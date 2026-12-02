# CLI

دو دستور خط فرمان روی سرور هست: `ghost7x` (منوی ترمینال) و `ghostctl` (گفتگو با ایجنت).

## ghost7x — منوی ترمینال روی سرور

```bash
sudo ghost7x menu        # منو را باز می‌کند
sudo ghost7x             # اگر پنل در حال اجراست منو، وگرنه پنل را بالا می‌آورد
ghost7x -list            # منو را یک‌بار چاپ می‌کند و خارج می‌شود (بدون تعامل)
ghost7x version
ghost7x -listen :8443 -data-dir /var/lib/ghost7x    # پرچم‌های پنل را به ghost7x-panel می‌دهد
```

منو از API محلی پنل روی loopback استفاده می‌کند و به گذرواژه‌ی مدیر نیاز ندارد: پنل هنگام راه‌اندازی یک توکن تصادفی در `<data-dir>/menu.token` (حالت ۰۶۰۰، فقط root) و آدرس شنود را در `<data-dir>/menu.addr` می‌نویسد. پنل این توکن را فقط از آدرس loopback می‌پذیرد؛ از راه دور همان احراز هویت قبلی (کوکی و CSRF) لازم است.

بخش‌های منو همان بخش‌های پنل‌اند و وضعیت هر کدام کنار شماره‌اش با نقطه‌ی سبز/زرد/قرمز نشان داده می‌شود:

| شماره | بخش | کار |
|---|---|---|
| ۱ | سرورها | فهرست با وضعیت آنلاین/آفلاین، جزئیات و اتصال مجدد |
| ۲ | تونل‌ها | جزئیات، روشن/خاموش، ری‌استارت، تست سرعت، لاگ تونل |
| ۳ | تست سرعت | تست از مسیر یک تونل برقرار (۴ جریان، ۱۰ ثانیه) |
| ۴ | لاگ‌ها | رویدادهای پنل و لاگ بافری هر تونل |
| ۵ | مسیریابی هوشمند | گروه‌ها، امتیاز هر مسیر و مسیر فعال |
| ۶ | سلامت | همان جدول و «مشکل‌ها و علت‌ها»ی صفحه‌ی سلامت پنل، به‌همراه `d` برای تشخیص |
| ۷ | تنظیمات | نسخه، آپ‌تایم، آدرس API، ماژول‌ها، خلاصه‌ی تنظیمات و بررسی به‌روزرسانی |
| ۸ | خروج | |

`NO_COLOR=1` یا `-no-color` خروجی را بدون رنگ می‌کند (مناسب لاگ و اسکرین‌شات). اگر پنل با `-data-dir` دیگری اجرا می‌شود، همان را به منو بدهید: `ghost7x menu -data-dir /path`. آدرس API را هم می‌توان با `-api` یا `GHOST7X_MENU_API` عوض کرد.

## ghostctl

`ghostctl` دو دسته کار می‌کند: بررسی محلی و گفتگو با ایجنت روی سوکت.

## محلی

```bash
ghostctl version
ghostctl transports                 # فهرست حامل‌ها و نیاز به root
ghostctl check -config /etc/ghost7x/agent.json
ghostctl keygen                     # کلید کلید متقارن
ghostctl doctor                     # CAP_NET_RAW و دسترسی raw socket
```

## ایجنت

سوکت پیش‌فرض `/var/lib/ghost7x/agent.sock` است؛ با `-socket` یا `GHOST7X_AGENT_SOCK` عوض می‌شود.

```bash
ghostctl status                     # گزارش کامل (JSON)
ghostctl tunnels                    # وضعیت تونل‌ها (JSON)
ghostctl restart <id|name>
ghostctl diagnose <id|name>
ghostctl speedtest <id|name> -streams 4 -seconds 10
ghostctl linktest -host 203.0.113.2 -port 443 -count 10
```

`speedtest` از مسیر واقعی حامل می‌گذرد و `mbps`، `best_mbps`، `p95_mbps`، `rtt_ms` و `loss_pct` را برمی‌گرداند. `linktest` علاوه بر RTT/jitter/loss، حامل پیشنهادی (`recommend`) و دلیلش را می‌دهد.

## کد خروج

- `0` موفق
- `1` خطای اجرا یا پاسخ ناموفق ایجنت
- `2` آرگومان ناقص
