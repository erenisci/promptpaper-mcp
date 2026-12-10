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
- Video wallpapers (`type: video`, `file` = the video) open and render with `-playInWindow` and capture fine.
- Bundled libraries work inside WE: p5.js as a classic script, three.js as an ES module from a relative path (WebGL works).
- `npx @anthropic-ai/mcpb pack bundle x.mcpb` on a staging folder (manifest, LICENSE, README, server/promptpaper.exe) gives a ~4.6 MB bundle, exactly as `release.yml` does it.
- Blank detection: luminance standard deviation, threshold 2.0. Calibrated on real captures: a page that failed to draw (background plus faint grain) measured 0.5, the sparsest real wallpaper 7.9. An exact "single color" check missed that case.
- Frame cost is measured with Playwright (`playwright-core`, channel `msedge`, no browser download) by wrapping `draw()`; Floating Ink at 1920x1080: median 3.2 ms, p95 5.1 ms after amortizing resampling (was 7.2 / 19.9 / 49 ms max).
- `update_project` writes `project.json` through `map[string]json.RawMessage` (numbers decoded with `UseNumber`), so unknown fields such as `contentrating`, `visibility` and large `workshopid` values survive; WE loads the rewritten file. Workshop tags seen on this machine (`Landscape`, `Anime`, `Pixel art`, `Game`) match `we.WorkshopTags`.
- Web wallpapers get user properties (plus WE's own `audioprocessing`, `alignmentfliph`, `wec_*`) and general properties (`fps`) in the preview window. WE does not throttle them: with the FPS limit at 20 a bare `requestAnimationFrame` loop ran at 143 fps, so the page must skip frames itself (WE docs agree).
- Audio data reaches `wallpaperRegisterAudioListener` only with `general.supportsaudioprocessing: true` (0 callbacks without, ~30/s with); `update_project` sets it via `audio_reactive`.
- Two monitors here. `-monitor 1` adds `Monitor1` to `config.json`; `-control closeWallpaper -monitor 1` removes it again, Monitor0 untouched.
- Claude Desktop is not installed on this machine, so the `.mcpb` install itself is only validated and packed, never installed.
- three.js `ShaderMaterial` writing `gl_FragColor` directly shows hex colors several times too dark (three converts hex to linear); build them from numbers. Measuring GPU cost needs a real GPU and a sync: headless Edge with `--use-angle=d3d11` reports the Intel UHD, and `readPixels` after each drawn frame gives the full frame time. Contours: per-pixel noise 13 ms, MSAA 4 ms.
- p5 global mode silently replaces user globals named like p5 functions (`smooth` broke Floating Ink v1). The guide warns about it.
- Steam path from the registry is lowercase (`c:/program files (x86)/steam`), so returned paths are lowercase. Harmless on Windows.

## Verified on this machine (2026-12-09)

- `animate_image` builds all five animated examples in real Wallpaper Engine (e2e), 0.2 to 0.7 ms CPU per frame at 1080p and 30 fps in Edge on the Intel UHD.
- Dragging a slider in WE sends every intermediate value as its own `applyUserProperties` call (a seed slider dragged from 1 to 999 showed every composition). Rebuilds must be debounced; the fx engine adds or removes particles instead of respawning them (checked: 0% of flakes move while the amount rises, 97% before).
- Contours' camera flew into hills for 57% of every period (found by the owner, confirmed by porting the shader's `land()` to JS and scanning the whole period). Fixed by squeezing land above a ceiling near the camera; a hard cap left a flat plateau without contour lines.
- Smooth recordings of wallpapers: replace `performance.now`, `Date.now` and `requestAnimationFrame` with a virtual clock in headless Edge and screenshot each step; Playwright's own video recording needs a separate ffmpeg download. Animated WebP is about a third of a GIF's size and GitHub READMEs play it.
- Public domain sources: Wikimedia Commons API `prop=imageinfo&iiprop=extmetadata` gives `LicenseShortName`; OpenGameArt answers automated fetches with 403. Anime art is almost never free to share; ukiyo-e from museums with CC0 is the substitute.

## Verified on this machine (2026-12-10)

