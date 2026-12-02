<p align="center">
  <img src="assets/logo.svg" alt="Ghost7X" width="120">
</p>

<h1 align="center">Ghost7X</h1>

<p align="center">
  <b>Go tunnel manager with a central panel, 16 transports, smart path switching and a Telegram bot.</b>
</p>

<p align="center">
  <a href="https://github.com/Config7x/Ghost7X/releases/latest">
    <img src="https://img.shields.io/github/v/release/Config7x/Ghost7X?logo=github&label=release&color=8b5cf6" alt="Latest release">
  </a>
  <a href="https://github.com/Config7x/Ghost7X/actions/workflows/ci.yml">
    <img src="https://github.com/Config7x/Ghost7X/actions/workflows/ci.yml/badge.svg" alt="CI">
  </a>
  <a href="go.mod">
    <img src="https://img.shields.io/github/go-mod/go-version/Config7x/Ghost7X?logo=go&label=Go&color=8b5cf6" alt="Go version">
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/github/license/Config7x/Ghost7X?color=8b5cf6" alt="License">
  </a>
  <a href="https://github.com/Config7x/Ghost7X/stargazers">
    <img src="https://img.shields.io/github/stars/Config7x/Ghost7X?style=flat&logo=github&color=8b5cf6" alt="GitHub stars">
  </a>
</p>

<p align="center">
  <a href="docs/README.md">Documentation</a> ·
  <a href="README_FA.md">فارسی</a> ·
  <a href="CHANGELOG.md">Changelog</a> ·
  <a href="https://github.com/Config7x/Ghost7X/releases">Releases</a>
</p>

---

## What is Ghost7X?

Ghost7X manages tunnels between an **entry server** (where users connect) and
an **exit server** (where traffic leaves to the internet) — the classic
Iran ⇄ abroad setup. One **panel** controls every server and tunnel, an
**agent** runs on each server, and a **CLI** (`ghostctl`) covers checks and
diagnostics. The panel UI is Persian/English, RTL-aware, and the tunnel
engine speaks 16 transports, from plain TCP to QUIC, KCP and hand-crafted
raw carriers.

## Highlights

| Area | What you get |
|---|---|
| **Tunnel engine** | 16 transports, AEAD + X25519 record encryption, adaptive FEC, Smart Path (new connections move to the fastest measured path, with hysteresis and instant failover), Chameleon camouflage with a rotating time-key |
| **Panel** | Dashboard with a live map, servers, tunnels and GRE/VXLAN networks, per-tunnel speed test with charts, monthly quotas and rate limits, encrypted backup/restore, automatic HTTPS (ACME), auto-update with rollback (stable/beta channels), Ctrl+K command palette, first-run tour |
| **Agents** | One agent per server, enrolled with a one-time token, controlled from the panel over a reverse connection (default port 29001), re-pairing and per-server keys |
| **Telegram bot** | Status, servers, tunnels, restart, speed test, mute and periodic reports — from your phone |
| **CLI** | `ghostctl status`, `tunnels`, `restart`, `diagnose`, `speedtest`, `linktest`, `token`, `pin`, `check`, `doctor` |
| **Testing** | `go test ./...` plus a two-server acceptance script that exercises a real tunnel end to end |

## Quick Start

### 1. Install the panel

On a fresh Ubuntu/Debian server (with systemd), one command downloads and
installs it — no clone needed:

```bash
curl -fsSL https://raw.githubusercontent.com/Config7x/Ghost7X/main/scripts/install.sh | sudo bash -s panel
```

Then run it with one word — the tool's name:

```bash
ghost7x
```

The installer installs the prerequisites, installs Go if it is missing (first
`golang-go` from the distribution, then the official tarball), builds from
source and starts the panel as a systemd service. Without Go it can use the
prebuilt binaries from a release archive instead (`GHOST7X_USE_PREBUILT=1`).
`ghost7x` with no arguments opens the on-server terminal menu when the panel service is already running, and starts the panel on port 8443 when it is not.

Open `http://SERVER_IP:8443`. On first run the setup page asks for the admin
password. Data lives in `/var/lib/ghost7x/ghost7x.db`. HTTPS is enabled with
a domain + ACME, or with `-tls-cert` / `-tls-key`.

Prefer to clone first? `git clone https://github.com/Config7x/Ghost7X.git`,
then `sudo ./scripts/install.sh panel` from the checkout.

### 2. Install an agent on every other server

In the panel, add the server and copy its enrollment token, then on that
server, one command:

```bash
curl -fsSL https://raw.githubusercontent.com/Config7x/Ghost7X/main/scripts/install.sh | sudo GHOST7X_PANEL_URL=https://panel.example.com GHOST7X_TOKEN=<TOKEN> bash -s agent
```

Or from a clone:

