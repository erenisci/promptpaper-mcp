# Promptpaper

**Wallpaper Engine MCP server.** Describe a wallpaper, Claude builds it.

Tell Claude what wallpaper you want, give it your images or music if you like, and it builds a
[Wallpaper Engine](https://www.wallpaperengine.io) wallpaper, previews it and sets it on your desktop.

This project is an [MCP](https://modelcontextprotocol.io) server written in Go. It ships as a single
`.exe`, so users do not need Node.js or Python. It runs with the user's own Claude, so there is no
server and no cost on our side.

> Status: early development. Web wallpapers only for now.

## Tools

| Tool | What it does |
| --- | --- |
| `we_status` | Finds the Wallpaper Engine install (registry, every Steam library, common paths) |
| `wallpaper_guide` | Authoring guide Claude reads before building |
| `create_web_wallpaper` | Creates a web project in `projects/myprojects` |
| `write_wallpaper_file` | Writes extra files (JS, CSS, shaders, `project.json`) |
| `import_asset` | Copies the user's images, videos or audio into the project |
| `list_wallpapers` | Lists projects |
| `apply_wallpaper` | Opens a preview window, or sets the wallpaper on a monitor |
| `capture_wallpaper` | Screenshots the preview window so Claude can see and fix its own result |

## Development

Requirements: Windows, Go 1.25 or newer, Wallpaper Engine from Steam.

```powershell
go mod tidy
go test ./...
go build -o dist/promptpaper.exe ./cmd/promptpaper
```

End-to-end test against the real Wallpaper Engine on your machine (screenshots and a report go to `out/e2e`):

```powershell
go test -tags e2e -count=1 -v ./cmd/promptpaper
$env:PROMPTPAPER_E2E_DESKTOP = "1"   # optional: also set and restore the desktop wallpaper
```

### Use it from Claude Code

```powershell
claude mcp add promptpaper -- "C:\path\to\promptpaper-mcp\dist\promptpaper.exe"
```

### Use it from Claude Desktop

Build a one-click bundle with the [MCPB CLI](https://github.com/modelcontextprotocol/mcpb):

```powershell
New-Item -ItemType Directory -Force server | Out-Null
go build -o server/promptpaper.exe ./cmd/promptpaper
npx @anthropic-ai/mcpb validate manifest.json
npx @anthropic-ai/mcpb pack . dist/promptpaper.mcpb
```

Double-click `dist/promptpaper.mcpb` to install it in Claude Desktop.

## Roadmap

- [x] Web wallpapers: create, write files, import assets, list, apply, preview window
- [x] Capture tool: screenshot the preview window so Claude can see and fix its own result
- [ ] User properties helpers (sliders, colors) and audio-reactive templates
- [ ] Video wallpapers
- [ ] Scene wallpapers
- [ ] Release pipeline: GitHub Actions builds the `.mcpb` on every tag

## Related projects

Other people have explored the same idea, and they are worth reading:

- [Fvnnico/wallpaper-engine-mcp](https://github.com/Fvnnico/wallpaper-engine-mcp) (TypeScript, scene-focused)
- [Rrttttttt/MCP-for-Wallpaper-Engine](https://github.com/Rrttttttt/MCP-for-Wallpaper-Engine)

## License

MIT
