# Promptpaper

**Describe a wallpaper. Claude builds it, checks it and puts it on your desktop.**

Promptpaper is an [MCP](https://modelcontextprotocol.io) server that connects Claude to [Wallpaper Engine](https://www.wallpaperengine.io) on your Windows PC. Give it an idea, a photo, a painting, an anime character or pixel art: it writes a real Wallpaper Engine project, screenshots it, proves that only the right things move, and sets it on the monitor you choose. People and animals in the picture breathe, blink and move.

[![CI](https://github.com/erenisci/promptpaper-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/erenisci/promptpaper-mcp/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/erenisci/promptpaper-mcp)](https://github.com/erenisci/promptpaper-mcp/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![Go 1.26+](https://img.shields.io/badge/go-1.26%2B-00ADD8)
![Windows 10/11](https://img.shields.io/badge/platform-Windows%2010%2F11-0078D6)

[![Four wallpapers made with Promptpaper, moving: Bierstadt's Sierra Nevada with running waterfalls, the aurora over Kirkjufell, a pixel castle mirrored in a lake, a rainy Tokyo street seen through a wet window](.github/readme/hero.webp)](examples)

One Go binary, no Node.js or Python, no account, no server: it runs on your PC with your own Claude.

**[See every wallpaper Claude has made with it](https://erenisci.github.io/promptpaper-mcp/gallery.html)**, 111 of them, best first and sorted by Workshop category.

- [Quick start](#quick-start)
- [Examples](#examples)
- [Living things](#living-things)
- [Gallery](#gallery)
- [Only what should move, moves](#only-what-should-move-moves)
- [Measured against the Workshop](#measured-against-the-workshop)
- [How it works](#how-it-works)
- [Tools](#tools)
- [Effects](#effects)
- [The effect engine](#the-effect-engine)
- [Scene wallpapers](#scene-wallpapers)
- [Development](#development)
- [Roadmap](#roadmap)

## Quick start

You need Windows 10 or 11 and [Wallpaper Engine](https://store.steampowered.com/app/431960/Wallpaper_Engine/) from Steam.

| Claude Desktop | Claude Code |
| --- | --- |
| Download `promptpaper-<version>.mcpb` from the [latest release](https://github.com/erenisci/promptpaper-mcp/releases/latest) and double-click it. | Download `promptpaper-<version>-windows-amd64.exe` from the same page, then:<br>`claude mcp add promptpaper -- "C:\path\to\promptpaper-<version>-windows-amd64.exe"` |

If double-clicking the `.mcpb` does nothing (the Microsoft Store version of Claude Desktop does not open it), close Claude Desktop, download the `.exe` instead and add it to `claude_desktop_config.json` (in the Store version: `%LOCALAPPDATA%\Claude-Data\claude_<id>\`; otherwise `%APPDATA%\Claude\`), keeping what is already there:

```json
"mcpServers": { "promptpaper": { "command": "C:\\path\\to\\promptpaper-<version>-windows-amd64.exe" } }
```

Promptpaper finds Wallpaper Engine through the registry and every Steam library. If yours is somewhere unusual, set the folder in the extension settings (`WE_INSTALL_PATH`).

Then talk to Claude as you would to a designer:

> Bring this painting to life: the clouds, the waterfalls, the lake. Keep the deer still.

> A lonely winter night with the northern lights. Use this photo.

> Bring this character to life: breathing, blinking, hair in the wind.

> Pixel art castle at night. Make the lake reflect everything and the airship fly.

> Something calm that reacts to my music, on my second monitor.

### Where you see it

- **In Wallpaper Engine, right away.** Every wallpaper appears in the *Installed* list as soon as it is built, with a thumbnail. Pick it there like any other wallpaper.
- **In a preview window.** Ask *"show me"* and Claude opens it in Wallpaper Engine's own preview window, without touching your desktop.
- **On your desktop, when you say so.** *"Put it on my second monitor"* sets it there. Claude never changes your desktop unprompted.
- Claude's own screenshots are taken in a window parked off screen and closed right after; nothing is left on your screen.

Every wallpaper comes with a settings panel in Wallpaper Engine: **Speed** first, then a switch and a strength slider for each effect.

## Examples

Each example is a folder you can rebuild with one tool call, and also a test: the end-to-end suite builds every one in the real Wallpaper Engine and fails on a blank frame. Grouped like Wallpaper Engine's Workshop tags. Full list in [examples](examples).

### Landscape

| Picture | Wallpaper |
| --- | --- |
| ![Bierstadt, Among the Sierra Nevada](examples/sierra-light/source.jpg) | ![Sierra Light, moving](.github/readme/sierra-light.webp) |
| Albert Bierstadt, 1868, public domain | **[Sierra Light](examples/sierra-light):** clouds drift, three waterfalls run, the lake ripples around the deer, trees and grass sway, light streams through the clouds. The deer and the cliffs stay still. |
| ![The aurora over Kirkjufell](examples/kirkjufell/source.jpg) | ![Kirkjufell, moving](.github/readme/kirkjufell.webp) |
| vaidyanathan, CC BY-SA 4.0 | **[Kirkjufell](examples/kirkjufell):** the aurora in the photo waves over the mountain, two waterfalls pour into the pool, the stream above them runs, spray drifts over the water. The mountain does not move by a pixel. |
| ![The aurora over Svolvær](examples/northern-lights/source.jpg) | ![Northern Lights, moving](.github/readme/northern-lights.webp) |
| Christoph Strässler, CC BY-SA 2.0 | **[Northern Lights](examples/northern-lights):** the aurora over a fishing village comes alive, stars fall, snow drifts, the lit windows found by `inspect_media lights` glow and their reflections tremble in the harbour. A clock sits in the empty sky. |
| ![A rainy street in Tokyo at night](examples/rainy-night/source.jpg) | ![Rainy Night, moving](.github/readme/rainy-night.webp) |
| Romain Guy, CC0 | **[Rainy Night](examples/rainy-night):** the street seen through a café window: drops gather on the glass and run down, each a small lens, the glass between them misted; the wet street ripples and a row of bars along the bottom moves with your music. |

### Animal

| Picture | Wallpaper |
| --- | --- |
| ![A bull elk in the snow, still](examples/elk-in-the-first-snow/source.jpg) | ![Elk in the First Snow, moving](.github/readme/elk-in-the-first-snow.webp) |
| U.S. Fish and Wildlife Service, public domain | **[Elk in the First Snow](examples/elk-in-the-first-snow):** the elk breathes, blinks, looks around and flicks its ears, its breath steams, and snow falls at two depths. `analyze_picture` cut it out and measured each part. |

### Game

| Picture | Wallpaper |
| --- | --- |
| ![A pixel art castle at night, still](examples/pixel-castle/background.png) | ![Pixel Castle, moving](.github/readme/pixel-castle.webp) |
| Original pixel art, drawn by [code](examples/pixel-castle/art/generate.html) | **[Pixel Castle](examples/pixel-castle):** the lake mirrors the moon, the castle and every shooting star, windows blink, torches flicker, the flag waves, the pines sway and an airship crosses the sky with a turning propeller; a pixel clock keeps time. The engine finds the art's own pixel size, so every effect moves in whole pixels. |

### Written from scratch

Not every wallpaper starts from a picture: Claude also writes them in p5.js, three.js or plain canvas, with the libraries bundled so they work offline.

| [Floating Ink](examples/floating-ink) | [Resonance](examples/resonance) | [Contours](examples/contours) |
| --- | --- | --- |
| ![Floating Ink](.github/readme/floating-ink.webp) | ![Resonance](.github/readme/resonance.webp) | ![Contours](.github/readme/contours.webp) |
| Suminagashi marbling with the exact area-preserving drop map, eight palettes. p5.js. | A sunset sea with islands, a boat and birds; music arrives as ripples. Plain Canvas 2D, audio reactive. | A terrain drawn as a map, flown over for days without hitting a hill. three.js and GLSL. |

## Living things

A person or an animal in a picture should not stand frozen in moving weather. Claude points at the parts (this face, that lock of hair, the tail), `analyze_picture` measures them, and `animate_image` moves them:

| Effect | Moves |
| --- | --- |
| `blink` | the upper lid comes down onto the lower one, in the skin or fur around the eye, every 6 to 14 seconds; animals now and then close theirs slowly |
| `breathe`, `vapour` | the chest rises and falls; breath shows in cold air, in the same rhythm |
| `turn`, `muzzle` | a head that idles, looks around or nods to music; ears that flick, a tail, nose and jaw |
| `strands`, `wings` | hair, scarves and capes swing from their root; wings beat and glide |
| `glide`, `birds` | a dragon, balloon or surfer leaves its place; a loose flock crosses the sky and is mirrored in the water |
| `billow`, `flame`, `liquid` | smoke and clouds roll where they are, fire licks upwards, paint and marble flow |
| `screens`, `shine`, `depth_camera` | televisions switch on, light runs over metal and glass, the camera sways through the depth of the scene |

Everything alive shares one tempo, taken from the rest of the picture, and every sudden motion has a shortest pause. What stands in front of a moving sky or in the water stays still.

The measuring is done by open models running on your own processor through [ONNX Runtime](https://github.com/microsoft/onnxruntime), called from Go without cgo. They are optional: Claude asks once, then downloads 900 MB from their authors' pages, and every file must match a pinned SHA-256. Pictures never leave the computer. An analysis takes 5 to 45 seconds. Two models look at every face, so a closing lid stays off the brow, a third one draws the blink of realistic faces step by step (large drawn eyes get painted lids), and eyes that are closed, hidden by hair or behind dark glasses do not blink. The parts of a face (hair, brows, ears, nose, lips, glasses) can be used as areas by name. It works best on drawn and painted faces.

For the best eyes there is a second download, the painter: [FLUX.2 klein](https://huggingface.co/black-forest-labs/FLUX.2-klein-4B), an open image editing model (Apache-2.0) that runs on your own graphics card. It paints the shut eyes of a character in the style of the picture, from flat anime to soft paintings, and Promptpaper works out every step of the blink in between. It works on drawn and painted faces only, not on photographs of people. It is 3 GB, wants a card with about 4 GB of memory, and takes about half a minute for each face, once: a finished wallpaper only carries small pictures and costs nothing extra to run. Tell Claude to install it, or to remove it when you need the space back. A download that is cut off goes on where it stopped.

## Gallery

[![Twelve wallpapers Claude made with Promptpaper, from a starry hill and a koi pond to a swordswoman under a crimson moon and a tiger](.github/readme/gallery.jpg)](https://erenisci.github.io/promptpaper-mcp/gallery.html)

The [gallery on the website](https://erenisci.github.io/promptpaper-mcp/gallery.html) shows every wallpaper Claude has made with Promptpaper so far as a moving clip, best first, filtered like the Workshop: Anime, Cyberpunk, Girls, Landscape, Pixel art, Sports, Vehicle and the rest of its 24 categories. A third of them Claude drew from scratch in code; the others started from a freely licensed photo, painting or illustration, credited under each clip. The filter [Comes alive](https://erenisci.github.io/promptpaper-mcp/gallery.html#Comes%20alive) shows those with a person or an animal that breathes and moves. Only the examples above live in this repository with their pictures.

## Only what should move, moves

The difference between a living picture and a picture with effects pasted on it is what stays still. A waterfall should run while the cliff beside it does not move. The ridge of a mountain must not wobble because the sky above it moves. Promptpaper treats this as a correctness problem, with four steps that work on any picture:

| 1. Coordinates | 2. Zoom on the edges | 3. Region map | 4. Motion map |
| --- | --- | --- | --- |
| ![The picture with a grid of tenths](.github/readme/mask-1-grid.jpg) | ![The peak enlarged with a grid of hundredths](.github/readme/mask-2-zoom.jpg) | ![Each effect's area drawn on the picture](.github/readme/mask-3-map.jpg) | ![What moved in 0.6 s painted red](.github/readme/mask-4-motion.jpg) |
| `inspect_media` with `grid` gives every place in the picture as fractions. | `zoom` enlarges a part with a grid down to thousandths, so Claude traces a ridge point by point. | `animate_image` returns a map of every area and point, before anything renders. | `capture_wallpaper` with `motion` takes two frames from the real Wallpaper Engine window 0.6 s apart and paints what changed in red. The peaks are grey. |

Under the hood:

- **Masks at picture resolution.** Areas are polygons in picture space, rasterized at up to 2048 pixels (one mask pixel per texel for pixel art), so they stay on their object at any screen size, zoom or parallax.
- **Edges snap to the picture.** Each mask is refined with a color guided filter (He, Sun and Tang, ECCV 2010) using the picture itself as the guide: a trace that is a little off ends exactly on the ridge, the shoreline or the silhouette. The filter's threshold ignores photo grain and faint texture, so only real edges pull the mask.
- **No pixel is dragged across the border.** A displaced pixel only takes its color from a source pixel that also belongs to a moving area, so a sky that flows never smears the mountain into itself.
- **Verified in the real renderer.** The motion map comes from Wallpaper Engine's own window, not from a browser simulation.

## Measured against the Workshop

What makes a wallpaper good is not a matter of taste alone: people vote with their subscriptions. To ground the rules in data, Promptpaper's design guide and checks come from [a study of 5,253 popular Workshop wallpapers](research/workshop.md) in 18 tags, including the measured motion of 2,232 animated previews.

- **Scenic wallpapers move little.** Landscape, Relaxing, Nature and Fantasy wallpapers move 1 to 4 percent of the frame (median); about 80 percent keep the middle and the left third, where the desktop icons are, calm. Anime, music and abstract wallpapers move around 15 percent.
- **4K is the norm.** Two thirds of this year's trending landscapes are 3840x2160.
- **The same features keep coming back.** Music reactivity, a clock and rain on a window are among the most common. All three are now effects.

`capture_wallpaper` with `motion: true` measures the visible motion of Claude's own result the same way and tells it where it stands: too faint to notice, in the range of popular scenic wallpapers, lively, or restless. `inspect_media` and `animate_image` warn about pictures that will look soft. Larger pictures are scaled to 4K when they are copied into the project, so a wallpaper starts quickly.

## How it works

```mermaid
sequenceDiagram
    actor You
    participant Claude
    participant P as Promptpaper (MCP, stdio)
    participant WE as Wallpaper Engine
    You->>Claude: "Bring this painting to life"
    Claude->>P: inspect_media (grid, zoom)
    P-->>Claude: size, preview with coordinates
    Claude->>P: animate_image (effects, areas, layers)
    P->>WE: writes projects/myprojects/promptpaper-<name>
    P-->>Claude: region map
    Claude->>P: capture_wallpaper (motion)
    P->>WE: opens the project in a hidden preview window
    WE-->>P: two frames
    P-->>Claude: screenshot and motion map
    Claude->>Claude: critique, fix areas, rebuild in place
    Claude->>P: apply_wallpaper (monitor 1)
    P->>WE: sets it on that monitor
```

Promptpaper writes plain Wallpaper Engine projects (`project.json` plus a web page, or a video), so everything it makes can be opened, edited and shared like any other wallpaper. New projects never overwrite existing ones; `animate_image` with `project` rebuilds one of its own projects in place.

## Tools

| Tool | What it does |
| --- | --- |
| `we_status` | Finds the Wallpaper Engine install: registry, every Steam library, common paths |
| `wallpaper_guide` | The authoring guide (design process, hard rules, Wallpaper Engine hooks), every effect with its options, the bundled libraries |
| `animate_image` | Brings a picture to life with effects and moving layers in one call; returns a region map; `project` rebuilds in place |
| `analyze_picture` | Finds what can come alive in a picture: the outline of each eye, the chest that breathes, locks of hair, people and animals cut out over a filled background, and the exact outline of anything else by name |
| `sharpen_drawing` | Draws a soft, small or badly compressed drawing again in up to 4K, with clean lines and its own colors |
| `create_web_wallpaper` | Creates a web wallpaper from Claude's own code, copying your files and bundled libraries in |
| `create_video_wallpaper` | Turns a video file or a direct video URL into a video wallpaper |
| `create_scene_wallpaper` | Builds a scene in Wallpaper Engine's own format: picture layers, its built-in effects limited to traced areas, its particle presets, bloom and mouse parallax; opens in Wallpaper Engine's editor |
| `scene_catalog` | Lists the scene effects (with every setting and range) and particle presets of your installed Wallpaper Engine |
| `write_wallpaper_file` | Writes extra files (JS, CSS, shaders) into a project |
| `find_media` | Finds your newest images, videos and audio in Desktop, Downloads, Pictures, Videos and Music |
| `inspect_media` | Size and a preview of an image; `grid`, `zoom` and `crop` give coordinates for placing effects; `lights` finds lit windows and lamps |
| `import_asset` | Copies a file or URL (up to 1 GB) into a project |
| `add_library` | Adds a bundled library (the effect engine, p5.js, three.js) so the wallpaper works offline |
| `update_project` | Title, Workshop tags, the settings panel (sliders, colors, switches) and audio, validated before anything is written |
| `list_wallpapers` | Lists projects |
| `apply_wallpaper` | Opens a preview window, or sets a wallpaper on a monitor |
| `capture_wallpaper` | Renders off screen and returns a screenshot, a contrast score (blank detection) and, with `motion`, a motion map and how much moves compared with popular Workshop wallpapers |

## Effects

`animate_image` has two kinds of effects. **Picture effects** move the picture's own pixels inside an area, on the GPU. **Overlays** draw on top of it. Every option is described by `wallpaper_guide`; [`internal/fx/catalog.json`](internal/fx/catalog.json) is the single source of truth for both Go and JavaScript.

| Picture effect | Moves | Typical use |
| --- | --- | --- |
| `flow` | a part of the picture along a direction, looping seamlessly (cinemagraph) | clouds, waterfalls, rivers, smoke, a sea of clouds |
| `sway` | a part as if in wind, anchored on one side | trees, grass, hair, banners |
| `breathe` | a body swelling and settling, anchored on the side it rests on | sleeping animals, resting people |
| `water` | ripples and glints; `reflect` mirrors everything above the waterline | lakes, seas, pixel-art water |
| `aurora` | `mode: "animate"` moves an aurora already in the photo; otherwise draws one | night skies |
| `stars` | twinkling stars and shooting stars, only where the sky is dark | night skies, reflected in water |
| `lights` | up to 32 points that flicker, pulse, blink, buzz like neon or glow; can follow the music | windows, lanterns, torches, signs |
| `light_rays`, `bloom` | beams from the bright parts around a sun or moon; glow | sunsets, moonlight |
| `haze`, `cloud_shadows`, `lightning` | heat shimmer, passing shadows, flashes | deserts, landscapes, storms |
| `glass_rain` | the whole screen becomes a rainy window: drops that act as lenses, running drops, misted glass | cities at night, cosy rooms |
| `daylight` | follows the real clock: night falls after sunset, sunrise and sunset warm the picture, stars and lights fade by day | landscapes, cities |
| `crt` | an old tube screen: scanlines, colour fringes, a rolling band, a torn-signal glitch now and then | retro, synthwave, pixel art |
| `drift`, `parallax` | a slow zoom; depth that follows the mouse | any picture |

Overlays: `snow`, `rain`, `petals`, `leaves`, `fireflies`, `embers`, `dust`, `fog`, a `clock` (with a pixel font for pixel art), a music `visualizer` (bars, a ring or a line), `now_playing` (cover, title and progress of the song playing on the computer), `tint`, `vignette`. `sound` plays ambient sound made live in the page (rain, storm with thunder after each lightning flash, wind, waves, a stream, birds, crickets, fire, a city, space) or loops your own file, with its own volume slider. **Layers** are your transparent PNGs placed on top; they `drift`, `patrol` (and turn around), `bob`, `float` or `sway`, and a horizontal strip of `frames` plays as an animation.

## The effect engine

[`internal/fx/fx.js`](internal/fx/fx.js) is a dependency-free engine that ships inside every animated wallpaper (and as a library, `add_library fx`, for hand-written pages).

```mermaid
flowchart LR
    I[picture] --> S
    M["masks in picture space<br/>A: flow 1-4<br/>B: sway, water, stars<br/>C: haze, aurora, cloud shadows"] --> S
    S["scene pass<br/>full resolution<br/>sway, flow, aurora, stars,<br/>lights, lightning"] --> G["glow pass<br/>half resolution<br/>light rays, bloom"]
    S --> R["mist pass<br/>quarter resolution<br/>for rain on glass"]
    S --> F["final pass<br/>water ripples, reflection,<br/>glints, drops on the glass,<br/>plus glow"]
    G --> F
    R --> F
    F --> O["Canvas 2D on top<br/>snow, rain, fog, layers,<br/>clock, visualizer, now playing,<br/>tint, vignette; Web Audio sound"]
```

- Rendering is capped at 1920 wide, so a 4K screen costs the same as 1080p. The page keeps to Wallpaper Engine's FPS limit itself (Wallpaper Engine does not throttle web wallpapers).
- Measured in Edge on Intel UHD integrated graphics at 1920x1080: under 1 ms of CPU per frame for the animated examples. Rain on glass is the heaviest effect on the GPU; in the same test Rainy Night still reached about 36 fps, above Wallpaper Engine's default of 30.
- Masks are built in short slices between frames, so the picture shows within about a second and the effects fade in once they are ready. Pictures larger than 4K are scaled down when they are copied into the project.
- Particle counts are fixed, and the engine rebuilds itself after a lost WebGL context (sleep, driver update, GPU reset).
- Slider drags in Wallpaper Engine send every intermediate value; settings that rebuild anything are debounced.

## Scene wallpapers

[![Three scenes built with create_scene_wallpaper: Sierra Nevada, a pixel castle, a rainy street](.github/readme/scenes.jpg)](examples)

`create_scene_wallpaper` writes Wallpaper Engine's own format instead of a web page: no browser runs behind it, and the result opens in Wallpaper Engine's editor for further work. It uses what the installed Wallpaper Engine ships, read from its files, so the catalog follows its version.

- **Effects only where they belong.** Each effect gets a mask from the areas Claude traced. Wallpaper Engine runs an effect over the whole picture whatever its mask covers, so an effect with an area runs on its own patch, cut from the picture at the layer's proportions, with its settings converted so it looks the same. Six effects on a 1080p picture went from 5.6 to 13 fps on integrated graphics.
- **Gentle by default.** Many of Wallpaper Engine's effects square their strength; the guide and the tool give values that keep a calm picture calm.
- **Layers that move by themselves**: clouds drift, a ship patrols, a lantern sways, with SceneScripts. Pixel art stays on its own grid and moves in whole pixels.
- **Switches that work while it runs.** Every effect, particle group and star field gets a switch in Wallpaper Engine's settings. Mouse parallax is one too, off at first: off, the whole picture shows.
- **Safe to rebuild.** A scene keeps the pictures it was made from, so a rebuild never loses quality, a failed rebuild puts the earlier one back, and a scene changed in the editor is never overwritten.

## Development

Requirements: Windows, Go 1.26 or newer, Wallpaper Engine from Steam. The packages under `internal` are unit-testable on any OS.

```powershell
go test ./...                                        # unit tests
GOOS=linux go vet ./...                              # also vet the non-Windows build
go build -o dist/promptpaper.exe ./cmd/promptpaper
```

End-to-end, against the real Wallpaper Engine on your machine: it drives the built server over stdio like Claude would, builds every example, rebuilds one in place, checks screenshots for blank frames, and writes them with a report to `out/e2e`:

```powershell
go test -tags e2e -count=1 -v ./cmd/promptpaper
$env:PROMPTPAPER_E2E_DESKTOP = "1"   # optional: also set and restore a desktop wallpaper
$env:PROMPTPAPER_E2E_MONITOR = "1"   # on that monitor (default 0); every other monitor must stay unchanged
```

Other tools:

| Command | What it does |
| --- | --- |
| `go run ./tools/fxpreview examples/<name>` | Builds an animated example into `out/preview/<name>` to open in a browser (serve it over HTTP) |
| `go run ./tools/generate` | Rewrites the claude.ai skill's generated files from the guide, the catalog and the engine; CI fails on drift |
| `go run ./tools/generate -site` | Also rewrites the website's example data |
| `go run ./tools/fetchlibs` | Refreshes the bundled libraries from npm (pinned in `libs.json`, sha512 checked) |

| Folder | What is in it |
| --- | --- |
| [`cmd/promptpaper`](cmd/promptpaper) | The MCP layer: tool definitions and handlers ([official Go SDK](https://github.com/modelcontextprotocol/go-sdk)) |
| [`internal/we`](internal/we) | Everything about Wallpaper Engine: finding it, projects, properties, applying. Standard library only |
| [`internal/fx`](internal/fx) | The effect engine (`fx.js`), its catalog and the Go validation |
| [`internal/vision`](internal/vision) | What `analyze_picture` measures: eyes, faces, cut-outs, outlines, filled backgrounds, depth |
| [`internal/media`](internal/media) | The user's files: find, inspect, previews with grids, region maps, light spots, 4K scaling, downloads |
| [`internal/capture`](internal/capture) | Window screenshots (Win32 `PrintWindow`, no cgo), blank detection, motion maps, visible motion judged against the Workshop study |
| [`internal/libs`](internal/libs), [`internal/guide`](internal/guide) | Bundled libraries; the guide Claude reads |
| [`examples`](examples) | Hand-tuned wallpapers; each one is also a test |
| [`research`](research/workshop.md) | The Workshop study behind the motion check and the newest effects |
| [`skill`](skill/wallpaper-engine-design) | The design guide as a Claude skill for claude.ai, without the tools |
| [`docs`](docs) | The [website](https://erenisci.github.io/promptpaper-mcp/) |

Releases: publishing one with `gh release create vX.Y.Z --generate-notes` makes GitHub Actions build the Windows binary, the `.mcpb` bundle and the skill zip and attach them.

## Roadmap

- [x] Web wallpapers: create, write files, import assets, list, apply, preview window
- [x] `capture_wallpaper`: Claude screenshots its own result and fixes it
- [x] The user's own material: find, inspect, import from paths and URLs
- [x] Video wallpapers
- [x] Bundled offline libraries (p5.js, three.js)
- [x] `update_project`: title, tags, validated settings panel, audio reactivity
- [x] `animate_image` with a WebGL engine: masks in picture space snapped to the picture's edges, reflections, frame-animated layers
- [x] Motion maps from the real renderer
- [x] One-click `.mcpb` bundle built by the release pipeline
- [x] The design guide as a Claude skill ([skill](skill/wallpaper-engine-design))
- [x] Pixel art on its own pixel grid; lights found in photos; rain on glass, a clock and a music visualizer
- [x] A motion check measured against 2,232 popular Workshop wallpapers
- [x] Ambient sound, now playing, the real time of day, CRT; Workshop categories on every project
- [x] Scene wallpapers: Wallpaper Engine's native format, with its built-in effects, masks from traced areas and its particle presets
- [x] `breathe` for sleeping animals and resting people; sharper scene backgrounds
- [x] Living things: blinking, breathing, hair, wings, flocks and a camera in depth
- [x] A gallery of every wallpaper made so far, in all 24 Workshop categories, on the [website](https://erenisci.github.io/promptpaper-mcp/gallery.html)

## Contributing

Bug reports, wallpaper results that looked wrong (there is an issue form for those), guide improvements and code are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md); security problems go through [SECURITY.md](SECURITY.md).

Related projects worth reading: [Fvnnico/wallpaper-engine-mcp](https://github.com/Fvnnico/wallpaper-engine-mcp) (TypeScript, scene-focused) and [Rrttttttt/MCP-for-Wallpaper-Engine](https://github.com/Rrttttttt/MCP-for-Wallpaper-Engine).

## License and credits

MIT. Bundled libraries keep their own licenses, copied into every project that uses them: [p5.js](https://github.com/processing/p5.js) (LGPL-2.1) and [three.js](https://github.com/mrdoob/three.js) (MIT).

The optional picture tools are downloaded, not bundled: ONNX Runtime and an ONNX export of the anime face HRNet (MIT); [Real-ESRGAN](https://github.com/xinntao/Real-ESRGAN) for drawings (BSD-3-Clause); [LivePortrait](https://github.com/KwaiVGI/LivePortrait) (MIT, as [ONNX files](https://huggingface.co/irhamtri/liveportrait-onnx), without its InsightFace models); MobileSAM, anime-seg, LaMa and Depth Anything V2 Small (Apache-2.0). The painter: [stable-diffusion.cpp](https://github.com/leejet/stable-diffusion.cpp) (MIT), FLUX.2 klein 4B (Apache-2.0), told what to do by two sentences that Qwen3 4B (Apache-2.0) read once. [face-parsing](https://github.com/yakhyo/face-parsing) is MIT, but its weights were trained on CelebAMask-HQ, a data set for non-commercial research; check that before using it in a commercial product. Links and checksums are in [`tools.go`](internal/vision/tools.go).

Pictures in the examples: Albert Bierstadt, *Among the Sierra Nevada, California* (public domain); vaidyanathan, *Aurora Borealis activity on top of the Kirkjufell mountain* (CC BY-SA 4.0) and Christoph Strässler, *Aurora Borealis over Svolvær* (CC BY-SA 2.0), so those two examples are CC BY-SA too; Romain Guy, *Alone* (CC0). Full credits in each example's README. Pixel Castle, Floating Ink, Resonance and Contours are original.

Promptpaper is not affiliated with Wallpaper Engine or Anthropic.
