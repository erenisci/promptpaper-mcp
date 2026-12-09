# Examples

Hand-tuned wallpapers that show what Promptpaper can build. Each one is also a regression test: the end-to-end test creates every example in Wallpaper Engine, captures it and fails if a frame comes out blank.

| Example | What it shows |
| --- | --- |
| [floating-ink](floating-ink) | Generative p5.js art with exact marbling math, user properties, left-side calm zone |
| [resonance](resonance) | Audio reactive without a library: onset detection, smoothed bands, a calm state for silence |
| [contours](contours) | three.js and shaders: noise terrain, map contour lines, fog, a GPU budget on integrated graphics |

## Adding an example

1. Create `examples/<name>/` with:
   - `index.html`: the wallpaper. Load bundled libraries from `lib/<name>/...`, never from a CDN.
   - `example.json`: `title`, `description`, `libraries` (for example `["p5"]`), optional Workshop `tags`, `audio_reactive` (for sound) and optional `properties` (applied with `update_project`, so they are validated the same way).
   - `README.md`: what it is, how it was made, its cost per frame if it is heavy.
2. Run `go test -tags e2e -count=1 -v ./cmd/promptpaper` and look at `out/e2e/examples/<name>.png`.
3. Copy that capture to `examples/<name>/preview.jpg` (or keep the one the test saves in the project) and open a pull request.

Examples must be original work, run offline and stay calm enough to live behind other windows all day.
