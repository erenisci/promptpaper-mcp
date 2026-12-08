# Promptpaper authoring guide

Read this before creating a wallpaper. It describes how Wallpaper Engine web wallpapers work and what makes a good one.

## Workflow

1. Ask the user only what you truly need (mood, colors, motion, assets). If they said "do it however you want", decide yourself.
2. If the user gave files (images, videos, music), call `import_asset` for each one after the project exists and reference them with relative paths such as `assets/photo.jpg`.
3. Call `create_web_wallpaper` with a complete, self-contained `index.html`.
4. Add extra files (JS, CSS, shaders) with `write_wallpaper_file` if the page grows large.
5. Call `capture_wallpaper` and look at the screenshot. Fix what looks wrong (layout, contrast, empty areas, errors) and capture again. Do this before showing the user. If the frame is blank, raise `wait_ms` or check the page for errors.
6. Tell the user it is ready; `apply_wallpaper` with `preview: true` opens the same pop-out window for them to watch the motion.
7. When the user is happy, call `apply_wallpaper` without `preview` to set it on the desktop.

## Hard rules

- The page fills the whole screen: `html, body { margin: 0; width: 100%; height: 100%; overflow: hidden; }`.
- No external network resources (CDNs, web fonts, remote images). Everything must live in the project folder. Users may be offline and Workshop review rejects remote loading.
- Keyboard input does not reach wallpapers. Mouse movement and clicks do. Never build anything that needs typing.
- Render with `requestAnimationFrame`. Never use tight `setInterval` loops.
- Keep GPU and CPU cost low. A wallpaper runs all day behind every other app. Prefer one canvas or one WebGL context, avoid huge particle counts, and cap internal resolution on 4K screens if the effect is heavy.
- Use relative paths only.

## Wallpaper Engine JavaScript hooks

User properties declared in `project.json` arrive through a global listener:

```js
window.wallpaperPropertyListener = {
  applyUserProperties(props) {
    if (props.speed) speed = props.speed.value;
    if (props.accent) {
      // colors arrive as "r g b" with floats from 0 to 1
      const [r, g, b] = props.accent.value.split(' ').map(Number);
    }
  },
  applyGeneralProperties(props) {
    if (props.fps) targetFps = props.fps; // the user's FPS limit
  },
};
```

Audio visualization (only when the user wants sound reactivity):

```js
window.wallpaperRegisterAudioListener((samples) => {
  // 128 values: 0-63 left channel, 64-127 right channel, low to high frequency
});
```

To expose a property, edit `project.json` with `write_wallpaper_file` and add entries under `general.properties`, for example:

```json
"speed":  { "order": 1, "text": "Speed",  "type": "slider", "value": 1, "min": 0.1, "max": 3, "step": 0.1, "fraction": true },
"accent": { "order": 2, "text": "Accent", "type": "color",  "value": "0.2 0.6 1" }
```

Other types: `bool`, `combo` (with `options`), `textinput`. Keep the existing `schemecolor` entry.

## What makes it look good

- Motion should be slow and calm unless the user asks otherwise. A wallpaper is looked at for hours.
- Leave visual breathing room where desktop icons usually sit (left side).
- Prefer a limited palette and soft gradients over many saturated colors.
- Test both dark and bright parts of an animation cycle so text and icons stay readable.
