#!/usr/bin/env bash
# Ghost7X installer for a fresh Ubuntu/Debian server.
#
# One command (downloads the installer and runs it; no clone needed):
#   curl -fsSL https://raw.githubusercontent.com/Config7x/Ghost7X/main/scripts/install.sh | sudo bash -s panel
# After install, run the panel with one word: ghost7x
#
# From a checkout:
#   sudo ./scripts/install.sh panel        # panel + service
#   sudo GHOST7X_PANEL_URL=https://panel.example.com GHOST7X_TOKEN=... \
#        ./scripts/install.sh agent        # agent + service
#   sudo ./scripts/install.sh update       # rebuild and restart
#   sudo ./scripts/install.sh uninstall    # remove the units, keep the data
#   sudo ./scripts/install.sh              # interactive menu
#
# The script installs Go when it is missing (apt, then the official tarball),
# builds from source, and falls back to prebuilt binaries in binaries/ or bin/.
# It never starts a service it could not configure.
set -euo pipefail

BIN_DIR=${GHOST7X_BIN_DIR:-/usr/local/bin}
DATA_DIR=${GHOST7X_DATA_DIR:-/var/lib/ghost7x}
CONF_DIR=${GHOST7X_CONF_DIR:-/etc/ghost7x}
UNIT_DIR=${GHOST7X_UNIT_DIR:-/etc/systemd/system}
GO_MIN=${GHOST7X_GO_MIN:-1.26}
NO_SYSTEMD=${GHOST7X_NO_SYSTEMD:-0}
SKIP_GO_INSTALL=${GHOST7X_SKIP_GO_INSTALL:-0}

# SRC_DIR is the project root: the script may sit in scripts/ or at the root of
# a release archive.
# When piped via stdin (curl | bash), BASH_SOURCE is unset; fall back to $0
# ("bash" -> ".", i.e. the current dir) and let ensure_source() fetch the tree.
SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
SRC_DIR="$(cd "$(dirname "$SCRIPT_PATH")" && pwd)"
if [[ ! -f "$SRC_DIR/go.mod" && -f "$SRC_DIR/../go.mod" ]]; then
	SRC_DIR="$(cd "$SRC_DIR/.." && pwd)"
fi

log() { echo "==> $*"; }
warn() { echo "هشدار: $*" >&2; }
die() {
	echo "خطا: $*" >&2
	exit 1
}

need_root() {
	if [[ ${EUID} -ne 0 ]]; then
		die "این اسکریپت باید با root اجرا شود: sudo $0 ${1:-}"
	fi
}

has() { command -v "$1" >/dev/null 2>&1; }

# go_version prints the installed Go version such as 1.26.8.
go_version() {
	local line
	line="$(go version 2>/dev/null || true)"
	[[ $line =~ go([0-9]+\.[0-9]+(\.[0-9]+)?) ]] || return 1
	echo "${BASH_REMATCH[1]}"
}

# version_ge A B is true when A >= B.
version_ge() {
	[[ "$(printf '%s\n%s\n' "$1" "$2" | sort -V | head -n1)" == "$2" ]]
}

go_usable() {
	has go || return 1
	local v
	v="$(go_version)" || return 1
	version_ge "$v" "$GO_MIN"
}

install_prereqs() {
	if has apt-get; then
		log "نصب پیش‌نیازها (curl، tar، ca-certificates، iproute2)"
		DEBIAN_FRONTEND=noninteractive apt-get update -qq || warn "apt-get update ناموفق بود؛ ادامه می‌دهیم"
		DEBIAN_FRONTEND=noninteractive apt-get install -y -qq ca-certificates curl tar iproute2 >/dev/null ||
			warn "نصب برخی پیش‌نیازها ناموفق بود"
	else
		warn "apt-get پیدا نشد؛ پیش‌نیازها باید از قبل نصب باشند (curl، tar، systemd)"
	fi
}

