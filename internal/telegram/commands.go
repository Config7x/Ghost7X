package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// reportTick is how often the bot checks whether a periodic report is due.
	reportTick = time.Second
	// maxMute is the longest period /mute accepts: 30 days.
	maxMute = 30 * 24 * time.Hour
	// minMute keeps a mistyped /mute from silencing the bot for seconds only.
	minMute = time.Minute
)

// reportChoices maps the values /report accepts to their period.
var reportChoices = map[string]time.Duration{
	"off": 0, "0": 0,
	"6": 6 * time.Hour, "6h": 6 * time.Hour,
	"12": 12 * time.Hour, "12h": 12 * time.Hour,
	"24": 24 * time.Hour, "24h": 24 * time.Hour, "1d": 24 * time.Hour,
}

// mute implements /mute [30m|2h|1d] and answers with the remaining time when
// called without an argument.
func (b *Bot) mute(ctx context.Context, chatID int64, args []string) error {
	if len(args) == 0 {
		until := b.be.MuteUntil(ctx)
		left := time.Until(until)
		if until.IsZero() || left <= 0 {
			return b.reply(ctx, chatID, "اعلان‌ها روشن است. برای خاموش کردن: /mute 30m")
		}
		return b.reply(ctx, chatID, fmt.Sprintf("اعلان‌ها %s دیگر خاموش است. /unmute برای روشن کردن.", humanDur(left)))
	}
	d, err := parseMute(args[0])
	if err != nil {
		return b.reply(ctx, chatID, "مدت نامعتبر: "+err.Error()+" — نمونه: /mute 30m یا /mute 2h یا /mute 1d")
	}
	if err := b.be.SetMuteUntil(ctx, time.Now().Add(d)); err != nil {
		return b.reply(ctx, chatID, "اعلان‌ها خاموش نشدند: "+err.Error())
	}
	return b.reply(ctx, chatID, fmt.Sprintf("اعلان‌ها برای %s خاموش شدند. گزارش دوره‌ای هم در این مدت ارسال نمی‌شود. /unmute برای روشن کردن.", humanDur(d)))
}

// setReport implements /report 6h|12h|24h|off and shows the current period when
// called without an argument.
func (b *Bot) setReport(ctx context.Context, chatID int64, args []string) error {
	if len(args) == 0 {
		every := b.be.ReportInterval(ctx)
		if every <= 0 {
			return b.reply(ctx, chatID, "گزارش دوره‌ای خاموش است. نمونه: /report 6h")
		}
		return b.reply(ctx, chatID, fmt.Sprintf("گزارش دوره‌ای هر %s ارسال می‌شود. /report off برای خاموش کردن.", humanDur(every)))
	}
	v := strings.ToLower(strings.TrimSpace(args[0]))
	every, ok := reportChoices[v]
	if !ok {
		return b.reply(ctx, chatID, "مقدار نامعتبر: "+args[0]+" — یکی از 6h، 12h، 24h یا off را بفرستید.")
	}
	if err := b.be.SetReportInterval(ctx, every); err != nil {
		return b.reply(ctx, chatID, "گزارش دوره‌ای تنظیم نشد: "+err.Error())
	}
	if every == 0 {
		return b.reply(ctx, chatID, "گزارش دوره‌ای خاموش شد.")
	}
	return b.reply(ctx, chatID, fmt.Sprintf("گزارش دوره‌ای از این پس هر %s ارسال می‌شود.", humanDur(every)))
}

// parseMute turns 30m, 2h, 1d or a bare number of minutes into a duration
// between one minute and thirty days.
func parseMute(s string) (time.Duration, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	var d time.Duration
	switch {
	case s == "":
		return 0, fmt.Errorf("مدت خالی است")
	case strings.HasSuffix(s, "d"):
		n, err := strconv.Atoi(strings.TrimSuffix(s, "d"))
		if err != nil {
			return 0, fmt.Errorf("مدت نامعتبر: %s", s)
		}
		d = time.Duration(n) * 24 * time.Hour
	case isDigits(s):
		n, err := strconv.Atoi(s)
		if err != nil {
			return 0, fmt.Errorf("مدت نامعتبر: %s", s)
		}
		d = time.Duration(n) * time.Minute
	default:
		v, err := time.ParseDuration(s)
		if err != nil {
			return 0, fmt.Errorf("مدت نامعتبر: %s", s)
		}
		d = v
	}
	if d < minMute || d > maxMute {
		return 0, fmt.Errorf("مدت باید بین ۱ دقیقه و ۳۰ روز باشد")
	}
	return d, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// humanDur renders a duration in Persian: 1 روز، 2 ساعت، 30 دقیقه.
func humanDur(d time.Duration) string {
	switch {
	case d >= 24*time.Hour && d%(24*time.Hour) == 0:
		return fmt.Sprintf("%d روز", int(d/(24*time.Hour)))
	case d >= time.Hour && d%time.Hour == 0:
		return fmt.Sprintf("%d ساعت", int(d/time.Hour))
	default:
		minutes := int((d + time.Minute - 1) / time.Minute)
		if minutes < 1 {
			minutes = 1
		}
		return fmt.Sprintf("%d دقیقه", minutes)
	}
}
