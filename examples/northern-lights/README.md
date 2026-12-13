# Northern Lights

![Northern Lights](preview.jpg)

Svolvaer in the Lofoten islands on a winter night: the aurora waves and light surges along it, stars twinkle and now and then one falls, snow drifts down, the village lights glow and their reflections tremble in the harbour. The mountains and the houses do not move by a pixel.

> **Prompt:** *"A winter night in a Norwegian fishing village under the northern lights. Make the aurora move and the harbour shimmer, keep the mountains still."*

## The picture

*Aurora Borealis (Northern Light) over Svolvær, Lofoten, Norway* by Christoph Strässler (2019), 6149x3459. **CC BY-SA 2.0**, so this example is CC BY-SA 2.0 too. [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Aurora_Borealis_(Northern_Light)_over_Svolv%C3%A6r,_Lofoten,_Norway2.jpg). The wallpaper adds motion and effects; the photograph itself is unchanged.

## How it was made

One `animate_image` call; the arguments are in [`example.json`](example.json) under `animate`.

- One polygon traces the sky above the peaks and the roofs, from `inspect_media` with `zoom` on the skyline; the engine snaps it to the ridges pixel by pixel.
- `aurora` with `mode: "animate"` moves the aurora that is already in the photo: its curtain waves and soft surges of light travel along it. `stars` twinkle in the same area, two shooting stars a minute.
- `water` covers the harbour: the reflections of the houses tremble, without a second mirror image (the photo already has one).
- `lights` sit on the 32 brightest lamps and windows, found by `inspect_media` with `lights: true` as the spots much brighter than their surroundings; they `pulse` slowly and softly, as lights do through falling snow. `bloom` lets them glow.
- A `clock` in a thin type sits in the empty sky above the aurora; the date, seconds and 12-hour time can be switched in Wallpaper Engine.
- Light `snow`, a slow `drift` and a `vignette` finish it.

Cost at 1920x1080: under 1 ms of CPU per frame at 30 fps.

## As a scene

The `scene` section builds the photograph with `create_scene_wallpaper`: `waterwaves` on the harbour (on patches around it, so the reflections tremble and the houses stay still), a slow `cloudmotion` on the sky, twinkling stars, Wallpaper Engine's flat snow and its bloom on the lights.
