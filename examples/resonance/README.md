# Resonance

![Resonance while music plays](preview.jpg)

A low sun over still water. When music plays, every bass hit drops a ripple at the sun's reflection; the mids widen the reflection and the highs make it glint. In silence the water stays almost still and a single slow ripple arrives now and then, so the wallpaper never looks broken when nothing is playing.

- No library: plain Canvas 2D
- Audio reactive: `update_project` with `audio_reactive: true` (Wallpaper Engine sends no sound without it)
- Properties: sun color, sound sensitivity, water speed, ripples in silence
- Respects the user's FPS limit and caps its internal resolution at 1920 wide
- Cost at 1920x1080: 0.5 ms per frame (median), 0.8 ms at the 95th percentile, measured in Edge with a synthetic track

## How it works

- Everything that does not move (sky, sun, haze, the calm left side, grain) is painted once into an offscreen canvas. Each frame copies it and draws only the swells, the rings and about 70 glints.
- The audio listener reduces Wallpaper Engine's 128 bins to three bands. They are smoothed with a time-based filter, so the picture follows the music without flickering at 30 fps.
- A ring is born when a fast bass envelope jumps above a slow one (an onset), not whenever the bass is loud. That is why held notes do not flood the water.
- A ring catches the light only where it crosses the sun's path, as real ripples do, and the glints it passes through brighten for a moment. The rest of the ring is a faint line in the water.

Built with Promptpaper in three capture-and-critique rounds. Round one drew the reflection as a barcode and the ring as a flat ellipse; round two broke the glints apart and lit the rings only near the sun's path; round three moved the haze off the water.
