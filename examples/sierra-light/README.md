# Sierra Light

![Sierra Light](preview.jpg)

Albert Bierstadt's 1868 view of the Sierra Nevada, alive: the clouds drift, three waterfalls run down the cliffs, the lake ripples and glints around the deer, the trees and the grass move in the wind and light streams through the clouds. The deer, the rocks and the mountains stay still, as they would.

> **Prompt:** *"Take this landscape painting and bring it to life: the clouds, the waterfalls, the lake, the trees. Keep the deer still."*

## The picture

Albert Bierstadt, *Among the Sierra Nevada, California*, 1868. Smithsonian American Art Museum. **Public domain**. [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Albert_Bierstadt_-_Among_the_Sierra_Nevada,_California_-_Google_Art_Project.jpg).

## How it was made

One `animate_image` call; the arguments are in [`example.json`](example.json) under `animate`. Every area is a polygon traced on the picture, in fractions of it, read off `inspect_media` with `grid: true`.

| What moves | Effect |
| --- | --- |
| The sky | `flow` to the right, slowly, above the mountains |
| Mist in the valley | `flow`, slower and rising a little |
| Three waterfalls | one `flow` straight down with three thin polygons |
| The lake | `water`, traced around the deer so they stand still in it |
| Trees on the right, grass in front | `sway`, rooted at the bottom |
| The painted light | `light_rays` from where it breaks through, `bloom` on the brightest parts |
| Air | sunlit `dust`, a slow `drift` zoom, a `vignette` |

Checked with a motion map: two frames half a second apart, subtracted. Only the sky, the mist, the waterfalls, the lake, the trees and the grass light up.

Cost at 1920x1080 in Edge on integrated graphics: 0.4 ms of CPU per frame; the effects themselves run on the GPU in three passes.

## As a scene

The `scene` section builds the painting with `create_scene_wallpaper`, in Wallpaper Engine's own format: `cloudmotion` on the sky, `waterflow` along the three falls and the drifting mist (each area with its own direction), `waterwaves` on the lake, `foliagesway` on the trees and on the grass below the deer, plus the `lightshafts` presets for sun shafts and dust. The values are gentle on purpose (`foliagesway` and the water effects square their strength), and every effect runs on a patch of the picture around its area, so six effects cost about what two cost on the whole picture. `godrays` and `bloom` looked good but halved the frame rate on integrated graphics, so the sun shafts are particles. About 13 fps on an Intel UHD at 1080p, in the range of popular Workshop scenes on the same machine.
