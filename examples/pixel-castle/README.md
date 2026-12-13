# Pixel Castle

![Pixel Castle](preview.jpg)

A pixel-art night in 4K: a castle on a rocky island in a lake. The lake mirrors the moon, the castle and every shooting star; windows go on and off, two torches flicker, the flag waves, the pines sway and a little airship crosses the sky with its propeller turning.

> **Prompt:** *"Pixel art castle at night. Here are my background and sprites: make the lake reflect everything, the lights flicker, and the airship fly with its propeller spinning."*

## The pictures

Original art made for Promptpaper, drawn by code in [`art/generate.html`](art/generate.html) (MIT, like the rest of the repository). Open it in a browser to see how they are drawn.

| File | Size | What |
| --- | --- | --- |
| `background.png` | 3840x2160 | the scene, 480x270 pixels scaled 8x; the lake is left plain for the engine to mirror |
| `cloud-a.png`, `cloud-b.png` | 576x160, 448x144 | clouds with transparent backgrounds |
| `airship.png` | 1536x224 | four frames of an airship, side by side, the propeller in a different position in each |

## How it was made

One `animate_image` call; the arguments are in [`example.json`](example.json) under `animate`.

- `pixelated: true` keeps every pixel a crisp square. The engine finds the art's own pixel size (8 here) and works on that grid: ripples, sway and layers move a whole art pixel at a time, lights shine as diamonds of art pixels with dithered steps, shooting stars run as a staircase of pixels, and fireflies are single pixels.
- `water` with `reflect: true` mirrors everything above the waterline, including the stars, the lit windows and the shooting stars, and ripples the reflection.
- `stars` only in the sky above the hills, sparse, with three shooting stars a minute.
- Two `lights` effects: the moon's halo `pulse`s slowly, the windows `blink` and the torches flicker. Their positions come from the art generator, which records where it drew them.
- Two `sway` effects: one for every pine (traced from the generator's own shapes), one anchored on the left for the flag.
- The airship layer uses `motion: "drift"`: it crosses the whole sky and comes round again. `frames: 4` and `fps: 12` play the four pictures in `airship.png` as an animation.
- A `clock` with `font: "pixel"` sits in the sky at the top left, drawn on the art's own pixel grid with a one-pixel shadow.

Cost at 1920x1080: under 1 ms of CPU per frame at 30 fps.

## As a scene

The `scene` section builds the same art with `create_scene_wallpaper`, in Wallpaper Engine's own format, so it opens in the editor. The picture is stored on its own grid (one texel per art pixel) and drawn without smoothing, lossless. `foliagesway` moves the pines and `waterwaves` the lake, each on a patch cut around its area; the two clouds are layers that drift by themselves in whole-pixel steps; a star field of our own (3x3 pixel stars) twinkles in the sky and Wallpaper Engine's fireflies drift by the trees. Mouse parallax is a switch in the settings, off at first. It runs at Wallpaper Engine's 20 fps limit on integrated graphics.
