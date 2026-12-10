# Examples

Hand-tuned wallpapers that show what Promptpaper can build. Each one is also a regression test: the end-to-end test creates every example in Wallpaper Engine, captures it and fails if a frame comes out blank.

Grouped like Wallpaper Engine's Workshop tags.

**Game**

| Example | What it shows |
| --- | --- |
| [pixel-castle](pixel-castle) | `animate_image` on 4K pixel art: everything on the art's own pixel grid, a lake that mirrors the castle and shooting stars, blinking windows, a waving flag, an animated airship, a pixel clock |

**Landscape**

| Example | What it shows |
| --- | --- |
| [sierra-light](sierra-light) | `animate_image` on a Bierstadt painting: clouds, three waterfalls, a lake around still deer, trees and grass, light rays |
| [northern-lights](northern-lights) | `animate_image` on a 6K photograph: the aurora in the photo comes alive over a lit fishing village, the harbour reflections tremble, a clock in the sky |
| [kirkjufell](kirkjufell) | `animate_image` on a 5K photograph: aurora over the mountain, two waterfalls and a stream, spray over the pool |
| [rainy-night](rainy-night) | `animate_image` on a 7K photograph: rain on the window glass, ripples on a wet street, a music visualizer |
| [resonance](resonance) | Audio reactive without a library: a sunset sea with islands, a boat and birds; music arrives as ripples |
| [contours](contours) | three.js and shaders: noise terrain, map contour lines, fog, a GPU budget on integrated graphics |

**Abstract**

| Example | What it shows |
| --- | --- |
| [floating-ink](floating-ink) | Generative p5.js art with exact marbling math, eight palettes, a left-side calm zone |

## Adding an example

1. Create `examples/<name>/` with:
   - `index.html`: the wallpaper. Load bundled libraries from `lib/<name>/...`, never from a CDN.
   - `example.json`: `title`, `description`, `libraries` (for example `["p5"]`), optional Workshop `tags`, `audio_reactive` (for sound) and optional `properties` (applied with `update_project`, so they are validated the same way).
   - Or, for an animated picture, no `index.html` but an `animate` section in `example.json` with the arguments of `animate_image` (paths relative to the example) and a `credit` line. Try it in a browser with `go run ./tools/fxpreview examples/<name>`.
   - `README.md`: what it is, how it was made, its cost per frame if it is heavy.
2. Run `go test -tags e2e -count=1 -v ./cmd/promptpaper` and look at `out/e2e/examples/<name>.png`.
3. Copy that capture to `examples/<name>/preview.jpg` (or keep the one the test saves in the project) and open a pull request.

Pictures must be at least 3840 pixels wide (pixel art: drawn small and saved scaled up to 3840x2160). Examples must be original work or pictures under a free license (public domain, CC0, CC BY, CC BY-SA), credited in `credit` and the README, run offline and stay calm enough to live behind other windows all day.
