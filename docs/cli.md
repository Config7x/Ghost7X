# CLI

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
