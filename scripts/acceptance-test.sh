#!/usr/bin/env bash
# Ghost7X acceptance test for two real servers.
#
# Run it from a machine that can reach the panel (and, for the outage test, SSH
# into the exit server). It talks to the panel's own HTTP API, so it measures
# what the operator sees.
#
#   PANEL_URL=https://panel.example.com PANEL_ADMIN_PASS=... TUNNEL=main \
#   PROBE_URL=http://ENTRY_IP:8080/ EXIT_SSH=root@exit-host SMART_GROUP=main-group \
#     ./scripts/acceptance-test.sh
#
# Tests, in order:
#   1. both agents online and the tunnel reports "up"
#   2. real traffic through the tunnel's public port (PROBE_URL)
#   3. speed test through the live carrier (panel speedtest API)
#   4. stop the exit agent and see the tunnel go down with an alert, then recover
#   5. the active path in a Smart group is the fastest measured one
#
# Exit status: 0 all passed, 1 a test failed, 2 only skips (missing variables).
set -uo pipefail

PANEL_URL=${PANEL_URL:?PANEL_URL is required, for example https://panel.example.com}
TUNNEL=${TUNNEL:?TUNNEL is required: the tunnel name shown in the panel}
PROBE_URL=${PROBE_URL:-}
EXIT_SSH=${EXIT_SSH:-}
SMART_GROUP=${SMART_GROUP:-}
DOWN_WAIT=${DOWN_WAIT:-120}
UP_WAIT=${UP_WAIT:-180}
SPEED_SECONDS=${SPEED_SECONDS:-10}

PANEL_URL=${PANEL_URL%/}
WORK="$(mktemp -d)"
JAR="$WORK/cookies"
CSRF=""

fail_count=0
skip_count=0
pass_count=0

cleanup() { rm -rf "$WORK"; }
trap cleanup EXIT

say() { echo "==> $*"; }
pass() {
	pass_count=$((pass_count + 1))
	echo "PASS  $*"
}
fail() {
	fail_count=$((fail_count + 1))
	echo "FAIL  $*" >&2
}
skip() {
	skip_count=$((skip_count + 1))
	echo "SKIP  $*"
}

for cmd in curl jq; do
	command -v "$cmd" >/dev/null 2>&1 || {
		echo "نیاز به $cmd دارید" >&2
		exit 1
	}
done
if [[ -z ${PANEL_ADMIN_PASS:-} ]]; then
	echo "PANEL_ADMIN_PASS لازم است (گذرواژه‌ی مدیر پنل؛ در Vault نگه دارید)." >&2
	exit 1
fi

# api METHOD PATH [BODY] prints the response body.
api() {
	local method=$1 path=$2 body=${3:-}
	local args=(-sS -X "$method" -b "$JAR" -c "$JAR" -H "Content-Type: application/json")
	[[ -n $CSRF ]] && args+=(-H "X-CSRF: $CSRF")
	[[ -n $body ]] && args+=(-d "$body")
	curl "${args[@]}" "$PANEL_URL$path"
}

# api_code METHOD PATH [BODY] prints the HTTP status.
api_code() {
	local method=$1 path=$2 body=${3:-}
	local args=(-sS -o /dev/null -w '%{http_code}' -X "$method" -b "$JAR" -c "$JAR" -H "Content-Type: application/json")
	[[ -n $CSRF ]] && args+=(-H "X-CSRF: $CSRF")
	[[ -n $body ]] && args+=(-d "$body")
	curl "${args[@]}" "$PANEL_URL$path"
}

state() { api GET /api/state; }

# tunnel_json prints the panel's view of $TUNNEL as one JSON object.
tunnel_json() { state | jq -c --arg n "$TUNNEL" '.tunnels[] | select(.name == $n)'; }

tunnel_field() { tunnel_json | jq -r "$1" 2>/dev/null; }

tunnel_up() { [[ "$(tunnel_field '.status.state')" == "up" ]]; }

# wait_for SECONDS COMMAND... — true when COMMAND succeeds in time.
wait_for() {
	local deadline=$((SECONDS + $1))
	shift
	while ((SECONDS < deadline)); do
		if "$@"; then return 0; fi
		sleep 2
	done
	return 1
}

# ---- login ---------------------------------------------------------------
login_body="$(jq -n --arg p "$PANEL_ADMIN_PASS" '{password:$p}')"
if [[ "$(api_code POST /api/login "$login_body")" != "200" ]]; then
	echo "ورود به پنل ناموفق بود؛ PANEL_URL و PANEL_ADMIN_PASS را بررسی کنید." >&2
	exit 1
fi
CSRF="$(api GET /api/session | jq -r '.csrf // empty')"
say "ورود موفق به $PANEL_URL"

# ---- test 1: both sides up ----------------------------------------------
if [[ -z "$(tunnel_json)" ]]; then
	echo "تونل $TUNNEL در پنل پیدا نشد." >&2
	exit 1
fi
TUNNEL_ID="$(tunnel_field '.id')"

if wait_for 60 tunnel_up; then
	pass "1) تونل $TUNNEL برقرار است (هر دو سمت)"
else
	fail "1) تونل $TUNNEL برقرار نشد (state=$(tunnel_field '.status.state'), علت=$(tunnel_field '.status.down_reason // .status.last_error'))"
fi

# ---- test 2: real traffic through the tunnel ----------------------------
if [[ -z $PROBE_URL ]]; then
	skip "2) ترافیک عبوری: PROBE_URL داده نشد (مثلاً http://ENTRY_IP:8080/ روی پورت هدایت‌شده)"
else
	ok=0
	bytes=0
	for _ in 1 2 3 4 5; do
		code_size="$(curl -sS -o "$WORK/probe" -w '%{http_code} %{size_download}' --max-time 20 "$PROBE_URL" 2>/dev/null || true)"
		read -r code size <<<"$code_size"
		if [[ $code == 200 && ${size:-0} -gt 1000 ]]; then
			ok=$((ok + 1))
			bytes=$size
		fi
	done
	if [[ $ok -ge 4 ]]; then
		pass "2) ترافیک عبوری: $ok/5 درخواست موفق، ${bytes} بایت در آخرین پاسخ"
	else
		fail "2) ترافیک عبوری: فقط $ok/5 درخواست موفق از $PROBE_URL"
	fi
fi

# ---- test 3: speed test through the carrier -----------------------------
# speed_of TUNNEL_ID prints the measured Mbps.
speed_of() {
	local id=$1 cmd body mbps deadline
	body="$(api POST "/api/tunnels/$id/speedtest" "{\"streams\":4,\"seconds\":$SPEED_SECONDS}")"
	cmd="$(jq -r '.command // empty' <<<"$body" 2>/dev/null)"
	[[ -n $cmd ]] || return 1
	deadline=$((SECONDS + SPEED_SECONDS + 60))
	while ((SECONDS < deadline)); do
		body="$(api GET "/api/commands/$cmd")"
		if [[ "$(jq -r '.done // false' <<<"$body" 2>/dev/null)" == "true" ]]; then
			mbps="$(jq -r '.result // empty' <<<"$body" | jq -r '.mbps // empty' 2>/dev/null)"
			if [[ -n $mbps ]]; then
				echo "$mbps"
				return 0
			fi
			return 1
		fi
		sleep 2
	done
	return 1
}

MAIN_MBPS=""
if [[ "$(tunnel_field '.status.state')" != "up" ]]; then
	fail "3) تست سرعت: تونل بالا نیست (state=$(tunnel_field '.status.state'))"
elif MAIN_MBPS="$(speed_of "$TUNNEL_ID")" && [[ -n $MAIN_MBPS ]]; then
	pass "3) تست سرعت از مسیر تونل: ${MAIN_MBPS} Mbps"
else
	fail "3) تست سرعت اجرا نشد (speedtest را در تنظیمات تونل بررسی کنید)"
	MAIN_MBPS=""
fi

# ---- test 4: outage and alert -------------------------------------------
if [[ -z $EXIT_SSH ]]; then
	skip "4) قطع تونل و هشدار: EXIT_SSH داده نشد (مثلاً root@exit-host)"
else
	before="$(date +%s)"
	say "توقف ایجنت روی $EXIT_SSH"
	if ! ssh -o BatchMode=yes -o ConnectTimeout=10 "$EXIT_SSH" 'systemctl stop ghost7x-agent'; then
		fail "4) توقف ایجنت روی $EXIT_SSH ناموفق بود"
	else
		down=1
		for _ in $(seq 1 $((DOWN_WAIT / 2))); do
			if [[ "$(tunnel_field '.status.state')" != "up" ]]; then
				down=0
				break
			fi
			sleep 2
		done
		if [[ $down == 0 ]]; then
			pass "4الف) تونل پس از قطع ایجنت به‌عنوان down دیده شد"
		else
			fail "4الف) تونل بعد از $DOWN_WAIT ثانیه هنوز down نشد"
		fi

		alerted="$(api GET "/api/events?kind=tunnel&limit=100" |
			jq -r --arg id "$TUNNEL_ID" --argjson t "$before" \
				'[.[] | select(.subject == $id and (.message | test("went down|degraded")))] | length' 2>/dev/null)"
		if [[ ${alerted:-0} -ge 1 ]]; then
			pass "4ب) هشدار قطعی در رویدادهای پنل ثبت شد ($alerted رویداد)"
		else
			fail "4ب) رویداد هشدار برای قطعی ثبت نشد"
		fi

		say "راه‌اندازی دوباره‌ی ایجنت روی $EXIT_SSH"
		ssh -o BatchMode=yes -o ConnectTimeout=10 "$EXIT_SSH" 'systemctl start ghost7x-agent' || true
		if wait_for "$UP_WAIT" tunnel_up; then
			pass "4ج) تونل بعد از بازگشت ایجنت دوباره برقرار شد"
		else
			fail "4ج) تونل بعد از $UP_WAIT ثانیه برنگشت"
		fi
	fi
