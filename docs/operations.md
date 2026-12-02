# نصب و بهره‌برداری

## پیش‌نیاز

- لینوکس با systemd (Ubuntu/Debian). Go لازم نیست از قبل نصب باشد؛ اسکریپت نصب خودش نصبش می‌کند.
- برای حامل‌های `paqet`، `xdi` و `ip-spoof` توانایی `CAP_NET_RAW`.
- برای GRE/VXLAN ماژول کرنل `gre` یا `vxlan` روی هر دو سرور.

## نصب

با یک دستور (بدون کلون):

```bash
curl -fsSL https://raw.githubusercontent.com/Config7x/Ghost7X/main/scripts/install.sh | sudo bash -s panel
```

بعد پنل با یک کلمه اجرا می‌شود: `ghost7x` (اگر سرویس بالاست، آدرس پنل را چاپ می‌کند).

یا از روی کلون:

```bash
sudo ./scripts/install.sh panel
```

روی هر سرور دیگر (توکن یک‌بارمصرف را از صفحه‌ی سرورها بگیرید)، با یک دستور:

```bash
curl -fsSL https://raw.githubusercontent.com/Config7x/Ghost7X/main/scripts/install.sh | sudo GHOST7X_PANEL_URL=https://panel.example.com GHOST7X_TOKEN=<TOKEN> bash -s agent
```

یا از روی کلون:

```bash
sudo GHOST7X_PANEL_URL=https://panel.example.com GHOST7X_TOKEN=<TOKEN> \
  ./scripts/install.sh agent
```

اسکریپت به‌ترتیب:

1. پیش‌نیازها را با `apt-get` نصب می‌کند (`ca-certificates`، `curl`، `tar`، `iproute2`).
2. اگر Go نبود یا قدیمی‌تر از ۱.۲۶ بود، اول `golang-go` را از مخزن و بعد tarball رسمی `go.dev` را نصب می‌کند.
3. از سورس می‌سازد؛ اگر ساخت ممکن نبود یا `GHOST7X_USE_PREBUILT=1` دادید، باینری‌های آماده‌ی `binaries/` یا `bin/` را نصب می‌کند.
4. واحد systemd را می‌نویسد، `daemon-reload` می‌کند و سرویس را با `systemctl is-active` تأیید می‌کند؛ در صورت شکست لاگ سرویس را چاپ می‌کند.

فایل‌های اجرایی در `/usr/local/bin` (`ghost7x`، `ghost7x-panel`، `ghost7x-agent`، `ghostctl`) و پیکربندی در `/etc/ghost7x` می‌نشیند. داده‌ها در `/var/lib/ghost7x`. دستور `ghost7x` پنل را اجرا می‌کند.

پنل روی `http://SERVER_IP:8443` بالا می‌آید؛ بار اول همان صفحه گذرواژه‌ی مدیر را می‌گیرد. HTTPS با ثبت دامنه در تنظیمات (ACME) یا `-tls-cert`/`-tls-key` فعال می‌شود.

نصب ایجنت بدون `GHOST7X_PANEL_URL` و `GHOST7X_TOKEN` سرویس را راه نمی‌اندازد و می‌گوید چه چیزی کم است؛ بعد از پر کردن `/etc/ghost7x/agent.json`:

```bash
sudo systemctl daemon-reload && sudo systemctl enable --now ghost7x-agent
```

در کانتینر بدون systemd از `GHOST7X_NO_SYSTEMD=1` استفاده کنید؛ باینری‌ها نصب می‌شوند ولی سرویس فعال نمی‌شود.

## systemd

واحدها در `systemd/` هستند:

```bash
sudo cp systemd/ghost7x-panel.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now ghost7x-panel
journalctl -u ghost7x-panel -f
```

## بکاپ و بازگردانی

در تنظیمات، یک عبارت عبور (حداقل ۱۲ نویسه) بدهید و «دریافت پشتیبان» را بزنید. فایل با Argon2id و ChaCha20-Poly1305 رمز می‌شود و شامل دیتابیس و تنظیمات است. بازگردانی همان فایل و عبارت عبور را می‌خواهد.

## به‌روزرسانی

