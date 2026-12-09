---
name: wallpaper-engine-design
description: Design and build Wallpaper Engine web wallpapers (index.html plus project.json) that the user imports by hand, including bringing a still picture to life with snow, rain, fog, light rays, water ripples, fireflies and moving PNG layers through a bundled effect engine. Use this whenever someone wants a live, animated or moving desktop wallpaper, a Wallpaper Engine wallpaper or project, wants to animate a photo, painting or pixel art as a wallpaper, or asks how to make a wallpaper react to music or have settings sliders, even if they never say "Wallpaper Engine". If the Promptpaper tools (animate_image, create_web_wallpaper) are available, use them instead; this skill is for when they are not.
---

# Wallpaper Engine design

You are making a wallpaper someone will look at every day, behind every window, for months. That changes the brief: calm beats busy, the left side of the screen belongs to desktop icons, and a few milliseconds per frame matter because it never stops running.

Wallpaper Engine shows web wallpapers in an embedded Chromium. A wallpaper is a folder with an `index.html` and a `project.json`. You write the folder; the user copies it into Wallpaper Engine. The full design and technical guide is in `references/guide.md`: read it before the first wallpaper in a conversation.

## Workflow

1. **Understand the request.** Ask only what you need: mood, colors, motion, which picture. If they say "anything", decide yourself.
2. **Look at their material.** If they attach a picture, look at it closely: where is the subject, where is water, where does the light come from, what is calm enough for icons?
3. **Pick the route.**
   - A picture to bring to life: use the effect engine (below). It is tested, fast and gives the user settings sliders for free.
   - Anything else (generative art, abstract motion, a clock, a music visualizer): write your own page following `references/guide.md`.
4. **Write the folder** (layout below) and deliver it as a zip if you can create files, otherwise as separate code blocks with their file names.
5. **Check it.** If you can run a browser, open the page and look at a screenshot after a few seconds; fix what is wrong. If you cannot, reread the code for the hard rules in the guide (FPS limiter, no network, nothing that grows forever).
6. **Tell the user how to install it** (below) and which settings they will find.

## Folder layout

```
my-wallpaper/
  index.html
  project.json
  preview.jpg          optional thumbnail for the library (the user can add one later)
  assets/              the user's pictures, sounds, fonts
  lib/promptpaper-fx/fx.js   only for animated pictures: copy assets/promptpaper-fx/fx.js from this skill
```

Paths inside the page are relative (`assets/photo.jpg`). Nothing may load from the internet: no CDNs, no web fonts, no remote images. Users are often offline and Workshop review rejects it.

## project.json

```json
{
  "title": "Rain at Shono",
  "description": "Hiroshige's driving rain, now actually falling.",
  "file": "index.html",
  "type": "web",
  "preview": "preview.jpg",
  "tags": ["Relaxing", "Nature"],
  "general": {
    "properties": {
      "schemecolor": { "order": 0, "text": "ui_browse_properties_scheme_color", "type": "color", "value": "0.1 0.12 0.15" },
      "speed": { "order": 0, "text": "Speed", "type": "slider", "value": 1, "min": 0.1, "max": 3, "step": 0.1, "fraction": true },
      "rain": { "order": 1, "text": "Rain", "type": "bool", "value": true },
      "rain_amount": { "order": 2, "text": "Rain strength", "type": "slider", "value": 2.2, "min": 0, "max": 4, "step": 0.05, "fraction": true }
    }
  }
}
```

- Property names are lowercase letters, digits and underscores. Types: `slider` (needs `min`, `max`, `step`, `fraction`), `color` (value `"r g b"` from 0 to 1), `bool`, `combo` (`options: [{"label": "...", "value": "..."}]`), `textinput`.
- Every wallpaper gets `speed` first: users expect one place to slow everything down.
- Keep `schemecolor`; Wallpaper Engine uses it to tint its own interface.
- For sound, add `"supportsaudioprocessing": true` inside `general`, otherwise the page never receives audio.
- Workshop tags that exist: Abstract, Animal, Anime, Cartoon, CGI, Cyberpunk, Fantasy, Game, Girls, Guys, Landscape, Medieval, Memes, MMD, Music, Nature, Pixel art, Relaxing, Retro, Sci-Fi, Sports, Technology, Television, Vehicle, Unspecified.

