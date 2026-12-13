# What popular Workshop wallpapers do

A study of the most popular Wallpaper Engine Workshop wallpapers, made to give Promptpaper's design rules and automatic checks real numbers instead of taste. December 2026.

Subjects, styles and features per tag are in [categories.md](categories.md).

## Method

- **Sample.** 18 Workshop tags: Abstract, Animal, Anime, Cartoon, CGI, Cyberpunk, Fantasy, Game, Landscape, Medieval, Music, Nature, Pixel art, Relaxing, Retro, Sci-Fi, Technology and Vehicle. Each tag contributed its 200 most subscribed wallpapers and its 100 trending ones of the past year. Only wallpapers rated for everyone were included. That gives 5,400 entries, 5,253 of them unique.
- **Metadata.** Collected from the public Workshop browse pages: type (scene, video, web), resolution tag, subscriber count, title and description.
- **Previews.** Every item's animated preview was downloaded and measured. 2,232 of them are animated.
- **Motion measure.** Frames are shrunk to 160x90 by averaging. A cell counts as moving when its brightness changes by 18 or more between frames a few apart, in at least 15 percent of the pairs. The measure also records where on a 3x3 grid the frame moves. Previews whose whole frame changes (a camera move or a cut) are counted apart.
- **Limits.** Previews are short, often made to show the wallpaper off, so they lean towards more motion than the wallpaper has on a desktop. The project files themselves were not downloaded.

## Findings

**Resolution.** 4K is the norm. Among the most subscribed, 54 percent of Landscape and 46 percent of Nature wallpapers are 3840x2160; among those trending this year, 68 and 66 percent. Pixel art is the exception: it scales up from small art.

**Type.** Scenes dominate everywhere except Music and Technology:

| Tag (most subscribed) | Scene | Video | Web |
| --- | --- | --- | --- |
| Landscape | 80% | 17% | 3% |
| Fantasy | 84% | 15% | 1% |
| Relaxing | 73% | 17% | 9% |
| Anime | 55% | 38% | 7% |
| Music | 52% | 33% | 15% |
| Abstract | 59% | 11% | 29% |

**What people put in them** (share of titles and descriptions that mention it):

- **Music reactivity:** 14 percent of Landscape, 27 percent of Relaxing and Abstract, 39 percent of Music.
- **A clock:** 10 to 15 percent in most tags, 29 percent in Technology.
- **Rain, lo-fi rooms and night scenes:** they lead Relaxing.
- **Stars and space:** 48 percent of Sci-Fi.

**How much moves.** This is the share of the frame that visibly moves, among animated previews without a camera move:

| Tag | 25th percentile | Median | 75th percentile | Center still | Left third calm |
| --- | --- | --- | --- | --- | --- |
| Landscape | 0.2% | 1.4% | 4.9% | 82% | 79% |
| Relaxing | 0.3% | 2.1% | 7.8% | 73% | 77% |
| Fantasy | 0.5% | 3.2% | 18% | 68% | 65% |
| Nature | 0.5% | 4.4% | 20% | 59% | 61% |
| Cyberpunk | 1.0% | 4.7% | 13% | 64% | 68% |
| Pixel art | 3.4% | 9.4% | 19% | 43% | 48% |
| Anime | 5.3% | 15% | 39% | 34% | 36% |
| Music | 5.4% | 16% | 31% | 31% | 38% |
| Abstract | 1.9% | 15% | 35% | 36% | 39% |

Scenic wallpapers move little: a few percent of the frame. That few percent is light, water, weather and particles, while the subject in the middle and the left third with the desktop icons stay calm. Character art, music and abstract wallpapers move far more, mostly as video or visualizers. Among the most subscribed, the top 50 move about as much as the rest in every tag except Anime.

## What Promptpaper does with it

- **Motion check.** `capture_wallpaper` with `motion: true` measures visible motion the same way and compares it with these ranges (`capture.JudgeMotion`). It says when effects are too faint to notice, when a picture is as busy as a music wallpaper, and when the left third moves more than the rest.
- **Resolution warnings.** `inspect_media` and `animate_image` warn when a picture is smaller than a 1080p screen. The guide asks for pictures 3840 pixels wide or more.
- **New effects.** The three most common features the effect engine lacked are now built in: `glass_rain` (a rainy window), `visualizer` (bars that follow the music) and `clock`.
- **Example checks.** The end-to-end test fails an animated example that moves visibly over a quarter of the frame.
