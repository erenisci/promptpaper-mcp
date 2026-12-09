# Rain at Shono

![Rain at Shono](preview.jpg)

Hiroshige drew this storm in 1833: travelers and palanquin bearers running down a slope under driving rain. The print already has the rain in it as fine diagonal lines; the wallpaper adds real rain falling at the same angle, a low drift of mist over the hill and a slow camera breath.

> **Prompt:** *"Make my wallpaper this Hiroshige print, with the rain really falling."*

## The picture

Utagawa Hiroshige, *Shono: Driving Rain* (Shono hakuu), from *The Fifty-Three Stations of the Tokaido*, 1833-34. Cleveland Museum of Art, 1948.306. Released as **CC0** by the museum. [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Clevelandart_1948.306.jpg).

## The call

One `animate_image` call builds the whole wallpaper:

```json
{
  "title": "Rain at Shono",
  "image": "C:/Users/you/Pictures/rain-at-shono.jpg",
  "crop": [0.045, 0.06, 0.94, 0.95],
  "effects": [
    {"type": "rain", "amount": 2.2, "angle": -0.35, "size": 1.6, "color": "#e4eaee"},
    {"type": "fog", "amount": 0.45, "color": "#9aa6ae", "area": [0, 0.5, 1, 1]},
    {"type": "drift", "zoom": 0.05},
    {"type": "vignette", "amount": 0.4, "left": 0.15}
  ]
}
```

- `crop` cuts away the museum scan's paper margin, so no gray border shows on a wide screen.
- `rain` uses `angle: -0.35` to match the lines Hiroshige carved, and a pale color so it reads against the gray sky. `size: 1.6` makes the streaks long enough to see at 1080p.
- `fog` sits in the lower half, where the hill meets the village.
- Every effect is a switch and a slider in Wallpaper Engine's settings panel; `speed` slows everything down together.

Cost at 1920x1080: 0.2 ms of CPU per frame at the default 30 fps.
