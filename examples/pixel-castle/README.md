# Pixel Castle

![Pixel Castle](preview.jpg)

A pixel-art night: a castle on a cliff, a full moon over the lake, clouds and a little airship drifting past. This one shows **layers**: transparent PNGs placed over a background that move on their own.

> **Prompt:** *"Pixel art castle at night. I have the background and some sprites with transparent backgrounds, make the clouds and the airship move."*

## The pictures

Original art made for Promptpaper, drawn by code in [`art/generate.html`](art/generate.html) (MIT, like the rest of the repository):

| File | Size | What |
| --- | --- | --- |
| `background.png` | 1920x1080 | the scene, 480x270 pixels scaled 4x |
| `cloud-a.png`, `cloud-b.png` | 288x80, 224x72 | clouds with transparent backgrounds |
| `airship.png` | 184x112 | an airship with a transparent background |

Open `art/generate.html` in a browser to see how they are drawn.

## The call

```json
{
  "title": "Pixel Castle",
  "image": "C:/Users/you/Pictures/pixel-castle.png",
  "pixelated": true,
  "background": "#0b0d24",
  "effects": [
    {"type": "stars", "amount": 0.7, "area": [0, 0, 1, 0.4], "size": 0.8},
    {"type": "water", "area": [0.27, 0.68, 1, 1], "strength": 0.7, "feather": 0.02},
    {"type": "fireflies", "amount": 0.7, "area": [0, 0.45, 0.3, 0.9], "color": "#ffcf6b"},
    {"type": "vignette", "amount": 0.3, "left": 0.1}
  ],
  "layers": [
    {"image": "C:/Users/you/Pictures/cloud-a.png", "x": 0.15, "y": 0.13, "width": 0.2, "motion": "drift", "speed": 0.6, "opacity": 0.9, "z": 30},
    {"image": "C:/Users/you/Pictures/cloud-b.png", "x": 0.6, "y": 0.27, "width": 0.16, "motion": "drift", "speed": 0.4, "opacity": 0.8, "z": 30},
    {"image": "C:/Users/you/Pictures/airship.png", "x": 0.35, "y": 0.2, "width": 0.096, "motion": "drift", "speed": -0.9, "z": 35}
  ]
}
```

- `pixelated: true` scales without smoothing, so every pixel stays a crisp square at any screen size.
- Each layer has `motion: "drift"`: it crosses the screen and comes back from the other side. A negative `speed` flies to the left. `z` puts the clouds behind the airship.
- Other motions: `bob` (up and down), `float` (bob plus sideways), `sway` (rocks around its bottom, for lanterns and plants).
- `stars` twinkle over the painted ones, `water` ripples the moon's reflection, warm `fireflies` hide in the pines.

Cost at 1920x1080: 0.7 ms of CPU per frame at 30 fps.
