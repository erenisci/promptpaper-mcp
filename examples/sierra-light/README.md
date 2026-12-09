# Sierra Light

![Sierra Light](preview.jpg)

Albert Bierstadt's 1868 view of the Sierra Nevada: a storm clearing over a mountain lake, light breaking through the clouds. In the wallpaper the light breathes in soft rays, dust glows in the sun, the lake ripples and mist moves along the valley floor.

> **Prompt:** *"Take this landscape painting and make the light move, and the lake."*

## The picture

Albert Bierstadt, *Among the Sierra Nevada, California*, 1868. Smithsonian American Art Museum. **Public domain**. [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Albert_Bierstadt_-_Among_the_Sierra_Nevada,_California_-_Google_Art_Project.jpg).

## The call

```json
{
  "title": "Sierra Light",
  "image": "C:/Users/you/Pictures/sierra-light.jpg",
  "focus": [0.4, 0.5],
  "effects": [
    {"type": "light_rays", "x": 0.36, "y": -0.1, "aim_x": 0.34, "aim_y": 0.8, "length": 0.75, "amount": 0.7, "spread": 0.5, "count": 8, "color": "#fff0cf"},
    {"type": "dust", "amount": 1.2, "area": [0.15, 0.15, 0.6, 0.85]},
    {"type": "water", "area": [0, 0.79, 0.6, 0.93], "strength": 1.2},
    {"type": "fog", "amount": 0.3, "color": "#e8e2d2", "area": [0, 0.55, 0.7, 0.85]},
    {"type": "drift", "zoom": 0.04},
    {"type": "vignette", "amount": 0.3, "left": 0.1}
  ]
}
```

- `light_rays` start above the screen (`y: -0.1`) where the painted light comes from and aim at the bright patch on the lake (`aim_x`, `aim_y`). They are drawn once, blurred, and only rotate and fade a little each frame, so they cost almost nothing.
- `water` covers only the lake (`area`); its soft edges (`feather`) keep the shoreline and the deer still.
- `dust` floats in the sunlit middle of the picture, not over the dark cliffs.

Cost at 1920x1080: 0.5 ms of CPU per frame at 30 fps.
