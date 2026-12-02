<p align="center">
  <img src="assets/logo.svg" alt="Ghost7X" width="120">
</p>

<h1 align="center">Ghost7X</h1>

<p align="center">
  <b>ابزار تونل و مدیریت سرور به زبان Go: پنل وب، ایجنت، و تونل با ۱۶ حامل مختلف.</b>
</p>

<p align="center">
  <a href="https://github.com/Config7x/Ghost7X/releases/latest">
    <img src="https://img.shields.io/github/v/release/Config7x/Ghost7X?logo=github&label=release&color=8b5cf6" alt="آخرین انتشار">
  </a>
  <a href="https://github.com/Config7x/Ghost7X/actions/workflows/ci.yml">
    <img src="https://github.com/Config7x/Ghost7X/actions/workflows/ci.yml/badge.svg" alt="CI">
  </a>
  <a href="go.mod">
    <img src="https://img.shields.io/github/go-mod/go-version/Config7x/Ghost7X?logo=go&label=Go&color=8b5cf6" alt="نسخه‌ی Go">
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/github/license/Config7x/Ghost7X?color=8b5cf6" alt="لایسنس">
  </a>
  <a href="https://github.com/Config7x/Ghost7X/stargazers">
    <img src="https://img.shields.io/github/stars/Config7x/Ghost7X?style=flat&logo=github&color=8b5cf6" alt="ستاره‌های گیت‌هاب">
  </a>
</p>

<p align="center">
  <a href="docs/README.md">مستندات</a> ·
  <a href="README.md">English</a> ·
  <a href="CHANGELOG.md">تغییرها</a> ·
  <a href="https://github.com/Config7x/Ghost7X/releases">انتشارها</a>
</p>

---

## Ghost7X چیست؟

Ghost7X تونل بین یک **سرور ورودی** (جایی که کاربرها وصل می‌شوند) و یک
**سرور خروجی** (جایی که ترافیک به اینترنت می‌رود) را مدیریت می‌کند — همان
چیدمان کلاسیک ایران ⇄ خارج. یک **پنل** همه‌ی سرورها و تونل‌ها را کنترل
می‌کند، روی هر سرور یک **ایجنت** اجرا می‌شود، و **CLI** (`ghostctl`) بررسی
و عیب‌یابی را انجام می‌دهد. رابط پنل فارسی/انگلیسی و راست‌چین است و موتور
تونل ۱۶ حامل دارد؛ از TCP ساده تا QUIC و KCP و حامل‌های خام دست‌ساز.

> وضعیت پروژه: هسته‌ی تونل، پنل و ایجنت کامل و تست‌شده است؛ تلگرام (با
> `/servers`، `/server`، `/tunnels`، `/tunnel`، `/mute` و گزارش دوره‌ای)،
> شبکه‌های خصوصی GRE/VXLAN، اسپیدتست از مسیر تونل، کوتا و محدودیت ترافیک،
> تست لینک، اتصال معکوس ایجنت، آپدیت با rollback و کانال stable/beta، CLI،
> گواهی خودکار ACME، نصب‌کننده‌ی خودکار و اسکریپت تست پذیرش هم پیاده
> شده‌اند. فهرست دقیق تغییرها در `CHANGELOG.md` آمده است.

## ویژگی‌ها

| بخش | چه چیزی می‌گیرید |
|---|---|
| **موتور تونل** | ۱۶ حامل، رمز AEAD + X25519، FEC تطبیقی، Smart Path (اتصال‌های تازه به سریع‌ترین مسیر اندازه‌گیری‌شده می‌روند، با هیسترزیس و فیل‌اور فوری)، استتار Chameleon با کلید زمانی چرخان |
| **پنل** | داشبورد با نقشه‌ی زنده، سرورها، تونل‌ها و شبکه‌های GRE/VXLAN، تست سرعت هر تونل با نمودار، کوتای ماهانه و محدودیت سرعت، بکاپ رمزگذاری‌شده، HTTPS خودکار (ACME)، آپدیت خودکار با بازگشت (کانال stable/beta)، پالت فرمان Ctrl+K، تور اولین ورود |
| **ایجنت‌ها** | یک ایجنت روی هر سرور، ثبت با توکن یک‌بارمصرف، کنترل از پنل با اتصال معکوس (پورت پیش‌فرض ۲۹۰۰۱)، اتصال مجدد و کلید اختصاصی هر سرور |
| **ربات تلگرام** | وضعیت، سرورها، تونل‌ها، ری‌استارت، تست سرعت، mute و گزارش دوره‌ای — از گوشی |
| **CLI** | `ghostctl status`، `tunnels`، `restart`، `diagnose`، `speedtest`، `linktest`، `token`، `pin`، `check`، `doctor` |
| **تست** | `go test ./...` و یک اسکریپت تست پذیرش روی دو سرور که تونل واقعی را سرتاسر می‌سنجد |