- `animate_image` effects that move parts of the picture (flow, sway, water, stars, lights, light rays, bloom, haze, aurora, cloud shadows, lightning) run in WebGL inside WE: a scene pass with masks in picture space, a half-resolution glow pass, a final water and reflection pass. Overlays (snow, rain, fog, ...) stay on a Canvas 2D on top. All seven examples render in WE (e2e) at under 1 ms CPU per frame.
- Effects placed on screen rectangles moved whole regions (Moonlit Ruins rippled the buildings, Sierra's deer moved). Areas are now polygons in picture fractions, `inspect_media grid:true` gives the coordinates and `animate_image` returns a map of every area; a motion map (two virtual-clock frames 0.5 s apart, `blend=difference`) proves what moves.
- `flow` (two phases crossfaded, cinemagraph style) only suits textures that can slide; on mist over rock it smears the rock.
- Light rays by radial blur must be normalized by the weight sum, otherwise the sky blows out.
- Rebuilding a project in place must not remove settings WE needs (`schemecolor`); only settings an effect made are removed.
- Wikimedia Commons answers fast repeated API calls with empty bodies; wait between calls. CC BY-SA pictures make the example CC BY-SA too; say so in its README.
- Masks for 4K+ pictures took 1.3 to 1.5 s in one go and the 3 s capture caught nothing. They are now built in 12 ms slices between frames; the plain picture shows at about 0.9 s and the effects fade in by about 2.1 s. That is in Edge; in Wallpaper Engine's preview window Sierra's light rays were still fading in at 3.6 s (visible motion 0.05 to 0.08 instead of 0.00, gone by 8 s; queueing slices with MessageChannel instead of setTimeout did not help). Motion checks of animated pictures therefore wait 5 s.
- Pixel art saved scaled up (8x) made "pixel" lights round: the engine now detects the art's own pixel size from the color changes along sampled rows and columns, and every effect works on that grid.
- Wallpaper Engine pauses web wallpapers while a full-screen game runs: every `animate_image` capture in an e2e run came out flat (contrast 0) while simple pages still drew. Run the e2e only when no game is running.
- A 5604x4003 picture (Kirkjufell) was still blank in WE after 3 s; `animate_image` now scales the project copy to 3840 on its longest side (pixel art excepted) and the e2e renders it in time. `glass_rain` is the heaviest effect: Rainy Night reached about 36 fps on the Intel UHD in headless Edge; the bimodal harness could not isolate the shader's own cost.
- Overlays (fog, snow, dust, ...) used to spread over their area's bounding box, and fog tiles ran past it (a fog rectangle at the bottom right covered half the screen). Every overlay whose area is smaller than the picture is now drawn through a soft mask of that area. Rebuilding with `animate_image` keeps crop, focus, pixel mode, background and seed unless given, and puts `index.html` and `project.json` back if it fails.
- Workshop study (`research/workshop.md`): 5,253 popular items in 18 tags, 2,232 animated previews measured. Scenic tags move 1 to 4 percent of the frame (median), anime, music and abstract about 15; `capture.JudgeMotion` uses these ranges. Rain on glass, a music visualizer and a clock were the most common features the engine lacked; all three render in Wallpaper Engine.

## Testing

- Unit: `go test ./...` (any OS; also run `GOOS=linux go vet ./...`).
- End to end on this machine: `go test -tags e2e -count=1 -v ./cmd/promptpaper`. Drives the built binary over stdio with the SDK client, writes screenshots and `report.txt` to `out/e2e` (gitignored), removes the projects it creates. `PROMPTPAPER_E2E_DESKTOP=1` also sets a desktop wallpaper on monitor `PROMPTPAPER_E2E_MONITOR` (default 0), restores it and fails if any other monitor changed. On the owner's machine always use `PROMPTPAPER_E2E_MONITOR=1`: monitor 0 is their working screen.
- Run tests yourself and put outputs under `out/`. Never leave windows open on the user's screen.
- Commits: no Co-Authored-By or other Claude attribution; the owner is the only contributor.

## Skills

The repo enables Anthropic's `example-skills` plugin in `.claude/settings.json` (marketplace `anthropics/skills`); contributors get it offered when they trust the folder. Use them like this:

| When | Skill |
| --- | --- |
| Designing or testing a wallpaper (fixtures, guide examples, showcase) | `example-skills:frontend-design` for the plan and critique, `example-skills:algorithmic-art` for generative work, `example-skills:canvas-design` for still compositions |
| Adding or changing a tool | `example-skills:mcp-builder` (naming, descriptions, annotations, actionable errors, evals) |
| Before committing a change | `/code-review`, then `/simplify` |
| Touching file paths, downloads or anything that writes to disk | `/security-review` |
| Turning the guide into a Claude skill for claude.ai users | `example-skills:skill-creator` |

End users in Claude Desktop do not have these skills, so design knowledge that matters for every wallpaper must also live in `internal/guide/guide.md` (written in our own words, not copied from the skills). The algorithmic-art skill loads p5.js from a CDN; in wallpapers use `add_library` / `libraries: ["p5"]` instead.

## Layout

- `cmd/promptpaper`: MCP layer only. `main.go` setup and helpers, `tools_project.go` (create, edit, apply, capture), `tools_media.go` (find, inspect, import, libraries). `e2e_test.go` behind the `e2e` tag; fixtures in `testdata/` (`photo.jpg` and `loop.mp4` were generated with ffmpeg, which the server does not need).
- `internal/we`: Wallpaper Engine logic, standard library only.
- `internal/media`: the user's files (find in Desktop/Downloads/Pictures/Videos/Music, inspect, JPEG preview, grid and region overlays, light spots for `inspect_media lights`, http(s) download with a 1 GB cap). Uses `golang.org/x/image` for webp/bmp and scaling.
- `internal/libs`: libraries pinned in `libs.json`, files in `dist/` embedded with `go:embed`. Refresh with `go run ./tools/fetchlibs` (checks npm's sha512 integrity). CI fails if `dist/` drifts from `libs.json`.
- `examples/`: hand-tuned wallpapers grouped by Workshop tag, each with `example.json`, `README.md` and `preview.jpg`. Pictures are at least 3840 wide and freely licensed. `.github/readme/` holds the README's hero, the example recordings (WebP) and the mask figures. Code examples have an `index.html` and are built with `create_web_wallpaper`; animated pictures have an `animate` section in `example.json` (arguments of `animate_image`, paths relative to the example) plus their source pictures. The e2e `examples` subtest builds each one through the tools and fails on a blank frame.
- `internal/capture`: window screenshot. Win32 calls in `capture_windows.go` (std `syscall`, no x/sys), stub in `capture_other.go`, pixel helpers testable anywhere (blank check, motion map, visible motion judged against the Workshop study).
- `internal/guide`: embedded authoring guide returned by `wallpaper_guide`.
- `internal/fx`: the effect engine behind `animate_image`. `catalog.json` is the single source of truth for effects and options (validated in Go, prepended to `fx.js` as `PromptpaperFXCatalog`); `fx.js` moves the picture's own pixels in WebGL (scene, glow and final passes, masks in picture space snapped to the picture's edges) and draws overlays (snow, rain, layers) on a Canvas 2D on top. A test checks that every catalog effect exists in the engine.
- `tools/fxpreview`: builds an example with an `animate` section into `out/preview/<name>` for a browser.
- `tools/generate`: writes the skill's `references/` and `assets/` from the guide, the fx catalog and engine; CI fails on drift. With `-site` it also writes `docs/examples.js` from the examples.
- `skill/wallpaper-engine-design`: the design guide as a Claude skill for claude.ai users without the server. `SKILL.md` is hand-written; it explains the import by hand. The release attaches it as a zip.
- `research/workshop.md`: the Workshop study behind the motion check and the new effects.
- `docs/`: GitHub Pages site (static, no build). `docs/examples.js` is generated by `tools/generate`; `docs/media` holds the recordings (MP4 for the site, WebP for the README) and before/after frames.

## Open source setup

- `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md` (Contributor Covenant 2.0, contact via GitHub profile), `SECURITY.md` (GitHub private vulnerability reporting; enable it in the repo settings).
- Issue forms: bug report, wallpaper result (bad-looking output feeds guide improvements), feature request. Blank issues off.
- Workflows: `ci.yml` (Windows tests + gofmt, Linux tests, manifest validation, libs drift), `release.yml` (runs when a release is published; builds the `.exe` and `.mcpb` and attaches them).
- The owner must stay the only contributor: no Dependabot or other bot commits, never merge bot PRs. Update dependencies with `go get -u` in a normal commit. Publish releases as the owner with `gh release create vX.Y.Z --generate-notes`, never from a workflow.

## Next steps

1. Update the website (`docs/`, `go run ./tools/generate -site`) for the new examples, once the owner has checked it.
2. Scene wallpapers.
3. Enable GitHub Pages from `docs/` on `main` (owner action in the repo settings, or `gh api`).
