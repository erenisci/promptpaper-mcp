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
- Description: "Wallpaper Engine MCP server: describe a wallpaper or hand Claude a picture, and it builds, checks and applies a moving one. People and animals breathe, blink and move. Single Go binary, one-click Claude Desktop install."
- Website (About link): https://erenisci.github.io/promptpaper-mcp/
- Topics: `wallpaper-engine`, `mcp`, `mcp-server`, `model-context-protocol`, `claude`, `claude-desktop`, `claude-code`, `mcpb`, `golang`, `live-wallpaper`, `animated-wallpaper`, `desktop-wallpaper`, `generative-art`, `image-animation`, `webgl`, `windows`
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
- Claude Desktop (Microsoft Store build, installed 2026-12-22) runs the v1.0.1 release binary: it starts, initializes and lists the tools. This build gives `.mcpb` no file association, so a double-click does nothing; it reads `mcpServers` from `%LOCALAPPDATA%\Claude-Data\claude_<id>\claude_desktop_config.json` (not `%APPDATA%\Claude`) and logs to `%LOCALAPPDATA%\Claude\logs\mcp-server-promptpaper.log`. It rewrites that config while running: edit it only while Claude Desktop is closed.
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
- With Wallpaper Engine closed, `wallpaper64.exe -control openWallpaper ...` does not forward and exit: it becomes Wallpaper Engine and keeps running. `we.Apply` now checks the process list and starts it detached (cold start to a captured frame in about 5 s); the old code waited 30 s and killed it, which also lost the saved wallpapers.
- `-monitor N` for a monitor that is not connected silently lands on monitor 0. `we.Apply` refuses it (`GetSystemMetrics(SM_CMONITORS)`), and the e2e desktop subtest skips. Wallpaper Engine keeps dated copies of `config.json` in `config_backups/`; `wallpaperconfigrecent` is not in time order.
- Wallpaper Engine minimizes to the tray on a plain close request; only a forced close ends it (its `config.json` is already written).
- WebGL 2 with float render targets (`EXT_color_buffer_float`, three color attachments) works in Wallpaper Engine's web renderer.
- `inspect_media` cannot open pictures over 80 megapixels (a 123 MP NASA original); it now says so and suggests a smaller copy.
- Sound: Web Audio plays in web wallpapers; procedural ambience (`sound` effect, `PromptpaperFX.sound`) is leveled by RMS per kind, and suspending the AudioContext in `setPaused` silences it.

## Verified on this machine (2026-12-12)

