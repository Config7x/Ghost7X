# Ghost7X

ابزار تونل و مدیریت سرور به زبان Go: پنل وب، ایجنت، و تونل با ۱۶ حامل مختلف.

> وضعیت پروژه: هسته‌ی تونل، پنل و ایجنت کامل و تست‌شده است؛ تلگرام (با `/servers`، `/server`، `/tunnels`، `/tunnel`، `/mute` و گزارش دوره‌ای)، شبکه‌های خصوصی GRE/VXLAN، اسپیدتست از مسیر تونل، کوتا و محدودیت ترافیک، تست لینک، اتصال معکوس ایجنت، آپدیت با rollback و کانال stable/beta، CLI، گواهی خودکار ACME، نصب‌کننده‌ی خودکار و اسکریپت تست پذیرش هم پیاده شده‌اند. فهرست دقیق تغییرها در `CHANGELOG.md` آمده است.

## اجزا

| جزء | مسیر | کار |
|---|---|---|
| پنل | `cmd/panel` | رابط وب، API، دیتابیس SQLite، مدیریت سرورها، تونل‌ها و شبکه‌ها |
| ایجنت | `cmd/agent` | روی هر سرور اجرا می‌شود، تونل و لینک خصوصی را بالا می‌آورد |
| CLI | `cmd/ghostctl` | بررسی پیکربندی، وضعیت زنده، تست سرعت و تست لینک |
| تونل | `internal/tunnel` | حامل‌ها، لایه‌ی رمز AEAD، FEC، Smart Path، اسپیدتست |
| شبکه | `internal/agent/netplan.go` | ساخت و نگهداری لینک GRE/VXLAN با فرمان‌های `ip` |
| تست لینک | `internal/linktest` | RTT/jitter/loss روی TCP و ICMP و پیشنهاد ترنسپورت |
| تلگرام | `internal/telegram` | ربات مدیریتی با پراکسی و قفل چت مدیر |

## نصب

روی سرور تازه‌ی Ubuntu یا Debian (با systemd):

```bash
sudo ./scripts/install.sh panel    # پنل روی پورت 8443
sudo GHOST7X_PANEL_URL=https://panel.example.com GHOST7X_TOKEN=<TOKEN> \
  ./scripts/install.sh agent      # روی هر سرور دیگر
```

اسکریپت پیش‌نیازها را نصب می‌کند، اگر Go نبود خودش نصب می‌کند (اول `golang-go` از مخزن، بعد tarball رسمی)، از سورس می‌سازد و واحد systemd را راه می‌اندازد. بدون Go هم می‌توان از باینری‌های آماده‌ی `binaries/` استفاده کرد: `GHOST7X_USE_PREBUILT=1`. جزئیات و عیب‌یابی در [`docs/operations.md`](docs/operations.md).

## ساخت

```bash
go build ./...
go build -o bin/panel ./cmd/panel
go build -o bin/agent ./cmd/agent
go build -o bin/ghostctl ./cmd/ghostctl
```

## اجرای پنل

```bash
bin/panel -listen 0.0.0.0:8443 -data-dir /var/lib/ghost7x
```

بار اول صفحه‌ی راه‌اندازی باز می‌شود و گذرواژه‌ی مدیر را می‌گیرد. داده‌ها در `<data-dir>/ghost7x.db` ذخیره می‌شوند.

### گواهی HTTPS

