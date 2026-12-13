# Kirkjufell

![Kirkjufell](preview.jpg)

Kirkjufell in Iceland on an autumn night: the aurora waves over the mountain, two waterfalls pour into the pool below them, the stream above runs towards the edge, spray drifts over the water and stars twinkle. The mountain, the cliffs and the grass stay still.

> **Prompt:** *"Bring this photo of Kirkjufell to life: the aurora, the waterfalls and the river. Nothing else should move."*

## The picture

*Aurora Borealis activity on top of the Kirkjufell mountain in September 2018* by vaidyanathan, 5604x4003. **CC BY-SA 4.0**, so this example is CC BY-SA 4.0 too. [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Aurora_Borealis_activity_on_top_of_the_Kirkjufell_mountain_in_September_2018.jpg). The wallpaper adds motion and effects; the photograph itself is unchanged.

## How it was made

One `animate_image` call; the arguments are in [`example.json`](example.json) under `animate`.

- The sky polygon follows the mountain's outline, traced on a zoomed grid; edge snapping does the last pixels.
- `aurora` with `mode: "animate"` moves the aurora and the clouds in it; a diffuse aurora like this one gets soft surges of light, not rays. `stars` twinkle, two shooting stars a minute.
- One `flow` with three polygons runs the waterfalls downwards (the third is the thin one behind the rock); a second, slower `flow` runs the stream above them towards the edge.
- `water` ripples the pool; `fog` adds spray drifting over it.
- A slow `drift` and a `vignette` finish it.

Cost at 1920x1080: under 1 ms of CPU per frame at 30 fps.

## As a scene

The `scene` section builds the photograph with `create_scene_wallpaper`, in Wallpaper Engine's own format: `waterflow` down the two falls and along the stream (the same traced areas as above, each with its own direction), `waterwaves` on the pool, a slow `cloudmotion` on the sky and a field of twinkling stars over it. Wallpaper Engine has no aurora effect; the cloud motion keeps the lights drifting very slowly.