## شروع سریع

### ۱. نصب پنل

روی سرور تازه‌ی Ubuntu یا Debian (با systemd)، با یک دستور دانلود و نصب
می‌شود — بدون کلون:

```bash
curl -fsSL https://raw.githubusercontent.com/Config7x/Ghost7X/main/scripts/install.sh | sudo bash -s panel
```

بعد با یک کلمه — اسم خود ابزار — اجرا می‌شود:

```bash
ghost7x
```

اسکریپت پیش‌نیازها را نصب می‌کند، اگر Go نبود خودش نصب می‌کند (اول
`golang-go` از مخزن، بعد tarball رسمی)، از سورس می‌سازد و پنل را به‌صورت
سرویس systemd راه می‌اندازد. بدون Go هم می‌توان از باینری‌های آماده‌ی آرشیو
انتشار استفاده کرد: `GHOST7X_USE_PREBUILT=1`. دستور `ghost7x` بدون آرگومان اگر سرویس پنل در حال اجراست منوی ترمینال را باز می‌کند و اگر نه، پنل را روی پورت 8443 بالا می‌آورد.

پنل روی `http://SERVER_IP:8443` باز می‌شود. بار اول صفحه‌ی راه‌اندازی
گذرواژه‌ی مدیر را می‌گیرد. داده‌ها در `/var/lib/ghost7x/ghost7x.db` ذخیره
می‌شوند. HTTPS با دامنه + ACME یا با `-tls-cert` / `-tls-key` فعال می‌شود.

اگر ترجیح می‌دهید اول کلون کنید: `git clone https://github.com/Config7x/Ghost7X.git`
و بعد از داخل آن `sudo ./scripts/install.sh panel`.

### ۲. نصب ایجنت روی بقیه‌ی سرورها

در پنل سرور را اضافه کنید و توکن ثبت آن را بردارید، بعد روی آن سرور، با یک دستور:

```bash
curl -fsSL https://raw.githubusercontent.com/Config7x/Ghost7X/main/scripts/install.sh | sudo GHOST7X_PANEL_URL=https://panel.example.com GHOST7X_TOKEN=<TOKEN> bash -s agent
```

یا از روی کلون:

```bash
sudo GHOST7X_PANEL_URL=https://panel.example.com GHOST7X_TOKEN=<TOKEN> \
  ./scripts/install.sh agent
```

نصب ایجنت بدون `GHOST7X_PANEL_URL` / `GHOST7X_TOKEN` سرویس را راه
نمی‌اندازد و فقط می‌گوید چه چیزی کم است. روش دستی معادل:

```bash
bin/agent enroll -panel https://panel.example.com -token <TOKEN> -config /etc/ghost7x/agent.json
bin/agent -config /etc/ghost7x/agent.json
```

ایجنت روی سوکت محلی `/var/lib/ghost7x/agent.sock` با `ghostctl` حرف می‌زند.

### ۳. ساخت تونل

در پنل جادوگر تونل را باز کنید: سرور ورودی و خروجی، حامل، پورت تونل و
پورت‌های هدایت را بدهید. برای شروع اول، **TCP** ساده‌ترین گزینه است.

### ۴. بررسی

```bash
ghostctl status     # گزارش زنده‌ی ایجنت (JSON)
ghostctl tunnels    # وضعیت تونل‌ها
```

