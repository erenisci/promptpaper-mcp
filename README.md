# Promptpaper

**Describe a wallpaper. Claude makes it move.**

Promptpaper connects Claude to [Wallpaper Engine](https://www.wallpaperengine.io) on your Windows PC. Ask in plain words, give it a picture if you like, and the result lands on your desktop.

[![CI](https://github.com/erenisci/promptpaper-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/erenisci/promptpaper-mcp/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/erenisci/promptpaper-mcp)](https://github.com/erenisci/promptpaper-mcp/releases/latest)

[![Four wallpapers made with Promptpaper: Hiroshige's rain, a pixel castle, Bierstadt's Sierra Nevada, Thomas Cole's ruins](docs/media/hero.webp)](https://erenisci.github.io/promptpaper-mcp/)

**[See it moving on the website](https://erenisci.github.io/promptpaper-mcp/)** · [Download](https://github.com/erenisci/promptpaper-mcp/releases/latest) · [Examples](examples)

## How to use it

### 1. Install

You need Windows 10 or 11 and [Wallpaper Engine](https://store.steampowered.com/app/431960/Wallpaper_Engine/) from Steam.

| Claude Desktop | Claude Code |
| --- | --- |
| Download `promptpaper-<version>.mcpb` from the [latest release](https://github.com/erenisci/promptpaper-mcp/releases/latest) and double-click it. | Download `promptpaper.exe` from the same page and run `claude mcp add promptpaper -- "C:\path\to\promptpaper.exe"` |

That is all: no Node.js, no Python, no account. Promptpaper finds Wallpaper Engine by itself; if it cannot, set the folder in the extension settings (`WE_INSTALL_PATH`).

### 2. Ask

Talk to Claude as you would to a designer:

> Make my wallpaper this Hiroshige print, with the rain really falling.

> Pixel art castle at night. Here are my sprites; make the clouds and the airship move.

> Something calm that reacts to my music.

> Use this video as my wallpaper on the second monitor.

### 3. Look

Claude builds the wallpaper, **takes a screenshot of it and fixes what looks wrong** before you see it. These are real rounds from making [Floating Ink](examples/floating-ink):

| Round 1 | Round 2 | Round 3 | Shipped |
| --- | --- | --- | --- |
| ![Empty screen](docs/media/ink-v1.jpg) | ![Sparse rings in a corner](docs/media/ink-v2.jpg) | ![Busy rings](docs/media/ink-v3.jpg) | ![Calm marbled ink](docs/media/ink-final.jpg) |
| Nothing drew: a name clashed with the drawing library. | Too sparse, crowded into one corner. | Too busy to live with all day. | Calm, the left side quiet for icons. |

It only sets the wallpaper on your desktop when you say so. Every wallpaper gets a settings panel in Wallpaper Engine: **Speed** first, then a switch and a slider for each effect.

## Bring a picture, it comes alive

Give Claude a photo, a painting or pixel art and it animates it with one tool call, `animate_image`. Left: the picture. Right: the wallpaper.

| Your picture | The wallpaper |
| --- | --- |
| ![Hiroshige, Shono: Driving Rain](docs/media/rain-at-shono-before.jpg) | ![The print with falling rain and mist](docs/media/rain-at-shono.webp) |
| *"Make my wallpaper this Hiroshige print, with the rain really falling."* | Rain at the printed angle, mist on the hill, the scan's border cropped away. [Rain at Shono](examples/rain-at-shono) |
| ![Bierstadt, Among the Sierra Nevada](docs/media/sierra-light-before.jpg) | ![The painting with light rays, dust and a rippling lake](docs/media/sierra-light.webp) |
| *"Take this landscape painting and make the light move, and the lake."* | Light rays from where the painted light comes, glowing dust, ripples only on the lake. [Sierra Light](examples/sierra-light) |
| ![Thomas Cole, Desolation](docs/media/moonlit-ruins-before.jpg) | ![The ruins with fireflies and moonlight on water](docs/media/moonlit-ruins.webp) |
| *"Fantasy ruins, night, fireflies. Use this painting."* | Fireflies in the ruins, the moon trembling on the water, a cooler night tint. [Moonlit Ruins](examples/moonlit-ruins) |
| ![A pixel art castle at night, still](docs/media/pixel-castle-before.jpg) | ![The castle with drifting clouds and an airship](docs/media/pixel-castle.webp) |
| *"Pixel art castle at night. Here are my sprites; make the clouds and the airship move."* | Transparent PNG layers drift across, stars twinkle, pixels stay crisp. [Pixel Castle](examples/pixel-castle) |

**What it can add**

| | |
| --- | --- |
| Falling | snow, rain, cherry petals, autumn leaves |
| Glowing | fireflies, embers, sunlit dust, twinkling stars |
| Light and air | light rays, drifting fog, a color tint, a vignette |
| Water | ripples on lakes, seas and reflections, only where the water is |
| Camera | a slow zoom, depth that follows the mouse |
| Layers | your transparent PNGs that drift across, bob, float or sway |

Each effect can be placed in one part of the picture. All of them together cost well under a millisecond per frame, so the wallpaper can run behind your work all day.

It is not limited to pictures: Claude also writes wallpapers from scratch with p5.js, three.js or plain canvas, and turns videos into wallpapers.

| [Floating Ink](examples/floating-ink) | [Resonance](examples/resonance) | [Contours](examples/contours) | [Snow at Kambara](examples/snow-at-kambara) |
| --- | --- | --- | --- |
| ![Floating Ink](docs/media/floating-ink.webp) | ![Resonance](docs/media/resonance.webp) | ![Contours](docs/media/contours.webp) | ![Snow at Kambara](docs/media/snow-at-kambara.webp) |
| Generative marbling | Reacts to your music | A three.js terrain drawn as a map | Hiroshige's snow, falling |

## How it works

![You ask Claude. Claude calls Promptpaper's tools, which write a project into Wallpaper Engine. A screenshot of the result goes back to Claude.](docs/media/how-it-works.svg)

Promptpaper is an [MCP](https://modelcontextprotocol.io) server: a small program that gives Claude a set of tools. Claude decides which ones to call. Promptpaper runs on your PC with your own Claude, so there is no server, no account and no cost on our side. Wallpapers are written straight into Wallpaper Engine's `projects/myprojects` folder as `promptpaper-<name>`, and existing projects are never overwritten.

| Tool | What it does |
| --- | --- |
| `we_status` | Finds the Wallpaper Engine install (registry, every Steam library, common paths) |
| `wallpaper_guide` | Design process, rules, effects and bundled libraries; Claude reads it before building |
| `animate_image` | Brings a picture to life with effects and moving layers, in one call |
| `create_web_wallpaper` | Creates a web wallpaper from Claude's own code, copying your files and libraries in |
| `create_video_wallpaper` | Turns your video file or a direct video URL into a video wallpaper |
| `write_wallpaper_file` | Writes extra files (JS, CSS, shaders) |
| `find_media` | Finds your newest images, videos and audio in Desktop, Downloads, Pictures, Videos and Music |
| `inspect_media` | Reports an image's size and shows Claude a preview before it designs around it |
| `import_asset` | Copies a file or URL into a project |
| `add_library` | Adds a bundled library (the effect engine, p5.js, three.js) so the wallpaper works offline |
| `update_project` | Changes title, tags and the settings panel (sliders, colors, switches), with validation |
| `list_wallpapers` | Lists projects |
| `apply_wallpaper` | Opens a preview window, or sets the wallpaper on a monitor |
| `capture_wallpaper` | Renders a project off screen and returns a screenshot and a contrast score, so Claude can check its own work |

## Development

Requirements: Windows, Go 1.26 or newer, Wallpaper Engine from Steam.

```powershell
go test ./...
go build -o dist/promptpaper.exe ./cmd/promptpaper
```

End-to-end test against the real Wallpaper Engine on your machine. It drives the built server like Claude would, builds every example, and writes screenshots and a report to `out/e2e`:

```powershell
go test -tags e2e -count=1 -v ./cmd/promptpaper
$env:PROMPTPAPER_E2E_DESKTOP = "1"   # optional: also set and restore a desktop wallpaper
$env:PROMPTPAPER_E2E_MONITOR = "1"   # on that monitor (default 0)
```

After changing the guide, the effect catalog or an example, run `go run ./tools/generate`: it rewrites the claude.ai skill's generated files and the website's example data (CI checks they match).

Try an animated example in a browser without Wallpaper Engine: `go run ./tools/fxpreview examples/rain-at-shono`, then serve `out/preview/rain-at-shono` over HTTP.

| Folder | What is in it |
| --- | --- |
| `cmd/promptpaper` | The MCP layer: tool definitions and handlers |
| `internal/we` | Everything about Wallpaper Engine: finding it, projects, properties, applying (standard library only) |
| `internal/fx` | The effect engine behind `animate_image` (`fx.js`, `catalog.json`) and its validation |
| `internal/media`, `internal/capture`, `internal/libs`, `internal/guide` | Your files, screenshots, bundled libraries, the guide Claude reads |
| `examples` | Hand-tuned wallpapers; each one is also a test |
| `docs` | The [website](https://erenisci.github.io/promptpaper-mcp/) |
| `skill` | The design guide as a Claude skill for claude.ai, without the tools |

Publishing a release (for example `gh release create v0.4.0 --generate-notes`) makes GitHub Actions build the `.exe` and the `.mcpb` bundle and attach them to it.

## Contributing

Bug reports, wallpaper results that looked wrong, guide improvements and code are all welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md). Security problems go through [SECURITY.md](SECURITY.md).

## Roadmap

- [x] Web wallpapers: create, write files, import assets, list, apply, preview window
- [x] Capture tool: Claude screenshots its own result and fixes it
- [x] The user's own material: find, inspect, import from paths and URLs
- [x] Video wallpapers
- [x] Bundled offline libraries (p5.js, three.js)
- [x] Release pipeline: GitHub Actions builds the `.mcpb` on every release
- [x] Example gallery that doubles as a regression test ([examples](examples))
- [x] `update_project`: title, tags, validated settings panel, audio reactivity
- [x] `animate_image`: effects and moving layers for any picture
- [x] Website
- [x] The design guide as a Claude skill, for claude.ai users without the tools ([skill](skill/wallpaper-engine-design))
- [ ] Scene wallpapers

## Related projects

Other people have explored the same idea, and they are worth reading:

- [Fvnnico/wallpaper-engine-mcp](https://github.com/Fvnnico/wallpaper-engine-mcp) (TypeScript, scene-focused)
- [Rrttttttt/MCP-for-Wallpaper-Engine](https://github.com/Rrttttttt/MCP-for-Wallpaper-Engine)

## License and credits

MIT. Bundled libraries keep their own licenses, which are copied into every project that uses them: [p5.js](https://github.com/processing/p5.js) (LGPL-2.1) and [three.js](https://github.com/mrdoob/three.js) (MIT).

Pictures in the examples: Hiroshige's prints from the Cleveland Museum of Art (CC0), Albert Bierstadt's and Thomas Cole's paintings (public domain); full credits in each example's README. Pixel Castle, Floating Ink, Resonance and Contours are original. Promptpaper is not affiliated with Wallpaper Engine or Anthropic.