# ensure_go installs a usable Go: the distribution package first, then the
# official tarball.
ensure_go() {
	if go_usable; then
		log "Go $(go_version) موجود است"
		return 0
	fi
	if [[ $SKIP_GO_INSTALL == 1 ]]; then
		return 1
	fi
	if has apt-get && ! has go; then
		log "Go پیدا نشد؛ نصب golang-go از مخزن توزیع"
		DEBIAN_FRONTEND=noninteractive apt-get install -y -qq golang-go >/dev/null 2>&1 || true
		if go_usable; then
			log "Go $(go_version) نصب شد"
			return 0
		fi
	fi
	local arch full url tmp
	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	armv7l) arch=armv6l ;;
	*) die "معماری $(uname -m) پشتیبانی نمی‌شود" ;;
	esac
	full="${GHOST7X_GO_VERSION:-${GO_MIN}.0}"
	if has go; then
		log "نسخه‌ی Go ($(go_version)) قدیمی‌تر از $GO_MIN است؛ نصب نسخه‌ی رسمی $full"
	fi
	url="https://go.dev/dl/go${full}.linux-${arch}.tar.gz"
	tmp="$(mktemp -d)"
	log "دانلود $url"
	if has curl; then
		curl -fsSL "$url" -o "$tmp/go.tgz" || {
			rm -rf "$tmp"
			return 1
		}
	else
		wget -q "$url" -O "$tmp/go.tgz" || {
			rm -rf "$tmp"
			return 1
		}
	fi
	rm -rf /usr/local/go
	tar -C /usr/local -xzf "$tmp/go.tgz"
	rm -rf "$tmp"
	export PATH="/usr/local/go/bin:$PATH"
	hash -r
	if go_usable; then
		log "Go $(go_version) نصب شد"
		return 0
	fi
	warn "نصب خودکار Go ناموفق بود"
	return 1
}

# prebuilt_dir prints the first directory holding panel and agent binaries.
prebuilt_dir() {
	local d
	for d in "$SRC_DIR/binaries" "$SRC_DIR/bin" "$SRC_DIR/dist" "$SRC_DIR"; do
		if [[ -x "$d/panel" && -x "$d/agent" ]]; then
			echo "$d"
			return 0
		fi
		if [[ -f "$d/panel" && -f "$d/agent" ]]; then
			echo "$d"
			return 0
		fi
	done
	return 1
}

build_from_source() {
	log "ساخت باینری‌ها از سورس (این چند دقیقه طول می‌کشد)"
	local out
	out="$(mktemp -d)"
	(
		cd "$SRC_DIR"
		CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$out/panel" ./cmd/panel
		CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$out/agent" ./cmd/agent
		CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$out/ghostctl" ./cmd/ghostctl
	)
	install -m 0755 "$out/panel" "$BIN_DIR/ghost7x-panel"
	install -m 0755 "$out/agent" "$BIN_DIR/ghost7x-agent"
	install -m 0755 "$out/ghostctl" "$BIN_DIR/ghostctl"
	rm -rf "$out"
}

install_prebuilt() {
	local d
	d="$(prebuilt_dir)" || die "نه Go قابل استفاده هست و نه باینری آماده در binaries/ یا bin/"
	log "استفاده از باینری‌های آماده در $d"
	install -m 0755 "$d/panel" "$BIN_DIR/ghost7x-panel"
	install -m 0755 "$d/agent" "$BIN_DIR/ghost7x-agent"
	if [[ -f "$d/ghostctl" ]]; then
		install -m 0755 "$d/ghostctl" "$BIN_DIR/ghostctl"
	fi
}

# ensure_source fetches the Ghost7X source when the script runs without a
# checkout (e.g. piped from curl): the one-command install has no local tree.
ensure_source() {
	if [[ -f "$SRC_DIR/go.mod" ]]; then
		return 0
	fi
	local url tmp
	url="${GHOST7X_SOURCE_URL:-https://github.com/Config7x/Ghost7X/archive/refs/heads/main.tar.gz}"
	tmp="$(mktemp -d)"
	log "دانلود سورس Ghost7X"
	if has curl; then
		curl -fsSL "$url" -o "$tmp/src.tgz" || die "دانلود سورس ناموفق بود"
	else
		wget -q "$url" -O "$tmp/src.tgz" || die "دانلود سورس ناموفق بود"
	fi
	tar -C "$tmp" -xzf "$tmp/src.tgz"
	SRC_DIR="$(echo "$tmp"/Ghost7X-*)"
	[[ -f "$SRC_DIR/go.mod" ]] || die "سورس دانلودشده معتبر نیست"
}

