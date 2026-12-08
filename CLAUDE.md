# Promptpaper

MCP server in Go that lets Claude build Wallpaper Engine wallpapers and apply them on this Windows machine.
Goal: learning, fun and a portfolio piece. Free to use; runs with the user's own Claude (no server, no API cost).

## Background (from the planning chat, Dec 2026)

- Distribution model: users plug this server into their own Claude (Claude Desktop or Claude Code). Do not build a standalone app with "Sign in with Claude": Anthropic does not allow third-party products to offer claude.ai login or subscription limits without approval; an API-key app would cost users per token.
- Similar projects exist (see README "Related projects"). Our angle: single binary with no Node.js, one-click `.mcpb` install, better Wallpaper Engine detection, aimed at designers and editors rather than developers.
- Phone/web use is out of scope for now: Wallpaper Engine runs only on Windows and files must be written on that machine. Remote use would need a local agent plus a relay, which is a separate, security-sensitive project.
- Owner's goals: learning, fun, portfolio. Keep the code readable and well tested.

## Decisions

- Go, shipped as a single `.exe`; packaged for Claude Desktop as an `.mcpb` bundle with `server.type = "binary"`.
- Official SDK: `github.com/modelcontextprotocol/go-sdk/mcp` (handler signature: `func(ctx, *mcp.CallToolRequest, In) (*mcp.CallToolResult, Out, error)`).
- `internal/we` has no external dependencies and holds all Wallpaper Engine logic; `cmd/promptpaper` is a thin MCP layer.
- Web wallpapers first. Video next. Scene wallpapers last.
- New projects go to `<WE>/projects/myprojects/promptpaper-<slug>` and are never overwritten.

## GitHub

- Repo: `erenisci/promptpaper-mcp`
- Description: "Wallpaper Engine MCP server: describe a wallpaper, Claude builds, previews and applies it. Single Go binary, one-click Claude Desktop install."
- Topics: `wallpaper-engine`, `mcp`, `mcp-server`, `model-context-protocol`, `claude`, `golang`, `live-wallpaper`, `windows`
- Naming: product name is Promptpaper, repo `promptpaper-mcp`, binary and MCP server key `promptpaper`. Do not put "Engine", "Claude" or a language suffix in the name (trademarks, and the user does not care about the language).
- Avoid the abbreviation "wpe": it is widely used for WP Engine, which has its own MCP server.

## Rules

- Code and comments in English. No emojis in code.
- Related projects (Fvnnico/wallpaper-engine-mcp, Rrttttttt/MCP-for-Wallpaper-Engine) may be read to learn the formats, but do not copy their code.
- Keep `internal/we` unit-testable on any OS.

## Verified on this machine (2026-12-08)

- Go 1.27 + go-sdk v1.9.1: `go test ./... && go build -o dist/promptpaper.exe ./cmd/promptpaper` is green.
- `openWallpaper` with the web entry file (`index.html`) works, also with `-playInWindow`.
- `npx @anthropic-ai/mcpb validate manifest.json` passes with `manifest_version` 0.2.
- `capture_wallpaper`: `PrintWindow` with `PW_CLIENTONLY | PW_RENDERFULLCONTENT` captures WE's D3D preview window correctly (~3 s at 1280x720), also after the window is moved off screen. WE closes the preview window on `WM_CLOSE`.
- Desktop apply round trip: WE records the new file in `config.json` (`<user>.general.wallpaperconfig.selectedwallpapers.Monitor0.file`); restoring a scene works by opening its `project.json`.
- Steam path from the registry is lowercase (`c:/program files (x86)/steam`), so returned paths are lowercase. Harmless on Windows.

## Testing

- Unit: `go test ./...` (any OS; also run `GOOS=linux go vet ./...`).
- End to end on this machine: `go test -tags e2e -count=1 -v ./cmd/promptpaper`. Drives the built binary over stdio with the SDK client, writes screenshots and `report.txt` to `out/e2e` (gitignored), removes the projects it creates. `PROMPTPAPER_E2E_DESKTOP=1` also sets the desktop wallpaper and restores the previous one.
- Run tests yourself and put outputs under `out/`. Never leave windows open on the user's screen.
- Commits: no Co-Authored-By or other Claude attribution; the owner is the only contributor.

## Layout

- `internal/we`: Wallpaper Engine logic, standard library only.
- `internal/capture`: window screenshot. Win32 calls in `capture_windows.go` (std `syscall`, no x/sys), stub in `capture_other.go`, pixel helpers testable anywhere.
- `internal/guide`: embedded authoring guide returned by `wallpaper_guide`.

## Next steps

1. GitHub Actions: test on windows-latest (plus `GOOS=linux go vet`), build the `.mcpb` on tags.
2. Video wallpapers (`type: video`), then scene wallpapers.
3. Ideas: save a capture as the project's `preview` image so it shows in WE's browser; `update_project` for title/tags/properties.