```bash
sudo ./scripts/install.sh update
```

باینری‌ها دوباره ساخته (یا از `binaries/` نصب) و سرویس‌های نصب‌شده ری‌استارت می‌شوند. برای آپدیت از داخل پنل، endpointهای `GET /api/update/check` و `POST /api/update/apply` با rollback خودکار هم هست.

## تست پذیرش روی دو سرور

```bash
PANEL_URL=https://panel.example.com PANEL_ADMIN_PASS=<از Vault> TUNNEL=main \
PROBE_URL=http://ENTRY_IP:8080/ EXIT_SSH=root@exit-host SMART_GROUP=main-group \
  ./scripts/acceptance-test.sh
```

| تست | چه چیزی را ثابت می‌کند | متغیر لازم |
|---|---|---|
| ۱ | تونل `up` است و هر دو سمت سالم‌اند | `TUNNEL` |
| ۲ | ۵ درخواست HTTP از پورت هدایت‌شده‌ی ورودی موفق‌اند | `PROBE_URL` |
| ۳ | اسپیدتست از مسیر زنده عدد Mbps می‌دهد | `TUNNEL` |
| ۴ | توقف ایجنت خروجی، تونل را down می‌کند، هشدار در `/api/events` ثبت می‌شود و بعد از بازگشت تونل برمی‌گردد | `EXIT_SSH` (ssh با کلید) |
| ۵ | مسیر فعال گروه Smart همان سریع‌ترین مسیر اندازه‌گیری‌شده است | `SMART_GROUP` |

کد خروج: ۰ همه قبول، ۱ شکست، ۲ فقط رد‌شده (متغیر اختیاری داده نشده). اسکریپت به `curl` و `jq` نیاز دارد و از API خود پنل استفاده می‌کند.

## گواهی

- خودکار: `panel_domain` + `panel_email` در تنظیمات؛ پنل با ACME (TLS-ALPN-01) گواهی می‌گیرد و در `<data-dir>/acme` کش می‌کند. پورت ۴۴۳ باید باز باشد.
- دستی: `-tls-cert` و `-tls-key`. فایل هنگام تغییر خودکار دوباره خوانده می‌شود؛ `SIGHUP` هم بارگذاری مجدد را اجباری می‌کند.

## کوتا

سهمیه‌ی ماهانه از جمع `usage_daily` محاسبه می‌شود. در ۸۰٪ هشدار یک‌باره و پس از عبور از سهمیه، تونل خاموش و رویداد ثبت می‌شود. سهمیه را در جادوگر یا ویرایش تونل صفر بگذارید تا بی‌نهایت شود.

## عیب‌یابی

```bash
ghostctl doctor                 # توانایی حامل‌های raw
ghostctl status                 # گزارش زنده‌ی ایجنت
ghostctl diagnose <tunnel-id>   # نمونه‌های سلامت
ghostctl linktest -host <peer> -port 443
ss -lntup | grep <port>
```

- `Unknown device type` هنگام ساخت لینک: `modprobe gre` یا `modprobe vxlan`.
- `permission denied` روی حامل raw: `sudo setcap cap_net_raw+ep /usr/local/bin/ghost7x-agent`.
- ربات تلگرام خاموش است ولی پنل کار می‌کند: ماژول تلگرام جداست و خطایش روی پنل و تونل اثر ندارد؛ لاگ پنل را ببینید.
- `scripts/install.sh` با «systemd در حال اجرا نیست» متوقف می‌شود: در کانتینر بدون systemd با `GHOST7X_NO_SYSTEMD=1` اجرا کنید و سرویس را دستی بالا بیاورید.
- ساخت از سورس شکست می‌خورد: با `GHOST7X_USE_PREBUILT=1` از باینری‌های `binaries/` نصب کنید، یا `GHOST7X_GO_VERSION` را به نسخه‌ی موجود روی `go.dev/dl` بدهید.
- نصب ایجنت سرویس را راه نمی‌اندازد: `/etc/ghost7x/agent.json` باید `panel_url` و `token` داشته باشد؛ توکن ۳۰ دقیقه اعتبار دارد و از صفحه‌ی سرورها دوباره گرفته می‌شود.
