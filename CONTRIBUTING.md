# Contributing

Contributions are welcome — bug fixes, new transports, panel improvements,
docs. The project is bilingual: user-facing strings (panel, errors) must
have both Persian and English text.

## How to contribute

1. Fork the repository and create a branch from `main`.
2. Make the change, with a test that fails without the fix when it is a bug.
3. Run the checks below. All of them must pass.
4. Open a pull request using the PR template. One change per PR; keep
   behaviour changes separate from pure refactors.

Bug reports and feature requests use the issue templates. Security problems
are **not** public issues — see [SECURITY.md](SECURITY.md).

## قبل از ارسال تغییر

```bash
gofmt -l .            # باید خالی باشد
go build ./...
go vet ./...
go test ./... -count=1
```

اگر روی کد همزمانی (ایجنت، پنل، تونل) کار می‌کنید، `-race` هم اجرا کنید:

```bash
go test -race ./internal/agent ./internal/panel ./internal/tunnel -count=1
```

## قواعد

- تغییرات ساختاری بدون تغییر رفتار را جدا از تغییر رفتار بفرستید.
- برای هر باگ یک تست که بدون اصلاح شکست می‌خورد اضافه کنید.
- پیام‌های کاربر (پنل و خطاها) باید فارسی و انگلیسی هر دو داشته باشند.
- تست‌ها را حذف یا skip نکنید؛ اگر تستی محیط خاص (root) می‌خواهد، شرط را در خود تست با پیام روشن بررسی کنید.

## ساختار

- `internal/model` — انواع مشترک؛ تغییر آن روی پنل، ایجنت و CLI اثر دارد.
- `internal/tunnel` — حامل‌ها و لایه‌ی امن؛ هر حامل جدید باید در `listenRawCarrier` و `dialRawCarrier` ثبت شود و در `validateCarrierConfig` مجاز باشد.
- `internal/panel` — API و UI؛ دارایی‌های وب در `internal/panel/web`.
