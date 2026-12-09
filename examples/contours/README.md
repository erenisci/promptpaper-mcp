# Contours

![Contours](preview.jpg)

Night terrain seen from low over a valley, drawn the way a map draws it. The land drifts slowly toward the viewer, the last light catches the ridges, and the far hills stack up in paler layers of fog. The mountain mass sits on the right; the valley on the left stays dark and quiet for desktop icons.

- Library: three.js (bundled, works offline), one mesh and two small shaders
- Properties: line color, light color, drift speed, line density
- Respects the user's FPS limit
- Cost at 1920x1080 on an Intel UHD integrated GPU: 4.9 ms per frame (median), 6.9 ms at the 95th percentile, GPU time included

## How it works

- The terrain is five octaves of value noise, evaluated in the vertex shader. A side mask raises the right half into ridges and lowers the left half into a valley.
- Contour lines are drawn in the fragment shader from the height (`fract(height * density)`), anti-aliased with `fwidth`. Every fifth line is a stronger index contour, as on a topographic map. Lines warm up where the low sun hits a slope and fade out toward the horizon.
- It runs for days without degrading. The noise is periodic along the drift direction (256 cells per 5632 units at the base octave, doubling with each octave) and time wraps at that period, so the shader never sees a large float. Frames at time 0 and at one full period match to 70.9 dB PSNR. The land repeats after about five hours.
- The camera flies along a pass. Near the camera, land above a ceiling is squeezed to a quarter of its height, and the ceiling rises with distance, so a peak can never reach the camera. A scan of the whole period on the CPU (the shader's noise ported to JavaScript) shows the land always stays below what the bottom of the screen looks at.
- The ground is a grid laid out in perspective: rows are spaced exponentially with distance and widen with the view, so every triangle stays a few pixels wide on screen. That keeps the lines smooth up close without computing the noise per pixel.

## What the capture-and-critique rounds changed

1. Contours were jagged up close and the scene was almost black. Computing the height per pixel smoothed the lines; the fog was invisible because three.js turns hex colors into linear values, which a raw `ShaderMaterial` prints several times darker.
2. A 20-second capture showed the mountain sliding over the icon area too quickly, so the drift was halved and the left side dimmed.
3. Measured on the GPU it cost 18 ms per frame. Profiling variants showed per-pixel noise was 13 ms of it. The perspective grid replaced it (8.7 ms) and shader anti-aliasing made MSAA unnecessary (4.9 ms).
4. A user watching it for a while saw the camera fly into a hill: the ground opened and showed the sky inside it until the hill had passed. Scanning the whole period showed it happened for 57% of the time. A hard ceiling closed the hole but left a flat, empty plateau without contour lines; squeezing the land above the ceiling instead keeps its shape and its lines.
