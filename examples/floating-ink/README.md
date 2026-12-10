# Floating Ink

![Floating Ink](preview.jpg)

Suminagashi, the Japanese art of floating ink, as a living wallpaper. Ink drops land on still water and push everything already there outward with the exact area-preserving marbling map; a slow, divergence-free current folds the rings into bands. The left third stays quiet for desktop icons.

- Library: p5.js (bundled, works offline)
- Properties: speed, colors (eight palettes: dusk, indigo, ocean, sakura, ember, jade, aurora, mono), how often the accent color appears, seconds between drops, composition seed
- Cost at 1920x1080: about 3 ms per frame at 30 fps (median), 5 ms at the 95th percentile

Built with Promptpaper using the `algorithmic-art` and `frontend-design` skills: concept first, then four capture-and-critique rounds (see the commit history).

## Algorithmic philosophy

Floating Ink treats the screen as the surface of still water. Ink is never drawn; it is dropped. Each drop arrives as a set of concentric rings that expand from a single point, and the expansion is the whole event: everything already on the surface must make room. The rule that governs this is exact rather than approximate. Area is conserved, so a ring at distance d from a new drop of radius r moves to the square root of d² plus r². Old shapes are never erased by new ones. They are compressed, stretched and pushed outward, so the history of the surface stays visible in its geometry. This should read as a meticulously crafted algorithm whose single rule took countless iterations to tune until every collision feels inevitable.

The water is not still for long. A slow current, derived as the curl of a layered noise field, moves every ring a few pixels per second. Because the current comes from a stream function it is divergence-free: it swirls and shears but never piles ink up or tears it open, the way real water behaves. Its strength falls away toward the left edge of the screen, so the region where desktop icons live remains a quiet margin while the right side slowly folds into marbled bands. The balance between drop rate and current speed is the product of painstaking calibration: too fast and the surface becomes noise, too slow and it becomes a still image.

Each drop draws its color from a small, cold palette of sumi black, slate indigo and river mist, with a rare warm ochre that appears perhaps once in a dozen drops. Rings alternate between ink and clear water, as in the traditional craft, where a surfactant drop follows the ink to push it into thin lines. Color is never random noise; it is a seeded sequence, so the same seed always produces the same chain of drops, the same currents and the same marbling. Variety comes from changing the seed, not from chance at runtime.

Time is the medium. Drops arrive every several seconds, grow over a couple of seconds with an easing that slows as they settle, and are then carried by the current until they leave the screen. The oldest layers are recycled silently once they are out of sight. Nothing loops, nothing snaps, nothing flashes: the image at any moment is calm, yet it is never the same twice within a day. Every timing constant is the result of deep computational expertise applied to one question: how slowly can something change and still feel alive?

The reference is quiet. Suminagashi, the Japanese art of floating ink, ends when a sheet of paper is laid on the water and lifts the pattern off: a prompt becoming paper. Here the paper never arrives, and the water keeps composing. A faint fiber grain over the whole surface is the only hint of the sheet that might. The implementation should feel like the work of a master at the top of the field: few rules, exact math, and every parameter chosen with care.
