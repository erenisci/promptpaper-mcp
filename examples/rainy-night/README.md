# Rainy Night

![Rainy Night](preview.jpg)

A side street in Tokyo in the rain, seen through a café window. Drops gather on the glass, sit, dry up and run down in jerks, each one a small lens that shows the street sharp and upside down; the glass between them is misted. Rain ripples the reflections on the wet street, the signs glow, and a row of bars along the bottom moves with whatever music is playing. The man with the umbrella and the buildings stay still behind the glass.

> **Prompt:** *"Make this a rainy window wallpaper, cosy, like sitting in a café. Add something that moves with my music."*

## The picture

*Alone* by Romain Guy (2014), 7360x4140, saved here at 5120x2880. **CC0**. [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Alone_(16974639801).jpg). The wallpaper adds motion and effects; the photograph itself is unchanged.

## How it was made

One `animate_image` call; the arguments are in [`example.json`](example.json) under `animate`.

- `glass_rain` draws the window: resting drops in two sizes, running drops that wipe a clear trail dotted with droplets, and mist between them (`mist` 0.45, so the street still reads).
- `water` ripples the wet street in three polygons that leave out the man walking on it.
- `bloom` lets the signs and lamps glow; `parallax` shifts the street a little behind the glass when the mouse moves.
- `visualizer` stands a row of 40 bars on the bottom edge in the warm color of the reflections. With no music playing it fades to a faint row of dots; Wallpaper Engine sends the audio because the project asks for it.
- A soft `vignette` finishes it.

Rain on glass and music visualizers are among the most common features of popular Workshop wallpapers in the Relaxing, Landscape and Music tags.

## As a scene

The `scene` section builds the photograph with `create_scene_wallpaper`: `waterripple` on the wet road only (traced around the walking man and the signs, so they stay still), Wallpaper Engine's perspective rain and splashes on the ground, and its bloom on the lights. About 18 fps on an Intel UHD at 1080p.