# install_launcher puts the one-word `ghost7x` command on PATH: with no
# arguments it starts the panel on :8443 (or prints its address when the
# service is already running); arguments are passed to the panel binary.
install_launcher() {
	cat >"$BIN_DIR/ghost7x" <<EOF
#!/bin/sh
# ghost7x — run the Ghost7X panel with one word.
if [ \$# -eq 0 ] && command -v systemctl >/dev/null 2>&1 && systemctl is-active -q ghost7x-panel 2>/dev/null; then
	ip=\$(hostname -I 2>/dev/null | cut -d' ' -f1)
	echo "Ghost7X panel is already running: http://\${ip:-SERVER_IP}:8443"
	exit 0
fi
if [ \$# -eq 0 ]; then
	exec $BIN_DIR/ghost7x-panel -listen 0.0.0.0:8443 -data-dir /var/lib/ghost7x
fi
exec $BIN_DIR/ghost7x-panel "\$@"
EOF
	chmod 0755 "$BIN_DIR/ghost7x"
}

install_binaries() {
	mkdir -p "$BIN_DIR"
	ensure_source
	if [[ ${GHOST7X_USE_PREBUILT:-0} == 1 ]] || ! ensure_go; then
		install_prebuilt
	elif ! build_from_source; then
		warn "ساخت از سورس ناموفق بود؛ باینری آماده نصب می‌شود"
		install_prebuilt
	fi
	install_launcher
	systemd_unit_check
	log "باینری‌ها در $BIN_DIR نصب شدند"
}

systemd_unit_check() {
	if [[ $NO_SYSTEMD == 1 ]]; then
		warn "حالت بدون systemd: سرویس‌ها فعال نمی‌شوند"
		return 0
	fi
	has systemctl || die "systemctl پیدا نشد؛ این نصب به systemd نیاز دارد (برای آزمایش GHOST7X_NO_SYSTEMD=1 بدهید)"
	local state
	state="$(systemctl is-system-running 2>/dev/null || true)"
	case "$state" in
	running | degraded | starting | maintenance) ;;
	*) die "systemd در حال اجرا نیست (وضعیت: ${state:-unknown})؛ در کانتینر بدون systemd از GHOST7X_NO_SYSTEMD=1 استفاده کنید" ;;
	esac
}

install_unit() {
	local unit=$1
	install -m 0644 "$SRC_DIR/systemd/$unit" "$UNIT_DIR/$unit"
	if [[ $NO_SYSTEMD == 1 ]]; then
		return 0
	fi
	systemctl daemon-reload
}

# start_service enables and starts a unit, then proves it is running.
start_service() {
	local unit=$1 state
	if [[ $NO_SYSTEMD == 1 ]]; then
		echo
		echo "برای راه‌اندازی دستی: systemctl daemon-reload && systemctl enable --now $unit"
		return 0
	fi
	systemctl enable --now "$unit" >/dev/null 2>&1 || true
	for _ in $(seq 1 20); do
		state="$(systemctl is-active "$unit" 2>/dev/null || true)"
		if [[ $state == active ]]; then
			log "$unit فعال است"
			return 0
		fi
		sleep 0.5
	done
	echo "--- journalctl -u ${unit%.service} -n 20 ---" >&2
	journalctl -u "${unit%.service}" -n 20 --no-pager >&2 || true
	die "$unit راه‌اندازی نشد (وضعیت: ${state:-unknown})"
}

server_ip() {
	if has ip; then
		ip -4 route get 1.1.1.1 2>/dev/null | awk '{for (i=1;i<=NF;i++) if ($i=="src") {print $(i+1); exit}}'
	fi
}

install_panel() {
	need_root panel
	install_prereqs
	install_binaries
	mkdir -p "$DATA_DIR" "$CONF_DIR"
	chmod 0750 "$DATA_DIR"
	install_unit ghost7x-panel.service
	start_service ghost7x-panel.service

	local ip scheme
	ip="${GHOST7X_PUBLIC_IP:-$(server_ip)}"
	scheme="http"
	if grep -qE -- '-tls-cert|-tls-key' "$UNIT_DIR/ghost7x-panel.service" 2>/dev/null; then
		scheme="https"
	fi
	echo
	echo "پنل نصب شد."
	echo "اجرا با یک کلمه: ghost7x"
	echo "آدرس:  ${scheme}://${ip:-SERVER_IP}:8443"
	echo "بار اول گذرواژه‌ی مدیر را در همان صفحه تعیین کنید."
	echo "HTTPS: در تنظیمات دامنه را ثبت کنید (ACME) یا -tls-cert و -tls-key را به ExecStart اضافه کنید."
	echo "داده‌ها: $DATA_DIR"
	echo "لاگ:    journalctl -u ghost7x-panel -f"
}