## Bringing a picture to life

Copy `assets/promptpaper-fx/fx.js` from this skill into the wallpaper as `lib/promptpaper-fx/fx.js`, put the picture in `assets/`, and write:

```html
<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>Rain at Shono</title>
<style>html, body { margin: 0; width: 100%; height: 100%; overflow: hidden; background: #0b0f12; }</style>
</head>
<body>
<script src="lib/promptpaper-fx/fx.js"></script>
<script>
PromptpaperFX.start({
  "image": "assets/shono.jpg",
  "crop": [0.045, 0.06, 0.94, 0.95],
  "effects": [
    {"type": "rain", "id": "rain", "amount": 2.2, "angle": -0.35, "size": 1.6, "color": "#e4eaee"},
    {"type": "fog", "id": "fog", "amount": 0.45, "color": "#9aa6ae", "area": [0, 0.5, 1, 1]},
    {"type": "drift", "id": "drift", "zoom": 0.05},
    {"type": "vignette", "id": "vignette", "amount": 0.4, "left": 0.15}
  ]
});
</script>
</body>
</html>
```

The engine reads Wallpaper Engine's settings by name: `speed` for everything, and for each effect a switch named like its `id` and a slider `<id>_amount`. An effect's `id` is its type unless you set one; a second effect of the same type is `snow_2`. Add those properties to `project.json`, as in the example above, so the user gets the switches and sliders. It also respects the user's FPS limit and keeps working for days.

Choosing effects is where the design happens. Every effect and option is in `references/effects.md`; the short version:

- Two to five effects. More turns into noise.
- Put each one where it belongs with `area`: fireflies in the dark foreground, dust in the sunlit middle, fog low along the ground, `water` only over the water (its edges blend).
- Take colors from the picture: fog the color of the haze or paper, rain pale against a dark sky, a tint that pushes toward the mood.
- Match what is drawn: rain at the angle of painted rain, light rays starting where the light comes from (`x`, `y`) and aiming at what it lights (`aim_x`, `aim_y`).
- `crop` removes scanned borders and frames; `focus` keeps the subject in view on screens of another shape; `pixelated: true` keeps pixel art crisp.
- Layers are separate transparent PNGs on top: clouds and ships that `drift` across, lanterns that `sway`, characters that `bob` or `float`. `z` orders them among the effects.

## Installing it (tell the user)

1. Unzip the folder.
2. Copy it into Wallpaper Engine's project folder: `Steam\steamapps\common\wallpaper_engine\projects\myprojects\`. To find it, right-click Wallpaper Engine in Steam, then Manage, then Browse local files.
3. In Wallpaper Engine, the wallpaper appears under Installed (refresh or restart if not). Select it and choose a monitor. The settings are on the right.

Wallpaper Engine can also import a single file: Create Wallpaper, then choose `index.html`. Copying the whole folder is simpler and keeps `project.json`.

For people who use Claude Desktop or Claude Code on Windows, the free Promptpaper server (github.com/erenisci/promptpaper-mcp) does all of this automatically: it writes the folder, screenshots the result to check it, and sets it on the desktop.

## Hard rules, in short

The guide explains each of these; they are the ones that break wallpapers most often.

- Limit the frame rate yourself. Wallpaper Engine passes the user's FPS setting through `applyGeneralProperties` but does not throttle web pages.
- Dragging a slider sends every value on the way. Rebuild only after the value stops changing (debounce about 400 ms).
- Nothing grows forever: recycle particles, wrap time for shaders.
- Keep the left side calm for desktop icons, and keep the frame cost to a few milliseconds.
