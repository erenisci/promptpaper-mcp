# Moonlit Ruins

![Moonlit Ruins](preview.jpg)

The last painting of Thomas Cole's *Course of Empire* series: a ruined city at dusk, a lone column, the moon rising over still water. Fireflies drift through the ruins, the water trembles under the moon, and a cool tint pushes the scene a little further into night.

> **Prompt:** *"Fantasy ruins, night, fireflies. Use this painting."*

## The picture

Thomas Cole, *The Course of Empire: Desolation*, 1836. New-York Historical Society. **Public domain**. [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Cole_Thomas_The_Course_of_Empire_Desolation_1836.jpg).

## The call

```json
{
  "title": "Moonlit Ruins",
  "image": "C:/Users/you/Pictures/moonlit-ruins.jpg",
  "focus": [0.5, 0.5],
  "effects": [
    {"type": "water", "area": [0.45, 0.42, 1, 0.73], "strength": 0.8},
    {"type": "fireflies", "amount": 1.4, "area": [0.05, 0.55, 0.8, 0.95]},
    {"type": "fog", "amount": 0.3, "color": "#b9c4cc", "area": [0, 0.55, 1, 0.9]},
    {"type": "tint", "color": "#5a78a8", "amount": 0.25},
    {"type": "drift", "zoom": 0.04},
    {"type": "vignette", "amount": 0.4, "left": 0.15}
  ]
}
```

- `water` covers the bay; the moon's reflection breaks up and comes back together.
- `fireflies` stay in the lower ruins (`area`), where they read as living things in the dark, not as noise in the sky.
- `tint` uses `soft-light` blending, so it cools the colors without flattening the painting.

Cost at 1920x1080: 0.6 ms of CPU per frame at 30 fps.