install_agent() {
	need_root agent
	install_prereqs
	install_binaries
	mkdir -p "$CONF_DIR"
	chmod 0750 "$CONF_DIR"

	local url token name
	url=${GHOST7X_PANEL_URL:-}
	token=${GHOST7X_TOKEN:-}
	name=${GHOST7X_NAME:-$(hostname)}

	if [[ -z $url && -t 0 ]]; then
		read -rp "آدرس پنل (مثلاً https://panel.example.com): " url
	fi
	if [[ -z $token && -t 0 ]]; then
		read -rsp "توکن ثبت ایجنت: " token
		echo
	fi

	if [[ -f $CONF_DIR/agent.json && -z ${GHOST7X_TOKEN:-} ]]; then
		log "فایل $CONF_DIR/agent.json از قبل هست و دست‌نخورده می‌ماند"
	else
		printf '{\n  "panel_url": "%s",\n  "token": "%s",\n  "name": "%s"\n}\n' "$url" "$token" "$name" >"$CONF_DIR/agent.json"
		chmod 600 "$CONF_DIR/agent.json"
	fi
	install_unit ghost7x-agent.service

	# A service with an empty panel_url or token cannot connect: install it but
	# leave it stopped and say exactly what is missing.
	local configured_url configured_token
	configured_url="$(sed -n 's/.*"panel_url": *"\([^"]*\)".*/\1/p' "$CONF_DIR/agent.json" | head -n1)"
	configured_token="$(sed -n 's/.*"token": *"\([^"]*\)".*/\1/p' "$CONF_DIR/agent.json" | head -n1)"
	if [[ -z $configured_url || -z $configured_token ]]; then
		warn "panel_url یا token خالی است؛ سرویس نصب شد ولی راه‌اندازی نشد."
		echo "فایل $CONF_DIR/agent.json را پر کنید و بعد:"
		echo "  systemctl daemon-reload && systemctl enable --now ghost7x-agent"
		return 0
	fi
	start_service ghost7x-agent.service
	echo
	if [[ $NO_SYSTEMD == 1 ]]; then
		echo "ایجنت نصب شد. سرویس با systemctl enable --now ghost7x-agent راه می‌افتد."
	else
		echo "ایجنت نصب و فعال شد."
		echo "وضعیت: journalctl -u ghost7x-agent -f"
	fi
}

update_all() {
	need_root update
	install_binaries
	if [[ $NO_SYSTEMD == 1 ]]; then
		return 0
	fi
	systemctl daemon-reload
	for unit in ghost7x-panel.service ghost7x-agent.service; do
		if systemctl list-unit-files "$unit" >/dev/null 2>&1 && [[ -n "$(systemctl list-unit-files "$unit" 2>/dev/null | grep -F "$unit")" ]]; then
			systemctl restart "$unit" || warn "$unit ری‌استارت نشد"
			log "$unit به‌روزرسانی شد"
		fi
	done
}

uninstall_all() {
	need_root uninstall
	for unit in ghost7x-panel.service ghost7x-agent.service; do
		if [[ $NO_SYSTEMD != 1 ]] && has systemctl; then
			systemctl disable --now "$unit" >/dev/null 2>&1 || true
		fi
		rm -f "$UNIT_DIR/$unit"
	done
	if [[ $NO_SYSTEMD != 1 ]] && has systemctl; then
		systemctl daemon-reload
	fi
	rm -f "$BIN_DIR/ghost7x" "$BIN_DIR/ghost7x-panel" "$BIN_DIR/ghost7x-agent" "$BIN_DIR/ghostctl"
	echo "سرویس‌ها و باینری‌ها حذف شدند. داده‌ها در $DATA_DIR و $CONF_DIR دست‌نخورده مانده‌اند."
}

menu() {
	cat <<'EOF'

  ╔══════════════════════════════════════╗
  ║        Ghost7X  Installer            ║
  ╠══════════════════════════════════════╣
  ║  1) نصب پنل (Panel)                   ║
  ║  2) نصب ایجنت (Agent)                 ║
  ║  3) به‌روزرسانی                       ║
  ║  4) حذف سرویس‌ها                      ║
  ║  0) خروج                              ║
  ╚══════════════════════════════════════╝

EOF
}

usage() {
	cat <<'EOF'
استفاده: sudo ./scripts/install.sh [panel|agent|update|uninstall]

نصب با یک دستور (بدون کلون):
  curl -fsSL https://raw.githubusercontent.com/Config7x/Ghost7X/main/scripts/install.sh | sudo bash -s panel
اجرا با یک کلمه: ghost7x

  panel      نصب پنل و سرویس systemd آن
  agent      نصب ایجنت؛ آدرس پنل و توکن از GHOST7X_PANEL_URL و GHOST7X_TOKEN
  update     بازسازی باینری‌ها و ری‌استارت سرویس‌های نصب‌شده
  uninstall  حذف سرویس‌ها و باینری‌ها (داده‌ها می‌مانند)

متغیرهای محیطی: GHOST7X_PANEL_URL، GHOST7X_TOKEN، GHOST7X_NAME، GHOST7X_LISTEN،
GHOST7X_NO_SYSTEMD=1 (بدون سرویس)، GHOST7X_SKIP_GO_INSTALL=1 (فقط باینری آماده)
EOF
}

if [[ $# -gt 0 ]]; then
	case "$1" in
	panel) install_panel ;;
	agent) install_agent ;;
	update) update_all ;;
	uninstall) uninstall_all ;;
	-h | --help | help) usage ;;
	*) usage >&2; exit 2 ;;
	esac
	exit 0
fi

need_root
while true; do
	menu
	read -rp "انتخاب: " choice
	case "$choice" in
	1) install_panel ;;
	2) install_agent ;;
	3) update_all ;;
	4) uninstall_all ;;
	0) exit 0 ;;
	*) echo "گزینه‌ی نامعتبر." ;;
	esac
done