یا در پنل: داشبورد → وضعیت تونل، و **Health Check** در صفحه‌ی سرور. اگر
نمی‌دانید کدام حامل بهتر است، تست لینک بزنید — RTT/jitter/loss را با TCP و
ICMP می‌سنجد و حامل پیشنهادی را می‌گوید:

```bash
ghostctl linktest -host 203.0.113.2 -port 443
```

## معماری

```mermaid
flowchart TB
    OP([اپراتور]) -->|HTTPS :8443| PANEL[پنل<br/>رابط وب + API + SQLite]
    TG([تلگرام]) -->|ربات| PANEL
    PANEL -->|کنترل معکوس :29001| IR[ایجنت — ورودی]
    PANEL -->|کنترل معکوس :29001| KH[ایجنت — خروجی]
    IR <-->|تونل · ۱۶ حامل<br/>AEAD + FEC + Smart Path| KH
    IR -->|هدایت پورت‌ها| USERS([کاربرها / سرویس‌ها])
    KH -->|خروج به اینترنت| NET([اینترنت])
```

- **پنل** تنها جایی است که اپراتور با آن کار می‌کند: همه‌ی وضعیت را در
  SQLite نگه می‌دارد و با اتصال کنترل معکوس با ایجنت‌ها حرف می‌زند.
- **ایجنت‌ها** ترافیک را جابه‌جا می‌کنند. هر تونل یک پورت عمومی روی ایجنت
  ورودی می‌گیرد و آن را از تونل به ایجنت خروجی می‌رساند.
- **ربات تلگرام** در تنظیمات پنل ساخته می‌شود (توکن ربات + چت مدیر) و از
  همان API رابط وب استفاده می‌کند.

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
| `pck` | PCK (بر پایه‌ی TCP) | نه |
| `stealth` | حالت پنهان‌کار (TCP) | نه |
| `paqet` | KCP داخل سگمنت‌های TCP دست‌ساز | بله (CAP_NET_RAW) |
| `xdi` | حامل ICMP echo | بله (CAP_NET_RAW) |
| `ip-spoof` | IPv4 با منبع جعلی، فقط جهت direct | بله (CAP_NET_RAW) |
| `auto` | tcpmux + kcp + ws به‌طور همزمان با failover | نه |

حامل‌های `paqet`، `xdi` و `ip-spoof` روی لینوکس با raw socket کار می‌کنند
و نیاز به `CAP_NET_RAW` دارند. برای `ip-spoof` گزینه‌ی `spoof_source` را
تنظیم کنید؛ طرف مقابل آدرس واقعی شما را از خود بسته‌ها یاد می‌گیرد و پاسخ
را همان‌جا می‌فرستد.

## پنل

داشبورد، سرورها، تونل‌ها، شبکه‌ها، تست سرعت، مصرف، لاگ، سلامت و تنظیمات
(تلگرام، بکاپ، ACME، آپدیت) — با نقشه‌ی زنده، صفحه‌ی تست سرعت با نمودار،
پالت فرمان (Ctrl+K)، تغییر نام تونل، فیلد سهمیه/محدودیت در جادوگر، نوار
مصرف ماهانه، راهنمای درجا و تور اولین ورود.

**کوتا و محدودیت.** در جادوگر تونل، سهمیه‌ی ماهانه (گیگابایت) و محدودیت
سرعت (Mbps) را وارد کنید. مصرف از ترافیک واقعی ایجنت جمع می‌شود؛ عبور از
سهمیه تونل را خاموش می‌کند و در ۸۰٪ هشدار یک‌باره در لاگ، پنل و تلگرام ثبت
می‌شود. صفر یعنی بی‌نهایت.

**شبکه‌های خصوصی GRE/VXLAN.** از بخش «شبکه‌ها» دو سرور، نوع لینک،
آدرس‌های تونل (/32) و برای VXLAN شماره‌ی VNI را بدهید. پنل نقطه‌های عمومی
را از آدرس سرورها پر می‌کند و ایجنت با `ip link`/`ip addr`/`ip route` لینک
را می‌سازد و وضعیت را گزارش می‌کند. برای ساخت لینک، هسته‌ی میزبان باید
ماژول `gre` یا `vxlan` داشته باشد.