```bash
sudo GHOST7X_PANEL_URL=https://panel.example.com GHOST7X_TOKEN=<TOKEN> \
  ./scripts/install.sh agent
```

Installing an agent without `GHOST7X_PANEL_URL` / `GHOST7X_TOKEN` does not
start the service — it only tells you what is missing. The equivalent manual
flow is:

```bash
bin/agent enroll -panel https://panel.example.com -token <TOKEN> -config /etc/ghost7x/agent.json
bin/agent -config /etc/ghost7x/agent.json
```

The agent talks to `ghostctl` over the local socket
`/var/lib/ghost7x/agent.sock`.

### 3. Create a tunnel

In the panel, open the tunnel wizard: pick the entry and exit servers, a
transport, the tunnel port and the forwarded ports. For a first deployment,
**TCP** is the simplest starting point.

### 4. Check it

```bash
ghostctl status     # live report from the agent (JSON)
ghostctl tunnels    # tunnel states
```

Or in the panel: Dashboard → tunnel status, and **Health Check** on the
server page. If you are unsure which transport to use, run a link test — it
measures RTT/jitter/loss over TCP and ICMP and recommends a transport:

```bash
ghostctl linktest -host 203.0.113.2 -port 443
```

## Architecture

```mermaid
flowchart TB
    OP([Operator]) -->|HTTPS :8443| PANEL[Panel<br/>web UI + API + SQLite]
    TG([Telegram]) -->|bot API| PANEL
    PANEL -->|reverse control :29001| IR[Agent — entry]
    PANEL -->|reverse control :29001| KH[Agent — exit]
    IR <-->|tunnel · 16 transports<br/>AEAD + FEC + Smart Path| KH
    IR -->|forwards ports| USERS([Users / services])
    KH -->|exit to the internet| NET([Internet])
```

- The **panel** is the only thing the operator touches: it keeps all state in
  SQLite and talks to agents over a reverse control connection.
- The **agents** move the traffic. Each tunnel binds a public port on the
  entry agent and forwards it through the tunnel to the exit agent.
- The **Telegram bot** is configured in the panel (bot token + admin chat)
  and drives the same API the web UI uses.

## Transports

| Transport | Description | Needs root / CAP_NET_RAW |
|---|---|---|
| `tcp` | Plain TCP | No |
| `tcpmux` | TCP with yamux multiplexing | No |
| `ws` / `wss` | WebSocket / WebSocket + TLS | No |
| `ws-mux` / `wss-mux` | WebSocket with multiplexing | No |
| `quic` | QUIC (UDP) | No |
| `kcp` / `udp-kcp-fec` | KCP over UDP, with FEC | No |
| `udp` | Plain UDP with minimal ARQ, no FEC | No |
| `pck` | PCK (TCP-based) | No |
| `stealth` | Stealth mode (TCP) | No |
| `paqet` | KCP inside hand-crafted TCP segments | Yes |
| `xdi` | ICMP echo carrier | Yes |
| `ip-spoof` | IPv4 with a spoofed source, direct only | Yes |
| `auto` | tcpmux + kcp + ws at once, with failover | No |

The `paqet`, `xdi` and `ip-spoof` carriers use raw sockets on Linux. For
`ip-spoof`, set `spoof_source`; the far side learns your real address from
the packets themselves and answers there.

## Panel

Dashboard, servers, tunnels, networks, speed test, usage, log, health and
settings (Telegram, backup, ACME, update) — with a live map, a speed-test
page with charts, a Ctrl+K command palette, tunnel rename, quota/limit
fields in the wizard, a monthly usage bar, inline help and a first-run tour.

**Quotas and limits.** The tunnel wizard takes a monthly quota (GB) and a
rate limit (Mbps). Usage is summed from real agent traffic; crossing the
quota switches the tunnel off, and at 80% a one-time warning is recorded in
the log, the panel and Telegram. Zero means unlimited.

**Private networks (GRE/VXLAN).** In *Networks*, give two servers, a link
type, tunnel addresses (/32) and, for VXLAN, a VNI. The panel fills the
public endpoints from the servers' addresses and the agent builds the link
with `ip link` / `ip addr` / `ip route` and reports its state. The host
kernel must have the `gre` or `vxlan` module (`modprobe gre` / `modprobe vxlan`).

**Backup and updates.** Backups are encrypted (Argon2id + ChaCha20-Poly1305).
Updates follow the stable/beta channels, verify an ed25519 signature and a
SHA-256 checksum, never downgrade, and ask separately before a major-version
change. A panel update keeps the previous binary and rolls back
automatically if the new version is not healthy within 30 seconds.

## Telegram bot

Set the bot token and admin chat in the panel settings, then pair the chat
with the panel's pairing code. Commands:

