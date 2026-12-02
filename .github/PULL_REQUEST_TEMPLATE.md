## What does this change?

## Why?

## How was it tested?

<!-- Commands you ran, e.g. `go test ./... -count=1`,
`go test -race ./internal/agent ./internal/panel ./internal/tunnel -count=1`,
or `./scripts/acceptance-test.sh` on two servers. -->

## Checklist

- [ ] `gofmt -l cmd internal` is empty
- [ ] `go vet ./...` passes
- [ ] `go test ./... -count=1` passes (or the failing part is explained)
- [ ] User-facing strings (panel, errors) have both Persian and English text
- [ ] Docs updated (`README.md` / `README_FA.md` / `docs/`) if behaviour changed
- [ ] No secrets, tokens or passwords are included