**بکاپ و آپدیت.** بکاپ‌ها رمزگذاری‌شده‌اند (Argon2id + ChaCha20-Poly1305).
آپدیت‌ها از کانال stable/beta می‌آیند، امضای ed25519 و SHA-256 را بررسی
می‌کنند، هیچ‌وقت downgrade نمی‌کنند و پیش از تغییر نسخه‌ی major جداگانه
تأیید می‌گیرند. آپدیت پنل باینری قبلی را نگه می‌دارد و اگر نسخه‌ی جدید در
۳۰ ثانیه سالم نشد، خودکار برگشت می‌خورد.

## تلگرام

در تنظیمات پنل، توکن ربات و چت مدیر را بدهید؛ سپس چت را با کد جفت‌سازی پنل
به حساب وصل کنید. دستورها:

| دستور | کار |
|---|---|
| `/status` | وضعیت سرورها و تونل‌ها |
| `/servers` و `/server NAME` | فهرست سرورها و جزئیات یک سرور (آدرس، حامل لینک، نسخه، بار، آپ‌تایم و تونل‌های مربوط) |
| `/tunnels` و `/tunnel NAME` | فهرست تونل‌ها و جزئیات یک تونل (حامل، جهت، حامل فعال، RTT/افت، ترافیک امروز، علت قطعی و پورت‌های هدایت) |
| `/restart [نام]` | راه‌اندازی دوباره‌ی یک تونل یا همه |
| `/speedtest [نام]` | تست سرعت از مسیر تونل |
| `/mute 30m\|2h\|1d` و `/unmute` | خاموش/روشن کردن اعلان‌ها تا ۳۰ روز؛ `/mute` بدون آرگومان زمان باقی‌مانده را نشان می‌دهد |
| `/report 6h\|12h\|24h\|off` | گزارش دوره‌ای وضعیت |

در بازه‌ی mute اعلان‌ها و گزارش دوره‌ای ارسال نمی‌شوند ولی پاسخ دستورها
می‌آید. مهلت mute در تنظیمات پنل ذخیره می‌شود و با ری‌استارت از دست نمی‌رود.

## CLI

```bash
ghostctl status            # گزارش زنده‌ی ایجنت (JSON)
ghostctl tunnels           # وضعیت تونل‌ها
ghostctl restart <id>      # راه‌اندازی دوباره‌ی یک تونل
ghostctl diagnose <id>     # نمونه‌های سلامت
ghostctl speedtest <id> -streams 4 -seconds 10
ghostctl linktest -host 203.0.113.2 -port 443
ghostctl transports | check -config ... | keygen | doctor
ghostctl token             # نمایش ماسک‌شده یا کامل توکن‌های یک کانفیگ
ghostctl pin -host ...     # پین SPKI و گواهی TLS یک هاست
```

### منوی ترمینال روی سرور

روی سرور پنل، `ghost7x` منوی شماره‌دار رنگی با همان هشت بخش پنل را باز می‌کند
— سرورها، تونل‌ها، تست سرعت، لاگ‌ها، مسیریابی هوشمند، سلامت، تنظیمات و خروج —
و وضعیت هر بخش کنار شماره‌اش با نقطه‌ی سبز/زرد/قرمز می‌آید. صفحه‌ی سلامت همان
جدول و «مشکل‌ها و علت‌ها»ی پنل را چاپ می‌کند. از 0.3.4 منو پنل را مدیریت هم
می‌کند: افزودن/ویرایش/حذف سرور و تونل (با پیش‌پرواز پیش از ساخت تونل)، ویرایش
تنظیمات، تغییر گذرواژه‌ی مدیر، جفت‌سازی و تست ربات تلگرام، خروجی/ورودی پشتیبان،
نصب به‌روزرسانی و ری‌استارت پنل. گذرواژه‌ها و سکرت‌ها بدون echo خوانده می‌شوند
و هیچ‌وقت چاپ نمی‌شوند.

