## What and why

<!-- What does this change, and which issue does it address? "Fixes #123" closes the issue on merge. -->

## How it was tested

- [ ] `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass
- [ ] End-to-end test on Windows with Wallpaper Engine (`go test -tags e2e -count=1 ./cmd/promptpaper`), or not needed because:
- [ ] Looked at the screenshots in `out/e2e` (for changes to how wallpapers render)

## Checklist

- [ ] Tests added or updated
- [ ] README, `manifest.json` and the guide updated if a tool changed
