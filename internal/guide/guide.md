# Promptpaper authoring guide

Read this before creating a wallpaper. It covers the workflow, how to design one that people keep on their screen, how to work with the user's own images and videos, and the technical rules of Wallpaper Engine web wallpapers.

## Workflow

1. Understand the request. Ask only what you truly need (mood, colors, motion, which files to use). If the user says "do it however you want", decide yourself.
2. If the user brings material (a photo, a video, a logo, music), locate it and look at it first. See "Working with the user's material".
3. Plan the design before writing code. See "Design process".
4. Create the project:
   - `animate_image` when the user wants a picture brought to life (their photo, a painting, a game screenshot, anime art, pixel art): clouds and waterfalls that flow, trees and hair that sway, water that ripples and reflects, stars, lights, light rays, weather and moving layers. One call builds the whole wallpaper with tested, fast effects and a settings panel; see "Animating a picture".
   - `create_web_wallpaper` with a complete `index.html`, plus `assets` (paths or URLs of the user's files) and `libraries` (for example `p5` or `three`) in the same call. Reference them as `assets/<file name>` and `lib/<name>/...`.
   - `create_video_wallpaper` when the user simply wants a video to play as the wallpaper.
   - `create_scene_wallpaper` when the user asks for a scene, wants to keep editing the result in Wallpaper Engine's editor, or has separate cut-out layers for depth. Wallpaper Engine draws it with its own engine and its own effects; see "Scene wallpapers".
5. Use `write_wallpaper_file` for extra files (JS, CSS, shaders). Use `update_project` for the title, tags and user properties; do not hand-edit `project.json`.
6. Call `capture_wallpaper` and look at the screenshot critically. Fix what is wrong (composition, contrast, empty or cluttered areas, errors, a blank frame) and capture again. Do at least one round of critique before you show the user. If the frame is blank, raise `wait_ms` or look for a script error. A second capture with a longer `wait_ms` shows whether the motion behaves over time.
   - `contrast` in the result is the spread of brightness: under 2 means nothing rendered, about 8 to 30 suits a calm wallpaper, above 40 is usually too busy to live with all day.
   - On the final version pass `save_as_preview: true` so the wallpaper gets a thumbnail in Wallpaper Engine's library.
7. Tell the user it is ready. `apply_wallpaper` with `preview: true` opens a window where they can watch the motion.
8. When the user is happy, call `apply_wallpaper` without `preview` to set it on the desktop.

## Design process

A wallpaper is looked at for hours, half-noticed, behind other windows. It should be calm, intentional and unmistakably about its subject.

1. **Concept first.** Write one sentence that says what the wallpaper is about and what it should feel like ("cold northern sky, slow and quiet"). Every choice below must serve that sentence.
2. **Palette.** Pick 3 to 6 named colors with hex values, including a dark and a light anchor. Stay within them.
3. **One focal element.** Decide the single memorable thing (a light, a shape, the user's photo, a motion) and keep everything else quiet. Spend boldness in one place.
4. **Motion principle.** Name how things move: drift, breathe, flow, orbit, flicker. Keep periods long (10 to 60 seconds for big movements). Nothing should snap, flash or loop visibly.
5. **Check for generic defaults.** If the plan would fit any other prompt, change it. Common tells of generated art: purple-to-pink gradients with floating bokeh circles, neon on pure black with one acid accent, random particles with no structure, centered composition with nothing at the edges, text added for decoration.
6. **Build, capture, critique.** Compare the screenshot with the concept sentence. Ask: is the focal element clear, is the left third calm enough for desktop icons, does it still look good if the motion stopped?

Text in a wallpaper is rare. Add it only if the user asks (a quote, a clock, a name); then choose one typeface deliberately, bundle it as an asset, and keep it small and well placed.

## What viewers judge

People decide in a few seconds whether a wallpaper is alive, fits its category and was made with care. These are the most common reasons a wallpaper gets rejected.

**Fit the category.** A Workshop tag promises a subject, and a wallpaper that misses it feels wrong however good it looks. See the category playbook below.

**Choose pictures with care.**
- No identifiable real people: faces turned away or too small to recognize, or use an illustration.
- Prefer modern photographs and illustrations; old oil paintings feel dated to most viewers unless the user asks for art.
- The picture must be sharp at the screen's size. If it looks soft or blocky, find a bigger one or crop less, before adding effects.

**An animated picture must visibly live.** If nothing obviously moves within three seconds, it reads as a still wallpaper, which is the most common complaint.
- Move everything that would move in reality, together: clouds, mist, every tree and the grass (not one tree), all the water (near and far), lights (glow, flicker, reflections), hair and cloth in the same wind as the trees.
- Keep still what is solid: ground, rocks, buildings, bodies. A grass area that includes the ground under it makes the earth shake; a waterfall's flow area that reaches into the trees above makes them pour down too.
- Tune speed: snow and rain drift, they do not rush; an aurora visibly breathes; motion too gentle to notice is as bad as too strong.

**Draw with care.** Generated scenes fail on details people spot at once.
- Things rest on the ground: rocks, buildings, trees and round shapes touch the surface they stand on; a castle sits on its hill, not over its edge; slopes of one hill match.
- Things connect: a path leads all the way to its door, characters walk it instead of jumping, a waterfall starts from a river or cliff edge, a river does not cross a tree.
- Things are whole and in proportion: a planet's ring passes behind it, a cup's handle touches the cup, stripes stay inside the cat, a tent is taller than the person beside it.
- Every shape reads as something; remove dots and blobs that mean nothing. Fill the depth: a detailed foreground, a middle ground and a distant layer, not an empty background. Perspective converges: banks and rows of trees meet toward the vanishing point.
- Game scenes follow game logic: collectibles in even rows and arcs along the path, hazards to avoid, a pace a player could follow.
- Characters vary: different people, outfits and movement between wallpapers, more than one gender, and crowds where each moves on its own and stays inside the scene.
- Invented places stay invented: map names that sound like real towns make viewers ask whether it is real.

**Finish.** Draw at the screen's full resolution with smooth edges (canvas sized by `devicePixelRatio`, antialiasing on). Nothing appears or vanishes in one frame: fade in and out over a second or more.

## Category playbook

What the 200 most popular wallpapers of each Workshop tag show, and how to make an original one. Many popular wallpapers use characters from films, series and games, real people or brands; never copy those. Instead, build an original subject that creates the same mood. The `Tags` of `update_project` should name the tag the wallpaper really fits.

Across tags:
- One strong subject that fills a third of the frame, usually on one side, with calm space on the other.
- One or two committed hues, not a rainbow.
- Night, dusk, rain, fog and glow are the common moods.
- A lone figure seen from behind gives scale and mood without a face.
- Clocks, the date or a wide-spaced weekday are welcome in many tags, and so is music reactivity.

| Tag | What viewers expect | What moves | Original route |
| --- | --- | --- | --- |
| Abstract | One glowing form on black (orb, ring, eclipse), spectrums, flowing gradients, topographic lines, ink | Slow flow, beat pulses | Generative code, one palette, audio reactive |
| Animal | Cats above all, watching a sunset or city; cute flat-cartoon animals | Blinks, tail, ears, breathing | One animal in a calm place with idle loops |
| Anime | Close anime portraits; vast summer skies with power lines, torii, a tall mountain; lofi rooms; night cities | Hair and cloth in wind, petals, clouds, stars | A layered sky scene, or an original illustration with hair and sky moving |
| Cartoon | Round, lovable creatures in cozy rituals (a pond, a picnic, a campfire) | Bobbing, blinking, steam, fireflies | Invent one character and give it a daily ritual |
| CGI | Rendered black holes, astronauts, samurai in fog, cars, isometric neon rooms | Camera drift, particles, fluid | three.js with lighting, fog, bloom and a slow camera |
| Cyberpunk | Dense night skylines from a balcony, sign-packed alleys, masked figures with glowing visors | Neon flicker, rain catching neon, mirrored wet ground, traffic, glitch | Every light glows and some flicker; rain on a city photo is not enough |
| Fantasy | A great glowing tree at sunset, floating islands, portals, dragons, castles on cliffs | Petals, glowing motes, embers, fog, light rays, swirling portals | Invented places with something impossible; a real town is not fantasy |
| Game | Hooded warriors in ruins, a figure facing fire, voxel or pixel worlds, menus | Embers, fog, idle characters, UI blinks | An invented game world that follows game logic, or a title screen for a game that does not exist |
| Girls | Painted beautiful women (semi-realistic or anime): close portraits, open-back gowns seen from behind, swordswomen, snow queens; glamorous, never explicit | Hair and dress in wind, blinking, snow, petals, glowing particles, light sweeps | Animate an illustration the user owns or may use; in code, a backlit silhouette with long simulated hair and a flowing dress. Never photos of real women or old paintings |
| Guys | Ink-wash swordsmen, anime men with glowing eyes, dark armored knights, a man in a long coat | Coat and hair in wind, ink splashes, rain, crackling energy | A strong, styled male figure ready for action with weather around him |
| Landscape | Painted skies and seas, a peak reflected in a lake, lone trees, seas of clouds, the Milky Way over water | Clouds, water shimmer, plants, stars, falling stars, light rays | Nature only; move clouds, water and plants together, keep rocks still |
| Medieval | Battle-worn knights, a samurai on a cliff under a full moon, wanderers, candlelit desks, castles at dusk | Embers, ash, snow, fog, cloaks, banners, candles | A figure, a weapon and weather; castles stand on their ground |
| MMD | Toon-shaded 3D characters dancing on lit stages (almost all video) | The dance, hair, skirts, lights on the beat | A procedural stage; vary dancers, outfits and genders, each with its own timing |
| Memes | Animals vibing to music, absurd things on a classic desktop, fake "everything is fine" system screens | A short loop on a beat | Light everyday humor about computers, work and pets; never dark |
| Music | Ring and bar visualizers, now-playing widgets, characters with headphones, turntables | Everything reacts to audio | Real audio reactivity that idles well in silence |
| Nature | Misty forests, rivers, curling waves, shores from above, blossom close-ups, flat-vector mountains | Water first, then fog, leaves, fire, birds | Animated water and forest photos, or layered vector scenes with depth |
| Pixel art | Dusk skylines in pink and purple, lofi rooms, isometric dioramas, rainy streets, cozy shops | Rain, neon, passing trains, fireflies, idle characters | Work on the art's own grid; clean slopes and outlines |
| Relaxing | Lofi rooms with a rainy window, lit cottages in snow, Japanese rooms in autumn, sleeping pets, big calm clocks | Rain on glass, steam, curtains, snow, fire, slow clouds, ambient sound | A cozy place with one window to the weather; nothing fast |
| Retro | Striped sun over a neon grid, palms, sports cars into the sunset, magenta skylines, CRTs, vaporwave | Scrolling grid and road, sliding sun stripes, VHS noise | Perfect perspective in code; original car shapes |
| Sci-Fi | Astronauts in neon nebulae, black holes with glowing disks, ringed planets, Earth from orbit | Nebula drift, swirling disks, stars, slow rotation | Physically right space (rings behind planets) with a small figure for scale |
| Sports | F1-style cars, drift smoke, a hoop in a park, surfers on big waves, a numbered jersey, stadium lights | Tire smoke, rain under floodlights, ball and net, spray, crowd flashes | Invented teams and athletes at a decisive moment, seen from behind or as silhouettes; modern photos, never old paintings |
| Technology | Clocks above all, system monitors, solar systems, terminals, HUD rings, RGB setups | Ticking seconds, rotating HUDs, streaming data | Useful widgets made beautiful; web wallpapers fit well |
| Television | Poster moments: a backlit antihero, a mask with glowing eyes, one iconic prop, the weekday in huge letters | Rain, smoke, flicker, particles in a beam | An original show's poster, or a TV showing a channel that does not exist; names must not sound real |
| Vehicle | Sports cars from the rear three-quarter with glowing taillights, wet night streets, neon garages, motorbikes | Rain, reflections, lights, exhaust and drift smoke | A generic sports car without badges at night in rain; a train is not what this tag means |

## Generative techniques

Algorithmic work looks crafted when it follows a rule, not when it is random. Useful building blocks:

- **Noise fields.** Layered value or Perlin noise (`noise()` in p5) drives position, color or flow direction. Several octaves at different scales give natural detail.
- **Flow fields.** Particles follow a vector field derived from noise; drawing with a very low alpha background leaves soft trails.
- **Particles with behavior.** Give particles a life cycle (birth, drift, fade) and a reason to move (attraction, wind, separation). Keep counts modest: a few hundred, not tens of thousands.
- **Recursion and subdivision.** Branching, L-systems and recursive splitting make organic structure.
- **Packing and relaxation.** Circle packing, Voronoi cells, points that push each other apart until they settle.
- **Wave interference.** Sums of sines over space and time for water, light and aurora effects.
- **Seeded randomness.** Use a fixed seed (`randomSeed`, `noiseSeed`) so the composition is stable across restarts; expose the seed as a user property if variety is wanted.

Libraries bundled with the server (`wallpaper_guide` lists them with versions and the exact script tag):

- `p5`: 2D generative art. Use `createCanvas(windowWidth, windowHeight)`, `pixelDensity(1)` and `windowResized()`. In p5's global mode your global names must not clash with p5 functions: a function called `smooth`, `filter`, `color`, `fill`, `noise`, `random` or `map` is silently replaced by p5's and breaks the sketch. Prefix helpers (`inkSmooth`) or use instance mode. For thousands of points, draw paths with `drawingContext` (Canvas 2D) instead of `vertex()`.
- `three`: 3D and shaders with WebGL. It is an ES module: `import * as THREE from './lib/three/three.module.js'` inside `<script type="module">`. Cap `renderer.setPixelRatio(Math.min(devicePixelRatio, 1.5))`.
  - In a `ShaderMaterial` that writes `gl_FragColor` directly, build colors from numbers (`new THREE.Color(0.17, 0.22, 0.24)`), not hex: three.js converts hex colors to linear space and they come out several times darker.
- **Baked light.** A still-life or a room can look like a photograph and still run on weak hardware: model it, render the light once with a path tracer in a shader (one picture per light source, plus one with masks), save the pictures in `assets/`, and let the page add them up and draw only what moves. Each light keeps its own brightness, so lamps can dim, meters can glow with the music and a neon color can be a setting. A record or a wheel seen under fixed light needs no new light while it turns; only its label does.
  - The GPU is the budget. Noise evaluated per pixel is the usual reason a shader wallpaper is slow; compute it per vertex on a mesh whose triangles stay a few pixels wide on screen (lay the grid out in perspective), and anti-alias thin lines in the shader with `fwidth` so `antialias: true` (MSAA) is not needed.

Plain Canvas 2D or CSS is often enough; only add a library when it clearly helps. Never load anything from a CDN.

## Working with the user's material

People often bring their own image or video and say "make this my wallpaper" or "adapt this photo". Respect the material: it is theirs, and the result should still clearly be their picture.

**Finding the file**
- You cannot read files attached to the chat from disk. Ask for the file's location, or call `find_media` (it lists the newest images, videos and audio in Desktop, Downloads, Pictures, Videos and Music; `query` filters by name).
- A URL works too if it points directly at the file (not at a web page). Only use material the user owns or has the right to use.

**Images**
- Always call `inspect_media` first. It returns the size in pixels and a preview so you can see the picture.
- Fit with `background-size: cover` (or `object-fit: cover`) and choose `background-position` so the subject stays visible after cropping to 16:9. Never stretch or distort.
- Quality comes first: a wallpaper fills a 1440p or 4K screen. Look for pictures 3840 pixels wide or more (Wikimedia Commons, museum open-access collections and Unsplash have many). If the user's picture is smaller than the screen (under 1920 pixels wide), tell them it will look soft and offer to find a larger version; otherwise hide it with a gentle blur, grain or a framed composition instead of upscaling hard.
- Add motion that suits the picture and stays subtle: a slow Ken Burns drift (scale 1.0 to 1.08 over a minute), mouse parallax of a few pixels, drifting light motes, rain or snow on top, a slow color grade, a light sweep. Keep the photo the focal element.
- A soft vignette or a darker left side keeps desktop icons readable.

**Animating a picture**

`animate_image` is the fastest and safest route when the request is "make this picture move". Use it instead of writing effects by hand unless the user wants something it cannot do. The goal is a living picture, not a picture with things pasted on it: the things in the picture should move the way they would in life.

1. Look with `inspect_media` and `grid: true`. Every area and point is a fraction of the picture: 0,0 top left, 1,1 bottom right; the grid shows the tenths. Read the coordinates of the things that should move off it. Where an area meets something that must stay still (a ridge against the sky, a shoreline, a figure), look again with `zoom` on that part: the grid gets finer, down to thousandths, so you can trace the edge point by point. If you will `crop`, pass the same crop to `inspect_media`. For `lights`, call `inspect_media` with `lights: true`: it finds the lit windows, lamps and lanterns and gives their positions and colors; keep the ones on real lights (not stars or reflections) and pass them as `points`. Lights in a photo glow and `pulse` slowly; only fire, candles and torches `flicker`.
2. List what would move in this picture and how: clouds drift, waterfalls fall, rivers run, smoke and mist rise, trees and grass sway, hair and capes stream, water ripples, lamps and windows glow, stars twinkle. People and animals breathe and blink: see "Living things" below. Then decide what stays still: buildings, rocks, the ground. A good wallpaper animates three to six things that belong there.
3. Choose the effect for each:
   - `flow` slides part of the picture in a direction and loops seamlessly, like a cinemagraph: clouds (`angle` 0, `speed` 0.1 to 0.3), waterfalls (`angle` 90, `speed` 1.5 to 3), rivers, rising smoke or mist (`angle` -90), a sea of clouds. It only works on things whose texture can slide: never on rock, faces or buildings under a mist.
   - `sway` bends part of the picture as if in wind; the `anchor` side stays still (bottom for trees and grass, top for hanging hair, banners and curtains).
   - `breathe` lets a sleeping animal or a resting person breathe: the body swells slowly away from the side it rests on (`anchor`) and settles again, at `rate` breaths a minute (about 12 for a person, 20 to 30 for a cat or dog). Trace the body only, not the ground under it.
   - `water` ripples water with glints of light. Set `reflect: true` when the water does not already show a reflection (pixel art, flat colors): it mirrors everything above the waterline (the top of the area), including stars, lights and shooting stars.
   - `aurora` with `mode: "animate"` brings an aurora that is already in the photo to life (its curtains wave, light runs along the rays); without it, `aurora` draws a new one into a dark sky.
   - `stars` (twinkling, plus `shooting` stars per minute), `lights` (points that `flicker` like fire, `pulse` like magic, `blink` like windows, buzz like `neon` signs with a rare dropout, or stay `steady`), `light_rays` (beams from the bright parts around a sun, moon or window at `x`, `y`), `bloom`, `aurora`, `cloud_shadows`, `haze` (heat shimmer), `lightning`.
   - Overlays on top: `snow`, `rain`, `petals`, `leaves`, `fireflies`, `embers`, `dust`, `fog`, then `tint` and `vignette`. Use weather only when it fits the picture.
   - `glass_rain` turns the screen into a rainy window: drops rest on the glass and run down, each a small lens, with the glass misted between them. It suits cities at night, cosy rooms and anything seen from inside; leave out `rain` streaks then, the rain is on the glass.
   - `clock` shows the time and date in a calm, thin type (`font: "pixel"` for pixel art). Put it where the picture is empty, usually in the sky above the subject, never over a face. People switch the date, seconds and 12-hour time themselves in Wallpaper Engine.
   - `visualizer` adds bars that move with the music on the computer: a row along the bottom, a `circle` around a moon or sun, or a `line`. Take its color from the picture and keep it off the subject.
   - `now_playing` shows the song playing on the computer (any player Windows knows, Spotify included): cover, title, artist and a progress bar. It fades away when the music stops. Put it in a quiet corner, like the clock.
   - `daylight` follows the real time of day: the picture darkens toward a blue night after sunset, warms at sunrise and sunset, and stars and lights fade out by day. Set `base` to what the picture shows (`night` for a night photo, which then lightens by day). `cycle` runs a whole day in that many minutes, for a living demo. Lights and windows glowing at night make it convincing.
   - `crt` makes the picture an old tube screen: scanlines, colour fringes at the edges, a band rolling down and a short torn-signal glitch now and then (`glitches` per minute). It suits retro, synthwave, VHS and pixel art; leave it off photos meant to look real.
   - `sound` plays ambient sound made live in the page, so it never loops audibly: `rain`, `storm` (thunder follows each `lightning` flash), `wind`, `waves`, `stream`, `forest` (birds), `night` (crickets), `fire`, `city` or `space`. Or `kind: "file"` with `file` set to a sound file (absolute path or URL; it is copied into the project and loops). Add it when the user asks for sound or ambience; otherwise, when the picture has an obvious calm sound, offer it instead of adding it, since a desktop that suddenly makes noise is unwelcome. It fades in quietly and people set the volume and switch it off in Wallpaper Engine. One or two sounds at most.
   - `drift` (slow zoom) and `parallax` (follows the mouse) move the whole picture gently. Parallax has to zoom in to leave room for its movement, so its switch starts off and the whole picture shows until the user turns it on.
4. Trace areas tightly. An area is a rectangle `[left, top, right, bottom]`, a polygon `[[x, y], ...]` or a list of polygons. Follow the real edge with enough points (a mountain ridge needs one every few hundredths); the engine then snaps the area's edge to the edges in the picture pixel by pixel (`edges`, on by default), so a trace a little off still ends exactly on the ridge. It only snaps to real edges: a trace that cuts through the middle of a mountain stays there. The other way round, a border meant to run through open sky or water close to a strong edge (a ridge, a roofline) can be pulled onto it: keep such borders a few hundredths away from the edge, or set `edges: false` on that effect. Water must cover only the water, not the deer standing in it or the boat on it; a waterfall area is a thin strip; stars belong to the sky above the mountains, not over them (they show wherever the picture is dark). Several separate things with the same motion go into one effect as a list of polygons.
5. Check the map `animate_image` returns: each effect's area is drawn in its own color with its name. If an area spills onto something that must stay still, fix it before anything else.
6. Capture with `wait_ms` 5000 and `motion: true`, and look at both pictures. The effects of a large picture take a few seconds to fade in; an earlier capture shows the fade, not the motion. The motion map paints in red what moved in 0.6 s: buildings, rocks and mountains must be grey, and people and animals show thin lines only (breathing, hair), never a filled shape. A thin red outline along every edge is the slow `drift` zoom; a filled red area is real motion. Fix any area that moves something it should not, and capture again. The result also says how much of the frame visibly moves compared with popular Workshop wallpapers (scenic ones move 1 to 4 percent, music and anime ones far more): if it calls the motion too faint or restless, adjust the amounts. To adjust, call `animate_image` again with `project` set to the same project: it is rebuilt in place, and pictures already in it can be given by their `assets/` path.

**Living things**

A picture with a person or an animal in it feels dead when only the weather moves. `analyze_picture` measures what can come alive, and `animate_image` then moves it. Use it for every picture with a person, animal, creature, or anything that hangs, flies or flutters, and whenever water, sky or a tree needs an exact outline.

0. A drawing whose lines look soft, jagged or dirty at full size, or that is smaller than the screen, goes through `sharpen_drawing` first; use the file it returns from then on. Compare the two rows it shows: shapes must be the same. Photos and pixel art stay as they are.
1. Look with `inspect_media` and `grid: true`, zoomed in on each face. Then point at the parts: one `face` per drawn face (its middle and width), one `hair` per lock that hangs free (root and tip), `cloth` for scarves, capes and ribbons. For an animal: `animal` on the chest or flank, `head`, one `eye` per open eye, each `ear`, `tail` and `nose`. A person lying down or seen from behind is a `body`. A bird, dragon, balloon, boat or surfer is a `flyer`. Everything an effect should cover or avoid is a `thing` with a name.
2. Check what comes back before going on; a wrong outline is the one thing viewers notice at once.
   - The close-ups: the green line follows the lids from corner to corner. Eyes that are closed or lie behind hair, a hat brim or dark glasses are left alone by themselves, and the notes say so. If one was missed, put a point on it in `not` of its face; if an open eye was skipped, point at it as `eye`. An `eye` whose outline took fur or skin with it needs its real width in `size` and points beside it in `not`.
   - The map of the face: its parts have names (`face`, `hair`, `brows`, `ears`, `nose`, `lips`, `glasses`; of a second face `hair 2` and so on) that any effect takes as its area, such as `shine` on glasses or hair. Hair swings around them without bending them. Flat cartoon faces get no named parts, only their eyes.
   - The body moves as one: the head turns with everything on it (hair, hat, headphones, antlers), only the neck gives, and a breath lifts the shoulders with the head on them. A lock swings only where it is surely hair, so the shoulder or jacket under it stays still; a note says when a lock could not be told from what it lies on. Then add points on the lock in `also` and points beside it in `not`, or leave it still.
   - The map: every outline sits on its own thing. An outline that took the surroundings needs `at` in the middle of the thing, more points on it in `also` and points next to it in `not`. A sea or sky that a figure cuts in two needs a point on each side in `also`. Small figures, rocks and boats in the water are things of their own: name them and give them to the water's `except`, or they ripple with it.
3. Call `animate_image` with the same picture and the `analysis`. It adds the living motion by itself, so give only the world around it. To change one of its effects, name its `id` with the options to change; `leave_out` drops one.

Rules that keep it natural:
- **Everything shares one tempo.** Breathing, blinking, hair and birds follow the slowest thing in the picture: a still lake and birds that race over it do not belong together. The engine sets a `pace` from the effects; set it yourself only when the mood says otherwise (0.6 for a quiet night, 1.5 for a dance floor).
- **Rare beats often.** A blink every 6 to 14 seconds, an ear flick, a look around, then rest. The engine keeps sudden motions apart; do not shorten the pauses to show off an effect.
- **Small beats large.** Defaults are measured from the size of the face or lock. If something looks weak, move more things rather than one thing further.
- **Faces and bodies suit the scene.** `nod` is for music, `look` for animals, `idle` for portraits, `still` for a figure that should only breathe.
- **What stands in front stays still.** A moving sky must not bend the tower before it. Name the tower as a `thing`: `billow`, `aurora` and `liquid` then leave it out by themselves, and every other area takes `except: ["tower"]`. An `area` takes names too, several at once: one `sway` with `area: ["left palm", "tall palms", "bushes"]` moves them all in the same wind. Fog with `except` passes behind a building.
- **Light has limits.** On a picture that is bright already, `light_rays` and `bloom` add little; choose clouds, birds or petals instead.
- `birds` cross the sky in a loose flock now and then and are mirrored in a `water` area. Give them a color from the picture's dark tones. `vapour` is breath in cold air (`style: "breath"`, in time with the breathing) or steam from a cup or chimney. `billow` rolls clouds and smoke where they are, `flame` moves fire, `screens` flickers televisions and monitors, `shine` sweeps light over metal, glass or a car, `liquid` slowly moves paint, marble or lava, `depth_camera` moves the camera a little through the picture.

More:
- `crop` removes scanned borders, letterbox bars and frames. `focus` keeps the subject in view when the picture is cropped to the screen.
- Match the picture: take colors for fog, rain, glints and lights from the picture itself; match the rain `angle` to rain that is already drawn.
- Pixel art: set `pixelated: true`. The engine finds the art's own pixel size (art saved at 4x or 8x is fine) and keeps every effect on that grid: ripples and sway move whole art pixels, lights become small diamonds with stepped glows, shooting stars run as a staircase, snow, rain and fireflies are single pixels, layers move a pixel at a time. Keep it sparse: stars at `amount` 0.3 or less (a pixel sky full of stars turns to noise, twice over in a reflection), few lights, one or two shooting stars a minute. A vehicle crossing the sky should `drift` across the whole screen; `patrol` only suits something that really goes back and forth on a short beat (a guard, a boat by a jetty).
- Pictures you draw yourself must make sense before they move: water comes from somewhere (a river, a cliff with a stream above), land has form (a lit side facing the moon or sun, a shadow side, texture), buildings stand on the ground. A waterfall out of a bare rock or a flat block of island looks wrong however well it is animated. Draw pixel art at 480x270 and save it scaled 8x (3840x2160).
- Layers are separate pictures on top (usually PNGs with transparency): clouds and ships that `drift` across or `patrol` back and forth (they turn around), lanterns that `sway`, characters that `bob` or `float`. A layer can be a horizontal strip of `frames` played at `fps`: a turning propeller, a flickering torch, a walking cat.
- `lights`, `light_rays`, `bloom` and `stars` take `audio` (0 to 2) to pulse with the music the user plays; the project then asks Wallpaper Engine for audio by itself, as it does for a `visualizer`.
- Every effect becomes a switch in Wallpaper Engine, plus a strength slider, after one `speed` slider for everything. Tell the user they can tune it there.
- Give every project its Workshop categories with `tags` (on `animate_image`, `create_web_wallpaper` and `create_video_wallpaper`, or later with `update_project`): one or two that really fit, such as `Landscape` and `Relaxing`, or `Anime` and `Music`. Wallpaper Engine shows and filters by them.
- The full list of effects and options is in this tool's `effects` field.
- The effect engine is also a library (`add_library` with `fx`) for pages you write yourself: load `lib/promptpaper-fx/fx.js` and call `PromptpaperFX.start({...})` with the same options.

**Scene wallpapers**

A scene is Wallpaper Engine's own format: pictures as layers, its built-in effects on them, its particle presets, bloom and mouse parallax. It runs without a browser, so it is the lightest kind of wallpaper, and the user can open it in Wallpaper Engine's editor and keep working on it. `animate_image` does more with one flat picture (edges snapped to the picture, reflections, glass rain, made sound, a clock, a visualizer); choose a scene when the user wants the editor, layered depth or Wallpaper Engine's own particles.

1. Call `scene_catalog`. The effects and presets come from the user's installed Wallpaper Engine; `scene_catalog` with `effect` gives one effect's settings (name, kind, default, range) and switches. Use only names it lists.
2. Look at every picture with `inspect_media` and `grid: true`. Areas are fractions of the layer's own picture, in the same formats as `animate_image`. Keep areas off what must stay still: a figure's legs inside a grass area sway with it, the foot of a sign inside a puddle area ripples.
3. Pick effects for what really moves, each limited to its area:
   - `waterwaves` for lakes and calm water, `waterripple` for rain on puddles and wet streets, `waterflow` for waterfalls, rivers and drifting mist, `foliagesway` for trees and grass, `cloudmotion` for skies (and for an aurora: Wallpaper Engine has no aurora effect, and a slow `cloudmotion` keeps it drifting), `shake` for flags and cloth, `shine` and `pulse` for lights, `iris` for eyes.
   - `waterflow` and `shake` move the picture along a direction: give the area with `angle` (0 right, 90 down: a waterfall; -90 up: smoke), or several `flows` with their own areas and angles in one effect. A flow's `amount` below 1 also fades it in (Wallpaper Engine mixes by it), so for slow and fast motion in one picture use separate effects (a sky: `cloudmotion`).
4. Start gentle; Wallpaper Engine's defaults are made for close-ups and smear a landscape. Several shaders square their strength, so small numbers matter:
   - `waterwaves` `strength` 0.03 to 0.05 with `scale` around 120 is a calm lake; `waterripple` `ripplestrength` 0.03 to 0.05 with `scale` 2 to 3 is rain on a street (0.1 floods it).
   - `foliagesway` `strength` 0.15 to 0.25 with `phase` 0.2 to 0.3: a low phase moves a tree as one, a high one makes it wobble like jelly.
   - `cloudmotion` `amount` 0.004 to 0.01 (the default 0.1 melts a sky); `waterflow` `strength` 0.3 to 0.5 for falls.
   - Pixel art moves in whole pixels, so it needs more: `foliagesway` 0.35 to 0.45.
5. Mind the cost. Every effect redraws its area each frame; Promptpaper gives each limited, local effect its own patch of the picture, so it costs only its area (a long band such as a lake becomes a row of tiles). Effects that spread light over the whole picture are expensive: `godrays` alone can halve the frame rate on laptop graphics, and `bloom` costs a full-screen pass too. Prefer the `lightshafts` particle presets for rays of light; they cost almost nothing.
6. Particles (`rain`, `snow`, `fog`, `leaves` with a Sakura variant, `ember`, `smoke`, `lightshafts`, `lightning`, `magic`, `interactive` with Fireflies) are made for a 1920 px canvas centred on the screen; the default position and size fit them to the canvas. Place local ones (a torch, a chimney's smoke) with `x` and `y` and lower `count` or `alpha` before adding more systems. For a night sky use `stars` with the sky's area: they twinkle in place, unlike the `stars` preset (a warp-speed star field).
7. Depth and motion: cut-out layers (`layers`, PNGs with transparency) with `depth` from 0 (far) to 1 (near) and `parallax: {}` follow the mouse once the user turns on the Mouse parallax switch (off at first, so the whole picture shows). A layer can also move by itself: `drift` (clouds, birds; crosses the screen and comes back), `bob`, `float`, `sway`, `patrol` (a ship going back and forth), with `speed` and `range`. Pixel art: set `pixelated: true`; the picture is stored on its own pixel grid, drawn without smoothing, and moving layers step whole pixels.
8. Capture with `motion: true`. Only the things that should move may light up; rebuild with `project` and the changed settings (pictures you leave out stay as they are, from the originals the scene keeps, with their crop; give `crop` to change it, `[0, 0, 1, 1]` to remove it). The canvas is the size of the user's largest screen.

Every effect, particle system and star field becomes a switch in Wallpaper Engine's settings. Wallpaper Engine's window keeps showing the old switches of a rebuilt scene until it is restarted; a new project shows the new ones.

**Videos**
- To play a video as it is, use `create_video_wallpaper` (mp4, webm, m4v, mov, avi or wmv).
- To combine a video with effects, overlays or a clock, build a web wallpaper with `<video src="assets/clip.mp4" autoplay muted loop playsinline>` and `object-fit: cover`.

**Audio, fonts, logos**
- Import them with `assets` or `import_asset` and reference them by relative path. Sound reactivity uses the audio listener below and needs no file.
- Sound in your own page: `add_library` with `fx`, load `lib/promptpaper-fx/fx.js` and call `PromptpaperFX.sound({ kind: "stream", amount: 0.3 })`: the same made sounds as the `sound` effect, without the effect engine. Pass its `setAmount`, `setOn` and `setPaused` the values of a volume slider, a switch and Wallpaper Engine's `setPaused` (so the sound stops whenever Wallpaper Engine pauses the wallpaper; it gives web wallpapers no volume control of their own). For your own `<audio>` file do the same by hand: a volume slider, a switch, pause on `setPaused`, start quietly and fade in. A wallpaper that suddenly makes noise gets removed.

## Hard rules

- The page fills the whole screen: `html, body { margin: 0; width: 100%; height: 100%; overflow: hidden; }`.
- No external network resources (CDNs, web fonts, remote images). Everything must live in the project folder. Users may be offline and Workshop review rejects remote loading.
- Keyboard input does not reach wallpapers. Mouse movement and clicks do. Never build anything that needs typing.
- Render with `requestAnimationFrame`. Never use tight `setInterval` loops.
- Respect the user's FPS limit yourself. Wallpaper Engine only passes the setting to the page and does not throttle web wallpapers: with an FPS limit of 20 a plain `requestAnimationFrame` loop still ran at 143 fps on a 144 Hz monitor. Read `fps` in `applyGeneralProperties` and skip frames:

  ```js
  let frameInterval = 1000 / 30, last = 0;
  window.wallpaperPropertyListener = {
    applyGeneralProperties(p) { if (p.fps) frameInterval = 1000 / p.fps; },
  };
  function loop(now) {
    requestAnimationFrame(loop);
    if (now - last < frameInterval - 1) return;
    last = Math.max(last + frameInterval, now - frameInterval); // carry what is left over
    draw(); // advance animation by elapsed time, not by frame count
  }
  requestAnimationFrame(loop);
  ```

  In p5 call `frameRate(p.fps)` instead; with three.js do the same check inside `setAnimationLoop`.
- Keep GPU and CPU cost low. A wallpaper runs all day behind every other app. Prefer one canvas or one WebGL context, avoid huge particle counts, and cap internal resolution on 4K screens if the effect is heavy. Aim for a few milliseconds of work per frame at 30 fps; spread periodic heavy work (resampling, rebuilding buffers) over several frames instead of doing it all at once.
- Shaders must compile fast. Wallpaper Engine runs WebGL on Direct3D, whose compiler unrolls every loop and inlines every function call, and the page stays blank until it finishes. A cloud shader that called a 6-octave `fbm` with an 8-hash value noise 11 times took 12 s to show anything. Read noise from a small random texture instead of hashing in the shader (one lookup per octave), precompute fields that several samples share, and keep octave loops short. `capture_wallpaper` waits 2.5 s by default: a shader wallpaper that is still blank there is usually still compiling.
- Use relative paths only.
- Every wallpaper gets the same first setting, so users find it everywhere: `speed`, text "Speed", a slider from 0.1 to 3 (value 1, `order: 0`, fraction) that scales all motion by multiplying the time step. Name other speeds after what they move ("Rain speed") and put them after it. `animate_image` adds it by itself.
- Dragging a slider in Wallpaper Engine sends every value on the way (1, 2, 3 ... 999), each as its own `applyUserProperties` call. Cheap settings (colors, speed, amounts) can apply at once. Anything that rebuilds the scene (a seed, a count, a grid size) must wait until the value stops changing: `clearTimeout(t); t = setTimeout(rebuild, 400);`. Otherwise the user watches every intermediate scene flash by.
- A camera that moves through generated terrain must never end up inside it. Keep the land near the camera below what the screen's bottom edge looks at (for example, squeeze heights above a ceiling that rises with distance), and check the whole period, not one frame: a peak that reaches the camera opens the ground and shows the sky through it.
- In an animated picture only what would move in life moves: an effect's area never covers people, animals, buildings or rocks that should stand still. Check the map `animate_image` returns, then prove it with `capture_wallpaper` and `motion: true` before you show the user.
- Wallpapers run for days without a restart. Nothing may grow without bound: recycle particles instead of pushing new ones, and keep time values small. In JavaScript a growing `t` is fine, but a shader uniform is a 32-bit float: after a few hours `noise(p + uTime)` turns blocky and motion stutters. Make the pattern periodic and wrap time (`time = (time + dt * speed) % PERIOD`), or feed the shader `sin`/`cos` of time instead of time itself.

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

Audio visualization (only when the user wants sound reactivity). Call `update_project` with `audio_reactive: true` first: without that flag Wallpaper Engine never calls the listener and the wallpaper silently ignores sound.

```js
window.wallpaperRegisterAudioListener((samples) => {
  // 128 values: 0-63 left channel, 64-127 right channel, low to high frequency.
  // Mostly 0 to 1 but peaks can exceed 1; clamp them. All zeros in silence.
});
```

The listener runs about 30 times a second. Store the values and smooth them over time (for example `level += (target - level) * 0.15` every frame) so the picture breathes with the music instead of flickering.

To expose a property, call `update_project` with `properties`, for example:

```json
{
  "speed":  { "type": "slider", "text": "Speed",  "value": 1, "min": 0.1, "max": 3, "step": 0.1, "fraction": true },
  "accent": { "type": "color",  "text": "Accent", "value": "0.2 0.6 1" },
  "rain":   { "type": "bool",   "text": "Rain",   "value": true },
  "mood":   { "type": "combo",  "text": "Mood",   "value": "calm",
              "options": [ { "label": "Calm", "value": "calm" }, { "label": "Storm", "value": "storm" } ] }
}
```

Names are lowercase (`props.speed` in the page). Wallpaper Engine also sends its own entries (`audioprocessing`, `alignmentfliph`, `wec_*`); ignore names you did not declare. `order` is optional; new properties go after the existing ones. Other types: `textinput`, `file`, `directory`. The default `schemecolor` stays. Good candidates: speed, the accent color, density, and a toggle for the most expensive effect.

Now playing: Wallpaper Engine reports the song any Windows media player plays, with no project setting needed. `wallpaperRegisterMediaPropertiesListener` gives `title` and `artist`, `wallpaperRegisterMediaThumbnailListener` the cover as a data URL plus `primaryColor` and `textColor` taken from it, `wallpaperRegisterMediaPlaybackListener` the `state` (compare with `window.wallpaperMediaIntegration.PLAYBACK_PLAYING`), `wallpaperRegisterMediaTimelineListener` `position` and `duration` in seconds. Timeline updates are rare: count the position on yourself while playing.

Set Workshop `tags` with `update_project` too (Abstract, Nature, Relaxing, Sci-Fi, ...); unknown tags are rejected with the full list.

## Wallpaper-specific checks

- Motion is slow and calm unless the user asks otherwise.
- The left third, where desktop icons usually sit, stays calm and readable.
- A limited palette and soft gradients beat many saturated colors.
- Check both the darkest and brightest moments of an animation cycle; icons and their labels must stay readable in both.
- Something visibly moves within three seconds, and nothing solid moves.
- The wallpaper fits its Workshop category at first glance (see "What viewers judge").