fi

# ---- test 5: fastest path in a Smart group ------------------------------
if [[ -z $SMART_GROUP ]]; then
	skip "5) سوییچ به سریع‌ترین مسیر: SMART_GROUP داده نشد"
else
	group_ids="$(state | jq -r --arg g "$SMART_GROUP" '.tunnels[] | select(.smart_group == $g) | .id' 2>/dev/null)"
	if [[ -z $group_ids ]]; then
		fail "5) گروه Smart با نام $SMART_GROUP تونلی ندارد"
	else
		best_mbps=0
		best_id=""
		for id in $group_ids; do
			[[ "$(state | jq -r --arg id "$id" '.tunnels[] | select(.id == $id) | .status.state')" == "up" ]] || continue
			mbps="$(speed_of "$id")" || continue
			say "  $(state | jq -r --arg id "$id" '.tunnels[] | select(.id == $id) | .name'): ${mbps} Mbps"
			if awk -v a="$mbps" -v b="$best_mbps" 'BEGIN{exit !(a>b)}'; then
				best_mbps=$mbps
				best_id=$id
			fi
		done
		if [[ -z $best_id ]]; then
			fail "5) هیچ تونلی در گروه بالا نبود؛ سوییچ سنجیده نشد"
		else
			active=""
			for _ in $(seq 1 45); do
				active="$(tunnel_field '.status.smart.active')"
				[[ -n $active && $active != "null" ]] && break
				sleep 2
			done
			active_score="$(state | jq -r --arg a "$active" 'first(.tunnels[] | select(.id == $a) | .status.smart.candidates[] | select(.tunnel_id == $a) | .score) // empty' 2>/dev/null)"
			if [[ $active == "$best_id" ]]; then
				pass "5) مسیر فعال ($active) همان سریع‌ترین مسیر است (${best_mbps} Mbps)"
			else
				fail "5) مسیر فعال '$active' سریع‌ترین نیست؛ سریع‌ترین $best_id با ${best_mbps} Mbps است (score مسیر فعال: ${active_score:-?})"
			fi
		fi
	fi
fi

# ---- summary -------------------------------------------------------------
echo
echo "خلاصه: $pass_count موفق، $fail_count ناموفق، $skip_count رد‌شده"
if [[ $fail_count -gt 0 ]]; then
	exit 1
fi
if [[ $skip_count -gt 0 ]]; then
	exit 2
fi
exit 0