```bash
sudo ghost7x menu     # باز کردن منو
sudo ghost7x          # اگر پنل در حال اجراست منو، وگرنه پنل را بالا می‌آورد
ghost7x -list         # چاپ یک‌باره‌ی منو و خروج (بدون تعامل)
ghost7x version
```

منو با توکن محلی (`<data-dir>/menu.token`، حالت ۰۶۰۰، فقط root) از راه loopback
با پنل حرف می‌زند و به گذرواژه‌ی مدیر نیاز ندارد. جزئیات در [`docs/cli.md`](docs/cli.md).

## ساخت

```bash
go build ./...
go build -o bin/panel ./cmd/panel
go build -o bin/agent ./cmd/agent
go build -o bin/ghostctl ./cmd/ghostctl
go build -o bin/ghost7x ./cmd/ghost7x
```

به Go نسخه‌ی 1.26.2 یا تازه‌تر نیاز است (`go.mod`).

## تست

```bash
go test ./... -count=1
go test -race ./internal/agent ./internal/panel ./internal/tunnel -count=1
```

تست‌های حامل‌های raw روی loopback اجرا می‌شوند و اگر میزبان `CAP_NET_RAW`
نداشته باشد با پیام روشن رد می‌شوند.

### تست پذیرش روی دو سرور

`scripts/acceptance-test.sh` پنج بررسی را روی یک پنل زنده انجام می‌دهد؛
از ماشینی که به پنل دسترسی دارد (و برای تست قطعی، SSH به سرور خروجی):

```bash
PANEL_URL=https://panel.example.com PANEL_ADMIN_PASS=... TUNNEL=main \
PROBE_URL=http://ENTRY_IP:8080/ EXIT_SSH=root@exit-host SMART_GROUP=main-group \
  ./scripts/acceptance-test.sh
```

۱. هر دو ایجنت آنلاین‌اند و تونل «up» گزارش می‌شود.
۲. ترافیک واقعی از پورت عمومی تونل (`PROBE_URL`) عبور می‌کند.
۳. اسپیدتست از مسیر حامل زنده (API اسپیدتست پنل).
۴. ایجنت خروجی قطع می‌شود: تونل پایین می‌آید، هشدار دیده می‌شود و بعد
   برمی‌گردد.
۵. مسیر فعال در گروه Smart سریع‌ترین مسیر اندازه‌گیری‌شده است.

کد خروج `۰` یعنی همه قبول، `۱` شکست، `۲` فقط ردشده (متغیر لازم داده
نشده). اسکریپت به `curl` و `jq` نیاز دارد. اجرای دو سروره‌ی آن هنوز انجام
نشده — اسکریپت آماده است، محیط دو سروره نبود.

## عیب‌یابی

- پورت باز نیست: `ss -lntup | grep <port>` و فایروال سرور را بررسی کنید.
- حامل raw خطای permission می‌دهد: با `CAP_NET_RAW` اجرا کنید یا
  `sudo setcap cap_net_raw+ep bin/agent`.
- لینک GRE/VXLAN خطای `Unknown device type` می‌دهد: ماژول کرنل را بارگذاری
  کنید (`modprobe gre` یا `modprobe vxlan`).
- لاگ پنل و ایجنت روی stderr می‌رود؛ با systemd در journalctl دیده می‌شود.

## مستندات

- [نصب و بهره‌برداری](docs/operations.md) — نصب پنل و ایجنت، systemd، بکاپ،
  به‌روزرسانی و عیب‌یابی.
- [شبکه‌های خصوصی](docs/networks.md) — ساخت لینک GRE/VXLAN و سرویس‌دهی از
  طریق آن.
- [CLI](docs/cli.md) — همه‌ی دستورهای `ghostctl`.
- [تغییرها](CHANGELOG.md) — تغییرهای هر نسخه.

## مشارکت

ببینید [CONTRIBUTING.md](CONTRIBUTING.md). گزارش باگ و پیشنهاد ویژگی با
قالب‌های ایشو ثبت می‌شود؛ مشکل امنیتی ایشوی عمومی **نیست** — ببینید
[SECURITY.md](SECURITY.md).

## لایسنس

MIT، ببینید [LICENSE](LICENSE).
