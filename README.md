# Promptpaper

**Wallpaper Engine MCP server.** Describe a wallpaper, Claude builds it.

Tell Claude what wallpaper you want, give it your images or music if you like, and it builds a
[Wallpaper Engine](https://www.wallpaperengine.io) wallpaper, previews it and sets it on your desktop.

This project is an [MCP](https://modelcontextprotocol.io) server written in Go. It ships as a single
`.exe`, so users do not need Node.js or Python. It runs with the user's own Claude, so there is no
server and no cost on our side.

[![CI](https://github.com/erenisci/promptpaper-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/erenisci/promptpaper-mcp/actions/workflows/ci.yml)

> Status: early development. Web and video wallpapers work; scene wallpapers are planned.

![Floating Ink, an example built with Promptpaper](examples/floating-ink/preview.jpg)

More in [examples](examples): [Resonance](examples/resonance) reacts to music, [Contours](examples/contours) is a three.js terrain drawn as a map.

## What you can ask for

- "Make me a calm aurora wallpaper, dark enough for my icons."
- "Turn the photo I just downloaded into a wallpaper with slow light leaks."
- "Use this video as my wallpaper on the second monitor."
- "Generative flow field in my brand colors, #0f172a and #38bdf8, with a speed slider."
- "Something calm that reacts to my music."

Claude reads a design guide first, builds the wallpaper, **takes a screenshot of it and fixes what looks wrong** before you see it, and only touches your desktop when you say so.

## Install

**Claude Desktop:** download `promptpaper-<version>.mcpb` from the [latest release](https://github.com/erenisci/promptpaper-mcp/releases/latest) and double-click it.

**Claude Code:** download the `.exe` from the release (or build it, see below) and run

```powershell
claude mcp add promptpaper -- "C:\path\to\promptpaper.exe"
```

Requirements: Windows 10 or 11 and [Wallpaper Engine](https://store.steampowered.com/app/431960/Wallpaper_Engine/) from Steam. Promptpaper finds it through the registry and every Steam library; if it cannot, set the folder in the extension settings (`WE_INSTALL_PATH`).

## Tools

| Tool | What it does |
| --- | --- |
| `we_status` | Finds the Wallpaper Engine install (registry, every Steam library, common paths) |
| `wallpaper_guide` | Design process, rules and bundled libraries; Claude reads it before building |
| `create_web_wallpaper` | Creates a web project, optionally copying your files and libraries in the same call |
| `create_video_wallpaper` | Turns your video file or a direct video URL into a video wallpaper |
| `write_wallpaper_file` | Writes extra files (JS, CSS, shaders, `project.json`) |
| `find_media` | Finds your newest images, videos and audio in Desktop, Downloads, Pictures, Videos and Music |
| `inspect_media` | Reports an image's size and shows Claude a preview before it designs around it |
| `import_asset` | Copies a file or URL into a project |
| `add_library` | Adds a bundled library (p5.js, three.js) so the wallpaper works offline |
| `update_project` | Changes title, tags and the sliders, colors and toggles in Wallpaper Engine's settings panel, with validation |
| `list_wallpapers` | Lists projects |
| `apply_wallpaper` | Opens a preview window, or sets the wallpaper on a monitor |
| `capture_wallpaper` | Renders a project off screen and returns a screenshot and a contrast score, so Claude can check its own work; can save it as the library thumbnail |

Projects are created in Wallpaper Engine's `projects/myprojects` folder as `promptpaper-<name>` and existing projects are never overwritten.

## Development

Requirements: Windows, Go 1.25 or newer, Wallpaper Engine from Steam.

```powershell
go test ./...
go build -o dist/promptpaper.exe ./cmd/promptpaper
```

End-to-end test against the real Wallpaper Engine on your machine (screenshots and a report go to `out/e2e`):

```powershell
go test -tags e2e -count=1 -v ./cmd/promptpaper
$env:PROMPTPAPER_E2E_DESKTOP = "1"   # optional: also set and restore the desktop wallpaper
```

Publishing a release (for example `gh release create v0.3.0 --generate-notes`) makes GitHub Actions build the `.exe` and the `.mcpb` bundle and attach them to it. See [`.github/workflows/release.yml`](.github/workflows/release.yml) to build a bundle by hand.

## Contributing

Bug reports, wallpaper results that looked wrong, guide improvements and code are all welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md). Security problems go through [SECURITY.md](SECURITY.md).

## Roadmap

- [x] Web wallpapers: create, write files, import assets, list, apply, preview window
- [x] Capture tool: Claude screenshots its own result and fixes it
- [x] The user's own material: find, inspect, import from paths and URLs
- [x] Video wallpapers
- [x] Bundled offline libraries (p5.js, three.js)
- [x] Release pipeline: GitHub Actions builds the `.mcpb` on every tag
- [x] Save a capture as the project's preview image in Wallpaper Engine's library
- [x] Example gallery that doubles as a regression test ([examples](examples))
- [x] `update_project`: title, tags, validated user properties (sliders, colors, toggles, menus), audio reactivity
- [x] Audio-reactive example ([resonance](examples/resonance))
- [ ] Scene wallpapers

## Related projects

Other people have explored the same idea, and they are worth reading:

- [Fvnnico/wallpaper-engine-mcp](https://github.com/Fvnnico/wallpaper-engine-mcp) (TypeScript, scene-focused)
- [Rrttttttt/MCP-for-Wallpaper-Engine](https://github.com/Rrttttttt/MCP-for-Wallpaper-Engine)

## License

MIT. Bundled libraries keep their own licenses, which are copied into every project that uses them: [p5.js](https://github.com/processing/p5.js) (LGPL-2.1) and [three.js](https://github.com/mrdoob/three.js) (MIT).
