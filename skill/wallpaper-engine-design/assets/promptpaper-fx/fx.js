// Promptpaper FX (MIT). Generated: catalog followed by the engine.
window.PromptpaperFXCatalog = {"effects":{"drift":{"title":"Slow zoom","summary":"The camera slowly zooms in and out around the focus point.","z":0,"max":1,"options":{"zoom":{"type":"number","default":0.06,"min":0,"max":0.3,"help":"how far it zooms, 0.06 = 6 percent"},"period":{"type":"number","default":60,"min":10,"max":600,"help":"seconds for one zoom in and out"},"amount":{"type":"number","default":1,"min":0,"max":2}}},"parallax":{"title":"Mouse parallax","summary":"The picture and layers shift a little with the mouse; layers with more depth move more. Its switch starts off, so the whole picture shows until the user turns it on.","off":true,"z":0,"max":1,"options":{"strength":{"type":"number","default":0.015,"min":0,"max":0.06,"help":"fraction of the screen width the image may move"},"amount":{"type":"number","default":1,"min":0,"max":2}}},"flow":{"title":"Flow","summary":"Makes part of the picture flow in place, like a cinemagraph: clouds drifting, waterfalls and rivers running, smoke and steam rising, a cape or hair streaming. Draw the area tightly around the thing that moves.","z":0,"max":4,"options":{"area":{"type":"area","default":[0,0,1,0.45],"help":"what flows; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"angle":{"type":"number","default":0,"min":-180,"max":180,"help":"direction in degrees: 0 right, 90 down (waterfalls), 180 left, -90 up (smoke, steam)"},"speed":{"type":"number","default":1,"min":0.05,"max":6,"help":"0.15 slow clouds, 1 river, 3 waterfall"},"amount":{"type":"number","default":1,"min":0,"max":1},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"sway":{"title":"Sway","summary":"Moves part of the picture gently as if in wind: tree crowns, grass, reeds, hair, cloth, flags. The anchor side stays still (bottom for trees and grass, top for hanging hair or banners).","z":0,"max":2,"options":{"area":{"type":"area","default":[0,0.4,1,1],"help":"what sways; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":3},"speed":{"type":"number","default":1,"min":0.1,"max":4},"anchor":{"type":"choice","default":"bottom","choices":["bottom","top","left","right"],"help":"the side that stays fixed"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"water":{"title":"Water","summary":"Ripples on water (lakes, seas, rivers, puddles) with glints of light; with reflect it mirrors what is above the waterline, so stars, the moon and lights shine in the water. Draw the area on the water only, not on boats, people or animals standing in it.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0.7,1,1],"help":"the water; its top is the waterline; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":4,"help":"ripple strength"},"speed":{"type":"number","default":1,"min":0.1,"max":4},"scale":{"type":"number","default":1,"min":0.3,"max":3,"help":"wave length"},"reflect":{"type":"bool","default":false,"help":"mirror the picture above the waterline into the water; use it when the water does not already show a reflection (pixel art, flat colors)"},"mirror":{"type":"number","default":0.7,"min":0,"max":1,"help":"strength of that reflection"},"glints":{"type":"number","default":0.5,"min":0,"max":3,"help":"sparkles of light on the waves"},"color":{"type":"color","default":"#ffffff","help":"color of the glints"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.015,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"stars":{"title":"Stars","summary":"Twinkling stars and shooting stars in the sky area. They only show where the picture is dark, and in the water when water reflects.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0,1,0.45],"help":"the sky; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":4,"help":"density"},"size":{"type":"number","default":1,"min":0.3,"max":3},"twinkle":{"type":"number","default":1,"min":0,"max":2},"shooting":{"type":"number","default":2,"min":0,"max":30,"help":"shooting stars per minute; 0 = none"},"trail":{"type":"number","default":1,"min":0.3,"max":3,"help":"length of a shooting star"},"color":{"type":"color","default":"#ffffff"},"audio":{"type":"number","default":0,"min":0,"max":2,"help":"how much it pulses with music (Wallpaper Engine's audio); 0 = not at all"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.03,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"lights":{"title":"Lights","summary":"Glowing lights at points of the picture: windows, lanterns, torches, candles, eyes, magic, a moon halo. flicker for fire, pulse for magic, blink for windows going on and off.","z":0,"max":2,"options":{"points":{"type":"points","default":[[0.5,0.5]],"help":"list of [x, y] or [x, y, size] in fractions of the picture"},"mode":{"type":"choice","default":"flicker","choices":["flicker","pulse","blink","neon","steady"],"help":"flicker like fire, pulse like magic, blink like windows that go on and off, neon like a sign that buzzes and now and then drops out, steady"},"color":{"type":"color","default":"#ffc56b"},"size":{"type":"number","default":1,"min":0.1,"max":10,"help":"radius, 1 = 3 percent of the picture height"},"amount":{"type":"number","default":1,"min":0,"max":3},"speed":{"type":"number","default":1,"min":0.1,"max":4},"audio":{"type":"number","default":0,"min":0,"max":2,"help":"how much it pulses with music (Wallpaper Engine's audio); 0 = not at all"}}},"light_rays":{"title":"Light rays","summary":"Volumetric light: beams stream from the bright parts of the picture around a light source (sun behind clouds or trees, the moon, a window), slowly shifting. Put x and y on the light source.","z":0,"max":1,"options":{"x":{"type":"number","default":0.75,"min":-0.5,"max":1.5,"help":"the light source, fraction of the picture width"},"y":{"type":"number","default":0.1,"min":-0.5,"max":1.5,"help":"the light source, fraction of the picture height"},"amount":{"type":"number","default":0.8,"min":0,"max":3},"threshold":{"type":"number","default":0.55,"min":0,"max":0.95,"help":"how bright a part must be to give rays; lower gives more"},"length":{"type":"number","default":0.6,"min":0.1,"max":1,"help":"how far the rays reach, 1 = all the way from the source"},"color":{"type":"color","default":"#fff1c9"},"audio":{"type":"number","default":0,"min":0,"max":2,"help":"how much it pulses with music (Wallpaper Engine's audio); 0 = not at all"}}},"bloom":{"title":"Bloom","summary":"A soft glow around the brightest parts (lamps, the moon, magic, neon), gently breathing.","z":0,"max":1,"options":{"amount":{"type":"number","default":0.6,"min":0,"max":3},"threshold":{"type":"number","default":0.6,"min":0,"max":0.95,"help":"how bright a part must be to glow"},"radius":{"type":"number","default":1,"min":0.2,"max":4},"breathe":{"type":"number","default":0.3,"min":0,"max":1},"audio":{"type":"number","default":0,"min":0,"max":2,"help":"how much it pulses with music (Wallpaper Engine's audio); 0 = not at all"}}},"haze":{"title":"Heat haze","summary":"The air shimmers over fire, deserts, hot roads, engines or magic.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0.5,1,1],"help":"where the air is hot; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":3},"speed":{"type":"number","default":1,"min":0.1,"max":4},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.03,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"aurora":{"title":"Aurora","summary":"Northern lights. mode add draws new curtains in a dark sky; mode animate brings an aurora already in the picture to life: its curtains wave and light runs along the rays. Draw the area around the aurora, not over mountains or trees.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0,1,0.45],"help":"the sky; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":3},"speed":{"type":"number","default":1,"min":0.1,"max":4},"color":{"type":"color","default":"#5cffb0","help":"lower edge"},"color2":{"type":"color","default":"#a070ff","help":"upper part"},"mode":{"type":"choice","default":"add","choices":["add","animate"],"help":"add: draw an aurora; animate: move the one in the picture (color and color2 are not used)"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.05,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"breathe":{"title":"Breathe","summary":"A sleeping animal or resting person breathes: the area swells slowly away from the side it rests on and settles again. Trace the body, not the ground under it; up to four bodies as a list of polygons, each swelling on its own.","z":0,"max":1,"options":{"area":{"type":"area","default":[0.3,0.3,0.7,0.8],"help":"the body; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":3},"rate":{"type":"number","default":18,"min":4,"max":40,"help":"breaths per minute: about 12 for a resting person, 20 to 30 for a sleeping cat or dog"},"anchor":{"type":"choice","default":"bottom","choices":["bottom","top","left","right"],"help":"the side the body rests on, which stays still"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"cloud_shadows":{"title":"Cloud shadows","summary":"Shadows of passing clouds slide over the land.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0.45,1,1],"help":"the land; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":0.8,"min":0,"max":2},"speed":{"type":"number","default":1,"min":0.1,"max":4},"scale":{"type":"number","default":1,"min":0.3,"max":3},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.05,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"lightning":{"title":"Lightning","summary":"A storm: the whole picture flashes now and then.","z":0,"max":1,"options":{"every":{"type":"number","default":12,"min":2,"max":120,"help":"average seconds between strikes"},"amount":{"type":"number","default":1,"min":0,"max":3},"color":{"type":"color","default":"#dfe8ff"}}},"daylight":{"title":"Day and night","summary":"The picture follows the time of day on the computer: a cool dawn, plain day, a golden hour before sunset, a violet dusk and a dark blue night. At night lights glow brighter and stars come out; by day they fade.","z":40,"max":1,"options":{"amount":{"type":"number","default":1,"min":0,"max":1.5},"sunrise":{"type":"number","default":6.5,"min":3,"max":10,"help":"hour of sunrise, 6.5 = 6:30"},"sunset":{"type":"number","default":19,"min":15,"max":23,"help":"hour of sunset"},"night":{"type":"number","default":0.8,"min":0,"max":1,"help":"how dark the night gets"},"cycle":{"type":"number","default":0,"min":0,"max":120,"help":"minutes for a whole day instead of the clock; 0 follows the real time"},"base":{"type":"choice","default":"day","choices":["day","night","dusk"],"help":"the light the picture already shows: a night photo is not darkened further at night but brightened by day"}}},"crt":{"title":"Old screen","summary":"The picture as on an old tube screen or VHS tape: scanlines, color fringes, a slow rolling band, a faint flicker and now and then a glitch that tears a few lines sideways.","z":96,"max":1,"options":{"amount":{"type":"number","default":0.6,"min":0,"max":1.5},"scanlines":{"type":"number","default":0.5,"min":0,"max":1},"fringe":{"type":"number","default":0.5,"min":0,"max":2,"help":"red and blue pulled apart at the edges"},"glitches":{"type":"number","default":3,"min":0,"max":30,"help":"glitches per minute"}}},"glass_rain":{"title":"Rain on glass","summary":"The screen becomes a rainy window: drops sit on the glass and run down, each one a tiny lens that shows the picture sharp and upside down, with the glass between them misted. Whole screen; pairs well with rain, a dim city or a cosy interior.","z":0,"max":1,"options":{"amount":{"type":"number","default":1,"min":0,"max":2},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.4,"max":2.5,"help":"drop size"},"mist":{"type":"number","default":0.6,"min":0,"max":2,"help":"how blurred the picture is between the drops; 0 = clear glass"}}},"fog":{"title":"Fog","summary":"Layers of soft fog drifting sideways through an area.","z":50,"options":{"amount":{"type":"number","default":0.6,"min":0,"max":2},"speed":{"type":"number","default":1,"min":0.1,"max":4},"scale":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#d7dee2"},"area":{"type":"area","default":[0,0.45,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"}}},"snow":{"title":"Snow","summary":"Snowflakes at several depths, swaying in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.2,"min":-2,"max":2},"color":{"type":"color","default":"#ffffff"},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"}}},"rain":{"title":"Rain","summary":"Slanted rain streaks at three depths.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3,"help":"streak length"},"angle":{"type":"number","default":0.12,"min":-0.8,"max":0.8,"help":"slant, negative leans the other way"},"color":{"type":"color","default":"#c3d0dc"},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"}}},"petals":{"title":"Petals","summary":"Cherry blossom petals tumbling down in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.4,"min":-2,"max":2},"color":{"type":"color","default":"#f6c4cf"},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"}}},"leaves":{"title":"Autumn leaves","summary":"Red, orange and yellow leaves tumbling down in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.6,"min":-2,"max":2},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"}}},"fireflies":{"title":"Fireflies","summary":"Glowing points wandering and blinking, for night scenes and fantasy.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#f4e27c"},"area":{"type":"area","default":[0,0.45,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"}}},"embers":{"title":"Embers","summary":"Sparks rising and flickering out, for fires, forges and battle scenes.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#ff8a3d"},"area":{"type":"area","default":[0,0.3,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"}}},"dust":{"title":"Dust motes","summary":"Tiny specks of light floating slowly, for sunbeams and quiet interiors.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#fff2d0"},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"}}},"now_playing":{"title":"Now playing","summary":"The song playing on the computer (Spotify, a browser, any player Windows knows): cover, title, artist and a progress bar, fading away when the music stops.","z":86,"max":1,"user":["cover"],"options":{"amount":{"type":"number","default":0.9,"min":0,"max":1,"help":"opacity"},"x":{"type":"number","default":0.04,"min":0,"max":1,"help":"anchor point, fraction of the screen width"},"y":{"type":"number","default":0.86,"min":0,"max":1,"help":"middle of the block, fraction of the screen height"},"align":{"type":"choice","default":"left","choices":["left","center","right"],"help":"which side of the block sits on x"},"size":{"type":"number","default":1,"min":0.4,"max":3,"help":"1 = the cover is 8 percent of the screen height"},"cover":{"type":"bool","default":true,"label":"album cover"},"progress":{"type":"bool","default":true,"help":"a thin bar with how far the song is, when the player tells"},"color":{"type":"color","default":"","help":"text color; empty is white, with the progress bar in the cover's main color"},"font":{"type":"choice","default":"regular","choices":["light","regular","bold","serif","mono","pixel"]},"shadow":{"type":"number","default":0.5,"min":0,"max":1}}},"visualizer":{"title":"Music visualizer","summary":"Bars that dance to the music playing on the computer (Wallpaper Engine's audio): a row of bars, a ring around a point, or a line. With no music they rest as a thin line of dots. Place it where the picture is calm, often along the bottom or around a moon or sun.","z":84,"max":2,"audio":true,"options":{"style":{"type":"choice","default":"bars","choices":["bars","circle","line"],"help":"bars: a row standing on y; circle: a ring of bars around (x, y); line: a glowing curve"},"x":{"type":"number","default":0.5,"min":0,"max":1,"help":"center, fraction of the screen width"},"y":{"type":"number","default":0.92,"min":0,"max":1,"help":"the line the bars stand on, or the ring's center, fraction of the screen height"},"width":{"type":"number","default":0.5,"min":0.05,"max":1,"help":"fraction of the screen width; for circle the ring's diameter"},"height":{"type":"number","default":0.12,"min":0.02,"max":0.5,"help":"tallest bar, fraction of the screen height"},"count":{"type":"number","default":48,"min":8,"max":128,"help":"number of bars"},"color":{"type":"color","default":"#ffffff"},"amount":{"type":"number","default":0.85,"min":0,"max":1,"help":"opacity"}}},"sound":{"title":"Ambient sound","summary":"Sound that fits the picture, made live and never repeating: rain, a storm (thunder follows the lightning effect), wind, waves, a stream or waterfall, a forest with birds, a night with crickets, a crackling fire, a distant city, a deep space hum. Or the user's own sound file, looped. Wallpaper Engine has no volume control for web wallpapers; this effect's volume slider is the only one.","z":0,"max":3,"options":{"amount":{"type":"number","default":0.35,"min":0,"max":1,"label":"volume","help":"volume"},"kind":{"type":"choice","default":"rain","choices":["rain","storm","wind","waves","stream","forest","night","fire","city","space","file"],"help":"file plays the file option"},"file":{"type":"file","default":"","help":"with kind file: a sound file (mp3, ogg, wav, flac, m4a) as absolute path or URL; it is copied into the project and looped"},"intensity":{"type":"number","default":0.5,"min":0,"max":1,"help":"light rain to downpour, breeze to gale, calm sea to surf"}}},"clock":{"title":"Clock","summary":"The time, and the date below it, over the picture: thin and calm by default, a pixel font for pixel art. The user can switch the date, seconds and the 12-hour format in Wallpaper Engine.","z":85,"max":1,"user":["date","seconds","twelve_hour"],"options":{"amount":{"type":"number","default":0.9,"min":0,"max":1,"help":"opacity"},"x":{"type":"number","default":0.5,"min":0,"max":1,"help":"center of the text, fraction of the screen width"},"y":{"type":"number","default":0.38,"min":0,"max":1,"help":"middle of the time, fraction of the screen height; keep it off faces and the subject"},"size":{"type":"number","default":1,"min":0.3,"max":4,"help":"1 = the time is 11 percent of the screen height"},"color":{"type":"color","default":"#ffffff"},"font":{"type":"choice","default":"light","choices":["light","regular","bold","serif","mono","pixel"],"help":"pixel draws crisp square pixels, for pixel art"},"date":{"type":"bool","default":true,"label":"date","help":"weekday and date below the time, in the user's language"},"seconds":{"type":"bool","default":false,"label":"seconds"},"twelve_hour":{"type":"bool","default":false,"label":"12-hour"},"shadow":{"type":"number","default":0.5,"min":0,"max":1,"help":"soft shadow so it reads on any picture"}}},"tint":{"title":"Color grade","summary":"A soft color wash over everything, optionally breathing slowly.","z":80,"options":{"color":{"type":"color","default":"#ffb36b"},"amount":{"type":"number","default":0.15,"min":0,"max":1},"breathe":{"type":"number","default":0,"min":0,"max":1,"help":"how much the strength rises and falls over about 40 seconds"}}},"vignette":{"title":"Vignette","summary":"Darker edges, plus an optional darker left side so desktop icons stay readable.","z":90,"options":{"amount":{"type":"number","default":0.45,"min":0,"max":1},"left":{"type":"number","default":0.2,"min":0,"max":1,"help":"extra darkening of the left third"}}}},"layer":{"summary":"A picture placed over the background, usually a PNG with transparency (a character, a cloud, an airship, a lantern). It can move and play frames.","options":{"x":{"type":"number","default":0.5,"min":-0.5,"max":1.5,"help":"center, fraction of the picture width"},"y":{"type":"number","default":0.5,"min":-0.5,"max":1.5,"help":"center, fraction of the picture height"},"width":{"type":"number","default":0.3,"min":0.01,"max":3,"help":"fraction of the picture width; height follows the picture"},"motion":{"type":"choice","default":"none","choices":["none","bob","float","sway","drift","patrol"],"help":"bob: up and down; float: bob plus a little sideways; sway: rocks around its bottom; drift: crosses the screen and wraps around; patrol: flies back and forth over range, turning around"},"speed":{"type":"number","default":1,"min":-5,"max":5,"help":"negative drifts to the left"},"range":{"type":"number","default":0.02,"min":0,"max":0.5,"help":"size of the motion, fraction of the picture (for patrol: how far it goes each way)"},"depth":{"type":"number","default":0.3,"min":0,"max":1,"help":"how much more than the background it follows the mouse"},"opacity":{"type":"number","default":1,"min":0,"max":1},"flip":{"type":"bool","default":false,"help":"mirror horizontally"},"z":{"type":"number","default":40,"min":0,"max":100,"help":"drawing order among particles and layers: layers 40, fog 50, particles 60, tint 80, vignette 90; the picture and its picture effects are always below"},"frames":{"type":"number","default":1,"min":1,"max":64,"help":"the picture is a horizontal strip of this many animation frames (a turning propeller, a flickering torch)"},"fps":{"type":"number","default":10,"min":1,"max":60,"help":"frames per second of that animation"}}}};
// Promptpaper FX: animates a still picture for Wallpaper Engine.
// WebGL moves the picture itself (flowing clouds and waterfalls, swaying
// trees, water with reflections, stars, lights, light rays); a Canvas 2D on
// top draws particles, fog and picture layers. No dependencies. Usage:
//
//   <script src="lib/promptpaper-fx/fx.js"></script>
//   <script>PromptpaperFX.start({ image: 'assets/photo.jpg', effects: [{ type: 'snow' }] });</script>
//
// The effect catalog (names, options, defaults) is prepended to this file as
// window.PromptpaperFXCatalog when Promptpaper copies it into a project.
(function () {
  'use strict';

  var CATALOG = window.PromptpaperFXCatalog || { effects: {}, layer: { options: {} } };
  var TAU = Math.PI * 2;
  var REF_AREA = 1920 * 1080;

  // ---- helpers -------------------------------------------------------------

  // a number from a string, for seeds that differ per effect id
  function hashString(str) {
    var h = 2166136261;
    for (var i = 0; i < str.length; i++) h = Math.imul(h ^ str.charCodeAt(i), 16777619);
    return h >>> 0;
  }

  function mulberry32(a) {
    return function () {
      a = (a + 0x6d2b79f5) | 0;
      var t = Math.imul(a ^ (a >>> 15), 1 | a);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  function clamp(v, lo, hi) { return v < lo ? lo : v > hi ? hi : v; }

  // '#rgb', '#rrggbb' or Wallpaper Engine's 'r g b' with floats from 0 to 1.
  function parseColor(c) {
    if (Array.isArray(c)) return c;
    c = String(c || '#ffffff').trim();
    if (c.charAt(0) === '#') {
      if (c.length === 4) c = '#' + c[1] + c[1] + c[2] + c[2] + c[3] + c[3];
      var n = parseInt(c.slice(1), 16);
      return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
    }
    var p = c.split(/\s+/).map(Number);
    return [Math.round(p[0] * 255), Math.round(p[1] * 255), Math.round(p[2] * 255)];
  }

  function rgba(rgb, a) { return 'rgba(' + rgb[0] + ',' + rgb[1] + ',' + rgb[2] + ',' + a + ')'; }

  function defaultsFor(options) {
    var out = {};
    for (var k in options) out[k] = options[k]['default'];
    return out;
  }

  function withDefaults(spec, options) {
    var out = defaultsFor(options || {});
    for (var k in spec) if (spec[k] !== undefined && spec[k] !== null) out[k] = spec[k];
    return out;
  }

  function canvas(w, h) {
    var c = document.createElement('canvas');
    c.width = Math.max(1, Math.round(w));
    c.height = Math.max(1, Math.round(h));
    return c;
  }

  // A soft round glow, drawn once and stamped many times.
  var glowCache = {};
  function glowSprite(rgb, hard) {
    var key = rgb.join(',') + (hard ? 'h' : 's');
    if (glowCache[key]) return glowCache[key];
    var c = canvas(64, 64), g = c.getContext('2d');
    var grad = g.createRadialGradient(32, 32, 0, 32, 32, 32);
    if (hard) {
      grad.addColorStop(0, rgba(rgb, 1));
      grad.addColorStop(0.45, rgba(rgb, 0.9));
      grad.addColorStop(1, rgba(rgb, 0));
    } else {
      grad.addColorStop(0, rgba([255, 255, 255], 1));
      grad.addColorStop(0.12, rgba(rgb, 0.9));
      grad.addColorStop(0.4, rgba(rgb, 0.25));
      grad.addColorStop(1, rgba(rgb, 0));
    }
    g.fillStyle = grad;
    g.fillRect(0, 0, 64, 64);
    glowCache[key] = c;
    return c;
  }

  function petalSprite(rgb) {
    var c = canvas(48, 48), g = c.getContext('2d');
    g.translate(24, 24);
    var grad = g.createLinearGradient(0, -20, 0, 20);
    grad.addColorStop(0, rgba([Math.min(255, rgb[0] + 20), Math.min(255, rgb[1] + 25), Math.min(255, rgb[2] + 25)], 1));
    grad.addColorStop(1, rgba([Math.round(rgb[0] * 0.9), Math.round(rgb[1] * 0.78), Math.round(rgb[2] * 0.82)], 1));
    g.fillStyle = grad;
    g.beginPath();
    g.moveTo(0, 20);
    g.bezierCurveTo(-16, 8, -15, -12, -5, -19);
    g.lineTo(0, -14); // the notch at the tip of a cherry petal
    g.lineTo(5, -19);
    g.bezierCurveTo(15, -12, 16, 8, 0, 20);
    g.fill();
    return c;
  }

  function leafSprite(rgb) {
    var c = canvas(48, 48), g = c.getContext('2d');
    g.translate(24, 24);
    g.fillStyle = rgba(rgb, 1);
    g.beginPath();
    g.moveTo(0, -21);
    g.bezierCurveTo(13, -12, 12, 10, 0, 21);
    g.bezierCurveTo(-12, 10, -13, -12, 0, -21);
    g.fill();
    g.strokeStyle = rgba([Math.round(rgb[0] * 0.6), Math.round(rgb[1] * 0.55), Math.round(rgb[2] * 0.5)], 0.8);
    g.lineWidth = 1.4;
    g.beginPath();
    g.moveTo(0, -18);
    g.lineTo(0, 22);
    g.stroke();
    return c;
  }

  // Value noise that tiles horizontally, for fog textures.
  function tiledNoise(w, h, cellsX, cellsY, rnd) {
    var grid = [];
    for (var i = 0; i < cellsX * (cellsY + 1); i++) grid.push(rnd());
    function at(x, y) { return grid[(y % (cellsY + 1)) * cellsX + (x % cellsX)]; }
    return function (px, py) {
      var x = (px / w) * cellsX, y = (py / h) * cellsY;
      var ix = Math.floor(x), iy = Math.floor(y), fx = x - ix, fy = y - iy;
      var u = fx * fx * (3 - 2 * fx), v = fy * fy * (3 - 2 * fy);
      var a = at(ix, iy), b = at(ix + 1, iy), c = at(ix, iy + 1), d = at(ix + 1, iy + 1);
      return a + (b - a) * u + (c - a) * v + (a - b - c + d) * u * v;
    };
  }

  // ---- effects -------------------------------------------------------------
  // Each factory gets (options, engine) and returns an object with optional
  // resize(), update(dt, t) and draw(ctx, t). Particle effects rebuild their
  // particles in resize() and when the amount changes.

  // Areas are fractions of the picture: a rectangle [left, top, right,
  // bottom], one polygon [[x, y], ...] or a list of polygons. Particles live
  // in the bounding box, where it lies on the screen.
  function polygons(area) {
    if (!area || !area.length) return [[[0, 0], [1, 0], [1, 1], [0, 1]]];
    if (typeof area[0] === 'number') return [[[area[0], area[1]], [area[2], area[1]], [area[2], area[3]], [area[0], area[3]]]];
    return typeof area[0][0] === 'number' ? [area] : area;
  }

  function bbox(area) {
    var b = [Infinity, Infinity, -Infinity, -Infinity];
    polygons(area).forEach(function (poly) {
      poly.forEach(function (pt) {
        b[0] = Math.min(b[0], pt[0]); b[1] = Math.min(b[1], pt[1]);
        b[2] = Math.max(b[2], pt[0]); b[3] = Math.max(b[3], pt[1]);
      });
    });
    return b;
  }

  // Overlays spread over the bounding box of their area and are masked by the
  // area itself, so fog traced around a deer never covers the deer and nothing
  // drifts out of its rectangle. The mask is built once per screen size with a
  // soft edge (hard in pixel art); edges on the picture's border are pushed
  // out so the overlay does not fade at the screen edge.
  function needsMask(area) {
    if (!area || !area.length) return false;
    if (typeof area[0] !== 'number') return true;
    return area[0] > 0 || area[1] > 0 || area[2] < 1 || area[3] < 1;
  }

  function drawMasked(f, ctx, t, E) {
    var m = f.mask;
    if (!m || m.w !== E.W || m.h !== E.H) {
      m = f.mask = { w: E.W, h: E.H, shape: canvas(E.W, E.H), layer: canvas(E.W, E.H) };
      var V = E.rest, c = m.shape.getContext('2d');
      var soft = E.pixelated ? 0 : Math.max(2, Math.min(V.w, V.h) * (f.o.feather || 0.012));
      if (soft) c.filter = 'blur(' + soft.toFixed(1) + 'px)';
      c.fillStyle = '#fff';
      c.beginPath();
      polygons(f.o.area).forEach(function (poly) {
        poly.forEach(function (pt, i) {
          var x = V.x + pt[0] * V.w, y = V.y + pt[1] * V.h, out = soft * 3 + 2;
          if (pt[0] <= 0) x -= out; else if (pt[0] >= 1) x += out;
          if (pt[1] <= 0) y -= out; else if (pt[1] >= 1) y += out;
          if (i) c.lineTo(x, y); else c.moveTo(x, y);
        });
        c.closePath();
      });
      c.fill();
      m.ctx = m.layer.getContext('2d');
    }
    var l = m.ctx;
    l.clearRect(0, 0, E.W, E.H);
    l.imageSmoothingEnabled = ctx.imageSmoothingEnabled;
    f.draw(l, t, E);
    l.globalCompositeOperation = 'destination-in';
    l.drawImage(m.shape, 0, 0);
    l.globalCompositeOperation = 'source-over';
    ctx.drawImage(m.layer, 0, 0);
  }

  function areaPx(o, E) {
    var a = bbox(o.area), V = E.rest;
    var x0 = Math.max(0, V.x + a[0] * V.w), y0 = Math.max(0, V.y + a[1] * V.h);
    var x1 = Math.min(E.W, V.x + a[2] * V.w), y1 = Math.min(E.H, V.y + a[3] * V.h);
    return { x: x0, y: y0, w: Math.max(1, x1 - x0), h: Math.max(1, y1 - y0) };
  }

  function countFor(base, o, A, E) {
    var frac = (A.w * A.h) / (E.W * E.H || 1);
    var screen = (E.W * E.H) / REF_AREA;
    return Math.round(base * o.amount * Math.max(0.15, frac) * Math.max(0.35, screen));
  }

  // Shared shape of the falling effects (snow, rain, petals, leaves).
  function falling(o, E, base, spawn, step, draw) {
    var parts = [], A, rnd = mulberry32(E.seed + base);
    var fx = {
      // keep: only add or remove particles (an amount slider moving);
      // otherwise start over (the screen changed size)
      resize: function (keep) {
        A = areaPx(o, E);
        var n = countFor(base, o, A, E);
        if (!keep || parts.length > n) parts.length = keep ? n : 0;
        while (parts.length < n) {
          var p = spawn(rnd, A);
          p.y = A.y + rnd() * A.h; // start already spread over the area
          parts.push(p);
        }
      },
      update: function (dt, t) {
        for (var i = 0; i < parts.length; i++) {
          var p = parts[i];
          step(p, dt, t, A);
          var m = p.r * 2 + 4;
          if (p.y - m > A.y + A.h) { var q = spawn(rnd, A); q.y = A.y - m; parts[i] = q; continue; }
          if (p.x < A.x - m) p.x += A.w + 2 * m;
          else if (p.x > A.x + A.w + m) p.x -= A.w + 2 * m;
        }
      },
      draw: function (ctx, t) { draw(ctx, parts, t, A); },
      setAmount: function (v) { o.amount = v; fx.resize(true); },
    };
    return fx;
  }

  var EFFECTS = {};

  // Screen pixels per picture texel when the picture is pixel art, else 0.
  // Overlays then draw square texels on the picture's own grid, so a snow
  // flake or a firefly looks like part of the art.
  function texel(E) {
    if (!E.pixelated || !E.imageReady) return 0;
    return E.view.w / Math.max(1, (E.crop[2] - E.crop[0]) * E.image.naturalWidth / E.pixelSize);
  }

  // How many image pixels one pixel of the art covers: pixel art is often
  // saved scaled up (4x, 8x) so it stays crisp. Color changes in sampled
  // rows and columns all fall on multiples of that size; a photo or a JPEG
  // gives 1.
  function detectPixelSize(img) {
    var w = img.naturalWidth, h = img.naturalHeight, n = 24, rows, cols;
    try {
      var c = canvas(w, n), g = c.getContext('2d', { willReadFrequently: true });
      var c2 = canvas(n, h), g2 = c2.getContext('2d', { willReadFrequently: true });
      g.imageSmoothingEnabled = g2.imageSmoothingEnabled = false;
      for (var i = 0; i < n; i++) {
        g.drawImage(img, 0, Math.floor((i + 0.5) * h / n), w, 1, 0, i, w, 1);
        g2.drawImage(img, Math.floor((i + 0.5) * w / n), 0, 1, h, i, 0, 1, h);
      }
      rows = g.getImageData(0, 0, w, n).data; cols = g2.getImageData(0, 0, n, h).data;
    } catch (err) { return 1; }
    function differs(d, a, b) { return d[a] !== d[b] || d[a + 1] !== d[b + 1] || d[a + 2] !== d[b + 2] || d[a + 3] !== d[b + 3]; }
    var xs = [], ys = [], k, x, y;
    for (k = 0; k < n; k++) {
      for (x = 1; x < w; x++) if (differs(rows, (k * w + x) * 4, (k * w + x - 1) * 4)) xs.push(x);
      for (y = 1; y < h; y++) if (differs(cols, (y * n + k) * 4, ((y - 1) * n + k) * 4)) ys.push(y);
    }
    if (xs.length + ys.length < 20) return 1;
    for (var N = 32; N >= 2; N--) {
      if (w % N || h % N) continue;
      var bad = 0;
      for (k = 0; k < xs.length; k++) if (xs[k] % N) bad++;
      for (k = 0; k < ys.length; k++) if (ys[k] % N) bad++;
      if (bad <= (xs.length + ys.length) * 0.002) return N;
    }
    return 1;
  }
  function texelRect(ctx, E, tx, x, y, w, h) {
    var V = E.view;
    ctx.fillRect(V.x + Math.floor((x - V.x) / tx) * tx, V.y + Math.floor((y - V.y) / tx) * tx, w * tx, h * tx);
  }
  // pixel art fades in steps, not smoothly
  function stepped(a) { return Math.ceil(clamp(a, 0, 1) * 3) / 3; }

  EFFECTS.snow = function (o, E) {
    var sprite = glowSprite(parseColor(o.color), true);
    return falling(o, E, 220, function (rnd, A) {
      var z = Math.pow(rnd(), 1.5);
      return { x: A.x + rnd() * A.w, y: 0, z: z, r: (1.3 + 3.4 * z) * o.size * E.scale, vy: (22 + 75 * z) * E.scale, ph: rnd() * TAU, sw: 6 + 20 * z };
    }, function (p, dt, t) {
      p.y += p.vy * o.speed * dt;
      p.x += (o.wind * 45 * (0.3 + p.z) * E.scale + Math.cos(t * 0.8 + p.ph) * p.sw * 0.5 * E.scale) * dt;
    }, function (ctx, parts) {
      var tx = texel(E);
      if (tx) ctx.fillStyle = o.color;
      for (var i = 0; i < parts.length; i++) {
        var p = parts[i];
        if (tx) {
          ctx.globalAlpha = stepped(0.35 + 0.6 * p.z);
          texelRect(ctx, E, tx, p.x, p.y, p.z > 0.75 ? 2 : 1, p.z > 0.75 ? 2 : 1);
          continue;
        }
        ctx.globalAlpha = 0.35 + 0.6 * p.z;
        ctx.drawImage(sprite, p.x - p.r * 1.6, p.y - p.r * 1.6, p.r * 3.2, p.r * 3.2);
      }
      ctx.globalAlpha = 1;
    });
  };

  EFFECTS.rain = function (o, E) {
    var rgb = parseColor(o.color);
    var fx = falling(o, E, 320, function (rnd, A) {
      var z = rnd();
      return { x: A.x + rnd() * A.w, y: 0, z: z, layer: z < 0.5 ? 0 : z < 0.85 ? 1 : 2, r: 2, len: (12 + 30 * z) * o.size * E.scale, vy: (850 + 900 * z) * E.scale };
    }, function (p, dt) {
      var d = p.vy * o.speed * dt;
      p.y += d;
      p.x += d * o.angle;
    }, function (ctx, parts) {
      var alpha = [0.1, 0.2, 0.34], width = [0.8, 1.1, 1.5], tx = texel(E);
      if (tx) {
        // pixel art: drops are short columns of texels
        ctx.fillStyle = rgba(rgb, 1);
        for (var k = 0; k < parts.length; k++) {
          var q = parts[k], n = Math.max(2, Math.round(q.len / tx * 0.6));
          ctx.globalAlpha = stepped(alpha[q.layer] * 1.6);
          for (var c = 0; c < n; c++) texelRect(ctx, E, tx, q.x - q.len * o.angle * c / n, q.y - c * tx, 1, 1);
        }
        ctx.globalAlpha = 1;
        return;
      }
      for (var l = 0; l < 3; l++) {
        ctx.strokeStyle = rgba(rgb, alpha[l]);
        ctx.lineWidth = width[l] * E.scale;
        ctx.beginPath();
        for (var i = 0; i < parts.length; i++) {
          var p = parts[i];
          if (p.layer !== l) continue;
          ctx.moveTo(p.x, p.y);
          ctx.lineTo(p.x - p.len * o.angle, p.y - p.len);
        }
        ctx.stroke();
      }
    });
    return fx;
  };

  function tumbling(o, E, base, sprites) {
    return falling(o, E, base, function (rnd, A) {
      var z = 0.35 + 0.65 * rnd();
      return {
        x: A.x + rnd() * A.w, y: 0, z: z, r: (7 + 11 * z) * o.size * E.scale,
        vy: (28 + 46 * z) * E.scale, rot: rnd() * TAU, spin: (rnd() - 0.5) * 2.2,
        flip: rnd() * TAU, flipSpeed: 1.2 + rnd() * 2.2, ph: rnd() * TAU,
        sprite: sprites[Math.floor(rnd() * sprites.length)],
      };
    }, function (p, dt, t) {
      p.y += p.vy * o.speed * dt * (0.8 + 0.4 * Math.sin(t * 1.3 + p.ph));
      p.x += (o.wind * 70 * p.z + Math.sin(t * 0.9 + p.ph) * 22 * p.z) * E.scale * dt;
      p.rot += p.spin * dt * o.speed;
      p.flip += p.flipSpeed * dt * o.speed;
    }, function (ctx, parts) {
      for (var i = 0; i < parts.length; i++) {
        var p = parts[i], c = Math.cos(p.rot), s = Math.sin(p.rot);
        var sy = 0.25 + 0.75 * Math.abs(Math.cos(p.flip)); // turning over in the air
        ctx.globalAlpha = 0.7 + 0.3 * p.z;
        ctx.setTransform(c, s, -s * sy, c * sy, p.x, p.y);
        ctx.drawImage(p.sprite, -p.r, -p.r, p.r * 2, p.r * 2);
      }
      ctx.setTransform(1, 0, 0, 1, 0, 0);
      ctx.globalAlpha = 1;
    });
  }

  EFFECTS.petals = function (o, E) {
    var rgb = parseColor(o.color);
    var light = [Math.min(255, rgb[0] + 12), Math.min(255, rgb[1] + 20), Math.min(255, rgb[2] + 18)];
    return tumbling(o, E, 45, [petalSprite(rgb), petalSprite(light)]);
  };

  EFFECTS.leaves = function (o, E) {
    var palette = ['#b8461b', '#d9782b', '#e3a93c', '#8c3a1c', '#a8592a', '#c9932f'];
    return tumbling(o, E, 30, palette.map(function (c) { return leafSprite(parseColor(c)); }));
  };

  // Glowing points that live inside the area: fireflies, embers, dust.
  function glowing(o, E, base, make, move, alphaOf) {
    var parts = [], A, rnd = mulberry32(E.seed + base * 7);
    var sprite = glowSprite(parseColor(o.color), false), rgb = parseColor(o.color);
    var fx = {
      resize: function (keep) {
        A = areaPx(o, E);
        var n = countFor(base, o, A, E);
        if (!keep || parts.length > n) parts.length = keep ? n : 0;
        while (parts.length < n) parts.push(make(rnd, A, true));
      },
      update: function (dt, t) {
        for (var i = 0; i < parts.length; i++) {
          if (move(parts[i], dt, t, A) === false) parts[i] = make(rnd, A, false);
        }
      },
      draw: function (ctx, t) {
        ctx.globalCompositeOperation = 'lighter';
        var tx = texel(E);
        if (tx) ctx.fillStyle = rgba(rgb, 1);
        for (var i = 0; i < parts.length; i++) {
          var p = parts[i], a = alphaOf(p, t);
          if (a <= 0.01) continue;
          if (tx) {
            // pixel art: one bright texel, a dim cross around the big ones
            var s = stepped(a);
            if (s <= 0) continue;
            ctx.globalAlpha = s;
            texelRect(ctx, E, tx, p.x, p.y, 1, 1);
            if (p.r > 12 * E.scale && s > 0.5) {
              ctx.globalAlpha = s * 0.3;
              texelRect(ctx, E, tx, p.x - tx, p.y, 1, 1); texelRect(ctx, E, tx, p.x + tx, p.y, 1, 1);
              texelRect(ctx, E, tx, p.x, p.y - tx, 1, 1); texelRect(ctx, E, tx, p.x, p.y + tx, 1, 1);
            }
            continue;
          }
          ctx.globalAlpha = Math.min(1, a);
          ctx.drawImage(sprite, p.x - p.r, p.y - p.r, p.r * 2, p.r * 2);
        }
        ctx.globalCompositeOperation = 'source-over';
        ctx.globalAlpha = 1;
      },
      setAmount: function (v) { o.amount = v; fx.resize(true); },
    };
    return fx;
  }

  EFFECTS.fireflies = function (o, E) {
    return glowing(o, E, 26, function (rnd, A) {
      return {
        hx: A.x + rnd() * A.w, hy: A.y + rnd() * A.h, x: 0, y: 0, z: rnd(),
        r: (16 + 18 * rnd()) * o.size * E.scale, fa: 0.07 + rnd() * 0.12, fb: 0.05 + rnd() * 0.1,
        pa: rnd() * TAU, pb: rnd() * TAU, blink: 0.25 + rnd() * 0.35, pbl: rnd() * TAU,
        wx: (25 + rnd() * 60) * E.scale, wy: (15 + rnd() * 40) * E.scale,
      };
    }, function (p, dt, t) {
      var s = t * o.speed;
      p.x = p.hx + Math.sin(s * p.fa * TAU + p.pa) * p.wx + Math.sin(s * p.fb * 2.3 + p.pb) * p.wx * 0.4;
      p.y = p.hy + Math.cos(s * p.fb * TAU + p.pb) * p.wy + Math.sin(s * p.fa * 1.7 + p.pa) * p.wy * 0.5;
    }, function (p, t) {
      var b = Math.sin(t * o.speed * p.blink * TAU + p.pbl);
      return b > 0 ? Math.pow(b, 2.5) : 0.04;
    });
  };

  EFFECTS.embers = function (o, E) {
    return glowing(o, E, 70, function (rnd, A, initial) {
      var life = 3 + rnd() * 5;
      return {
        x: A.x + rnd() * A.w, y: initial ? A.y + rnd() * A.h : A.y + A.h + 5, z: rnd(),
        r: (2.5 + 4.5 * rnd()) * o.size * E.scale, vy: -(35 + 90 * rnd()) * E.scale,
        sw: (8 + 25 * rnd()) * E.scale, ph: rnd() * TAU, age: initial ? rnd() * life : 0, life: life, fl: 6 + rnd() * 10,
      };
    }, function (p, dt, t, A) {
      p.age += dt * o.speed;
      p.y += p.vy * o.speed * dt;
      p.x += Math.sin(t * 1.7 + p.ph) * p.sw * dt;
      return p.age < p.life && p.y > A.y - 10;
    }, function (p, t) {
      var k = p.age / p.life;
      var fade = k < 0.1 ? k / 0.1 : 1 - (k - 0.1) / 0.9;
      return fade * (0.65 + 0.35 * Math.sin(t * p.fl + p.ph));
    });
  };

  EFFECTS.dust = function (o, E) {
    return glowing(o, E, 90, function (rnd, A) {
      return {
        x: A.x + rnd() * A.w, y: A.y + rnd() * A.h, z: rnd(), r: (1.5 + 3 * rnd()) * o.size * E.scale,
        vx: (rnd() - 0.5) * 9 * E.scale, vy: (rnd() - 0.6) * 6 * E.scale, ph: rnd() * TAU, tw: 0.2 + rnd() * 0.5,
      };
    }, function (p, dt, t, A) {
      p.x += (p.vx + Math.sin(t * 0.3 + p.ph) * 4 * E.scale) * o.speed * dt;
      p.y += (p.vy + Math.cos(t * 0.23 + p.ph) * 3 * E.scale) * o.speed * dt;
      if (p.x < A.x) p.x += A.w; else if (p.x > A.x + A.w) p.x -= A.w;
      if (p.y < A.y) p.y += A.h; else if (p.y > A.y + A.h) p.y -= A.h;
    }, function (p, t) {
      return 0.2 + 0.45 * (0.5 + 0.5 * Math.sin(t * p.tw * TAU + p.ph));
    });
  };

  EFFECTS.fog = function (o, E) {
    var rgb = parseColor(o.color), tex = null, A;
    function build() {
      // a horizontally tiling cloud texture with a soft top edge
      var w = 512, h = 256, rnd = mulberry32(E.seed + 99);
      var n1 = tiledNoise(w, h, 4, 2, rnd), n2 = tiledNoise(w, h, 8, 4, rnd), n3 = tiledNoise(w, h, 16, 8, rnd);
      tex = canvas(w, h);
      var g = tex.getContext('2d'), img = g.createImageData(w, h), d = img.data;
      for (var y = 0; y < h; y++) {
        var edge = Math.min(1, y / (h * 0.45)) * Math.min(1, (h - y) / (h * 0.2));
        for (var x = 0; x < w; x++) {
          var v = n1(x, y) * 0.55 + n2(x, y) * 0.3 + n3(x, y) * 0.15;
          v = Math.max(0, (v - 0.32) / 0.68);
          var i = (y * w + x) * 4;
          d[i] = rgb[0]; d[i + 1] = rgb[1]; d[i + 2] = rgb[2];
          d[i + 3] = Math.round(255 * v * v * edge * edge);
        }
      }
      g.putImageData(img, 0, 0);
    }
    return {
      resize: function () { A = areaPx(o, E); if (!tex) build(); },
      draw: function (ctx, t) {
        var layers = [[0.55, 1.0, 0], [0.35, 1.7, 0.37]];
        for (var l = 0; l < layers.length; l++) {
          var w = A.w * 1.4 * o.scale * layers[l][1], h = A.h;
          var off = ((t * o.speed * 9 * E.scale * layers[l][1] + layers[l][2] * w) % w + w) % w;
          ctx.globalAlpha = Math.min(1, o.amount * layers[l][0]);
          for (var x = A.x - off; x < A.x + A.w; x += w) ctx.drawImage(tex, x, A.y, w + 1, h);
        }
        ctx.globalAlpha = 1;
      },
      setAmount: function (v) { o.amount = v; },
    };
  };

  // Bars that follow the music. Wallpaper Engine sends 128 levels (64 per
  // ear, lows first) about 30 times a second; E.audio keeps the latest.
  // Each bar rises at once and falls back slowly, as on a hi-fi.
  EFFECTS.visualizer = function (o, E) {
    var n = Math.round(clamp(o.count, 8, 128)), level = new Float32Array(n), rgb = parseColor(o.color);
    var active = 0; // eases to 1 while music plays, so silence leaves only a faint trace
    function sample() {
      var a = E.audio;
      for (var i = 0; i < n; i++) {
        var v = 0;
        if (a) {
          // the left half of the row is the left ear, mirrored around the middle
          var half = n / 2, k = i < half ? half - 1 - i : i - half, ear = i < half ? 0 : 64;
          var lo = Math.floor(k / half * 48), hi = Math.max(lo + 1, Math.floor((k + 1) / half * 48));
          for (var j = lo; j < hi; j++) v = Math.max(v, a[ear + j] || 0);
          v = Math.min(1, v * (1 + k / half * 1.5));
        }
        level[i] = v > level[i] ? v : Math.max(v, level[i] - 0.025);
      }
      var peak = 0;
      for (var i = 0; i < n; i++) peak = Math.max(peak, level[i]);
      active += ((peak > 0.02 ? 1 : 0) - active) * (peak > 0.02 ? 0.2 : 0.01);
    }
    return {
      update: function () { sample(); },
      draw: function (ctx) {
        var tx = texel(E), alpha = clamp(o.amount, 0, 1) * (0.25 + 0.75 * active);
        var W = o.width * E.W, H = o.height * E.H, cx = o.x * E.W, cy = o.y * E.H;
        var min = Math.max(2, E.H * 0.004);
        ctx.fillStyle = rgba(rgb, alpha);
        ctx.strokeStyle = rgba(rgb, alpha);
        if (o.style === 'circle') {
          var R = W / 2, bw = Math.max(1.5, TAU * R / n * 0.45);
          ctx.lineWidth = bw; ctx.lineCap = tx ? 'butt' : 'round';
          ctx.beginPath();
          for (var i = 0; i < n; i++) {
            var ang = -Math.PI / 2 + (i + 0.5) / n * TAU, h = min + level[i] * H;
            var c = Math.cos(ang), s = Math.sin(ang);
            ctx.moveTo(cx + c * R, cy + s * R);
            ctx.lineTo(cx + c * (R + h), cy + s * (R + h));
          }
          ctx.stroke();
        } else if (o.style === 'line') {
          ctx.lineWidth = Math.max(2, E.H * 0.003); ctx.lineJoin = 'round';
          ctx.shadowColor = rgba(rgb, alpha * 0.8); ctx.shadowBlur = E.H * 0.01;
          ctx.beginPath();
          // a smooth curve through the bar tops: midpoints joined by quadratics
          var px = cx - W / 2, py = cy - level[0] * H;
          ctx.moveTo(px, py);
          for (var i = 1; i < n; i++) {
            var x = cx - W / 2 + i / (n - 1) * W, y = cy - level[i] * H;
            ctx.quadraticCurveTo(px, py, (px + x) / 2, (py + y) / 2);
            px = x; py = y;
          }
          ctx.lineTo(px, py);
          ctx.stroke();
          ctx.shadowBlur = 0;
        } else {
          var step = W / n, bw = step * 0.55;
          for (var i = 0; i < n; i++) {
            var h = min + level[i] * H, x = cx - W / 2 + i * step + (step - bw) / 2;
            if (tx) texelRect(ctx, E, tx, x, cy - h, Math.max(1, Math.round(bw / tx)), Math.max(1, Math.round(h / tx)));
            else if (ctx.roundRect) { ctx.beginPath(); ctx.roundRect(x, cy - h, bw, h, bw / 2); ctx.fill(); }
            else ctx.fillRect(x, cy - h, bw, h);
          }
        }
      },
      setAmount: function (v) { o.amount = v; },
    };
  };

  // The time and the date. The text is drawn once into its own canvas when
  // it changes (once a second or a minute) and stamped every frame.
  var CLOCK_FONTS = {
    light: '300 {px}px "Segoe UI Light", "Segoe UI", "Helvetica Neue", Arial, sans-serif',
    regular: '400 {px}px "Segoe UI", "Helvetica Neue", Arial, sans-serif',
    bold: '700 {px}px "Segoe UI", "Helvetica Neue", Arial, sans-serif',
    serif: '400 {px}px Georgia, "Times New Roman", serif',
    mono: '400 {px}px Consolas, "Courier New", monospace',
    pixel: '700 {px}px Consolas, "Courier New", monospace',
  };
  function pad2(n) { return n < 10 ? '0' + n : '' + n; }

  EFFECTS.clock = function (o, E) {
    var key = '', img = null, day = null, date = '';
    var dateFormat = new Intl.DateTimeFormat(undefined, { weekday: 'long', day: 'numeric', month: 'long' });
    function render(time, date) {
      var H = E.H * 0.11 * o.size, pixel = o.font === 'pixel';
      // pixel: draw small and hard-edged, then scale up without smoothing
      // pixel: on the art's own pixel grid when the picture is pixel art
      var tx = texel(E), k = pixel ? Math.max(2, Math.round(tx || H / 14)) : 1, th = H / k;
      var dh = pixel ? Math.max(th * 0.32, 9) : th * 0.26;
      var font = CLOCK_FONTS[o.font] || CLOCK_FONTS.light;
      var m = canvas(8, 8).getContext('2d');
      m.font = font.replace('{px}', th);
      var w = m.measureText(time).width;
      if (date) { m.font = font.replace('{px}', dh).replace(/^\d+/, pixel ? '700' : '400'); w = Math.max(w, m.measureText(date).width); }
      var pad = pixel ? 2 : Math.ceil(th * 0.25);
      var c = canvas(w + pad * 2, th * 1.15 + (date ? dh * 1.6 : 0) + pad * 2), g = c.getContext('2d');
      g.textAlign = 'center'; g.textBaseline = 'middle'; g.fillStyle = o.color;
      if (!pixel && o.shadow > 0) { g.shadowColor = 'rgba(0,0,0,' + (0.6 * o.shadow) + ')'; g.shadowBlur = th * 0.08; g.shadowOffsetY = th * 0.02; }
      g.font = font.replace('{px}', th);
      g.fillText(time, c.width / 2, pad + th * 0.55);
      if (date) {
        g.font = font.replace('{px}', dh).replace(/^\d+/, pixel ? '700' : '400');
        g.fillText(date, c.width / 2, pad + th * 1.15 + dh * 0.7);
      }
      if (pixel) {
        // hard edges: every pixel either fully on or off
        var d = g.getImageData(0, 0, c.width, c.height);
        for (var i = 3; i < d.data.length; i += 4) d.data[i] = d.data[i] > 110 ? 255 : 0;
        g.putImageData(d, 0, 0);
        var big = canvas(c.width * k, c.height * k), bg = big.getContext('2d');
        bg.imageSmoothingEnabled = false;
        if (o.shadow > 0) {
          // a pixel shadow: the same shape one pixel down and right, dark
          var sh = canvas(c.width, c.height), sg = sh.getContext('2d');
          sg.drawImage(c, 0, 0); sg.globalCompositeOperation = 'source-in';
          sg.fillStyle = 'rgba(0,0,0,' + (0.7 * o.shadow) + ')'; sg.fillRect(0, 0, c.width, c.height);
          bg.drawImage(sh, k, k, big.width, big.height);
        }
        bg.drawImage(c, 0, 0, big.width, big.height);
        c = big;
      }
      return c;
    }
    return {
      draw: function (ctx) {
        var now = new Date(), h = now.getHours();
        var hh = o.twelve_hour ? (h + 11) % 12 + 1 : pad2(h);
        var time = hh + ':' + pad2(now.getMinutes()) + (o.seconds ? ':' + pad2(now.getSeconds()) : '') + (o.twelve_hour ? (h < 12 ? ' AM' : ' PM') : '');
        // the date string changes once a day (or when the switch flips)
        var d = o.date ? now.getDate() : -1;
        if (d !== day) { day = d; date = o.date ? dateFormat.format(now) : ''; }
        var k = time + '|' + date + '|' + E.W + 'x' + E.H + '|' + texel(E);
        if (k !== key) { key = k; img = render(time, date); }
        ctx.globalAlpha = clamp(o.amount, 0, 1);
        var smooth = ctx.imageSmoothingEnabled;
        ctx.imageSmoothingEnabled = o.font !== 'pixel';
        ctx.drawImage(img, Math.round(o.x * E.W - img.width / 2), Math.round(o.y * E.H - E.H * 0.11 * o.size * 0.6));
        ctx.imageSmoothingEnabled = smooth;
        ctx.globalAlpha = 1;
      },
      setAmount: function (v) { o.amount = v; },
    };
  };

  // ---- sound ------------------------------------------------------------------
  // Ambient sound made live with Web Audio, so it never loops audibly and needs
  // no sound files (or the user's own file, looped). Wallpaper Engine pauses
  // the audio with the wallpaper and mutes it when the user mutes wallpapers.
  function audioContext(E) {
    if (E.audioCtx === undefined) {
      var AC = window.AudioContext || window.webkitAudioContext;
      E.audioCtx = AC ? new AC() : null;
    }
    return E.audioCtx;
  }

  function noiseBuffer(ctx) {
    if (!ctx.__noise) {
      var len = ctx.sampleRate * 3, b = ctx.createBuffer(2, len, ctx.sampleRate), rnd = mulberry32(7);
      for (var ch = 0; ch < 2; ch++) {
        var d = b.getChannelData(ch);
        for (var i = 0; i < len; i++) d[i] = rnd() * 2 - 1;
      }
      ctx.__noise = b;
    }
    return ctx.__noise;
  }

  // Sound kinds. Each builds its steady bed into out and returns tick(now,
  // until, rnd, E), which schedules the events (drops, birds, waves) due
  // before until, in audio time.
  function soundKinds() {
    function noise(ctx, rate) {
      var n = ctx.createBufferSource();
      n.buffer = noiseBuffer(ctx); n.loop = true; n.playbackRate.value = rate || 1;
      n.loopStart = 0; n.start(0, Math.random() * 2);
      return n;
    }
    function filter(ctx, type, f, q) { var b = ctx.createBiquadFilter(); b.type = type; b.frequency.value = f; b.Q.value = q || 0.7; return b; }
    function gain(ctx, v) { var g = ctx.createGain(); g.gain.value = v; return g; }
    function pan(ctx, v) { if (!ctx.createStereoPanner) return gain(ctx, 1); var p = ctx.createStereoPanner(); p.pan.value = v; return p; }
    function chain() { for (var i = 0; i + 1 < arguments.length; i++) arguments[i].connect(arguments[i + 1]); return arguments[arguments.length - 1]; }
    // a short burst of noise through a band: a rain drop, a crackle
    function burst(ctx, out, at, len, f, q, v, p) {
      var n = ctx.createBufferSource(), g = gain(ctx, 0);
      n.buffer = noiseBuffer(ctx);
      chain(n, filter(ctx, 'bandpass', f, q), g, pan(ctx, p), out);
      g.gain.setValueAtTime(0, at);
      g.gain.linearRampToValueAtTime(v, at + 0.003);
      g.gain.exponentialRampToValueAtTime(0.0001, at + len);
      n.start(at, Math.random() * 2.5, len + 0.05);
    }
    // a sweep of a sine: a bird's note, a bubble
    function chirp(ctx, out, at, len, f0, f1, v, p) {
      var o = ctx.createOscillator(), g = gain(ctx, 0);
      o.type = 'sine';
      o.frequency.setValueAtTime(f0, at);
      o.frequency.exponentialRampToValueAtTime(f1, at + len);
      chain(o, g, pan(ctx, p), out);
      g.gain.setValueAtTime(0, at);
      g.gain.linearRampToValueAtTime(v, at + len * 0.2);
      g.gain.linearRampToValueAtTime(0, at + len);
      o.start(at); o.stop(at + len + 0.02);
    }
    // wind: two bands of noise whose loudness and pitch wander, left and right
    function windBed(ctx, out, level) {
      var bands = [-0.6, 0.6].map(function (p) {
        var f = filter(ctx, 'bandpass', 500, 0.8), g = gain(ctx, 0);
        chain(noise(ctx, 0.5), f, g, pan(ctx, p), out);
        return { f: f, g: g, v: 0.5, next: 0 };
      });
      return function (now, until, rnd) {
        bands.forEach(function (b) {
          if (now < b.next) return;
          b.v = clamp(b.v + (rnd() - 0.5) * 0.6, 0.15, 1);
          var dur = 1.5 + rnd() * 3;
          b.g.gain.setTargetAtTime(level * (0.25 + 0.75 * b.v), now, dur / 2);
          b.f.frequency.setTargetAtTime(250 + 700 * b.v, now, dur / 2);
          b.next = now + dur;
        });
      };
    }
    function rainBed(ctx, out, i) {
      chain(noise(ctx), filter(ctx, 'highpass', 400), filter(ctx, 'lowpass', 6000 + 4000 * i), gain(ctx, 0.12 + 0.3 * i), out);
      var next = 0;
      return function (now, until, rnd) {
        // single drops close by, on leaves and roofs
        if (next < now) next = now;
        while (next < until) {
          burst(ctx, out, next, 0.015 + 0.03 * rnd(), 1500 + 4000 * rnd(), 1.2, 0.04 + 0.12 * rnd() * (0.4 + i), rnd() * 1.6 - 0.8);
          next += -Math.log(1 - rnd() * 0.999) / (6 + 40 * i);
        }
      };
    }
    function thunder(ctx, out, at, v, rnd) {
      var n = noise(ctx, 0.6), lp = filter(ctx, 'lowpass', 900, 0.5), g = gain(ctx, 0);
      chain(n, lp, g, out);
      g.gain.setValueAtTime(0, at);
      g.gain.linearRampToValueAtTime(v, at + 0.08 + 0.2 * rnd());
      g.gain.setTargetAtTime(v * 0.5, at + 0.6, 0.6);
      g.gain.setTargetAtTime(0, at + 1.5 + rnd(), 1.2);
      lp.frequency.setValueAtTime(900, at);
      lp.frequency.exponentialRampToValueAtTime(90, at + 5);
      n.stop(at + 9);
    }
    return {
      rain: function (ctx, out, i) { return rainBed(ctx, out, i); },
      storm: function (ctx, out, i) {
        var rain = rainBed(ctx, out, Math.max(0.6, i)), seen = null, next = 0;
        chain(noise(ctx, 0.3), filter(ctx, 'lowpass', 140), gain(ctx, 0.12), out);
        return function (now, until, rnd, E) {
          rain(now, until, rnd);
          // thunder follows each flash of the lightning effect after 0.5 to
          // 3 s; without one it rolls now and then by itself
          if (seen === null) seen = E.strikes || 0;
          if ((E.strikes || 0) > seen) { seen = E.strikes; thunder(ctx, out, now + 0.5 + 2.5 * rnd(), 0.5 + 0.4 * rnd(), rnd); next = now + 25; }
          if (!next) next = now + 10 + 20 * rnd();
          if (now > next) { thunder(ctx, out, now, 0.25 + 0.35 * rnd(), rnd); next = now + 20 + 40 * rnd(); }
        };
      },
      wind: function (ctx, out, i) {
        var bed = windBed(ctx, out, 0.35 + 0.65 * i);
        var wf = filter(ctx, 'bandpass', 1100, 9), wg = gain(ctx, 0), wnext = 0;
        chain(noise(ctx), wf, wg, out);
        return function (now, until, rnd) {
          bed(now, until, rnd);
          // a thin whistle in the strongest gusts
          if (now > wnext) {
            var d = 2 + 4 * rnd();
            wg.gain.setTargetAtTime(rnd() < 0.3 ? 0.08 * i : 0, now, d / 3);
            wf.frequency.setTargetAtTime(800 + 700 * rnd(), now, d / 2);
            wnext = now + d;
          }
        };
      },
      waves: function (ctx, out, i) {
        var lp = filter(ctx, 'lowpass', 500, 0.5), g = gain(ctx, 0.05), next = 0;
        chain(noise(ctx), lp, g, out);
        chain(noise(ctx, 0.5), filter(ctx, 'lowpass', 350), gain(ctx, 0.05 + 0.05 * i), out);
        return function (now, until, rnd) {
          if (now < next) return;
          // a wave builds, breaks and drains back over the sand
          var period = 6 + 6 * rnd() - 2 * i, peak = (0.25 + 0.45 * i) * (0.6 + 0.4 * rnd()), rise = period * 0.4;
          g.gain.cancelScheduledValues(now);
          g.gain.setValueAtTime(g.gain.value, now);
          g.gain.linearRampToValueAtTime(peak, now + rise);
          g.gain.setTargetAtTime(0.04, now + rise + 0.2, period * 0.2);
          lp.frequency.cancelScheduledValues(now);
          lp.frequency.setValueAtTime(lp.frequency.value, now);
          lp.frequency.exponentialRampToValueAtTime(1500 + 2500 * i, now + rise);
          lp.frequency.setTargetAtTime(400, now + rise + 0.3, period * 0.25);
          next = now + period;
        };
      },
      stream: function (ctx, out, i) {
        chain(noise(ctx), filter(ctx, 'bandpass', 900 + 600 * i, 0.4), gain(ctx, 0.12 + 0.25 * i), out);
        chain(noise(ctx, 0.4), filter(ctx, 'lowpass', 300), gain(ctx, 0.1 * i), out);
        var next = 0;
        return function (now, until, rnd) {
          if (next < now) next = now;
          // bubbles: short rising notes, many of them
          while (next < until) {
            var f = 500 + 1500 * rnd();
            chirp(ctx, out, next, 0.02 + 0.04 * rnd(), f, f * (1.6 + rnd()), 0.02 + 0.03 * rnd(), rnd() * 1.4 - 0.7);
            next += -Math.log(1 - rnd() * 0.999) / (8 + 20 * i);
          }
        };
      },
      forest: function (ctx, out, i) {
        var bed = windBed(ctx, out, 0.12 + 0.12 * i), next = 0;
        return function (now, until, rnd) {
          bed(now, until, rnd);
          if (!next) next = now + 1;
          if (next > until) return;
          // a bird calls: a whistle, a trill or a warble, near or far
          var at = next, p = rnd() * 1.6 - 0.8, near = rnd(), v = 0.02 + 0.06 * near * near, kind = rnd();
          var base = 2000 + 3500 * rnd();
          if (kind < 0.4) {
            var notes = 2 + Math.floor(rnd() * 4);
            for (var k = 0; k < notes; k++) chirp(ctx, out, at + k * (0.18 + 0.1 * rnd()), 0.1 + 0.08 * rnd(), base * (0.8 + 0.3 * rnd()), base * (1.1 + 0.4 * rnd()), v, p);
          } else if (kind < 0.75) {
            for (var k2 = 0; k2 < 8 + rnd() * 10; k2++) chirp(ctx, out, at + k2 * 0.055, 0.04, base, base * 1.3, v * 0.8, p);
          } else {
            for (var k3 = 0; k3 < 4; k3++) chirp(ctx, out, at + k3 * 0.12, 0.11, base * (1.2 - 0.1 * k3), base * (0.9 + 0.2 * rnd()), v, p);
          }
          next = at + 1.5 + (6 - 4 * i) * rnd();
        };
      },
      night: function (ctx, out, i) {
        var bed = windBed(ctx, out, 0.06);
        var crickets = [];
        for (var c = 0; c < 2 + Math.round(3 * i); c++) crickets.push({ f: 4200 + 700 * Math.random(), p: Math.random() * 1.6 - 0.8, gap: 0.45 + 0.5 * Math.random(), next: 0, v: 0.015 + 0.03 * Math.random() });
        return function (now, until, rnd) {
          bed(now, until, rnd);
          crickets.forEach(function (k) {
            if (k.next < now) k.next = now + rnd();
            // a chirp is three or four quick pulses of one high tone
            while (k.next < until) {
              for (var n = 0; n < 3 + (rnd() < 0.5 ? 1 : 0); n++) chirp(ctx, out, k.next + n * 0.03, 0.018, k.f, k.f * 1.01, k.v, k.p);
              k.next += k.gap * (0.9 + 0.2 * rnd()) + (rnd() < 0.08 ? 2 + 3 * rnd() : 0);
            }
          });
        };
      },
      fire: function (ctx, out, i) {
        var roar = gain(ctx, 0.15 + 0.2 * i), next = 0, rnext = 0;
        chain(noise(ctx, 0.5), filter(ctx, 'lowpass', 350), roar, out);
        return function (now, until, rnd) {
          if (now > rnext) { roar.gain.setTargetAtTime((0.1 + 0.2 * i) * (0.6 + 0.6 * rnd()), now, 0.3); rnext = now + 0.4 + rnd(); }
          if (next < now) next = now;
          // crackles come in little clusters, with a louder pop now and then
          while (next < until) {
            var pop = rnd() < 0.08;
            burst(ctx, out, next, pop ? 0.04 : 0.004 + 0.012 * rnd(), pop ? 700 + 500 * rnd() : 1800 + 3500 * rnd(), pop ? 1 : 2, (pop ? 0.4 : 0.1 + 0.25 * rnd()) * (0.5 + i), rnd() * 0.8 - 0.4);
            next += rnd() < 0.6 ? 0.02 + 0.06 * rnd() : -Math.log(1 - rnd() * 0.999) / (2 + 6 * i);
          }
        };
      },
      city: function (ctx, out, i) {
        chain(noise(ctx, 0.4), filter(ctx, 'lowpass', 220), gain(ctx, 0.2 + 0.15 * i), out);
        chain(noise(ctx), filter(ctx, 'bandpass', 700, 0.5), gain(ctx, 0.015), out);
        var next = 0;
        return function (now, until, rnd) {
          if (!next) next = now + 2 * rnd();
          if (now < next) return;
          // a car passes: a swell of road noise moving from one side to the other
          var d = 2.5 + 3 * rnd(), n = noise(ctx, 0.8), f = filter(ctx, 'bandpass', 300, 0.9), g = gain(ctx, 0), p = pan(ctx, 0);
          chain(n, f, g, p, out);
          var v = (0.08 + 0.2 * rnd()) * (0.5 + i), dir = rnd() < 0.5 ? -1 : 1;
          g.gain.setValueAtTime(0, now);
          g.gain.linearRampToValueAtTime(v, now + d * 0.5);
          g.gain.linearRampToValueAtTime(0, now + d);
          f.frequency.setValueAtTime(300, now);
          f.frequency.linearRampToValueAtTime(800, now + d * 0.5);
          f.frequency.linearRampToValueAtTime(250, now + d);
          if (p.pan) { p.pan.setValueAtTime(-0.8 * dir, now); p.pan.linearRampToValueAtTime(0.8 * dir, now + d); }
          n.stop(now + d + 0.1);
          next = now + (8 - 6 * i) * (0.4 + rnd());
        };
      },
      space: function (ctx, out, i) {
        var lp = filter(ctx, 'lowpass', 300, 1), g = gain(ctx, 0.12), next = 0;
        chain(lp, g, out);
        [55, 82.4, 110.2, 164.9].forEach(function (f, k) {
          var o = ctx.createOscillator();
          o.type = k < 2 ? 'sine' : 'triangle';
          o.frequency.value = f; o.detune.value = (k % 2 ? 4 : -4);
          chain(o, gain(ctx, k < 2 ? 0.5 : 0.12), lp);
          o.start();
        });
        chain(noise(ctx), filter(ctx, 'bandpass', 2800, 12), gain(ctx, 0.02 + 0.03 * i), out);
        return function (now, until, rnd) {
          if (now < next) return;
          // the hum opens and closes slowly
          var d = 8 + 10 * rnd();
          lp.frequency.setTargetAtTime(180 + 500 * rnd() * (0.5 + i), now, d / 3);
          g.gain.setTargetAtTime(0.08 + 0.08 * rnd(), now, d / 3);
          next = now + d;
        };
      },
    };
  }
  var SOUND_KINDS = null;
  // Levels that make every kind about equally loud at the same volume,
  // measured as the average loudness of each at full volume.
  var SOUND_TRIM = { rain: 0.7, storm: 0.65, wind: 0.6, waves: 1.3, stream: 1.3, forest: 1.8, night: 3.5, fire: 3, city: 1.8, space: 0.8, file: 1 };

  EFFECTS.sound = function (o, E) {
    var ctx = null, out = null, tick = null, el = null, on = true, rnd = mulberry32(E.seed + 1777 + hashString(o.id || ''));
    var unplug = 0;   // switched off, the sound leaves the graph once faded, so it costs nothing
    function volume() { return on ? Math.pow(clamp(o.amount, 0, 1), 1.6) : 0; }
    function start() {
      ctx = audioContext(E);
      if (!ctx) return;
      out = ctx.createGain();
      out.gain.value = 0;
      out.connect(ctx.destination);
      if (o.kind === 'file') {
        el = new Audio(fileURL(o.file));
        el.loop = true;
        ctx.createMediaElementSource(el).connect(out);
        el.play().catch(function () {});
      } else {
        SOUND_KINDS = SOUND_KINDS || soundKinds();
        var trim = ctx.createGain();
        trim.gain.value = SOUND_TRIM[o.kind] || 1;
        trim.connect(out);
        tick = (SOUND_KINDS[o.kind] || SOUND_KINDS.rain)(ctx, trim, clamp(o.intensity, 0, 1));
      }
      out.gain.setTargetAtTime(volume(), ctx.currentTime, 1.5); // fade in
      // a browser starts audio only after a click; Wallpaper Engine at once
      if (ctx.state === 'suspended') addEventListener('pointerdown', function () { ctx.resume().catch(function () {}); }, { once: true });
    }
    return {
      update: function () {
        if (!ctx) { if (ctx === null) start(); if (!ctx) { ctx = false; return; } }
        var now = ctx.currentTime;
        if (tick && on) tick(now, now + 0.3, rnd, E);
      },
      setAmount: function (v) { o.amount = v; if (out) out.gain.setTargetAtTime(volume(), ctx.currentTime, 0.1); },
      setPaused: function (paused) { if (el && on) { if (paused) el.pause(); else el.play().catch(function () {}); } },
      setOn: function (v) {
        on = v;
        if (!out) return;
        clearTimeout(unplug);
        if (v) { try { out.connect(ctx.destination); } catch (e) {} }
        out.gain.setTargetAtTime(volume(), ctx.currentTime, 0.3);
        if (!v) unplug = setTimeout(function () { if (out && !on) out.disconnect(); }, 1500);
        if (el) { if (v) el.play().catch(function () {}); else el.pause(); }
      },
      stop: function () {
        clearTimeout(unplug);
        if (el) { el.pause(); el.removeAttribute('src'); el.load(); el = null; }
        if (out) { out.disconnect(); out = null; }
        tick = null;
      },
    };
  };

  // ---- now playing ------------------------------------------------------------
  // Wallpaper Engine reports the song any Windows media player plays. The
  // listeners are registered once for the page; the effect draws from E.media.
  function msNow() { return window.performance ? performance.now() : Date.now(); }

  function listenToMedia(E) {
    if (E.media) return;
    var m = E.media = { title: '', artist: '', cover: null, color: '', playing: false, pos: 0, dur: 0, at: 0, version: 0 };
    var coverNo = 0;
    function on(name, fn) { if (window[name]) window[name](fn); }
    on('wallpaperRegisterMediaPropertiesListener', function (e) {
      m.title = e.title || ''; m.artist = e.artist || e.albumArtist || ''; m.version++;
    });
    on('wallpaperRegisterMediaThumbnailListener', function (e) {
      m.color = e.primaryColor || '';
      var no = ++coverNo;   // a cover that loads after a newer event is dropped
      if (!e.thumbnail || /,$/.test(e.thumbnail)) { m.cover = null; m.version++; return; }
      var img = new Image();
      img.onload = function () { if (no === coverNo) { m.cover = img; m.version++; } };
      img.src = e.thumbnail;
    });
    on('wallpaperRegisterMediaPlaybackListener', function (e) {
      var I = window.wallpaperMediaIntegration || { PLAYBACK_PLAYING: 1 };
      // the position counted on locally since the last timeline update is
      // kept, so a pause and resume do not throw the bar back
      if (m.playing) m.pos = Math.min(m.dur || Infinity, m.pos + (msNow() - m.at) / 1000);
      m.playing = e.state === I.PLAYBACK_PLAYING;
      m.at = msNow();
    });
    on('wallpaperRegisterMediaTimelineListener', function (e) {
      m.pos = e.position || 0; m.dur = e.duration || 0; m.at = msNow();
    });
  }

  EFFECTS.now_playing = function (o, E) {
    listenToMedia(E);
    var shown = 0, key = '', img = null;
    function render() {
      var m = E.media, S = E.H * 0.08 * o.size, pixel = o.font === 'pixel';
      var tx = texel(E), k = pixel ? Math.max(2, Math.round(tx || S / 10)) : 1;
      var font = CLOCK_FONTS[o.font] || CLOCK_FONTS.regular, ts = S * 0.3 / k, as = S * 0.22 / k;
      var g0 = canvas(8, 8).getContext('2d');
      g0.font = font.replace('{px}', ts).replace(/^\d+/, '600');
      var tw = g0.measureText(m.title).width;
      g0.font = font.replace('{px}', as);
      tw = Math.max(tw, g0.measureText(m.artist).width, S * 2.5 / k);
      var cov = o.cover && m.cover ? S / k : 0, gap = cov ? S * 0.25 / k : 0, pad = Math.ceil(S * 0.12 / k);
      var c = canvas(cov + gap + tw + pad * 2, S / k + pad * 2), g = c.getContext('2d');
      if (o.shadow > 0 && !pixel) { g.shadowColor = 'rgba(0,0,0,' + (0.6 * o.shadow) + ')'; g.shadowBlur = S * 0.06; g.shadowOffsetY = S * 0.015; }
      if (cov) {
        g.save();
        g.beginPath();
        if (g.roundRect && !pixel) g.roundRect(pad, pad, cov, cov, cov * 0.08); else g.rect(pad, pad, cov, cov);
        g.fill();
        g.clip();
        g.imageSmoothingEnabled = !pixel;
        g.drawImage(m.cover, pad, pad, cov, cov);
        g.restore();
      }
      var x = pad + cov + gap;
      g.fillStyle = o.color || '#ffffff';
      g.textBaseline = 'middle';
      g.font = font.replace('{px}', ts).replace(/^\d+/, '600');
      g.fillText(m.title, x, pad + S / k * 0.33);
      g.globalAlpha = 0.75;
      g.font = font.replace('{px}', as);
      g.fillText(m.artist, x, pad + S / k * 0.62);
      if (pixel) {
        var d = g.getImageData(0, 0, c.width, c.height);
        for (var i = 3; i < d.data.length; i += 4) d.data[i] = d.data[i] > 110 ? 255 : 0;
        g.putImageData(d, 0, 0);
        var big = canvas(c.width * k, c.height * k), bg = big.getContext('2d');
        bg.imageSmoothingEnabled = false;
        bg.drawImage(c, 0, 0, big.width, big.height);
        c = big;
      }
      return { c: c, x: (pad + cov + gap) * k, w: tw * k, bar: (pad + S / k * 0.84) * k };
    }
    return {
      draw: function (ctx, t) {
        var m = E.media, want = m.playing && m.title ? 1 : 0;
        shown += (want - shown) * 0.06;
        if (shown < 0.01) return;
        var k = [m.version, o.size, o.font, o.cover, o.color, E.W, E.H, texel(E)].join('|');
        if (k !== key) { key = k; img = render(); }
        var c = img.c, x = o.x * E.W - (o.align === 'center' ? c.width / 2 : o.align === 'right' ? c.width : 0);
        x = Math.round(x); var y = Math.round(o.y * E.H - c.height / 2);
        ctx.globalAlpha = clamp(o.amount, 0, 1) * shown;
        var smooth = ctx.imageSmoothingEnabled;
        ctx.imageSmoothingEnabled = o.font !== 'pixel';
        ctx.drawImage(c, x, y);
        ctx.imageSmoothingEnabled = smooth;
        if (o.progress && m.dur > 0) {
          // the player reports the position now and then; count on in between
          var pos = Math.min(m.dur, m.pos + (m.playing ? (msNow() - m.at) / 1000 : 0));
          var h = Math.max(2, Math.round(E.H * 0.003 * o.size)), w = img.w;
          ctx.fillStyle = 'rgba(255,255,255,0.25)';
          ctx.fillRect(x + img.x, y + img.bar, w, h);
          ctx.fillStyle = o.color || (m.color && m.color !== '#000000' ? m.color : '#ffffff');
          ctx.fillRect(x + img.x, y + img.bar, Math.round(w * pos / m.dur), h);
        }
        ctx.globalAlpha = 1;
      },
      setAmount: function (v) { o.amount = v; },
    };
  };

  EFFECTS.tint = function (o) {
    var rgb = parseColor(o.color);
    return {
      draw: function (ctx, t, E) {
        var k = o.amount * (1 + o.breathe * 0.6 * Math.sin(t * TAU / 40));
        ctx.globalCompositeOperation = 'soft-light';
        ctx.globalAlpha = clamp(k, 0, 1);
        ctx.fillStyle = rgba(rgb, 1);
        ctx.fillRect(0, 0, E.W, E.H);
        ctx.globalCompositeOperation = 'source-over';
        ctx.globalAlpha = 1;
      },
      setAmount: function (v) { o.amount = v; },
    };
  };

  EFFECTS.vignette = function (o, E) {
    var tex = null;
    function build() {
      tex = canvas(E.W, E.H);
      var g = tex.getContext('2d');
      var r = Math.hypot(E.W, E.H) / 2;
      var grad = g.createRadialGradient(E.W / 2, E.H / 2, r * 0.45, E.W / 2, E.H / 2, r);
      grad.addColorStop(0, 'rgba(0,0,0,0)');
      grad.addColorStop(1, 'rgba(0,0,0,1)');
      g.fillStyle = grad;
      g.fillRect(0, 0, E.W, E.H);
      if (o.left > 0) {
        var side = g.createLinearGradient(0, 0, E.W * 0.45, 0);
        side.addColorStop(0, 'rgba(0,0,0,' + o.left + ')');
        side.addColorStop(1, 'rgba(0,0,0,0)');
        g.fillStyle = side;
        g.fillRect(0, 0, E.W, E.H);
      }
    }
    return {
      resize: build,
      draw: function (ctx) {
        ctx.globalAlpha = clamp(o.amount, 0, 1);
        ctx.drawImage(tex, 0, 0);
        ctx.globalAlpha = 1;
      },
      setAmount: function (v) { o.amount = v; },
    };
  };

  // ---- the picture (WebGL) -------------------------------------------------
  // The picture and every effect that moves its pixels are drawn by WebGL in
  // three passes: the scene (sway, haze, flow, cloud shadows, aurora, stars,
  // shooting stars, lights, lightning), a half-size glow pass (light rays
  // from the bright parts of the picture, bloom) and the final pass (water
  // with ripples, reflections and glints, plus the glow). Areas become mask
  // textures in picture space, so an effect stays on the thing it belongs to
  // whatever the shape of the screen, the zoom or the parallax.

  var GLSL_COMMON = [
    'precision highp float;',
    'varying vec2 vUv;',
    'float hash(vec2 p) { p = fract(p * vec2(123.34, 456.21)); p += dot(p, p + 45.32); return fract(p.x * p.y); }',
    'float noise(vec2 p) { vec2 i = floor(p), f = fract(p); vec2 u = f * f * (3.0 - 2.0 * f);',
    '  return mix(mix(hash(i), hash(i + vec2(1.0, 0.0)), u.x), mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), u.x), u.y); }',
    'float fbm(vec2 p) { float v = 0.0, a = 0.5; for (int i = 0; i < 4; i++) { v += a * noise(p); p *= 2.03; a *= 0.5; } return v; }',
    'float lum(vec3 c) { return dot(c, vec3(0.299, 0.587, 0.114)); }',
    // 2x2 ordered dither threshold for a texel: pixel art shades in steps
    'float bayer(vec2 t) { vec2 m = mod(floor(t), 2.0); return (mod(2.0 * m.x + 3.0 * m.y, 4.0) + 0.5) / 4.0; }',
  ].join('\n');

  var GLSL_VERTEX = 'attribute vec2 a; varying vec2 vUv;\n' +
    'void main() { vUv = vec2(a.x * 0.5 + 0.5, 0.5 - a.y * 0.5); gl_Position = vec4(a, 0.0, 1.0); }';

  var GLSL_SCENE = GLSL_COMMON + [
    'uniform sampler2D uImg, uA, uB, uC;',
    'uniform vec2 uScale, uOffset, uPx, uTex;',
    'uniform vec4 uCrop;',
    'uniform float uT, uPix;',
    'uniform vec2 uFlow[4];',
    'uniform vec4 uFlowK;',
    'uniform float uFlowP;',
    'uniform vec4 uSway;',      // strength and speed of sway 1 and 2
    'uniform vec4 uHaze;',      // strength, speed
    'uniform vec4 uBreath;',    // strength, breaths per minute, axis weights x and y
    'uniform vec4 uBreathB[4];', // each body's box (empty when x1 < x0)
    'uniform vec2 uBreathC[4];', // the point each body swells away from
    'uniform vec4 uStars;',     // density, size in px, twinkle, strength
    'uniform vec3 uStarC;',
    'uniform vec4 uShoot;',     // per minute, on, length
    'uniform vec4 uStarBox;',
    'uniform vec4 uShadow;',    // strength, speed, scale
    'uniform vec4 uAur;',       // strength, speed, animate (1) or add (0)
    'uniform vec3 uAurC1, uAurC2;',
    'uniform vec4 uAurBox;',
    'uniform vec4 uL[32];',     // light: x, y, radius, intensity
    'uniform vec3 uLC[32];',
    'uniform int uLN;',         // lights in use; the loop stops there
    'uniform float uFlash;',
    'uniform vec3 uFlashC;',
    'uniform vec4 uDayMul;',    // time of day: multiply color, desaturation
    'uniform vec4 uDayTint;',   // and a soft tint (rgb, strength)
    '#ifdef FX_PIX',
    'vec2 snap(vec2 p) { return (floor(p * uTex) + 0.5) / uTex; }',
    '#else',
    'vec2 snap(vec2 p) { return p; }',
    '#endif',
    'vec3 pic(vec2 p) { return texture2D(uImg, mix(uCrop.xy, uCrop.zw, snap(clamp(p, 0.0, 1.0)))).rgb; }',
    'vec2 swayAt(vec2 p, float s) {',
    '  return vec2(0.006 * (0.6 * sin(s * 1.1 + p.y * 7.0 + p.x * 5.0) + 0.3 * sin(s * 1.9 + p.x * 13.0 + p.y * 3.0) + 0.35 * (noise(p * 9.0 + s * 0.35) - 0.5)),',
    '              0.0015 * sin(s * 1.5 + p.x * 9.0));',
    '}',
    'void main() {',
    '  vec2 p = snap(vUv * uScale + uOffset);',
    '  vec4 ma = texture2D(uA, p), mb = texture2D(uB, p), mc = texture2D(uC, p);',
    '  float t = uT;',
    '  vec2 d = vec2(0.0);',
    '#if defined(FX_SWAY)',
    '  if (mb.r * uSway.x > 0.001) d += mb.r * uSway.x * swayAt(p, t * uSway.y);',
    '  if (mb.g * uSway.z > 0.001) d += mb.g * uSway.z * swayAt(p + 3.7, t * uSway.w);',
    '#endif',
    '#if defined(FX_HAZE)',
    '  float hw = mc.r * uHaze.x;',
    '  if (hw > 0.001) { float s = t * uHaze.y;',
    '    d += hw * 0.003 * vec2(noise(p * vec2(50.0, 30.0) + vec2(0.0, s * 2.0)) - 0.5, noise(p * vec2(30.0, 60.0) + vec2(s * 1.7, 9.0)) - 0.5); }',
    '#endif',
    '#if defined(FX_BREATHE)',
    // breathing: the area swells away from its resting side and settles,
    // a quick inhale and a slower exhale
    '  float bw = mc.a * uBreath.x;',
    '  if (bw > 0.001) { float ph = fract(t * uBreath.y / 60.0);',
    '    float b = ph < 0.4 ? smoothstep(0.0, 0.4, ph) : 1.0 - smoothstep(0.4, 1.0, ph);',
    // each body swells about its own point: the one whose box holds p,
    // or the nearest box in the feathered edge just outside it
    '    vec2 bc = uBreathC[0]; float bd = 1e9;',
    '    for (int i = 0; i < 4; i++) { vec4 bx = uBreathB[i];',
    '      vec2 q = max(bx.xy - p, p - bx.zw); float o = max(max(q.x, q.y), 0.0);',
    '      if (bx.z >= bx.x && o < bd) { bd = o; bc = uBreathC[i]; } }',
    '    d += bw * b * 0.03 * (p - bc) * uBreath.zw; }',
    '#endif',
    '#if defined(FX_AURORA)',
    '  float aw = mc.g * uAur.x, s = t * uAur.y, ax = p.x * uPx.x / uPx.y;',
    '  if (uAur.z > 0.5 && aw > 0.001)',
    '    d += aw * vec2(0.005 * (fbm(vec2(ax * 2.5 + s * 0.035, p.y * 1.2 - s * 0.02)) - 0.5), 0.003 * (noise(vec2(ax * 5.0 - s * 0.04, s * 0.03)) - 0.5));',
    '#endif',
    // a pixel only moves if the pixel it shows also belongs to a moving
    // area, so nothing is dragged in from outside the mask
    '  vec2 q = p - d;',
    '#if defined(FX_SWAY) || defined(FX_HAZE) || defined(FX_AURORA) || defined(FX_BREATHE)',
    '  if (dot(d, d) > 0.0) { vec4 sb = texture2D(uB, snap(q)), sc = texture2D(uC, snap(q));',
    '    float inside = sb.r * step(0.001, uSway.x) + sb.g * step(0.001, uSway.z) + sc.r * step(0.001, uHaze.x) + sc.g * step(0.5, uAur.z) * step(0.001, uAur.x) + sc.a * step(0.001, uBreath.x);',
    '    q = p - d * smoothstep(0.0, 0.5, inside); }',
    '#endif',
    '  vec3 col = pic(q);',
    '#if defined(FX_FLOW)',
    '  for (int i = 0; i < FX_NF; i++) {',
    '    float w = ma[i] * uFlowK[i];',
    '    if (w > 0.002) {',
    '      float ph = fract(t / uFlowP + noise(p * 5.0 + float(i) * 3.0) * 0.5);',
    '      vec2 v = uFlow[i] * uFlowP;',
    '      float k = 1.0 - abs(2.0 * ph - 1.0);',
    '      vec2 s1 = q - v * ph, s2 = q - v * fract(ph + 0.5);',
    '      vec3 c1 = mix(col, pic(s1), texture2D(uA, snap(s1))[i]), c2 = mix(col, pic(s2), texture2D(uA, snap(s2))[i]);',
    '      vec3 c = c1 * k + c2 * (1.0 - k);',
    '      col = mix(col, c, min(1.0, w));',
    '    }',
    '  }',
    '#endif',
    '  float L = lum(col);',
    '#if defined(FX_SHADOW)',
    '  float sh = mc.b * uShadow.x;',
    '  if (sh > 0.001) {',
    '    vec2 sp = p * vec2(uPx.x / uPx.y, 1.0) * 2.2 / uShadow.z + vec2(t * 0.012, t * 0.004) * uShadow.y;',
    '    col *= 1.0 - sh * 0.5 * smoothstep(0.42, 0.68, fbm(sp));',
    '  }',
    '#endif',
    '#if defined(FX_AURORA)',
    '  if (aw > 0.001 && uAur.z > 0.5) {',
    // the aurora in the picture: light runs along its rays and breathes
    // judged on a small neighbourhood, so grain and faintly tinted clouds
    // do not flicker
    '    vec2 o = 3.0 / uPx; vec3 av = (pic(q) + pic(q + vec2(o.x, 0.0)) + pic(q - vec2(o.x, 0.0)) + pic(q + vec2(0.0, o.y)) + pic(q - vec2(0.0, o.y))) / 5.0;',
    '    float glowing = smoothstep(0.1, 0.4, lum(av)) * smoothstep(0.1, 0.3, max(av.r, max(av.g, av.b)) - min(av.r, min(av.g, av.b)));',
    // soft surges of light travel along it; fine rays only shimmer, so a
    // diffuse aurora does not turn into stripes
    '    float rays = noise(vec2(ax * 30.0 + fbm(vec2(ax * 2.0, s * 0.05)) * 6.0, p.y * 2.0 + s * 0.25));',
    '    float surge = fbm(vec2(ax * 1.6 - s * 0.05, p.y * 1.2 + s * 0.015));',
    '    col *= 1.0 + aw * glowing * (0.07 * (rays - 0.5) + 0.45 * (surge - 0.5));',
    '  } else if (aw > 0.001) {',
    '    float h = clamp((p.y - uAurBox.y) / max(0.001, uAurBox.w - uAurBox.y), 0.0, 1.0);',
    '    float yb = 0.7 + 0.45 * (fbm(vec2(ax * 1.3 + s * 0.02, s * 0.01)) - 0.5);',
    '    float up = yb - h;',
    '    float inten = up > 0.0 ? exp(-up * 3.5) * smoothstep(0.0, 0.03, up) : 0.0;',
    '    float r = 0.4 + 0.6 * noise(vec2(ax * 28.0 + fbm(vec2(ax * 3.0, s * 0.05)) * 8.0, s * 0.2));',
    '    col += mix(uAurC1, uAurC2, clamp(up * 1.8, 0.0, 1.0)) * aw * inten * r * smoothstep(0.65, 0.15, L);',
    '  }',
    '#endif',
    // the time of day grades the picture; stars and lights come after it, so
    // they glow at night instead of darkening with it
    // colors fade in the dark, as the eye sees at night
    '  col = mix(col, vec3(lum(col)), uDayMul.w) * uDayMul.rgb;',
    '  col = mix(col, col * (0.55 + 0.9 * uDayTint.rgb), uDayTint.a);',
    '#if defined(FX_STARS)',
    '  float stw = mb.a * uStars.w;',
    '  if (stw > 0.01) {',
    '    float dark = smoothstep(0.55, 0.15, L);',
    '#ifdef FX_PIX',
    '    {',
    '      float cell = floor(11.0 / sqrt(uStars.x) + 1.0);',
    '      vec2 tp = floor(p * uTex), id = floor(tp / cell);',
    '      vec2 rel = tp - id * cell - floor(vec2(hash(id), hash(id + 7.1)) * cell);',
    '      float big = step(0.85, hash(id + 3.3));',
    '      float on = (rel.x == 0.0 && rel.y == 0.0) ? 1.0 : (big > 0.0 && abs(rel.x) + abs(rel.y) == 1.0 ? 0.45 : 0.0);',
    '      float tw = 1.0 - uStars.z * 0.5 * (0.5 + 0.5 * sin(t * (0.6 + 2.0 * hash(id + 1.7)) + hash(id) * 30.0));',
    '      tw = floor(tw * 3.0 + 0.5) / 3.0;',
    '      col += uStarC * on * tw * stw * dark * step(0.25, hash(id + 5.0)) * (0.5 + 0.5 * hash(id + 9.0));',
    '    }',
    '#else',
    '    {',
    '      float cellPx = 26.0 / sqrt(uStars.x);',
    '      vec2 qp = p * uPx / cellPx, id = floor(qp);',
    '      vec2 dp = (fract(qp) - 0.15 - 0.7 * vec2(hash(id), hash(id + 7.1))) * cellPx;',
    '      float big = pow(hash(id + 3.3), 6.0);',
    '      float r = (0.6 + 2.0 * big) * uStars.y;',
    '      float b = exp(-dot(dp, dp) / (r * r));',
    '      float tw = 1.0 - uStars.z * 0.5 * (0.5 + 0.5 * sin(t * (0.6 + 2.0 * hash(id + 1.7)) + hash(id) * 30.0));',
    '      col += uStarC * b * tw * stw * dark * step(0.2, hash(id + 5.0)) * (0.35 + 0.65 * hash(id + 9.0));',
    '    }',
    '#endif',
    '  }',
    '  if (uShoot.y > 0.5 && mb.a > 0.01) {',
    '    float period = 180.0 / max(0.1, uShoot.x);',
    '    vec2 pp = p * uPx;',
    '    for (int i = 0; i < 3; i++) {',
    '      float fi = float(i), k = t / period + fi * 0.37, c = floor(k);',
    '      float a = (fract(k) * period - hash(vec2(c, fi)) * (period - 1.1)) / 1.1;',
    '      if (a > 0.0 && a < 1.0) {',
    '        vec2 st = mix(uStarBox.xy, uStarBox.zw, vec2(hash(vec2(c, fi + 11.0)), 0.6 * hash(vec2(c, fi + 23.0))));',
    '        float ang = radians(20.0 + 20.0 * hash(vec2(c, fi + 41.0)));',
    '        vec2 dir = vec2(cos(ang) * (hash(vec2(c, fi + 31.0)) < 0.5 ? -1.0 : 1.0), sin(ang));',
    '        float fade = smoothstep(0.0, 0.1, a) * smoothstep(1.0, 0.6, a), b;',
    '#ifdef FX_PIX',
    '        {',
    // pixel art: a 2:1 staircase of texels, the head moving a texel at a
    // time, the tail fading in steps
    '          vec2 tp = floor(p * uTex), st0 = floor(st * uTex);',
    '          float sx = dir.x < 0.0 ? -1.0 : 1.0, n = floor(a * uTex.y * 0.5 * uShoot.z);',
    '          vec2 head = st0 + vec2(sx * n, floor(n * 0.5));',
    '          float dx = (head.x - tp.x) * sx, dy = head.y - tp.y, len = max(4.0, floor(uTex.y * 0.04 * uShoot.z));',
    '          float on = step(0.0, dx) * step(dx, len) * step(abs(dy - floor(dx * 0.5)), 0.1);',
    '          b = on * (dx < 0.5 ? 1.0 : (floor((1.0 - dx / len) * 3.0) + 1.0) / 4.0) * 1.2;',
    '          fade = floor(fade * 3.0 + 0.5) / 3.0;',
    '        }',
    '#else',
    '        {',
    '          vec2 rel = pp - (st * uPx + dir * uPx.y * 0.35 * uShoot.z * a);',
    '          float along = -dot(rel, dir), across = abs(dot(rel, vec2(-dir.y, dir.x)));',
    '          b = step(-1.3, along) * smoothstep(uPx.y * 0.12 * uShoot.z, 0.0, along) * exp(-across * across / 1.69) * 1.6;',
    '        }',
    '#endif',
    '        col += uStarC * b * fade * mb.a;',
    '      }',
    '    }',
    '  }',
    '#endif',
    '#if defined(FX_LIGHTS)',
    '  vec2 asp = vec2(uPx.x / uPx.y, 1.0);',
    '  for (int i = 0; i < FX_NL; i++) {',
    '    if (i >= uLN) break;',
    '    vec4 l = uL[i];',
    '    if (l.w > 0.001) {',
    '      float g;',
    '#ifdef FX_PIX',
    '      {',
    // pixel art: the light's own texel shines, around it a diamond (small
    // lights) or a disc of texels in dithered steps
    '        vec2 tv = floor(p * uTex) - floor(l.xy * uTex);',
    '        float R = max(1.5, l.z * uTex.y), dist = R < 5.0 ? abs(tv.x) + abs(tv.y) : length(tv);',
    '        g = dist < 0.5 ? 1.0 : floor(clamp(1.0 - dist / R, 0.0, 1.0) * 3.0 + bayer(tv)) / 3.0 * 0.5;',
    '      }',
    '#else',
    '      {',
    '        vec2 v = (p - l.xy) * asp;',
    '        float d2 = dot(v, v) / (l.z * l.z);',
    '        g = exp(-d2 * 3.0) * 0.55 + exp(-d2 * 30.0) * 0.8;',
    '      }',
    '#endif',
    '      col += uLC[i] * g * l.w;',
    '    }',
    '  }',
    '#endif',
    '  col += uFlash * (col * 1.2 + uFlashC * 0.12);',
    '  gl_FragColor = vec4(col, 1.0);',
    '}',
  ].join('\n');

  var GLSL_GLOW = GLSL_COMMON + [
    'uniform sampler2D uScene;',
    'uniform vec2 uLight;',
    'uniform vec4 uRay;',     // amount, threshold, length, on
    'uniform vec3 uRayC;',
    'uniform vec4 uBloom;',   // amount, threshold, radius, on
    'uniform float uT, uAspect;',
    'vec3 sc(vec2 u) { return texture2D(uScene, vec2(u.x, 1.0 - u.y)).rgb; }',
    'void main() {',
    '  vec3 o = vec3(0.0);',
    '#if defined(FX_RAYS)',
    '  if (uRay.w > 0.5) {',
    '    vec2 dl = (vUv - uLight) * (uRay.z / 40.0), c = vUv;',
    '    float dec = 1.0, ws = 0.0;',
    '    vec3 acc = vec3(0.0);',
    '    for (int i = 0; i < 40; i++) {',
    '      c -= dl;',
    '      vec3 s = sc(c);',
    '      acc += s * max(0.0, lum(s) - uRay.y) / (1.0 - uRay.y + 0.001) * dec;',
    '      ws += dec;',
    '      dec *= 0.955;',
    '    }',
    '    vec2 r = (vUv - uLight) * vec2(uAspect, 1.0);',
    '    float ang = atan(r.y, r.x);',
    '    float shafts = 0.5 + 0.5 * noise(vec2(ang * 9.0 + uT * 0.04, uT * 0.07));',
    '    o += acc / ws * uRay.x * shafts * uRayC * 0.9;',
    '  }',
    '#endif',
    '#if defined(FX_BLOOM)',
    '  if (uBloom.w > 0.5) {',
    '    vec3 acc = vec3(0.0);',
    '    for (int i = 0; i < 12; i++) {',
    '      float a = float(i) * 2.39996, rr = uBloom.z * (0.3 + 0.7 * fract(float(i) * 0.618));',
    '      vec3 s = sc(vUv + vec2(cos(a) / uAspect, sin(a)) * rr);',
    '      acc += s * max(0.0, lum(s) - uBloom.y);',
    '    }',
    '    o += acc / 12.0 * uBloom.x * 1.2;',
    '  }',
    '#endif',
    '  gl_FragColor = vec4(o, 1.0);',
    '}',
  ].join('\n');

  // Misted glass for glass_rain: the scene blurred once at a quarter of the
  // screen, which costs a sixteenth of doing it per screen pixel.
  var GLSL_MIST = GLSL_COMMON + [
    'uniform sampler2D uScene;',
    'uniform float uR, uAspect;',
    'void main() {',
    '  vec3 c = vec3(0.0);',
    '  for (int i = 0; i < 12; i++) { float an = float(i) * 2.39996, rr = uR * sqrt((float(i) + 0.5) / 12.0);',
    '    vec2 u = vUv + vec2(cos(an) / uAspect, sin(an)) * rr;',
    '    c += texture2D(uScene, vec2(u.x, 1.0 - u.y)).rgb; }',
    '  gl_FragColor = vec4(c / 12.0, 1.0);',
    '}',
  ].join('\n');

  var GLSL_FINAL = GLSL_COMMON + [
    'uniform sampler2D uScene, uGlow, uB, uMist;',
    'uniform vec2 uScale, uOffset, uTex;',
    'uniform float uPix, uT, uGlowOn;',
    'uniform vec4 uWater;',     // strength, speed, wave length, reflect
    'uniform vec4 uWater2;',    // glints, reflection strength
    'uniform vec4 uWaterBox;',
    'uniform vec3 uGlint;',
    'uniform vec4 uGlass;',     // amount, speed, drop size, mist
    'uniform vec4 uCrt;',       // amount, fringe, glitch now, grain
    'uniform float uAspect;',
    'vec3 sc(vec2 u) { return texture2D(uScene, vec2(u.x, 1.0 - u.y)).rgb; }',
    // Drops resting on the glass: one per cell, they form, sit and dry up.
    // Returns the direction from the drop's center (scaled by its radius) and
    // how much of the pixel the drop covers.
    '#if defined(FX_GLASS)',
    'vec3 beads(vec2 q, float n, float t) {',
    '  vec2 g = q * n, id = floor(g), f = fract(g) - 0.5;',
    '  float h = hash(id), h2 = hash(id + 17.3);',
    '  vec2 d = f - (vec2(h, h2) - 0.5) * 0.6;',
    '  float life = fract(t * 0.025 + h * 9.1);',
    // sizes vary a lot, and many cells stay empty, so it never looks like a grid
    '  float r = (0.05 + 0.3 * h2 * h2) * step(0.3, fract(h * 13.7)) * smoothstep(0.0, 0.05, life) * (1.0 - smoothstep(0.55, 1.0, life));',
    '  return vec3(d / max(r, 0.001), smoothstep(r, r * 0.75, length(d)));',
    '}',
    // Drops running down: tall cells, one drop each that slips in jerks along
    // a wavy path and wipes a clear trail dotted with droplets behind it.
    // Returns direction, drop cover, droplet cover, clear trail.
    'vec4 runs(vec2 q, float n, float t, out float trail) {',
    '  vec2 g = vec2(q.x * n, q.y * n / 4.0), id = floor(g), f = fract(g);',
    '  float h = hash(id), h2 = hash(id + 31.7);',
    '  if (h2 < 0.35) { trail = 0.0; return vec4(0.0); }',
    '  float ph = fract(t * (0.05 + 0.06 * h2) + h * 7.3);',
    '  float y = ph + 0.035 * sin(ph * 37.0 + h * 9.0);',
    '  float x = 0.5 + (h - 0.5) * 0.5 + 0.06 * sin(f.y * 13.0 + h * 40.0);',
    '  float r = 0.15 + 0.1 * h2;',
    '  vec2 d = vec2(f.x - x, (f.y - y) * 4.0 * 0.8);',
    '  float drop = smoothstep(r, r * 0.75, length(d)) * smoothstep(0.0, 0.03, ph);',
    '  float behind = step(f.y, y) * smoothstep(y - 0.55, y, f.y);',
    '  trail = smoothstep(r * 0.7, r * 0.25, abs(f.x - x)) * behind;',
    '  float k = floor(f.y * 22.0), hk = hash(vec2(k, id.x + h));',
    '  vec2 dd = vec2(f.x - x - (hk - 0.5) * r * 0.6, (fract(f.y * 22.0) - 0.5) * 4.0 / 22.0);',
    '  float rr = r * (0.2 + 0.3 * hk) * step(0.4, hk);',
    '  float dots = smoothstep(rr, rr * 0.6, length(dd)) * behind;',
    '  vec2 nrm = drop > dots ? d / r : dd / max(rr, 0.001);',
    '  return vec4(nrm, max(drop, dots), 0.0);',
    '}',
    '#endif',
    'void main() {',
    '  vec3 col = sc(vUv);',
    '  vec2 p = vUv * uScale + uOffset;',
    '#ifdef FX_PIX',
    '  p = (floor(p * uTex) + 0.5) / uTex;',
    '#endif',
    '#if defined(FX_WATER)',
    '  float w = uWater.x > 0.001 ? texture2D(uB, p).b : 0.0;',
    '  if (w > 0.002) {',
    '    vec2 su = (p - uOffset) / uScale;',
    '    float depth = clamp((p.y - uWaterBox.y) / max(0.001, uWaterBox.w - uWaterBox.y), 0.0, 1.0);',
    '    float s = uT * uWater.y, fr = mix(300.0, 70.0, depth) / uWater.z, amp = uWater.x * (0.3 + 1.5 * depth);',
    '    vec2 r = vec2(0.0022 * amp * (sin(p.y * fr + s * 1.6 + noise(p * vec2(6.0, 40.0) + s * 0.2) * 4.0) + 0.5 * sin(p.y * fr * 0.37 - s + p.x * 7.0)),',
    '                  0.0012 * amp * sin(p.y * fr * 0.5 + p.x * 11.0 + s * 1.1));',
    '#ifdef FX_PIX',
    '    r = floor(r * uTex + 0.5) / uTex;',
    '#endif',
    '    vec3 wc = sc(su + r / uScale);',
    '    if (uWater.w > 0.5) {',
    '      vec2 m = vec2(p.x, 2.0 * uWaterBox.y - p.y) + r * vec2(1.0, 2.5);',
    '      wc = mix(wc, sc((m - uOffset) / uScale) * vec3(0.78, 0.84, 0.95), uWater2.y * mix(0.85, 0.55, depth));',
    '    }',
    '    float g = pow(noise(vec2(p.x * 140.0, p.y * mix(900.0, 250.0, depth)) + vec2(s * 0.6, -s * 0.25)), 10.0);',
    '    wc += uGlint * g * uWater2.x * (0.25 + 2.0 * lum(wc));',
    '    col = mix(col, wc, w);',
    '  }',
    '#endif',
    '#if defined(FX_GLASS)',
    '  if (uGlass.x > 0.001) {',
    '    vec2 q = vec2(vUv.x * uAspect, vUv.y);',
    '    float n = 6.0 / uGlass.z, t = uT * uGlass.y, trail;',
    '    vec3 b1 = beads(q, n * 1.8, t), b2 = beads(q + 0.37, n * 5.0, t + 5.0);',
    '    vec4 rn = runs(q, n, t, trail);',
    '    vec2 nrm = rn.z > 0.0 ? rn.xy : (b1.z > 0.0 ? b1.xy : b2.xy);',
    '    float m = max(rn.z, max(b1.z, b2.z)), a = min(1.0, uGlass.x);',
    // the glass between drops is misted; trails wiped by running drops are clear
    '    if (uGlass.w > 0.001) {',
    '      vec3 bl = texture2D(uMist, vec2(vUv.x, 1.0 - vUv.y)).rgb * 0.92 + 0.03;',
    '      col = mix(col, bl, a * min(1.0, uGlass.w * 1.5) * (1.0 - trail));',
    '    }',
    // each drop is a small lens: the picture behind it, sharp and flipped
    '    float e = length(nrm);',
    '    vec3 dc = sc(vUv - vec2(nrm.x / uAspect, nrm.y) * 0.03 * uGlass.z * min(1.0, uGlass.x + 0.3));',
    '    dc *= 1.0 - 0.35 * smoothstep(0.55, 1.0, e);',
    '    dc += 0.35 * pow(max(0.0, dot(nrm, vec2(-0.45, -0.6))), 6.0);',
    '    col = mix(col, dc, m * a);',
    '  }',
    '#endif',
    '#if defined(FX_RAYS) || defined(FX_BLOOM)',
    '  if (uGlowOn > 0.5) {',
    '#ifdef FX_PIX',
    // pixel art: the glow per texel, posterized with a dither
    '      vec2 su = (p - uOffset) / uScale;',
    '      col += floor(texture2D(uGlow, vec2(su.x, 1.0 - su.y)).rgb * 4.0 + bayer(p * uTex)) / 4.0;',
    '#else',
    '    col += texture2D(uGlow, vec2(vUv.x, 1.0 - vUv.y)).rgb;',
    '#endif',
    '  }',
    '#endif',
    // an old screen: red and blue pulled apart towards the edges, during a
    // glitch some bands torn sideways, a faint flicker and grain. The shift is
    // added as a difference, so water and drops drawn above stay in place.
    '#ifdef FX_CRT',
    '  if (uCrt.x > 0.001) {',
    '    float tk = floor(uT * 14.0), band = floor(vUv.y * 40.0);',
    '    float torn = uCrt.z * step(0.8, hash(vec2(band, tk)));',
    '    vec2 sh = vec2((hash(vec2(band, tk + 3.0)) - 0.5) * 0.05 * torn, 0.0);',
    '    vec2 fr = (vUv - 0.5) * 0.008 * uCrt.y * uCrt.x;',
    '    vec3 base = sc(vUv);',
    '    col += vec3(sc(vUv + sh + fr).r, sc(vUv + sh).g, sc(vUv + sh - fr).b) - base;',
    '    col *= 1.0 + 0.02 * uCrt.x * sin(uT * 47.0);',
    '    col += (hash(gl_FragCoord.xy + fract(uT * 7.0) * 113.0) - 0.5) * 0.05 * uCrt.w;',
    '  }',
    '#endif',
    '  gl_FragColor = vec4(col, 1.0);',
    '}',
  ].join('\n');

  // How many of each picture effect one wallpaper may have: they share mask
  // channels and uniform slots. The server checks the same limits.
  var PICTURE_SLOTS = { flow: 4, sway: 2, water: 1, stars: 1, haze: 1, aurora: 1, cloud_shadows: 1, breathe: 1, lights: 2, light_rays: 1, bloom: 1, lightning: 1, glass_rain: 1, daylight: 1, crt: 1 };

  function compile(gl, vs, fs) {
    function shader(type, src) {
      var s = gl.createShader(type);
      gl.shaderSource(s, src);
      gl.compileShader(s);
      if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s));
      return s;
    }
    var p = gl.createProgram();
    gl.attachShader(p, shader(gl.VERTEX_SHADER, vs));
    gl.attachShader(p, shader(gl.FRAGMENT_SHADER, fs));
    gl.bindAttribLocation(p, 0, 'a');
    gl.linkProgram(p);
    if (!gl.getProgramParameter(p, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(p));
    var u = {}, n = gl.getProgramParameter(p, gl.ACTIVE_UNIFORMS);
    for (var i = 0; i < n; i++) {
      var name = gl.getActiveUniform(p, i).name.replace(/\[0\]$/, '');
      u[name] = gl.getUniformLocation(p, name);
    }
    return { p: p, u: u };
  }

  function texture(gl, nearest) {
    var t = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, t);
    var f = nearest ? gl.NEAREST : gl.LINEAR;
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, f);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, f);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    return t;
  }

  function target(gl, w, h) {
    var tex = texture(gl, false);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, w, h, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
    var fb = gl.createFramebuffer();
    gl.bindFramebuffer(gl.FRAMEBUFFER, fb);
    gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, tex, 0);
    gl.bindFramebuffer(gl.FRAMEBUFFER, null);
    return { tex: tex, fb: fb, w: w, h: h };
  }

  // A grey mask of the areas in picture space, softened by feather (a
  // fraction of the picture width). Sway masks grow from 0 at their anchor
  // to 1 at the far side, so a tree moves at its crown and not at its root.
  function maskOf(area, mw, mh, feather, anchor) {
    var c = canvas(mw, mh), g = c.getContext('2d');
    g.fillStyle = '#000';
    g.fillRect(0, 0, mw, mh);
    g.filter = feather > 0 ? 'blur(' + Math.max(0.5, feather * mw) + 'px)' : 'none';
    polygons(area).forEach(function (poly) {
      var b = bbox(poly);
      var x0 = b[0] * mw, y0 = b[1] * mh, x1 = b[2] * mw, y1 = b[3] * mh;
      if (anchor) {
        var gr = anchor === 'top' ? g.createLinearGradient(0, y0, 0, y1) :
          anchor === 'left' ? g.createLinearGradient(x0, 0, x1, 0) :
          anchor === 'right' ? g.createLinearGradient(x1, 0, x0, 0) : g.createLinearGradient(0, y1, 0, y0);
        gr.addColorStop(0, '#000');
        gr.addColorStop(0.35, '#555');
        gr.addColorStop(1, '#fff');
        g.fillStyle = gr;
      } else {
        g.fillStyle = '#fff';
      }
      g.beginPath();
      poly.forEach(function (pt, i) { if (i) g.lineTo(pt[0] * mw, pt[1] * mh); else g.moveTo(pt[0] * mw, pt[1] * mh); });
      g.closePath();
      g.fill();
    });
    var d = g.getImageData(0, 0, mw, mh).data, out = new Float32Array(mw * mh);
    for (var i = 0; i < out.length; i++) out[i] = d[i * 4] / 255;
    return out;
  }

  // Mean over a (2r+1) square around every pixel, clamped at the borders.
  function boxMean(src, w, h, r) {
    var tmp = new Float32Array(w * h), out = new Float32Array(w * h), x, y, s, n;
    for (y = 0; y < h; y++) {
      var row = y * w;
      s = 0; n = 0;
      for (x = 0; x <= Math.min(r, w - 1); x++) { s += src[row + x]; n++; }
      for (x = 0; x < w; x++) {
        tmp[row + x] = s / n;
        var add = x + r + 1, sub = x - r;
        if (add < w) { s += src[row + add]; n++; }
        if (sub >= 0) { s -= src[row + sub]; n--; }
      }
    }
    // vertical pass a whole row at a time, so memory is read in order
    var col = new Float64Array(w), k;
    n = 0;
    function addRow(y, sign) { var o = y * w; for (var i = 0; i < w; i++) col[i] += sign * tmp[o + i]; }
    for (y = 0; y <= Math.min(r, h - 1); y++) { addRow(y, 1); n++; }
    for (y = 0; y < h; y++) {
      k = y * w;
      for (x = 0; x < w; x++) out[k + x] = col[x] / n;
      if (y + r + 1 < h) { addRow(y + r + 1, 1); n++; }
      if (y - r >= 0) { addRow(y - r, -1); n--; }
    }
    return out;
  }

  // Edge-aware refinement of masks: a color guided filter (He, Sun and Tang)
  // with the picture as the guide. A mask traced roughly along a ridge ends
  // up following the ridge pixel by pixel, while flat parts keep their soft
  // edge. The coefficients are computed at a quarter of the size and applied
  // at full size (the fast variant), so a 2048-pixel mask takes a moment
  // once at load.
  //
  // Building it takes a few steps, each a few tens of milliseconds, so the
  // page runs them between frames (see picture's load).
  function guideSteps(img, crop, mw, mh, done) {
    var G = { w: mw, h: mh, I: null, low: null, stats: {} }, d;
    var s = mw > 256 ? 4 : 1;
    G.lw = Math.max(1, Math.round(mw / s)); G.lh = Math.max(1, Math.round(mh / s));
    return [
      function () {
        var c = canvas(mw, mh), g = c.getContext('2d', { willReadFrequently: true });
        var iw = img.naturalWidth, ih = img.naturalHeight;
        g.drawImage(img, crop[0] * iw, crop[1] * ih, (crop[2] - crop[0]) * iw, (crop[3] - crop[1]) * ih, 0, 0, mw, mh);
        // a picture from another origin cannot be read: masks stay as traced
        try { d = g.getImageData(0, 0, mw, mh).data; } catch (err) { G = null; }
      },
      function () {
        if (!G) return;
        var n = mw * mh, I = [new Float32Array(n), new Float32Array(n), new Float32Array(n)];
        for (var i = 0; i < n; i++) { I[0][i] = d[i * 4] / 255; I[1][i] = d[i * 4 + 1] / 255; I[2][i] = d[i * 4 + 2] / 255; }
        d = null;
        G.I = I;
      },
      // photo grain and JPEG blocks are not edges: smooth them out of the guide
      function () { if (G && mw > 256) G.I[0] = boxMean(G.I[0], mw, mh, 1); },
      function () { if (G && mw > 256) G.I[1] = boxMean(G.I[1], mw, mh, 1); },
      function () { if (G && mw > 256) G.I[2] = boxMean(G.I[2], mw, mh, 1); },
      function () {
        if (G) G.low = G.I.map(function (ch) { return shrink(ch, mw, mh, G.lw, G.lh); });
        done(G);
      }
    ];
  }

  function shrink(src, w, h, lw, lh) {
    var out = new Float32Array(lw * lh), cnt = new Float32Array(lw * lh);
    for (var y = 0; y < h; y++) {
      var ly = Math.min(lh - 1, Math.floor(y * lh / h));
      for (var x = 0; x < w; x++) {
        var k = ly * lw + Math.min(lw - 1, Math.floor(x * lw / w));
        out[k] += src[y * w + x]; cnt[k]++;
      }
    }
    for (var i = 0; i < out.length; i++) out[i] /= cnt[i] || 1;
    return out;
  }

  // Box statistics of the guide for one radius: means and the inverse of
  // the regularized color covariance, shared by every mask.
  function guideStats(G, r, eps) {
    var key = r + ':' + eps;
    if (G.stats[key]) return G.stats[key];
    var L = G.low, w = G.lw, h = G.lh, n = w * h;
    var m = L.map(function (ch) { return boxMean(ch, w, h, r); });
    function prod(a, b) { var o = new Float32Array(n); for (var i = 0; i < n; i++) o[i] = L[a][i] * L[b][i]; return boxMean(o, w, h, r); }
    var rr = prod(0, 0), rg = prod(0, 1), rb = prod(0, 2), gg = prod(1, 1), gb = prod(1, 2), bb = prod(2, 2);
    var inv = [0, 1, 2, 3, 4, 5].map(function () { return new Float32Array(n); });
    for (var i = 0; i < n; i++) {
      var a = rr[i] - m[0][i] * m[0][i] + eps, b = rg[i] - m[0][i] * m[1][i], c = rb[i] - m[0][i] * m[2][i];
      var e = gg[i] - m[1][i] * m[1][i] + eps, f = gb[i] - m[1][i] * m[2][i], k = bb[i] - m[2][i] * m[2][i] + eps;
      var A = e * k - f * f, B = c * f - b * k, C = b * f - c * e;
      var det = a * A + b * B + c * C || 1e-9;
      inv[0][i] = A / det; inv[1][i] = B / det; inv[2][i] = C / det;
      inv[3][i] = (a * k - c * c) / det; inv[4][i] = (b * c - a * f) / det; inv[5][i] = (a * e - b * b) / det;
    }
    return (G.stats[key] = { m: m, inv: inv });
  }

  function snapMask(G, p, radius) {
    var w = G.lw, h = G.lh, n = w * h, L = G.low;
    var r = Math.max(1, Math.round(radius * w)), eps = 0.01;
    var S = guideStats(G, r, eps), m = S.m, inv = S.inv;
    var pl = shrink(p, G.w, G.h, w, h), mp = boxMean(pl, w, h, r);
    var ip = [0, 1, 2].map(function (k) { var o = new Float32Array(n); for (var i = 0; i < n; i++) o[i] = L[k][i] * pl[i]; return boxMean(o, w, h, r); });
    var A = [new Float32Array(n), new Float32Array(n), new Float32Array(n)], B = new Float32Array(n);
    for (var i = 0; i < n; i++) {
      var c0 = ip[0][i] - m[0][i] * mp[i], c1 = ip[1][i] - m[1][i] * mp[i], c2 = ip[2][i] - m[2][i] * mp[i];
      var a0 = inv[0][i] * c0 + inv[1][i] * c1 + inv[2][i] * c2;
      var a1 = inv[1][i] * c0 + inv[3][i] * c1 + inv[4][i] * c2;
      var a2 = inv[2][i] * c0 + inv[4][i] * c1 + inv[5][i] * c2;
      A[0][i] = a0; A[1][i] = a1; A[2][i] = a2;
      B[i] = mp[i] - a0 * m[0][i] - a1 * m[1][i] - a2 * m[2][i];
    }
    A = A.map(function (ch) { return boxMean(ch, w, h, r); });
    B = boxMean(B, w, h, r);
    // apply at full size, the coefficients interpolated bilinearly
    var W = G.w, H = G.h, I = G.I, out = new Float32Array(W * H);
    for (var y = 0; y < H; y++) {
      var fy = Math.max(0, Math.min(h - 1, (y + 0.5) * h / H - 0.5)), y0 = Math.floor(fy), y1 = Math.min(h - 1, y0 + 1), ty = fy - y0;
      for (var x = 0; x < W; x++) {
        var fx = Math.max(0, Math.min(w - 1, (x + 0.5) * w / W - 0.5)), x0 = Math.floor(fx), x1 = Math.min(w - 1, x0 + 1), tx = fx - x0;
        var i00 = y0 * w + x0, i01 = y0 * w + x1, i10 = y1 * w + x0, i11 = y1 * w + x1;
        var k00 = (1 - tx) * (1 - ty), k01 = tx * (1 - ty), k10 = (1 - tx) * ty, k11 = tx * ty;
        var j = y * W + x, q = B[i00] * k00 + B[i01] * k01 + B[i10] * k10 + B[i11] * k11;
        for (var ch = 0; ch < 3; ch++) {
          var a = A[ch];
          q += (a[i00] * k00 + a[i01] * k01 + a[i10] * k10 + a[i11] * k11) * I[ch][j];
        }
        // the filter's soft band, tightened so the edge is crisp
        out[j] = Math.max(0, Math.min(1, (q - 0.15) / 0.7));
      }
    }
    return out;
  }

  // The light of the hour, for the daylight effect: how dark it is (night,
  // 0 to 1, from the real time and the picture's own light) and the multiply
  // color and tint the scene pass applies. Keyframes in hours around sunrise
  // and sunset; between them it blends, round the clock.
  var DAY_KEYS = [
    // hour offset from: 'r' sunrise or 's' sunset, darkness, tint, strength
    ['r', -1.0, 1.0, '#5a6ad0', 0.12], ['r', -0.2, 0.55, '#ff9f8a', 0.28], ['r', 0.8, 0.15, '#ffc89a', 0.22],
    ['r', 2.5, 0.0, '#ffffff', 0.0], ['s', -2.5, 0.0, '#ffffff', 0.0], ['s', -0.8, 0.08, '#ffb050', 0.35],
    ['s', 0.0, 0.35, '#ff7a5a', 0.35], ['s', 0.6, 0.7, '#8a6ad0', 0.25], ['s', 1.2, 1.0, '#5a6ad0', 0.12],
  ];
  var BASE_DARK = { day: 0, dusk: 0.4, night: 1 };
  // the time of day moves slowly: worked out once a second (ten times a
  // second for a fast demo cycle) instead of every frame
  var dayCache = { at: -1e9, key: '', state: null };
  function dayNow(o) {
    var now = Date.now(), key = o.sunrise + ',' + o.sunset + ',' + o.cycle;
    if (key !== dayCache.key || now - dayCache.at >= (o.cycle > 0 ? 100 : 1000)) {
      dayCache = { at: now, key: key, state: dayState(o, new Date(now)) };
    }
    return dayCache.state;
  }

  function dayState(o, date) {
    var h = o.cycle > 0
      ? (date.getTime() / 60000 / o.cycle * 24) % 24
      : date.getHours() + date.getMinutes() / 60 + date.getSeconds() / 3600;
    var keys = DAY_KEYS.map(function (k) { return [((k[0] === 'r' ? o.sunrise : o.sunset) + k[1] + 24) % 24, k[2], parseColor(k[3]), k[4]]; });
    keys.sort(function (a, b) { return a[0] - b[0]; });
    var i = 0;
    while (i < keys.length && keys[i][0] <= h) i++;
    var a = keys[(i + keys.length - 1) % keys.length], b = keys[i % keys.length];
    var span = (b[0] - a[0] + 24) % 24 || 24, f = ((h - a[0] + 24) % 24) / span;
    var dark = a[1] + (b[1] - a[1]) * f, ta = (a[3] + (b[3] - a[3]) * f) * o.amount;
    var tint = [0, 1, 2].map(function (c) { return (a[2][c] + (b[2][c] - a[2][c]) * f) / 255; });
    // a picture that already shows night is not darkened again, it lightens
    // by day; darken toward a deep blue, lighten toward a soft warm white
    var d = (dark - (BASE_DARK[o.base] || 0)) * o.amount, night = [0.1, 0.16, 0.4], dayc = [1.16, 1.12, 1.04];
    var mul = [0, 1, 2].map(function (c) {
      // amount goes up to 1.5: the darkening is capped so no channel goes below its night tint
      return d >= 0 ? 1 + (night[c] - 1) * Math.min(1, d * o.night) : 1 + (dayc[c] - 1) * -d;
    });
    return { night: dark, mul: mul, desat: Math.min(1, Math.max(0, d) * o.night) * 0.6, tint: [tint[0], tint[1], tint[2], ta] };
  }

  function lightLevel(mode, t, ph, speed) {
    var s = t * speed;
    if (mode === 'pulse') return 0.6 + 0.4 * Math.sin(s * 1.5 + ph * TAU);
    if (mode === 'blink') {
      // windows that are lit for a while, then dark: a random pattern per light
      var k = s / 7 + ph * 13, n = Math.floor(k), f = k - n;
      var on = mulberry32(n * 7919 + Math.floor(ph * 1e6))() > 0.3 ? 1 : 0;
      var next = mulberry32((n + 1) * 7919 + Math.floor(ph * 1e6))() > 0.3 ? 1 : 0;
      var m = clamp((f - 0.9) / 0.1, 0, 1);
      return 0.06 + 0.94 * (on + (next - on) * m);
    }
    if (mode === 'neon') {
      // a sign that buzzes and now and then drops out for a moment
      var k2 = s / 9 + ph * 11, n2 = Math.floor(k2), f2 = k2 - n2;
      var drop = mulberry32(n2 * 104729 + Math.floor(ph * 1e6))() > 0.65 && f2 > 0.5 && f2 < 0.53;
      return drop ? 0.08 : 0.93 + 0.07 * Math.sin(s * 120 + ph * 30);
    }
    if (mode === 'flicker') {
      var a = Math.sin(s * 7.3 + ph * 40) * 0.5 + Math.sin(s * 11.7 + ph * 17) * 0.3 + Math.sin(s * 23.1 + ph * 5) * 0.2;
      return 0.78 + 0.22 * a;
    }
    return 1;
  }

  // Shaders get time modulo this many seconds: float32 loses precision as
  // time grows (after days noise would step and lights jitter). 16384 s is a
  // multiple of the 4 s flow period, so flows continue seamlessly; anything
  // else changes phase once every four and a half hours.
  var SHADER_PERIOD = 16384;

  // Shader code for the effects this wallpaper has, and nothing else.
  // Wallpaper Engine runs WebGL on Direct3D, whose compiler unrolls every
  // loop and inlines every call: with all effects in, the page stood still
  // for one to two seconds before the first frame. Effects that are present
  // but switched off in the settings stay in and are skipped at run time.
  function shaderDefines(byType, px) {
    var d = [];
    function def(name, on) { if (on) d.push('#define ' + name); }
    def('FX_PIX', px);
    def('FX_FLOW', byType.flow);
    def('FX_SWAY', byType.sway);
    def('FX_HAZE', byType.haze);
    def('FX_AURORA', byType.aurora);
    def('FX_BREATHE', byType.breathe);
    def('FX_SHADOW', byType.cloud_shadows);
    def('FX_STARS', byType.stars);
    def('FX_LIGHTS', byType.lights);
    def('FX_RAYS', byType.light_rays);
    def('FX_BLOOM', byType.bloom);
    def('FX_WATER', byType.water);
    def('FX_GLASS', byType.glass_rain);
    def('FX_CRT', byType.crt);
    // loop bounds: the flows and light points there are (at least one, so
    // the loops stay valid when the effect is absent)
    var nl = 0;
    (byType.lights || []).forEach(function (f) { nl += (f.o.points || []).length; });
    d.push('#define FX_NF ' + Math.max(1, (byType.flow || []).length));
    d.push('#define FX_NL ' + Math.max(1, Math.min(32, nl)));
    return d.join('\n') + '\n';
  }

  function picture(cfg, E, gl) {
    var px = !!cfg.pixelated;
    var buf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buf);
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
    gl.enableVertexAttribArray(0);
    gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);

    var imgTex = texture(gl, px), masks = [texture(gl, px), texture(gl, px), texture(gl, px)];
    var scene = null, glow = null, mist = null, ready = false, building = 0, readyAt = -1;
    function now() { return window.performance ? performance.now() : Date.now(); }
    var boxes = { water: [0, 0.7, 1, 1], stars: [0, 0, 1, 0.5], aurora: [0, 0, 1, 0.5] };
    var byType = {};
    E.effects.forEach(function (f) { if (f.picture) (byType[f.type] = byType[f.type] || []).push(f); });
    function first(type) { return byType[type] ? byType[type][0] : null; }
    function live(f) { return f && f.on ? f.o : null; }
    var progs, defs = shaderDefines(byType, px);
    try {
      progs = {
        scene: compile(gl, GLSL_VERTEX, defs + GLSL_SCENE),
        glow: compile(gl, GLSL_VERTEX, defs + GLSL_GLOW),
        fin: compile(gl, GLSL_VERTEX, defs + GLSL_FINAL),
        mist: compile(gl, GLSL_VERTEX, GLSL_MIST),
      };
    } catch (err) {
      console.error('Promptpaper FX: WebGL shader failed: ' + err.message);
      return null;
    }

    // Masks: A = flow 1-4, B = sway 1-2, water, stars, C = haze, aurora,
    // cloud shadows, breathe.
    // The work is a list of steps; load runs them between frames.
    function maskSteps() {
      var img = E.image;
      var iw = (E.crop[2] - E.crop[0]) * img.naturalWidth / E.pixelSize, ih = (E.crop[3] - E.crop[1]) * img.naturalHeight / E.pixelSize;
      // Masks are as sharp as the picture: one mask pixel per picture pixel
      // up to 2048 (pixel art: exactly one per texel).
      var k = Math.min(1, 2048 / Math.max(iw, ih));
      var mw = Math.max(16, Math.round(iw * k)), mh = Math.max(16, Math.round(ih * k));
      var G = null, steps = [], snap = false;
      var chans = [[null, null, null, null], [null, null, null, null], [null, null, null, null]];
      function mask(c, j, f, anchor) {
        steps.push(function () { chans[c][j] = maskOf(f.o.area, mw, mh, f.o.feather, anchor); });
        if (f.o.edges === false) return;
        snap = true;
        // pixel art has crisp edges already: a short reach is enough
        steps.push(function () { if (G) chans[c][j] = snapMask(G, chans[c][j], px ? 0.004 : 0.008); });
      }
      (byType.flow || []).forEach(function (f, i) { mask(0, i, f); });
      (byType.sway || []).forEach(function (f, i) { mask(1, i, f, f.o.anchor); });
      var w = first('water'), s = first('stars'), h = first('haze'), a = first('aurora'), c = first('cloud_shadows');
      if (w) { mask(1, 2, w); boxes.water = bbox(w.o.area); }
      if (s) { mask(1, 3, s); boxes.stars = bbox(s.o.area); }
      if (h) mask(2, 0, h);
      if (a) { mask(2, 1, a); boxes.aurora = bbox(a.o.area); }
      if (c) mask(2, 2, c);
      var br = first('breathe');
      if (br) { mask(2, 3, br); boxes.breathe = polygons(br.o.area).slice(0, 4).map(function (poly) { return bbox([poly]); }); }
      if (snap) steps = guideSteps(img, E.crop, mw, mh, function (g) { G = g; }).concat(steps);
      steps.push(function () {
        chans.forEach(function (ch, k) {
          var data = new Uint8Array(mw * mh * 4);
          for (var j = 0; j < 4; j++) {
            if (!ch[j]) continue;
            for (var i = 0; i < mw * mh; i++) data[i * 4 + j] = Math.round(ch[j][i] * 255);
          }
          gl.bindTexture(gl.TEXTURE_2D, masks[k]);
          gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, mw, mh, 0, gl.RGBA, gl.UNSIGNED_BYTE, data);
        });
      });
      return steps;
    }

    function load() {
      gl.bindTexture(gl.TEXTURE_2D, imgTex);
      // a picture larger than the GPU allows would sample as black: scale
      // it down first (crop and areas are fractions, so they still fit)
      var img = E.image, max = gl.getParameter(gl.MAX_TEXTURE_SIZE) || 4096;
      var k = Math.min(1, max / Math.max(img.naturalWidth, img.naturalHeight));
      if (k < 1) {
        var c = canvas(Math.floor(img.naturalWidth * k), Math.floor(img.naturalHeight * k));
        c.getContext('2d').drawImage(img, 0, 0, c.width, c.height);
        img = c;
      }
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, img);
      // Masks take a moment for a large picture. Build them a step at a
      // time between frames; the plain picture shows meanwhile and the
      // effects fade in once they are ready.
      var steps = maskSteps(), run = ++building;
      ready = false;
      (function next() {
        if (run !== building || gl.isContextLost()) return;
        var t0 = now();
        while (steps.length && now() - t0 < 12) steps.shift()();
        if (steps.length) return setTimeout(next, 0);
        ready = true;
        readyAt = -1;
      })();
    }

    function resize() {
      [scene, glow, mist].forEach(function (r) { if (r) { gl.deleteTexture(r.tex); gl.deleteFramebuffer(r.fb); } });
      scene = target(gl, E.W, E.H);
      glow = target(gl, Math.max(1, E.W >> 1), Math.max(1, E.H >> 1));
      mist = target(gl, Math.max(1, E.W >> 2), Math.max(1, E.H >> 2));
    }

    var lightsU = new Float32Array(128), lightsC = new Float32Array(96);
    var flowU = new Float32Array(8), flowK = new Float32Array(4);
    var flash = { next: 0, start: -10 }, strikes = mulberry32(E.seed + 7919);
    var glitch = { next: 0, until: -1, rnd: mulberry32(E.seed + 4099) };

    function rgb01(c) { var r = parseColor(c); return [r[0] / 255, r[1] / 255, r[2] / 255]; }

    function draw(t) {
      var V = E.view, img = E.image, A = E.audioLevel || 0;
      gl.viewport(0, 0, E.W, E.H);
      gl.clearColor(0, 0, 0, 1);
      if (!ready) return 0;
      if (readyAt < 0) readyAt = now();
      // pixel art is measured in its own pixels, however much it was scaled up
      var iw = (E.crop[2] - E.crop[0]) * img.naturalWidth / E.pixelSize, ih = (E.crop[3] - E.crop[1]) * img.naturalHeight / E.pixelSize;
      var scale = [E.W / V.w, E.H / V.h], offset = [-V.x / V.w, -V.y / V.h];

      // ---- scene
      var P = progs.scene, u = P.u;
      gl.useProgram(P.p);
      gl.bindFramebuffer(gl.FRAMEBUFFER, scene.fb);
      gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, imgTex);
      gl.activeTexture(gl.TEXTURE1); gl.bindTexture(gl.TEXTURE_2D, masks[0]);
      gl.activeTexture(gl.TEXTURE2); gl.bindTexture(gl.TEXTURE_2D, masks[1]);
      gl.activeTexture(gl.TEXTURE3); gl.bindTexture(gl.TEXTURE_2D, masks[2]);
      gl.uniform1i(u.uImg, 0); gl.uniform1i(u.uA, 1); gl.uniform1i(u.uB, 2); gl.uniform1i(u.uC, 3);
      gl.uniform2f(u.uScale, scale[0], scale[1]);
      gl.uniform2f(u.uOffset, offset[0], offset[1]);
      gl.uniform2f(u.uPx, V.w, V.h);
      gl.uniform2f(u.uTex, iw, ih);
      gl.uniform4f(u.uCrop, E.crop[0], E.crop[1], E.crop[2], E.crop[3]);
      gl.uniform1f(u.uT, t % SHADER_PERIOD);
      gl.uniform1f(u.uPix, px ? 1 : 0);

      flowK.fill(0);
      (byType.flow || []).forEach(function (f, i) {
        var o = live(f);
        if (!o) return;
        var ang = o.angle * Math.PI / 180, sp = 0.02 * o.speed;
        // picture fractions per second; the y speed is scaled so an angle
        // means the same direction on a wide picture
        flowU[i * 2] = Math.cos(ang) * sp * ih / iw;
        flowU[i * 2 + 1] = Math.sin(ang) * sp;
        flowK[i] = o.amount;
      });
      gl.uniform2fv(u.uFlow, flowU);
      gl.uniform4fv(u.uFlowK, flowK);
      gl.uniform1f(u.uFlowP, 4);

      var sw = byType.sway || [], s0 = live(sw[0]), s1 = live(sw[1]);
      gl.uniform4f(u.uSway, s0 ? s0.amount : 0, s0 ? s0.speed : 1, s1 ? s1.amount : 0, s1 ? s1.speed : 1);
      var hz = live(first('haze'));
      gl.uniform4f(u.uHaze, hz ? hz.amount : 0, hz ? hz.speed : 1, 0, 0);
      var bt = live(first('breathe'));
      if (bt) {
        // swell away from the resting side, mostly across it
        var an = bt.anchor, side = an === 'left' || an === 'right', bxs = [], cs = [];
        gl.uniform4f(u.uBreath, bt.amount, bt.rate, side ? 1 : 0.35, side ? 0.35 : 1);
        for (var bi = 0; bi < 4; bi++) {
          var bb = boxes.breathe[bi] || [1, 1, 0, 0];
          bxs.push(bb[0], bb[1], bb[2], bb[3]);
          cs.push(an === 'left' ? bb[0] : an === 'right' ? bb[2] : (bb[0] + bb[2]) / 2,
            an === 'top' ? bb[1] : an === 'bottom' ? bb[3] : (bb[1] + bb[3]) / 2);
        }
        gl.uniform4fv(u.uBreathB, bxs);
        gl.uniform2fv(u.uBreathC, cs);
      } else {
        gl.uniform4f(u.uBreath, 0, 0, 0, 0);
      }

      // time of day: grades the picture, and by day stars fade and lights dim
      var dl = live(first('daylight')), day = dl ? dayNow(dl) : null;
      E.night = day ? day.night : 1;
      gl.uniform4f(u.uDayMul, day ? day.mul[0] : 1, day ? day.mul[1] : 1, day ? day.mul[2] : 1, day ? day.desat : 0);
      gl.uniform4f(u.uDayTint, day ? day.tint[0] : 1, day ? day.tint[1] : 1, day ? day.tint[2] : 1, day ? day.tint[3] : 0);
      var lit = day ? 0.12 + 0.88 * day.night : 1;

      var st = live(first('stars'));
      if (st) {
        var sc = rgb01(st.color);
        gl.uniform4f(u.uStars, Math.max(0.05, st.amount), st.size * Math.max(0.6, E.scale), st.twinkle * (1 + A * (st.audio || 0)), day ? day.night : 1);
        gl.uniform3f(u.uStarC, sc[0], sc[1], sc[2]);
        gl.uniform4f(u.uShoot, st.shooting, st.shooting > 0 && E.night > 0.4 ? 1 : 0, st.trail, 0);
        gl.uniform4f(u.uStarBox, boxes.stars[0], boxes.stars[1], boxes.stars[2], boxes.stars[3]);
      } else {
        gl.uniform4f(u.uStars, 1, 1, 0, 0);
        gl.uniform4f(u.uShoot, 0, 0, 0, 0);
      }

      var cs = live(first('cloud_shadows'));
      gl.uniform4f(u.uShadow, cs ? cs.amount : 0, cs ? cs.speed : 1, cs ? cs.scale : 1, 0);
      var au = live(first('aurora'));
      if (au) {
        var c1 = rgb01(au.color), c2 = rgb01(au.color2);
        gl.uniform4f(u.uAur, au.amount, au.speed, au.mode === 'animate' ? 1 : 0, 0);
        gl.uniform3f(u.uAurC1, c1[0], c1[1], c1[2]);
        gl.uniform3f(u.uAurC2, c2[0], c2[1], c2[2]);
        gl.uniform4f(u.uAurBox, boxes.aurora[0], boxes.aurora[1], boxes.aurora[2], boxes.aurora[3]);
      } else {
        gl.uniform4f(u.uAur, 0, 1, 0, 0);
      }

      lightsU.fill(0);
      var n = 0;
      (byType.lights || []).forEach(function (f) {
        var o = live(f);
        if (!o) return;
        var c = rgb01(o.color), pts = o.points || [];
        for (var i = 0; i < pts.length && n < 32; i++, n++) {
          var pt = pts[i], ph = ((i * 0.6180339) % 1 + (E.seed % 97) / 97) % 1;
          lightsU[n * 4] = pt[0];
          lightsU[n * 4 + 1] = pt[1];
          lightsU[n * 4 + 2] = 0.03 * o.size * (pt[2] || 1);
          lightsU[n * 4 + 3] = o.amount * lit * lightLevel(o.mode, t, ph, o.speed) * (1 + A * (o.audio || 0) * 2);
          lightsC[n * 3] = c[0]; lightsC[n * 3 + 1] = c[1]; lightsC[n * 3 + 2] = c[2];
        }
      });
      gl.uniform4fv(u.uL, lightsU);
      gl.uniform3fv(u.uLC, lightsC);
      gl.uniform1i(u.uLN, n);

      var lt = live(first('lightning')), fl = 0;
      if (lt) {
        // the first strike waits like every other one, not at the start
        if (!flash.next) flash.next = t + lt.every * (0.5 + strikes());
        if (t > flash.next) {
          flash.start = t;
          E.strikes = (E.strikes || 0) + 1; // thunder in the sound effect follows
          flash.next = t + lt.every * (0.5 + strikes());
        }
        var k = t - flash.start;
        // a strike: two or three quick flashes, then darkness
        if (k < 0.9) fl = Math.max(0, Math.sin(k * 26)) * Math.exp(-k * 4) + (k > 0.25 && k < 0.45 ? 0.5 : 0) * Math.exp(-k * 3);
        var lc = rgb01(lt.color);
        gl.uniform3f(u.uFlashC, lc[0], lc[1], lc[2]);
        fl *= lt.amount;
      }
      gl.uniform1f(u.uFlash, fl);
      gl.drawArrays(gl.TRIANGLES, 0, 3);

      // ---- glow: light rays and bloom at half size
      var ray = live(first('light_rays')), bl = live(first('bloom'));
      var glowOn = !!(ray || bl);
      if (glowOn) {
        P = progs.glow; u = P.u;
        gl.useProgram(P.p);
        gl.bindFramebuffer(gl.FRAMEBUFFER, glow.fb);
        gl.viewport(0, 0, glow.w, glow.h);
        gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, scene.tex);
        gl.uniform1i(u.uScene, 0);
        gl.uniform1f(u.uT, t % SHADER_PERIOD);
        gl.uniform1f(u.uAspect, E.W / E.H);
        if (ray) {
          var rc = rgb01(ray.color);
          gl.uniform2f(u.uLight, (ray.x - offset[0]) / scale[0], (ray.y - offset[1]) / scale[1]);
          gl.uniform4f(u.uRay, ray.amount * (1 + A * (ray.audio || 0) * 2), ray.threshold, ray.length, 1);
          gl.uniform3f(u.uRayC, rc[0], rc[1], rc[2]);
        } else {
          gl.uniform4f(u.uRay, 0, 0, 0, 0);
        }
        if (bl) {
          var breathe = 1 + bl.breathe * 0.35 * Math.sin(t * TAU / 9);
          gl.uniform4f(u.uBloom, bl.amount * breathe * (1 + A * (bl.audio || 0) * 2), bl.threshold, bl.radius * 0.03, 1);
        } else {
          gl.uniform4f(u.uBloom, 0, 0, 0, 0);
        }
        gl.drawArrays(gl.TRIANGLES, 0, 3);
        gl.viewport(0, 0, E.W, E.H);
      }

      // ---- mist: the scene blurred at a quarter size, for glass_rain
      var gr = live(first('glass_rain'));
      if (gr && gr.mist > 0) {
        P = progs.mist; u = P.u;
        gl.useProgram(P.p);
        gl.bindFramebuffer(gl.FRAMEBUFFER, mist.fb);
        gl.viewport(0, 0, mist.w, mist.h);
        gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, scene.tex);
        gl.uniform1i(u.uScene, 0);
        gl.uniform1f(u.uR, gr.mist * 0.007);
        gl.uniform1f(u.uAspect, E.W / E.H);
        gl.drawArrays(gl.TRIANGLES, 0, 3);
        gl.viewport(0, 0, E.W, E.H);
      }

      // ---- final: water and glow onto the screen
      P = progs.fin; u = P.u;
      gl.useProgram(P.p);
      gl.bindFramebuffer(gl.FRAMEBUFFER, null);
      gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, scene.tex);
      gl.activeTexture(gl.TEXTURE1); gl.bindTexture(gl.TEXTURE_2D, glow.tex);
      gl.activeTexture(gl.TEXTURE2); gl.bindTexture(gl.TEXTURE_2D, masks[1]);
      gl.activeTexture(gl.TEXTURE3); gl.bindTexture(gl.TEXTURE_2D, mist.tex);
      gl.uniform1i(u.uScene, 0); gl.uniform1i(u.uGlow, 1); gl.uniform1i(u.uB, 2); gl.uniform1i(u.uMist, 3);
      gl.uniform2f(u.uScale, scale[0], scale[1]);
      gl.uniform2f(u.uOffset, offset[0], offset[1]);
      gl.uniform2f(u.uTex, iw, ih);
      gl.uniform1f(u.uPix, px ? 1 : 0);
      gl.uniform1f(u.uT, t % SHADER_PERIOD);
      gl.uniform1f(u.uGlowOn, glowOn ? 1 : 0);
      var wa = live(first('water'));
      if (wa) {
        var gc = rgb01(wa.color);
        gl.uniform4f(u.uWater, wa.amount, wa.speed, wa.scale, wa.reflect ? 1 : 0);
        gl.uniform4f(u.uWater2, wa.glints, wa.mirror, 0, 0);
        gl.uniform4f(u.uWaterBox, boxes.water[0], boxes.water[1], boxes.water[2], boxes.water[3]);
        gl.uniform3f(u.uGlint, gc[0], gc[1], gc[2]);
      } else {
        gl.uniform4f(u.uWater, 0, 1, 1, 0);
      }
      gl.uniform4f(u.uGlass, gr ? gr.amount : 0, gr ? gr.speed : 1, gr ? gr.size : 1, gr ? gr.mist : 0);
      var crt = live(first('crt'));
      if (crt) {
        // glitches come at random, glitches per minute on average, and last
        // a fifth of a second or so
        if (!glitch.next) glitch.next = t + 60 / Math.max(0.1, crt.glitches) * (0.5 + glitch.rnd());
        if (crt.glitches > 0 && t > glitch.next) {
          glitch.until = t + 0.12 + 0.25 * glitch.rnd();
          glitch.next = t + 60 / crt.glitches * (0.4 + 1.2 * glitch.rnd());
        }
        gl.uniform4f(u.uCrt, crt.amount, crt.fringe, t < glitch.until ? Math.min(1, crt.amount) : 0, crt.amount * (E.pixelated ? 0 : 1));
      } else {
        gl.uniform4f(u.uCrt, 0, 0, 0, 0);
      }
      gl.uniform1f(u.uAspect, E.W / E.H);
      gl.drawArrays(gl.TRIANGLES, 0, 3);
      // how far the effects have faded in over the plain picture
      return Math.min(1, (now() - readyAt) / 800);
    }

    return { load: load, resize: resize, draw: draw };
  }

  // Effects that change the picture itself are drawn by WebGL; the engine
  // only keeps their options, toggles and amounts.
  Object.keys(PICTURE_SLOTS).concat(['drift', 'parallax']).forEach(function (type) {
    EFFECTS[type] = function (o) {
      return { picture: true, setAmount: function (v) { o.amount = v; } };
    };
  });

  // The old screen also draws over the 2D effects: scanlines and a slow band
  // rolling down, as on a tube screen; the fringes and glitches are in the
  // final shader pass.
  EFFECTS.crt = function (o, E) {
    var pattern = null, ph = 0;
    return {
      picture: true,
      setAmount: function (v) { o.amount = v; },
      draw: function (ctx, t) {
        var a = clamp(o.amount, 0, 1.5);
        if (o.scanlines > 0) {
          var period = E.pixelated ? Math.max(2, Math.round(texel(E))) : Math.max(2, Math.round(E.H / 360));
          if (!pattern || ph !== period) {
            var c = canvas(1, period), g = c.getContext('2d');
            g.fillStyle = '#000'; g.fillRect(0, period - Math.max(1, Math.floor(period / 3)), 1, Math.max(1, Math.floor(period / 3)));
            pattern = ctx.createPattern(c, 'repeat'); ph = period;
          }
          ctx.globalAlpha = Math.min(1, 0.35 * o.scanlines * a);
          ctx.fillStyle = pattern;
          ctx.fillRect(0, 0, E.W, E.H);
        }
        var y = ((t / 9) % 1) * (E.H * 1.4) - E.H * 0.2, bh = E.H * 0.18;
        var gr = ctx.createLinearGradient(0, y - bh, 0, y + bh);
        gr.addColorStop(0, 'rgba(255,255,255,0)'); gr.addColorStop(0.5, 'rgba(255,255,255,1)'); gr.addColorStop(1, 'rgba(255,255,255,0)');
        ctx.globalAlpha = 0.035 * a;
        ctx.fillStyle = gr;
        ctx.fillRect(0, y - bh, E.W, bh * 2);
        ctx.globalAlpha = 1;
      },
    };
  };

  // ---- layers --------------------------------------------------------------

  // A project path such as "assets/village #2.jpg" as a URL: '#', '?' and
  // '%' are legal in file names but end or change a URL. Full URLs pass.
  function fileURL(p) {
    if (/^[a-z][a-z0-9+.-]*:/i.test(p)) return p;
    return String(p).split('/').map(encodeURIComponent).join('/');
  }

  // A picture on top of the background, placed in picture fractions so it
  // stays on the spot it was put on. A horizontal strip of frames plays as
  // an animation (a turning propeller, a flickering torch).
  function makeLayer(spec, E) {
    var o = withDefaults(spec, CATALOG.layer.options);
    var img = new Image();
    var L = { o: o, img: img, ready: false, z: o.z, on: true, id: o.id || 'layer' };
    img.onload = function () { L.ready = true; };
    img.onerror = function () { console.error('Promptpaper FX: cannot load layer ' + o.image); };
    img.src = fileURL(o.image);
    L.draw = function (ctx, t) {
      if (!L.ready) return;
      var V = E.view, frames = Math.max(1, Math.round(o.frames));
      var fw = img.naturalWidth / frames, fh = img.naturalHeight;
      var w = o.width * V.w, h = w * fh / fw;
      var cx = V.x + o.x * V.w, cy = V.y + o.y * V.h, rot = 0, s = t * o.speed, face = 1;
      if (o.motion === 'bob') cy += Math.sin(s * 0.8) * o.range * V.h;
      else if (o.motion === 'float') { cy += Math.sin(s * 0.6) * o.range * V.h; cx += Math.sin(s * 0.37 + 1) * o.range * V.w * 0.6; }
      else if (o.motion === 'sway') rot = Math.sin(s * 0.7) * o.range * 2;
      else if (o.motion === 'drift') {
        var span = E.W + w;
        cx = ((cx + w / 2 + t * o.speed * E.W * 0.01) % span + span) % span - w / 2;
      } else if (o.motion === 'patrol') {
        // back and forth over range, turning to face the way it goes
        var om = 0.01 * Math.abs(o.speed) / Math.max(0.02, o.range);
        cx += Math.sin(t * om) * o.range * V.w;
        cy += Math.sin(t * 0.8) * 0.004 * V.h;
        face = Math.cos(t * om) >= 0 ? 1 : -1;
      }
      var par = E.parallax;
      if (par) { cx -= E.mouse.x * par * E.W * o.depth * 2; cy -= E.mouse.y * par * E.H * o.depth * 2; }
      // pixel art moves a whole texel at a time
      var tx = texel(E);
      if (tx) { cx = V.x + Math.round((cx - V.x) / tx) * tx; cy = V.y + Math.round((cy - V.y) / tx) * tx; }
      var frame = frames > 1 ? Math.floor(t * o.fps) % frames : 0;
      ctx.globalAlpha = o.opacity;
      var c = Math.cos(rot), sn = Math.sin(rot), fl = (o.flip ? -1 : 1) * face;
      // sway rocks around the bottom center, everything else around the center
      var py = o.motion === 'sway' ? cy + h / 2 : cy, dy = o.motion === 'sway' ? -h : -h / 2;
      ctx.setTransform(c * fl, sn * fl, -sn, c, cx, py);
      ctx.drawImage(img, frame * fw, 0, fw, fh, -w / 2, dy, w, h);
      ctx.setTransform(1, 0, 0, 1, 0, 0);
      ctx.globalAlpha = 1;
    };
    return L;
  }

  // ---- engine --------------------------------------------------------------

  function start(cfg) {
    cfg = cfg || {};
    var glView = document.createElement('canvas'), view = document.createElement('canvas');
    glView.style.cssText = view.style.cssText = 'position:fixed;left:0;top:0;width:100%;height:100%;display:block';
    if (cfg.pixelated) glView.style.imageRendering = view.style.imageRendering = 'pixelated';
    document.body.appendChild(glView);
    document.body.appendChild(view);
    var gl = glView.getContext('webgl', { alpha: false, antialias: false, preserveDrawingBuffer: false });
    var ctx = view.getContext('2d');

    var E = {
      W: 0, H: 0, scale: 1, seed: cfg.seed || 1, speed: 1, frameInterval: 1000 / 30,
      mouse: { x: 0, y: 0, tx: 0, ty: 0 }, parallax: 0, audioLevel: 0,
      focus: cfg.focus || [0.5, 0.5], background: cfg.background || '#0b0f12', crop: cfg.crop || [0, 0, 1, 1],
      image: null, imageReady: false, effects: [], layers: [], drawables: [], stats: { frames: 0 },
      pixelated: !!cfg.pixelated, pixelSize: 1,
      view: { x: 0, y: 0, w: 1, h: 1 }, rest: { x: 0, y: 0, w: 1, h: 1 },
    };
    var base = {};

    var seen = {};
    (cfg.effects || []).forEach(function (spec) {
      var def = CATALOG.effects[spec.type], make = EFFECTS[spec.type];
      if (!make) { console.error('Promptpaper FX: unknown effect ' + spec.type); return; }
      var o = withDefaults(spec, def && def.options);
      var fx = make(o, E);
      fx.o = o;
      fx.type = spec.type;
      // ids as the server gives them: snow, snow_2, snow_3
      seen[spec.type] = (seen[spec.type] || 0) + 1;
      fx.id = spec.id || spec.type + (seen[spec.type] > 1 ? '_' + seen[spec.type] : '');
      fx.z = o.z !== undefined ? o.z : (def ? def.z : 60);
      fx.on = !(def && def.off);   // Wallpaper Engine's settings switch it later
      E.effects.push(fx);
      if (fx.picture && !base[spec.type]) base[spec.type] = fx;
    });
    (cfg.layers || []).forEach(function (spec, i) {
      var L = makeLayer(spec, E);
      if (!spec.id) L.id = 'layer_' + (i + 1);
      E.layers.push(L);
    });
    E.drawables = E.effects.filter(function (f) { return !f.picture || f.draw; }).concat(E.layers);
    E.drawables.sort(function (a, b) { return a.z - b.z; });

    var pic = gl ? picture(cfg, E, gl) : null;
    if (!pic) {
      // no WebGL: the picture is drawn plainly under the 2D effects
      glView.remove();
      console.error('Promptpaper FX: WebGL is not available; picture effects are off.');
    } else {
      // After sleep, a driver update or a GPU reset every WebGL object is
      // gone: draw the plain picture meanwhile and rebuild when it is back.
      glView.addEventListener('webglcontextlost', function (ev) { ev.preventDefault(); pic = null; });
      glView.addEventListener('webglcontextrestored', function () {
        pic = picture(cfg, E, gl);
        if (!pic) return;
        if (E.imageReady) pic.load();
        pic.resize();
      });
    }

    if (cfg.image) {
      E.image = new Image();
      E.image.onload = function () {
        E.pixelSize = cfg.pixelated ? detectPixelSize(E.image) : 1;
        E.imageReady = true;
        if (pic) pic.load();
        resize();
      };
      E.image.onerror = function () { console.error('Promptpaper FX: cannot load ' + cfg.image); };
      E.image.src = fileURL(cfg.image);
    }

    // Wallpaper Engine settings: global speed, FPS limit, and per effect a
    // toggle named like the effect id plus <id>_amount.
    var prev = window.wallpaperPropertyListener || {};
    window.wallpaperPropertyListener = {
      applyUserProperties: function (p) {
        if (p.speed) E.speed = p.speed.value;
        E.effects.forEach(function (f) {
          if (p[f.id]) { f.on = !!p[f.id].value; if (f.setOn) f.setOn(f.on); }
          if (p[f.id + '_amount'] && f.setAmount) f.setAmount(p[f.id + '_amount'].value);
          // switches the user has for this effect (clock_date)
          ((CATALOG.effects[f.type] || {}).user || []).forEach(function (name) {
            if (p[f.id + '_' + name]) f.o[name] = !!p[f.id + '_' + name].value;
          });
        });
        if (prev.applyUserProperties) prev.applyUserProperties(p);
      },
      applyGeneralProperties: function (p) {
        if (p.fps) E.frameInterval = 1000 / Math.max(10, p.fps);
        if (prev.applyGeneralProperties) prev.applyGeneralProperties(p);
      },
      setPaused: function (paused) {
        // Wallpaper Engine stops the frames, but sound would play on (over a
        // full-screen game): suspend it too
        if (E.audioCtx) (paused ? E.audioCtx.suspend() : E.audioCtx.resume()).catch(function () {});
        E.effects.forEach(function (f) { if (f.setPaused) f.setPaused(paused); });
        if (prev.setPaused) prev.setPaused(paused);
      },
    };

    // Music: effects with an audio option pulse with the low end, and
    // visualizers read every level. Wallpaper Engine sends 128 levels (64 per
    // ear, lows first) about 30 times a second.
    if (window.wallpaperRegisterAudioListener && E.effects.some(function (f) { return f.o.audio > 0 || (CATALOG.effects[f.type] || {}).audio; })) {
      window.wallpaperRegisterAudioListener(function (a) {
        E.audio = a;
        var s = 0;
        for (var i = 0; i < 6; i++) s += (a[i] || 0) + (a[64 + i] || 0);
        var v = Math.min(1, s / 12 * 1.6);
        E.audioLevel += (v - E.audioLevel) * (v > E.audioLevel ? 0.6 : 0.15);
      });
    }

    addEventListener('mousemove', function (e) {
      E.mouse.tx = (e.clientX / innerWidth) * 2 - 1;
      E.mouse.ty = (e.clientY / innerHeight) * 2 - 1;
    });

    function on(type) { return base[type] && base[type].on ? base[type].o : null; }

    // Where the picture lies on the screen: covering it, around the focus
    // point, zoomed by drift and shifted by the mouse.
    function place(t, moving) {
      var V = { x: 0, y: 0, w: E.W, h: E.H };
      if (!E.imageReady) return V;
      var img = E.image;
      var iw = (E.crop[2] - E.crop[0]) * img.naturalWidth, ih = (E.crop[3] - E.crop[1]) * img.naturalHeight;
      var drift = on('drift'), par = on('parallax');
      E.parallax = par ? par.strength * par.amount : 0;
      var zoom = 1 + E.parallax * 2.2;
      if (moving && drift) zoom *= 1 + drift.zoom * drift.amount * (0.5 - 0.5 * Math.cos(TAU * t / drift.period));
      var k = Math.max(E.W / iw, E.H / ih) * zoom;
      V.w = iw * k;
      V.h = ih * k;
      V.x = clamp((E.W - V.w) * E.focus[0] - (moving ? E.mouse.x * E.parallax * E.W : 0), E.W - V.w, 0);
      V.y = clamp((E.H - V.h) * E.focus[1] - (moving ? E.mouse.y * E.parallax * E.H : 0), E.H - V.h, 0);
      return V;
    }

    function resize() {
      // render at most 1920 wide: 4K screens cost the same as 1080p
      E.scale = Math.min(1, 1920 / Math.max(innerWidth, innerHeight * 16 / 9));
      E.W = view.width = glView.width = Math.max(1, Math.round(innerWidth * E.scale));
      E.H = view.height = glView.height = Math.max(1, Math.round(innerHeight * E.scale));
      E.rest = E.view = place(0, false);
      if (pic) pic.resize();
      E.effects.forEach(function (f) { if (f.resize) f.resize(); });
    }
    addEventListener('resize', resize);
    resize();

    function drawPlain() {
      ctx.clearRect(0, 0, E.W, E.H);
      // while fading, the WebGL frame below already has the background
      if (ctx.globalAlpha === 1) {
        ctx.fillStyle = E.background;
        ctx.fillRect(0, 0, E.W, E.H);
      }
      if (!E.imageReady) return;
      var img = E.image, V = E.view;
      ctx.imageSmoothingEnabled = !cfg.pixelated;
      ctx.drawImage(img, E.crop[0] * img.naturalWidth, E.crop[1] * img.naturalHeight,
        (E.crop[2] - E.crop[0]) * img.naturalWidth, (E.crop[3] - E.crop[1]) * img.naturalHeight, V.x, V.y, V.w, V.h);
    }

    var last = 0, prevT = 0, t = 0;
    function frame(now) {
      requestAnimationFrame(frame);
      if (now - last < E.frameInterval - 1) return;
      last = now;
      var dt = prevT ? Math.min(0.1, (now - prevT) / 1000) : 0;
      prevT = now;
      dt *= E.speed;
      t += dt;
      E.mouse.x += (E.mouse.tx - E.mouse.x) * Math.min(1, dt * 2);
      E.mouse.y += (E.mouse.ty - E.mouse.y) * Math.min(1, dt * 2);
      E.view = place(t, true);
      var shown = pic ? pic.draw(t) : 0;
      if (shown < 1) {
        // effects not ready (or no WebGL): the plain picture, fading out
        ctx.globalAlpha = 1 - shown;
        drawPlain();
        ctx.globalAlpha = 1;
      } else {
        ctx.clearRect(0, 0, E.W, E.H);
      }
      ctx.imageSmoothingEnabled = !cfg.pixelated;
      for (var i = 0; i < E.drawables.length; i++) {
        var f = E.drawables[i];
        if (!f.on) continue;
        if (f.update) f.update(dt, t);
        if (!f.draw) continue;
        if (f.o && needsMask(f.o.area)) drawMasked(f, ctx, t, E);
        else f.draw(ctx, t, E);
      }
      E.stats.frames++;
    }
    requestAnimationFrame(frame);
    return E;
  }

  // Ambient sound on its own, for pages that draw everything themselves:
  // var s = PromptpaperFX.sound({ kind: 'stream', amount: 0.3 }); then
  // s.setAmount(v), s.setOn(bool) and s.setPaused(bool) from the page's
  // wallpaperPropertyListener. It schedules itself; no frame loop needed.
  function sound(opts) {
    var def = CATALOG.effects.sound, o = withDefaults(opts || {}, def && def.options);
    var E = { seed: (opts && opts.seed) || 1, strikes: 0 }, fx = EFFECTS.sound(o, E), on = true;
    var timer = setInterval(function () { if (on) fx.update(); }, 100);
    fx.update();
    return {
      setAmount: fx.setAmount,
      setOn: function (v) { on = !!v; fx.setOn(on); },
      setPaused: function (paused) {
        if (E.audioCtx) (paused ? E.audioCtx.suspend() : E.audioCtx.resume()).catch(function () {});
        fx.setPaused(paused);
      },
      thunder: function () { E.strikes++; },
      // stop for good: the sound graph and this handle's own AudioContext are released
      stop: function () { clearInterval(timer); fx.stop(); if (E.audioCtx) E.audioCtx.close().catch(function () {}); E.audioCtx = null; },
    };
  }

  window.PromptpaperFX = { start: start, sound: sound, effects: Object.keys(EFFECTS), version: 2 };
})();