| Command | What it does |
|---|---|
| `/status` | Server and tunnel status |
| `/servers` and `/server NAME` | Server list, and one server's details (address, link transport, version, load, uptime, its tunnels) |
| `/tunnels` and `/tunnel NAME` | Tunnel list, and one tunnel's details (transport, direction, active carrier, RTT/loss, today's traffic, last failure cause, forwarded ports) |
| `/restart [name]` | Restart one tunnel or all |
| `/speedtest [name]` | Speed test through the tunnel |
| `/mute 30m\|2h\|1d` and `/unmute` | Silence notifications (up to 30 days); `/mute` alone shows the remaining time |
| `/report 6h\|12h\|24h\|off` | Periodic status reports |

While muted, notifications and periodic reports stop, but command replies
still work. The mute deadline is stored in the panel settings and survives a
restart.

## CLI

```bash
ghostctl status            # live report from the agent (JSON)
ghostctl tunnels           # tunnel states
ghostctl restart <id>      # restart a tunnel
ghostctl diagnose <id>     # health samples
ghostctl speedtest <id> -streams 4 -seconds 10
ghostctl linktest -host 203.0.113.2 -port 443
ghostctl transports | check -config ... | keygen | doctor
ghostctl token             # show (masked or full) tokens of a config
ghostctl pin -host ...     # pin the SPKI / TLS certificate of a host
```

### Terminal menu on the server

On the panel host, `ghost7x` opens a numbered colour menu with the same eight
sections as the panel — Servers, Tunnels, Speed test, Logs, Smart routing,
Health, Settings, Exit — with a green/amber/red status dot next to each
section. The Health screen prints the same table and "problems and causes" as
the panel health page. Since 0.3.4 the menu also manages the panel: add/edit/
delete servers and tunnels (with preflight before creating a tunnel),
edit settings, change the admin password, pair and test the Telegram bot,
export/import backups, install updates, and restart the panel. Passwords and
secrets are read without echo and never printed.

```bash
sudo ghost7x menu     # open the menu
sudo ghost7x          # menu if the panel is running, otherwise start the panel
ghost7x -list         # print the menu once and exit (no interaction)
ghost7x version
```

The menu talks to the panel over loopback with a local token
(`<data-dir>/menu.token`, 0600, root only) and needs no admin password.
Details in [`docs/cli.md`](docs/cli.md).

## Build

```bash
go build ./...
go build -o bin/panel ./cmd/panel
go build -o bin/agent ./cmd/agent
go build -o bin/ghostctl ./cmd/ghostctl
go build -o bin/ghost7x ./cmd/ghost7x
```

Go 1.26.2 or newer is required (`go.mod`).

## Testing

```bash
go test ./... -count=1
go test -race ./internal/agent ./internal/panel ./internal/tunnel -count=1
```

Raw-carrier tests run on loopback; if the host has no `CAP_NET_RAW` they
fail with a clear message instead of a hang.

### Two-server acceptance test

`scripts/acceptance-test.sh` runs five checks against a live panel, from a
machine that can reach the panel (and SSH into the exit server for the outage
test):

```bash
PANEL_URL=https://panel.example.com PANEL_ADMIN_PASS=... TUNNEL=main \
PROBE_URL=http://ENTRY_IP:8080/ EXIT_SSH=root@exit-host SMART_GROUP=main-group \
  ./scripts/acceptance-test.sh
```

1. Both agents online and the tunnel reports "up".
2. Real traffic through the tunnel's public port (`PROBE_URL`).
3. Speed test through the live carrier (panel speedtest API).
4. Stop the exit agent: the tunnel goes down, an alert appears, then it recovers.
5. The active path in a Smart group is the fastest measured one.

Exit code `0` means all passed, `1` a test failed, `2` only skips (a
required variable was not given). The script needs `curl` and `jq`.
The two-server run itself is still pending — the script is ready, the
environment was not.

## Troubleshooting

- **Port not open:** `ss -lntup | grep <port>` and the server firewall.
- **Raw carrier permission error:** run with `CAP_NET_RAW`, or
  `sudo setcap cap_net_raw+ep bin/agent`.
- **GRE/VXLAN `Unknown device type`:** load the kernel module
  (`modprobe gre` or `modprobe vxlan`).
- **Logs:** panel and agent log to stderr; under systemd, see them with
  `journalctl -u ghost7x-panel` / `journalctl -u ghost7x-agent`.

## Documentation

- [Installation & operations](docs/operations.md) — panel and agent install,
  systemd, backup, updates, troubleshooting.
- [Private networks](docs/networks.md) — GRE/VXLAN links and serving through them.
- [CLI](docs/cli.md) — every `ghostctl` command.
- [Changelog](CHANGELOG.md) — what changed in each version.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Bug reports and feature requests go
through the issue templates; security problems are **not** public issues —
see [SECURITY.md](SECURITY.md).

## License

MIT, see [LICENSE](LICENSE).