در تنظیمات پنل دامنه و ایمیل را وارد کنید و «گواهی خودکار فعال» را روشن نگه دارید. پنل با ACME (Let's Encrypt) روی همان پورت TLS گواهی می‌گیرد و در `<data-dir>/acme` کش می‌کند. برای گواهی دستی، `-tls-cert` و `-tls-key` را بدهید؛ فایل‌ها هنگام تغییر خودکار دوباره خوانده می‌شوند و `SIGHUP` هم بارگذاری مجدد را اجباری می‌کند.

## ثبت ایجنت

```bash
bin/agent enroll -panel https://panel.example.com -token <TOKEN> -config /etc/ghost7x/agent.json
bin/agent -config /etc/ghost7x/agent.json
```

ایجنت روی سوکت محلی `/var/lib/ghost7x/agent.sock` با `ghostctl` حرف می‌زند.

## حامل‌ها

| حامل | توضیح | نیاز به root |
|---|---|---|
| `tcp` | TCP ساده | نه |
| `tcpmux` | TCP با yamux | نه |
| `ws` / `wss` | WebSocket / WebSocket+TLS | نه |
| `ws-mux` / `wss-mux` | WebSocket با multiplex | نه |
| `quic` | QUIC (UDP) | نه |
| `kcp` / `udp-kcp-fec` | KCP روی UDP، با FEC | نه |
| `udp` | UDP ساده با ARQ حداقلی، بدون FEC | نه |
| `pck` | PCK (TCP مبدل) | نه |
| `stealth` | حالت پنهان‌کار | نه |
| `paqet` | KCP داخل سگمنت‌های TCP دست‌ساز | بله (CAP_NET_RAW) |
| `xdi` | حامل ICMP echo | بله (CAP_NET_RAW) |
| `ip-spoof` | IPv4 با منبع جعلی، فقط جهت direct | بله (CAP_NET_RAW) |
| `auto` | tcpmux + kcp + ws به‌طور همزمان با failover | نه |

حامل‌های `paqet`، `xdi` و `ip-spoof` روی لینوکس با raw socket کار می‌کنند و نیاز به `CAP_NET_RAW` دارند. برای `ip-spoof` گزینه‌ی `spoof_source` را تنظیم کنید؛ طرف مقابل آدرس واقعی شما را از خود بسته‌ها یاد می‌گیرد و پاسخ را همان‌جا می‌فرستد.

## کوتا و محدودیت

در جادوگر تونل، سهمیه‌ی ماهانه (گیگابایت) و محدودیت سرعت (Mbps) را وارد کنید. مصرف از ترافیک واقعی ایجنت در جدول `usage_daily` جمع می‌شود؛ عبور از سهمیه تونل را خاموش می‌کند و در ۸۰٪ هشدار یک‌باره در لاگ، پنل و تلگرام ثبت می‌شود. صفر یعنی بی‌نهایت.

## شبکه‌های خصوصی GRE/VXLAN

از بخش «شبکه‌ها» دو سرور، نوع لینک، آدرس‌های تونل (/32) و برای VXLAN شماره‌ی VNI را بدهید. پنل نقطه‌های عمومی را از آدرس سرورها پر می‌کند و ایجنت با `ip link`/`ip addr`/`ip route` لینک را می‌سازد و وضعیت را گزارش می‌کند. برای ساخت لینک، هسته‌ی میزبان باید ماژول `gre` یا `vxlan` داشته باشد.

## اسپیدتست و تست لینک

دکمه‌ی «تست سرعت» روی هر تونل، چند استریم رمزگذاری‌شده تا سینک خروجی باز می‌کند و Mbps میانگین، اوج، صدک ۹۵، RTT و افت بسته را برمی‌گرداند؛ همان تست از تلگرام با `/speedtest <نام تونل>` هم در دسترس است. «تست لینک» روی یک سرور، RTT/jitter/loss را با TCP و ICMP می‌سنجد و حامل پیشنهادی را می‌گوید.

## تلگرام

در تنظیمات پنل، توکن ربات و چت مدیر را بدهید؛ سپس چت را با کد جفت‌سازی پنل به حساب وصل کنید. دستورها:

| دستور | کار |
|---|---|
| `/status` | وضعیت سرورها و تونل‌ها |
| `/servers` و `/server NAME` | فهرست سرورها و جزئیات یک سرور |
| `/tunnels` و `/tunnel NAME` | فهرست تونل‌ها و جزئیات یک تونل |
| `/restart [نام]` | راه‌اندازی دوباره‌ی یک تونل یا همه |
| `/speedtest [نام]` | تست سرعت از مسیر تونل |
| `/mute 30m\|2h\|1d` و `/unmute` | خاموش/روشن کردن اعلان‌ها تا ۳۰ روز |
| `/report 6h\|12h\|24h\|off` | گزارش دوره‌ای وضعیت |

در بازه‌ی mute اعلان‌ها و گزارش دوره‌ای ارسال نمی‌شوند ولی پاسخ دستورها می‌آید. مهلت mute در تنظیمات پنل ذخیره می‌شود و با ری‌استارت از دست نمی‌رود.

## CLI

```bash
ghostctl status            # گزارش زنده‌ی ایجنت (JSON)
ghostctl tunnels           # وضعیت تونل‌ها
ghostctl restart <id>      # راه‌اندازی دوباره
ghostctl diagnose <id>     # نمونه‌های سلامت
ghostctl speedtest <id> -streams 4 -seconds 10
ghostctl linktest -host 203.0.113.2 -port 443
ghostctl transports | check -config ... | keygen | doctor
```

## عیب‌یابی

- پورت باز نیست: `ss -lntup | grep <port>` و فایروال سرور را بررسی کنید.
- حامل raw خطای permission می‌دهد: با `CAP_NET_RAW` اجرا کنید یا `sudo setcap cap_net_raw+ep bin/agent`.
- لینک GRE/VXLAN خطای `Unknown device type` می‌دهد: ماژول کرنل را بارگذاری کنید (`modprobe gre` یا `modprobe vxlan`).
- لاگ پنل و ایجنت روی stderr می‌رود؛ با systemd در journalctl دیده می‌شود.

## مستندات

راهنمای نصب و بهره‌برداری، شبکه‌های خصوصی و CLI در [`docs/`](docs/README.md) است.

## تست

```bash
go test ./... -count=1
go test -race ./internal/agent ./internal/panel ./internal/tunnel -count=1
```

تست‌های حامل‌های raw روی loopback اجرا می‌شوند و اگر میزبان `CAP_NET_RAW` نداشته باشد با پیام روشن رد می‌شوند.

### تست پذیرش روی دو سرور

```bash
PANEL_URL=https://panel.example.com PANEL_ADMIN_PASS=<از Vault> TUNNEL=main \
PROBE_URL=http://ENTRY_IP:8080/ EXIT_SSH=root@exit-host SMART_GROUP=main-group \
  ./scripts/acceptance-test.sh
```

برقراری تونل، ترافیک عبوری، اسپیدتست از مسیر، قطع ایجنت و دیدن هشدار و بازگشت، و سریع‌ترین بودن مسیر فعال را می‌سنجد. کد خروج ۰ یعنی همه قبول، ۱ شکست، ۲ فقط بخشی رد‌شده (متغیر لازم داده نشده).

---

## English summary

Ghost7X is a Go tunnel manager: a web panel (`cmd/panel`), an agent (`cmd/agent`), a CLI (`cmd/ghostctl`) and a tunnel engine with 16 carriers, AEAD record encryption, FEC and smart path selection. It ships a Persian/English RTL panel with a live map, a tunnel wizard, monthly quotas and rate limits, GRE/VXLAN private links, a real throughput test through the tunnel, a link test that recommends a carrier, an encrypted backup/restore flow, a Telegram bot and automatic HTTPS certificates through ACME.

Build with `go build ./...`; the panel keeps its state in SQLite under `-data-dir`. Install on a fresh Ubuntu/Debian server with `sudo ./scripts/install.sh panel` (it installs Go when missing and builds from source) or from the prebuilt `binaries/` with `GHOST7X_USE_PREBUILT=1`. A two-server acceptance test lives in `scripts/acceptance-test.sh`. See `CHANGELOG.md`.

## License

MIT, see `LICENSE`.