- Preview windows: `-playInWindow` also takes `-x X -y Y`; an off-screen position is clamped to (0,0), the primary monitor. The window takes focus; `capture_wallpaper` hands it back (`AttachThreadInput` + `SetForegroundWindow`) to whatever was in front before, unless that was Wallpaper Engine itself.
- After a cold start the main `wallpaper64.exe` and the user's own wallpapers also start after a capture began, so their sessions were muted too; `capture_wallpaper` now unmutes muted processes that still run once the preview has closed.
- Each preview runs its own `webwallpaper64.exe` tree with its own audio session. `capture_wallpaper` mutes only sessions of Wallpaper Engine processes started at or after the capture began (Core Audio over raw COM vtables, `audio_windows.go`); the main `wallpaper64.exe` session is left alone. `general.user.playbackaudio` in `config.json` is not a global mute.
- Direct3D shader compiles block the page: a cloud shader calling a 6-octave `fbm` over an 8-hash value noise 11 times kept Summer Wires blank for 12 s in Wallpaper Engine and in Edge with `--use-angle=d3d11` (the page's main thread was blocked the whole time). A 256x256 random texture for the noise brought it to 0.4 s with the same look. Long tasks seen by a `PerformanceObserver` measure it; timing `getShaderParameter` does not (the compile is deferred and cached).
- The same cost hit every `animate_image` wallpaper: the scene, glow and final shaders held every effect, and the page blocked for 1 to 2.2 s before its first frame (the pictures with the least visible motion in the Wallpaper Engine check were the slowest). `fx.js` now compiles only the effects a wallpaper has (`shaderDefines`: `#define FX_*` per present effect, pixel mode and loop bounds); effects switched off in the settings stay in. Blocking fell to 0.2 to 0.6 s on all 41 projects, and every effect alone and all together, with and without pixel mode, renders the same pixels as before on a virtual clock (max difference 2 of 255).

- Scene wallpapers: `scene.json` (objects with `origin` y up from the bottom, `general.orthogonalprojection` as the canvas), `models/*.json` -> `materials/*.json` (`genericimage2`) -> `materials/*.tex`. `.tex` written by `we.EncodeTex` (TEXV0005/TEXI0001/TEXB0003, FreeImage JPEG with mips for opaque pictures, PNG for alpha, sides padded to powers of two) loads in Wallpaper Engine without the editor.
- Built-in effects must be copied into the project (`effects/<id>/effect.json` plus its `dependencies`, some of them under `assets/` itself): without them Wallpaper Engine logs "Failed opening: materials/effects/<id>.json" and the effect is silently skipped. Masks go in the effect's `opacitymask` slot as `.tex`; a `visible` bound to a user bool property switches each effect. Settings and switches come from the shaders' annotations (`uniform ... // {"material":...}`, `// [COMBO] {...}`), so the catalog follows the installed version (45 effects, 17 particle groups here).
- Particle presets are made for a 1920 px canvas centred on the screen; `instanceoverride` scales count, size, speed, alpha, lifetime and colour. A test scene (Sierra Light: cloudmotion, waterwaves, foliagesway, dust motes) rendered in Wallpaper Engine with only the traced areas moving.
- The 7 `animate_image` wallpapers with the least motion stayed low after a 5 s wait in Wallpaper Engine (visible 0 to 0.001): their effects are simply gentle, not slow to start.
- Scene switches: a plain `"visible": {"user": ...}` binding on effects and objects applies only when the wallpaper loads; ticking it in the settings did nothing. A SceneScript binding (`script` returning `scriptProperties.on`, `scriptproperties.on` bound to the user property) switches live. `-control applyProperties` changed nothing in any format tried. Wallpaper Engine's window keeps a rebuilt project's old switches until it restarts.
- Mouse parallax, measured with markers: positions of depth d are spread by 1 + amount * d around the canvas center (sizes are not), and the mouse shifts a layer by up to 0.25 * amount * d of the canvas each way (mouse influence 0.5). That parallax cannot be switched while the wallpaper runs and always crops the picture, so scenes now leave it off and move objects with SceneScripts of their own (`input.cursorWorldPosition`, `engine.frametime`) behind a "Mouse parallax" switch that starts off; on, covering layers grow by 2 * 0.25 * amount * d + 0.4% and shift against the mouse. A cursor off the wallpaper reads far outside the canvas and slid the picture off screen until it was clamped. Web wallpapers' parallax switch starts off too (catalog `off`).
- Wallpaper Engine renders on the Intel UHD here (no GPU preference for `wallpaper64.exe`, FPS limit 20). Every effect pass covers its object's whole texture, whatever its mask: about 10 ms at 1080p, so Sierra with six effects on the background ran at 5.6 fps. `godrays` alone added 61% GPU, `bloom` 29%, particles nothing measurable. Effects limited to an area now run on patches cut at the layer's proportions (bands become rows of tiles that fade into each other), with settings converted by the shader's units: Sierra 13 fps, Rainy Night 18, Pixel Castle 20. Popular Workshop scenes measured 2 to 18 fps on this machine.
- Shader units that matter for gentle values: `foliagesway` moves by strength^2 * 0.005 of the texture (0.12 did nothing on pixel art), `waterripple` and `waterwaves` square their strength too, `cloudmotion`'s default amount 0.1 is about 190 px at 1080p and melts a sky, `waterflow` mixes the flowed picture by the flow vector's length (a slow 0.05 flow is 95% still).
- Pixel art in scenes: stored on its own grid (pixel size detected like `fx.js` does), drawn with the texture's point flag and kept lossless; JPEG had put 455 off-palette colours on screen. Wallpaper Engine's `particle/halo` sprite is mostly glow, so small stars use a sprite of our own.
- Library thumbnails: 54 web projects had none. Existing ones were rendered in headless Edge (no window on the user's screen); `animate_image` now writes one from the picture until a capture replaces it.

## Verified on this machine (2026-12-13)

- Scripted parallax checked in Wallpaper Engine's preview: off, the picture covers the canvas exactly; on, it grows and follows the cursor with no edge showing even with the cursor clamped to a corner. Screenshots of a monitor only show the wallpaper while nothing covers it; use `capture_wallpaper` (its own window) to check a wallpaper.
- Scenes keep the pictures they were built from in `sources/` (photos as JPEG q95 up to 3840 px, pixel art and cut-outs as PNG, with their crop): rebuilds start from them, so a kept picture is never encoded twice and a new crop applies. A `.promptpaper-scene` stamp (SHA-256 of `scene.json`) lets a rebuild refuse scenes edited in the editor.
- Go 1.27.4's standard library had four govulncheck findings (`net/http`, `encoding/json`), fixed in 1.27.5; `go.mod` pins `toolchain go1.27.5`, which CI and the release build follow.
- A scene preview opened right after another one closed sometimes stays black for several seconds (up to a quarter of back-to-back captures, none with a 3 s pause, none when waiting 15 s; on screen or off, focus given back or not). `capture.Options.UntilDrawn` keeps looking while the frame is blank; `capture_wallpaper` allows 10 s.
- `comCall` (COM over raw vtables) crashed with a nil interface: out-parameters passed as `uintptr(unsafe.Pointer(&v))` to our own Go function can stay on a stack that moves before the call. `//go:uintptrescapes` on `comCall` moves them to the heap, as `LazyProc.Call` does.

## Verified on this machine (2026-12-23), for v1.1.0

- `analyze_picture` runs open models through ONNX Runtime from Go without cgo (`syscall`, function table of API 17). The tools (559 MB then, 610 MB with the head map) were downloaded from an empty folder, verified and used within 30 s on this connection. An analysis takes 5 s (things only) to 45 s (an animal with many parts).
- Closing eyelids: stretching the picture above the eye drags brows, hair and hats along. The lid is now a patch of the face's own skin (a weighted average around the eye; fur comes from the fill model), with a lash line drawn in the measured color. The eye's mask must stop within a third of the eye's half width, or it wipes brows that touch the lashes.
- Neither the share of skin inside the outline nor the face model's own score tells an eye hidden by hair from an open one (0.08 and 0.85, the same as good eyes). A second model (face parsing, 19 classes, 53 MB) does; its weights were trained on CelebAMask-HQ, whose data is for non-commercial research.
- The head map (`features.go`) looks at the head upright and at two sizes. Checked on 12 painted portraits and 8 faces of 5 cartoon drawings: it knows a face when it finds the mouth or an eye where the 28-point model has one; on flat cartoons it finds neither (it calls eyes hair) and is dropped. There the lid points carry the outline: six points within 0.15 of the line between the corners mean a shut eye, a mean certainty under 0.75 an eye behind a hand (open ones measured 0.81 and more).
- Lids used to run into the brow on 4 of the 12 portraits. The brow (map, or the three brow points of a tilted head) is now a wall for the outline, the lid and its soft edge.
- A closed lid looks pasted on for three reasons, all fixed in general (v1.1.1): its color was an average that met the skin nowhere (now Laplace's equation from the skin at its edge, plus the grain of the skin below), the soft fringe of the lashes stayed as a ring (now absorbed, but not hair, which is far from skin), and it was flat (now a fold, a lit ball and a shaded lash line, in a deeper tone of the skin instead of gray). A drawn blush under the eye is not the skin's color: the color most of the cheek has wins.
- An aurora in the picture may swell freely but fades by a third at most: at amount 1.5 it sank below the clouds beside it and drew their edges as black outlines.
- `asks.exe` and other lab tools run `dist/promptpaper.exe`: build it first, or they measure the old code.
- Heads cut off by the picture's edge must go on in the edge's color: beside black, the model takes hair for background.
- Water: ripple and glint phases of the form `y * f(depth)` have a turning point and draw tall bars there. The phase must be the integral of the density. Every water wallpaper up to v1.0.1 had it.
- Masks, cut-outs, plate and depth map are made from the cropped picture; the engine must not crop them again (it cut limbs off along the mesh cells).
- Hair, ribbons and wings are thin, so most of the strip they swing in is background: choosing the layer by coverage bent the background and left the ribbon still (9 of the lab's pages). They now belong to the cut-out their root is fixed to.
- Lightning lit the whole picture at once (brightness 56 to 116 of 255 in one frame), day-long that is a strobe. It now lights the clouds around one place, about every 25 s.
- Every effect that moves pixels must check the mask where it samples, not only where it draws: `billow` pulled a pole and the moon's rim into the sky as ghosts (`flow` and `sway` already checked).
- `animate_image` says so when under 15% of the picture moves; lights and particles do not count.
- Light is added less where the picture is bright already (burnt-out share on a sunset: 5.4% before, 0.2% after).
- Pixel size of generated or resaved pixel art: the exact detector can answer 2 (the file was doubled after it was blurred). Gaps between edges give the size within 0.6 px on enlarged, blurred and JPEG versions of Pixel Castle.
- Frame cost of analyzed pictures at 1080p on the Intel UHD in Edge: 5 to 20 ms (12 pages; Kirkjufell with aurora, two flows and depth is the slowest).
- In Wallpaper Engine (1920x1080 preview window, Intel UHD) 16 of them hold the FPS limit of 20 exactly and reach 40 to 97 fps without it; all 38 pictures of the review draw without errors, and closed eyelids look as in Edge.
- `if (now - last < interval - 1) return; last = now;` loses the leftover of every frame: 18 fps of 20 on a 144 Hz screen, 25 of 30 at 75 Hz. The engine and the guide carry it over (`last = Math.max(last + interval, now - interval)`).
- With `playbackmaximized: pause` a maximized window on a monitor stops its wallpaper, so measure in a preview window. A page can report its own numbers with `new Image().src = "http://127.0.0.1:<port>/..."`.

## Verified on this machine (2026-12-24), for v1.1.2

- Bodies by weight maps (`rig.go`): moving areas with a soft edge made the head nod while hair and headphones stayed, and the shoulder ripple with a lock. The study now solves Laplace's equation inside the character's mask, with the head held at 1 and the body at 0, and saves the weights as pictures (`cfg.maps`, option `map` of `turn`, `strands` and `breathe`). Headphones against the face drifted 15.5 px before, 2.4 px after.
- Hair is found by color and streakiness learned from the head map's surest hair (`hair.go`); places too smooth or far too dark (headphones, a leather jacket) must not teach it.
- Tested on 17 pictures from Openverse and Wikimedia that no rule had been written for (several people, hats, cartoons, horses, dogs, cats). That found more than weeks with our own pictures; do it for every rule about characters.
- The face model always answers, also for cartoons it does not know: 32 known faces scored 0.68 and more, 7 unknown ones 0.53 and less with the chin above the brow. Under 0.6 the pointed-at head breathes and turns, but does not blink.
- The color below an eye can be a scarf or the iris (outline missed the eye). It must be found elsewhere on the face: skin was off by 0.75 of its brightness at most (a cheek in shadow), wrong places by 1.09 and more. The first limit, 0.6, silently stopped the headphones girl from blinking: run all our pictures again after every new limit.
- If one eye of a face cannot close, neither does the other (it would wink forever). Every creature blinks in its own time (`pairs` in `live.js`).
- Two cut-outs with half covered edges on the same line let the background shine through: keep the rear one going under the front one, and take the front one out only where ears or tails swing far.
- Fur lids: the fill model shows its grid when enlarged, so only its smooth color is used; the hairs are the picture's own, mirrored at a smoothed upper edge (a ragged edge gives the grain of wood). The dark rim of the eye must be masked too, or the lid turns gray.
- Judge eyelids and bodies in 1920x1080 close-ups cut out of a 4K page, in motion, never from small stills.

## Verified on this machine (2026-12-24), after v1.1.2

- Fur ended as if cut with scissors: no outline follows single hairs, and `Fill` clears a strip around the outline, so the fringe was in neither layer. Cut-outs that stay in their place now take that strip along with a soft edge (`furry` in `study.go`, width `fringe`, always narrower than the hole). Where another cut-out lies beside it the outline stays hard. A color guided filter alone brought back only a quarter of the lost fur. Compare the still page with the picture itself: the share of visibly different pixels fell from 1.0-1.6% to 0.04-0.35% on five of them.
- Go's decoders ignore ICC profiles and EXIF orientation, browsers follow both. An Adobe RGB photo got a filled background and lids in other colors than the picture (11 of 255 on red), and a phone photo lay on its side for `analyze_picture` and `inspect_media`. `internal/media` now converts to sRGB (`icc.go`, checked against Little CMS) and turns pictures upright (`exif.go`) whenever it reads one.

## Verified on this machine (2026-12-24), for v1.2.0

- Eyes are closed in three ways. LivePortrait (MIT, 267 MB of the picture tools, on the processor) for faces it knows; its own frames are used as they are (`shut.go`, `blinkSteps`): bending its lash lines or painting between them made V and U shapes that read as fake. Drawn faces are closed the way an illustrator would (`drawn.go`). Animals get fur painted over the eye and their own lash band comes down (`lid.go` and the LID shader). A painting model (FLUX.2 klein, 3 GB) was tried and taken out again: large, slow, needs a graphics card, and its lids looked worse. Talking Head Anime 3 works at 192 px, changes the skin's color and fails on painted faces.
- Drawn eyes: moving the drawn lashes themselves tore them wherever a fold, a lock or a tip hung on to them. Now the whole eye with all its lines is wiped, the skin around it runs across, and one clean stroke in the lashes' own color and strength comes down in 8 pictures, in the format of LivePortrait's, so the engine needs nothing new. Lessons: beside the eye only the map of the head may say what is hair (a blush or a wing of the lashes looked like it), over the eye it must also be sure; a stroke is painted at most 1.5 times finer than the picture, or it flickers in jags; the outline must be the plain one, a widened one took the brow or the cheek along.
- LivePortrait's closed picture is refused (`errDrawn`) when the eyes are tall, when its two eyes do not look alike, or when over 0.17 of an eye still looks open (`leftOpen`: 0.04 to 0.11 on shut eyes, 0.24 on one it left half open). More strength does not close such an eye.
- Six frames crossfaded make the eye jump open at the end of a blink. `between.go` measures the motion from each frame to the next and the SHUT shader slides both along it, so an eye at rest is the picture itself; check with the change per frame over a whole blink.
- Animals are different: the rim of the eye stays fixed at the corners (`furDrops`). Look at animals after every change for people, and the other way round.
- Flows repeated the identical picture every period (14 s apart was pixel for pixel the same) and slow ones only pulsed. Every run now starts at another place, and the period follows the speed (4, 8 or 16 s).
- `acc = 0` in a hand-written frame loop loses the leftover of every frame just like `last = now` does; 14 of our own pages and 3 examples had one of the two. Count frames on simulated 60, 75 and 144 Hz screens.
- `internal/fx/fx.js` is not the engine a page needs: `fx.ProjectFiles()` puts the catalog and `live.js` in front of it. Copy that one (or the skill's `assets/promptpaper-fx/fx.js`), and open every page after replacing it.
- Look at every wallpaper with `out/`-style motion sheets (0.5 s apart and 14 s apart): that showed a flow meant as steam that bent a pillow, a white rim in a source picture and scenes that looked still.
- Jagged edges on Crimson Moon Blade had two causes: the old hard cut-out took the drawn outline away (the soft strip fixes that), and the picture itself had been enlarged and saved as JPEG. `sharpen_drawing` redraws such drawings (Real-ESRGAN anime 6B, 4 min on the CPU beside a game). It keeps the colors (mean change 1.1 of 255) but wipes fine glitter and lashes off richly rendered pictures such as Neon Rain: compare its close-ups before using it.
- An eye's outline can climb to the brow (The Detective, after sharpening). `Face.Eye` measures it against the lid points: good outlines stayed under 0.22 eye widths above them, that one measured 0.48. Above 0.3 it looks again close to the lid. After any change of a picture, look at the blink frame by frame again.
- A server closed in the middle of a download (Claude quit, computer off) began a large file again. Files above 100 MB now keep their finished 32 MB parts (`unfinished-*` and a `.parts` list) and go on from there; other leftovers go after a day.
- A `pulse` over a whole sky turns night into day (Kirkjufell scene): limit it to the aurora's bands, bounds about 0.72 to 1.16.

## Verified on this machine (2026-12-25), for v1.2.0

- Side B (a record player at a rainy window) was path traced in a WebGL 2 shader: 1,740 rays per pixel at 3840x2160 in 15 minutes on the RTX 3050 Ti (`--force_high_performance_gpu` in headless Edge), drawn in 240 px tiles so that Windows does not reset the driver. The first draw compiles for about 25 s. The page itself takes 12.6 ms per frame at 1080p on the Intel UHD and 1.0 MB of pictures.
- `out/up/site.js` crossfades the last second into the first and starts one second in, so a blink forced at 3.2 s is at 2.2 s in the clip.
- The owner may start a game at any moment: look for one right before every e2e run, capture or render, not only once per session.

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

- `cmd/promptpaper`: MCP layer only. `main.go` setup and helpers, `tools_project.go` (create, edit, apply, capture), `tools_media.go` (find, inspect, import, libraries), `tools_fx.go` (`animate_image`), `tools_vision.go` (`analyze_picture`), `tools_sharpen.go` (`sharpen_drawing`), `tools_scene.go` (`create_scene_wallpaper`, `scene_catalog`). `e2e_test.go` behind the `e2e` tag; fixtures in `testdata/` (`photo.jpg` and `loop.mp4` were generated with ffmpeg, which the server does not need).
- `internal/we`: Wallpaper Engine logic, standard library only.
- `internal/media`: the user's files (find in Desktop/Downloads/Pictures/Videos/Music, inspect, JPEG preview, grid and region overlays, light spots for `inspect_media lights`, the busiest spots for close-ups in `busy.go`, http(s) download with a 1 GB cap). Uses `golang.org/x/image` for webp/bmp and scaling.
- `internal/libs`: libraries pinned in `libs.json`, files in `dist/` embedded with `go:embed`. Refresh with `go run ./tools/fetchlibs` (checks npm's sha512 integrity). CI fails if `dist/` drifts from `libs.json`.
- `examples/`: hand-tuned wallpapers grouped by Workshop tag, each with `example.json`, `README.md` and `preview.jpg`. Pictures are at least 3840 wide and freely licensed. `.github/readme/` holds the README's hero, the example recordings (WebP) and the mask figures. Code examples have an `index.html` and are built with `create_web_wallpaper`; an `analyze` section (arguments of `analyze_picture`) gives an animated picture its living motion, and the e2e skips it where the picture tools are missing; animated pictures have an `animate` section in `example.json` (arguments of `animate_image`, paths relative to the example) plus their source pictures. The e2e `examples` subtest builds each one through the tools and fails on a blank frame.
- `internal/capture`: window screenshot. Win32 calls in `capture_windows.go` (std `syscall`, no x/sys), stub in `capture_other.go`, pixel helpers testable anywhere (blank check, motion map, visible motion judged against the Workshop study).
- `internal/guide`: embedded authoring guide returned by `wallpaper_guide`.
- `internal/vision`: what `analyze_picture` measures: eyes, faces, cut-outs, outlines, filled background, depth. `tools.go` pins the models by URL and SHA-256, `study.go` turns the parts Claude points at into effects, `features.go` maps the parts of a head, `lid.go` closes the eyes of animals, `drawn.go` those of drawn people, `rig.go` solves how much every place moves with the head, the breath and a lock, `hair.go` follows the hair over the character, `shut.go` closes a face's eyes with a model (LivePortrait) and `between.go` measures the motion between its frames, `sharpen.go` redraws soft drawings, `store.go` keeps analyses in the user's cache.
- `internal/fx/live.js`: the living layer of the engine (mesh bending, blinking, breathing, flyers, depth camera); its rhythm limits are at the top.
- `internal/fx`: the effect engine behind `animate_image`. `catalog.json` is the single source of truth for effects and options (validated in Go, prepended to `fx.js` as `PromptpaperFXCatalog`); `fx.js` moves the picture's own pixels in WebGL (scene, glow and final passes, masks in picture space snapped to the picture's edges) and draws overlays (snow, rain, layers) on a Canvas 2D on top. A test checks that every catalog effect exists in the engine.
- `tools/fxpreview`: builds an example with an `animate` section into `out/preview/<name>` for a browser.
- `tools/generate`: writes the skill's `references/` and `assets/` from the guide, the fx catalog and engine; CI fails on drift. With `-site` it also writes `docs/examples.js` from the examples.
- `skill/wallpaper-engine-design`: the design guide as a Claude skill for claude.ai users without the server. `SKILL.md` is hand-written; it explains the import by hand. The release attaches it as a zip.
- `research/workshop.md`: the Workshop study behind the motion check and the new effects.
- `docs/`: GitHub Pages site (static, no build). `docs/examples.js` is generated by `tools/generate`; `docs/media` holds the recordings (MP4, 24 fps on a virtual clock in headless Edge with `--lang=en-US`, so clocks show English dates; one extra second is recorded and crossfaded into the start so each clip loops without a jump) and before/after frames. Walls of clips are bento grids laid out by `docs/clips.js` so every row is full at 4, 2 and 1 columns. The hero shows wallpapers Claude drew, the home page the ten best others, a wall of close-ups (`docs/media/living/`, 960x540 cut out of a 1080p page) shows living things, and `gallery.html` every one made so far, best first (ranked by hand), with a "Comes alive" filter for entries marked `living`, from `docs/gallery.js` and clips in `docs/media/gallery/`; Pixabay and Unsplash pictures appear there only as short clips, never as files in the repo.

## Open source setup

- `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md` (Contributor Covenant 2.0, contact via GitHub profile), `SECURITY.md` (GitHub private vulnerability reporting; enable it in the repo settings).
- Issue forms: bug report, wallpaper result (bad-looking output feeds guide improvements), feature request. Blank issues off.
- Workflows: `ci.yml` (Windows tests + gofmt, Linux tests, manifest validation, libs drift), `release.yml` (runs when a release is published; builds the `.exe` and `.mcpb` and attaches them).
- The owner must stay the only contributor: no Dependabot or other bot commits, never merge bot PRs. Update dependencies with `go get -u` in a normal commit. Versions follow SemVer: a fix is x.y.Z, new tools or effects that leave existing wallpapers and calls working are x.Y.0, and only a breaking change is X.0.0. Bump `manifest.json` and `version` in `main.go` in the release commit. Publish releases as the owner with `gh release create vX.Y.Z --generate-notes`, never from a workflow.

## Next steps

1. v1 is finished; further work is updates. Wallpapers the owner dislikes get fixed or dropped, and the gallery order follows their verdicts.
2. GitHub Pages is live from `docs/` on `main` (https://erenisci.github.io/promptpaper-mcp/).
