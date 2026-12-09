# Snow at Kambara

![Snow at Kambara](preview.jpg)

Hiroshige's *Evening Snow at Kambara*: a village asleep under deep snow, two figures walking home. Snow keeps falling, a pale mist lies over the road and the picture breathes very slowly.

> **Prompt:** *"Animate this snowy print. Gentle snow, nothing busy, I want to look at it all winter."*

## The picture

Utagawa Hiroshige, *Kambara: Evening Snow*, from *The Fifty-Three Stations of the Tokaido*, 1833-34. Cleveland Museum of Art, 1940.984. Released as **CC0** by the museum. [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Ando_Hiroshige_-_Kambara-_Evening_Snow_-_1940.984_-_Cleveland_Museum_of_Art.jpg).

## The call

```json
{
  "title": "Snow at Kambara",
  "image": "C:/Users/you/Pictures/snow-at-kambara.jpg",
  "crop": [0.035, 0.03, 0.972, 0.955],
  "focus": [0.5, 0.55],
  "effects": [
    {"type": "snow", "amount": 1.6, "wind": 0.25, "size": 1.2},
    {"type": "fog", "amount": 0.5, "color": "#efe6d6", "area": [0, 0.6, 1, 1]},
    {"type": "drift", "zoom": 0.05},
    {"type": "vignette", "amount": 0.35, "left": 0.1}
  ]
}
```

- `crop` removes the worn edge of the sheet; `focus` keeps the village in view when the picture is cropped to the screen.
- `snow` falls in three depths: small slow flakes far away, larger faster ones close. `wind: 0.25` gives them a slight drift.
- The `fog` color is taken from the paper, warm off-white, so it looks printed rather than added.

Cost at 1920x1080: 0.5 ms of CPU per frame at 30 fps.
