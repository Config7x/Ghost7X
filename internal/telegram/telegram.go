// Package telegram talks to the Telegram Bot API for the panel's management
// bot: long polling for commands, sending replies and pushing alerts. The
// bot is optional and isolated from the panel so a broken token, a blocked
// network or a hanging request can never stop a tunnel or the web UI.
package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

// DefaultAPIBase is the public Bot API; a relay address can replace it when
// api.telegram.org is blocked.
const DefaultAPIBase = "https://api.telegram.org"

// Config describes one bot connection. Token is never logged.
type Config struct {
	Token    string
	APIBase  string        // empty means DefaultAPIBase
	ProxyURL string        // http://, https:// or socks5://[user:pass@]host:port
	Timeout  time.Duration // per request, default 45s
	Logger   Logger        // optional
}

// Logger is the small logging surface the package needs.
type Logger interface {
	Printf(format string, args ...any)
}

// Update is one getUpdates entry.
type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message"`
}

// Message is the subset of a Telegram message the bot reads.
type Message struct {
	MessageID int64  `json:"message_id"`
	From      *User  `json:"from"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
}

// User is the sender.
type User struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
}

// Chat identifies where a message came from.
type Chat struct {
	ID    int64  `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
}

// Client is a minimal Bot API client.
type Client struct {
	token string
	base  string
	hc    *http.Client
	log   Logger
}

func (c *Client) logf(format string, args ...any) {
	if c.log != nil {
		c.log.Printf(format, args...)
	}
}

// NewClient validates the config and builds an HTTP client, applying the
// proxy when one is configured.
func NewClient(cfg Config) (*Client, error) {
	token := strings.TrimSpace(cfg.Token)
	if token == "" {
		return nil, errors.New("telegram: empty bot token")
	}
	base := strings.TrimRight(strings.TrimSpace(cfg.APIBase), "/")
	if base == "" {
		base = DefaultAPIBase
	}
	if _, err := url.Parse(base); err != nil {
		return nil, fmt.Errorf("telegram: bad api base: %w", err)
	}
	tr := &http.Transport{
		DialContext:         (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
		TLSHandshakeTimeout: 15 * time.Second,
		MaxIdleConns:        4,
		IdleConnTimeout:     90 * time.Second,
	}
	if cfg.ProxyURL != "" {
		u, err := url.Parse(cfg.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("telegram: bad proxy url: %w", err)
		}
		if u.Scheme == "socks5" || u.Scheme == "socks5h" {
			var auth *proxy.Auth
			if u.User != nil {
				pw, _ := u.User.Password()
				auth = &proxy.Auth{User: u.User.Username(), Password: pw}
			}
			d, err := proxy.SOCKS5("tcp", u.Host, auth, &net.Dialer{Timeout: 15 * time.Second})
			if err != nil {
				return nil, fmt.Errorf("telegram: socks5 proxy: %w", err)
			}
			tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				type ctxDialer interface {
					DialContext(context.Context, string, string) (net.Conn, error)
				}
				if cd, ok := d.(ctxDialer); ok {
					return cd.DialContext(ctx, network, addr)
				}
				return d.Dial(network, addr)
			}
		} else {
			tr.Proxy = http.ProxyURL(u)
		}
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 45 * time.Second
	}
	return &Client{
		token: token,
		base:  base,
		hc:    &http.Client{Timeout: timeout, Transport: tr},
		log:   cfg.Logger,
	}, nil
}

// apiBase returns the bot-scoped base URL. It is kept out of error messages
// so a token cannot leak through a log line.
func (c *Client) apiBase() string { return c.base + "/bot" + c.token }

type apiResponse struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
	ErrorCode   int             `json:"error_code"`
	Parameters  *struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

// retryAfterError is returned when Telegram asks the bot to slow down.
type retryAfterError struct{ seconds int }

func (e retryAfterError) Error() string {
	return fmt.Sprintf("telegram: rate limited for %ds", e.seconds)
}

func (c *Client) call(ctx context.Context, method string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiBase()+"/"+method, strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("telegram: build request failed")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.hc.Do(req)
	if err != nil {
		// Deliberately no URL in the message: it carries the token.
		return fmt.Errorf("telegram: %s request failed: %w", method, redactErr(err))
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("telegram: %s read failed: %w", method, err)
	}
	var ar apiResponse
	if err := json.Unmarshal(body, &ar); err != nil {
		return fmt.Errorf("telegram: %s returned %d with a non-JSON body", method, res.StatusCode)
	}
	if !ar.OK {
		if ar.ErrorCode == 429 && ar.Parameters != nil {
			return retryAfterError{seconds: ar.Parameters.RetryAfter}
		}
		desc := ar.Description
		if desc == "" {
			desc = fmt.Sprintf("http %d", res.StatusCode)
		}
		return fmt.Errorf("telegram: %s failed: %s", method, desc)
	}
	if out != nil && len(ar.Result) > 0 {
		if err := json.Unmarshal(ar.Result, out); err != nil {
			return fmt.Errorf("telegram: %s result: %w", method, err)
		}
	}
	return nil
}

// redactErr strips request URLs from transport errors, which would otherwise
// contain the bot token.
func redactErr(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("%s %s: %w", ue.Op, redactURL(ue.URL), ue.Err)
	}
	return err
}

func redactURL(raw string) string {
	if i := strings.Index(raw, "/bot"); i >= 0 {
		return raw[:i] + "/bot<token>"
	}
	return raw
}

// GetMe validates the token and returns the bot user.
func (c *Client) GetMe(ctx context.Context) (User, error) {
	var u User
	err := c.call(ctx, "getMe", url.Values{}, &u)
	return u, err
}

// GetUpdates long-polls for new messages.
func (c *Client) GetUpdates(ctx context.Context, offset int64, wait time.Duration) ([]Update, error) {
	form := url.Values{}
	form.Set("timeout", fmt.Sprintf("%d", int(wait.Seconds())))
	if offset > 0 {
		form.Set("offset", fmt.Sprintf("%d", offset))
	}
	form.Set("allowed_updates", `["message"]`)
	var ups []Update
	err := c.call(ctx, "getUpdates", form, &ups)
	return ups, err
}

// SendMessage posts text to one chat.
func (c *Client) SendMessage(ctx context.Context, chatID int64, text string) error {
	form := url.Values{}
	form.Set("chat_id", fmt.Sprintf("%d", chatID))
	form.Set("text", text)
	form.Set("disable_web_page_preview", "true")
	return c.call(ctx, "sendMessage", form, nil)
}
