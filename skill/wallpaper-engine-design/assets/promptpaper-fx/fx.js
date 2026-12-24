// Promptpaper FX (MIT). Generated: catalog, living motion, engine.
window.PromptpaperFXCatalog = {"effects":{"drift":{"title":"Slow zoom","summary":"The camera slowly zooms in and out around the focus point.","z":0,"max":1,"options":{"zoom":{"type":"number","default":0.06,"min":0,"max":0.3,"help":"how far it zooms, 0.06 = 6 percent"},"period":{"type":"number","default":60,"min":10,"max":600,"help":"seconds for one zoom in and out"},"amount":{"type":"number","default":1,"min":0,"max":2}}},"parallax":{"title":"Mouse parallax","summary":"The picture and layers shift a little with the mouse; layers with more depth move more. Its switch starts off, so the whole picture shows until the user turns it on.","off":true,"z":0,"max":1,"options":{"strength":{"type":"number","default":0.015,"min":0,"max":0.06,"help":"fraction of the screen width the image may move"},"amount":{"type":"number","default":1,"min":0,"max":2}}},"flow":{"title":"Flow","summary":"Makes part of the picture flow in place, like a cinemagraph: clouds drifting, waterfalls and rivers running, smoke and steam rising, a cape or hair streaming. Draw the area tightly around the thing that moves.","z":0,"max":4,"options":{"area":{"type":"area","default":[0,0,1,0.45],"help":"what flows; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"angle":{"type":"number","default":0,"min":-180,"max":180,"help":"direction in degrees: 0 right, 90 down (waterfalls), 180 left, -90 up (smoke, steam)"},"speed":{"type":"number","default":1,"min":0.05,"max":6,"help":"0.15 slow clouds, 1 river, 3 waterfall"},"amount":{"type":"number","default":1,"min":0,"max":1},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"sway":{"title":"Sway","summary":"Moves part of the picture gently as if in wind: tree crowns, grass, reeds, hair, cloth, flags. The anchor side stays still (bottom for trees and grass, top for hanging hair or banners).","z":0,"max":2,"options":{"area":{"type":"area","default":[0,0.4,1,1],"help":"what sways; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"amount":{"type":"number","default":1,"min":0,"max":3},"speed":{"type":"number","default":1,"min":0.1,"max":4},"anchor":{"type":"choice","default":"bottom","choices":["bottom","top","left","right"],"help":"the side that stays fixed"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"water":{"title":"Water","summary":"Ripples on water (lakes, seas, rivers, puddles) with glints of light; with reflect it mirrors what is above the waterline, so stars, the moon and lights shine in the water. Draw the area on the water only, not on boats, people or animals standing in it.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0.7,1,1],"help":"the water; its top is the waterline; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"amount":{"type":"number","default":1,"min":0,"max":4,"help":"ripple strength"},"speed":{"type":"number","default":1,"min":0.1,"max":4},"scale":{"type":"number","default":1,"min":0.3,"max":3,"help":"wave length"},"reflect":{"type":"bool","default":false,"help":"mirror the picture above the waterline into the water; use it when the water does not already show a reflection (pixel art, flat colors)"},"mirror":{"type":"number","default":0.7,"min":0,"max":1,"help":"strength of that reflection"},"glints":{"type":"number","default":0.5,"min":0,"max":3,"help":"sparkles of light on the waves"},"color":{"type":"color","default":"#ffffff","help":"color of the glints"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.015,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"stars":{"title":"Stars","summary":"Twinkling stars and shooting stars in the sky area. They only show where the picture is dark, and in the water when water reflects.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0,1,0.45],"help":"the sky; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"amount":{"type":"number","default":1,"min":0,"max":4,"help":"density"},"size":{"type":"number","default":1,"min":0.3,"max":3},"twinkle":{"type":"number","default":1,"min":0,"max":2},"shooting":{"type":"number","default":2,"min":0,"max":30,"help":"shooting stars per minute; 0 = none"},"trail":{"type":"number","default":1,"min":0.3,"max":3,"help":"length of a shooting star"},"color":{"type":"color","default":"#ffffff"},"audio":{"type":"number","default":0,"min":0,"max":2,"help":"how much it pulses with music (Wallpaper Engine's audio); 0 = not at all"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.03,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"lights":{"title":"Lights","summary":"Glowing lights at points of the picture: windows, lanterns, torches, candles, eyes, magic, a moon halo. flicker for fire, pulse for magic, blink for windows going on and off.","z":0,"max":2,"options":{"points":{"type":"points","default":[[0.5,0.5]],"help":"list of [x, y] or [x, y, size] in fractions of the picture"},"mode":{"type":"choice","default":"flicker","choices":["flicker","pulse","blink","neon","steady"],"help":"flicker like fire, pulse like magic, blink like windows that go on and off, neon like a sign that buzzes and now and then drops out, steady"},"color":{"type":"color","default":"#ffc56b"},"size":{"type":"number","default":1,"min":0.1,"max":10,"help":"radius, 1 = 3 percent of the picture height"},"amount":{"type":"number","default":1,"min":0,"max":3},"speed":{"type":"number","default":1,"min":0.1,"max":4},"audio":{"type":"number","default":0,"min":0,"max":2,"help":"how much it pulses with music (Wallpaper Engine's audio); 0 = not at all"}}},"light_rays":{"title":"Light rays","summary":"Volumetric light: beams stream from the bright parts of the picture around a light source (sun behind clouds or trees, the moon, a window), slowly shifting. Put x and y on the light source.","z":0,"max":1,"options":{"x":{"type":"number","default":0.75,"min":-0.5,"max":1.5,"help":"the light source, fraction of the picture width"},"y":{"type":"number","default":0.1,"min":-0.5,"max":1.5,"help":"the light source, fraction of the picture height"},"amount":{"type":"number","default":0.8,"min":0,"max":3},"threshold":{"type":"number","default":0.55,"min":0,"max":0.95,"help":"how bright a part must be to give rays; lower gives more"},"length":{"type":"number","default":0.6,"min":0.1,"max":1,"help":"how far the rays reach, 1 = all the way from the source"},"color":{"type":"color","default":"#fff1c9"},"audio":{"type":"number","default":0,"min":0,"max":2,"help":"how much it pulses with music (Wallpaper Engine's audio); 0 = not at all"}}},"bloom":{"title":"Bloom","summary":"A soft glow around the brightest parts (lamps, the moon, magic, neon), gently breathing.","z":0,"max":1,"options":{"amount":{"type":"number","default":0.6,"min":0,"max":3},"threshold":{"type":"number","default":0.6,"min":0,"max":0.95,"help":"how bright a part must be to glow"},"radius":{"type":"number","default":1,"min":0.2,"max":4},"breathe":{"type":"number","default":0.3,"min":0,"max":1},"audio":{"type":"number","default":0,"min":0,"max":2,"help":"how much it pulses with music (Wallpaper Engine's audio); 0 = not at all"}}},"haze":{"title":"Heat haze","summary":"The air shimmers over fire, deserts, hot roads, engines or magic.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0.5,1,1],"help":"where the air is hot; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"amount":{"type":"number","default":1,"min":0,"max":3},"speed":{"type":"number","default":1,"min":0.1,"max":4},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.03,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"aurora":{"title":"Aurora","summary":"Northern lights. mode add draws new curtains in a dark sky; mode animate brings an aurora already in the picture to life: its curtains wave and light runs along the rays. Draw the area around the aurora, not over mountains or trees.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0,1,0.45],"help":"the sky; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"amount":{"type":"number","default":1,"min":0,"max":3},"speed":{"type":"number","default":1,"min":0.1,"max":4},"color":{"type":"color","default":"#5cffb0","help":"lower edge"},"color2":{"type":"color","default":"#a070ff","help":"upper part"},"mode":{"type":"choice","default":"add","choices":["add","animate"],"help":"add: draw an aurora; animate: move the one in the picture (color and color2 are not used)"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.05,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"breathe":{"title":"Breathe","summary":"A sleeping animal or resting person breathes: the area swells slowly away from the side it rests on and settles again. Trace the body, not the ground under it; up to four bodies as a list of polygons, each swelling on its own.","z":0,"max":1,"options":{"area":{"type":"area","default":[0.3,0.3,0.7,0.8],"help":"the body; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":3},"rise":{"type":"area","default":[],"help":"what the breath lifts: the head and shoulders above the chest; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"map":{"type":"number","default":0,"min":0,"max":24,"help":"filled in by analyze_picture: which of the measured weight maps says how much every place moves; 0 for the area alone"},"lift":{"type":"number","default":0.0055,"min":0,"max":0.03,"help":"with map: how far a breath lifts shoulders and head, fraction of the picture height"},"rate":{"type":"number","default":18,"min":4,"max":40,"help":"breaths per minute: about 12 for a resting person, 20 to 30 for a sleeping cat or dog"},"anchor":{"type":"choice","default":"bottom","choices":["bottom","top","left","right"],"help":"the side the body rests on, which stays still"},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"cloud_shadows":{"title":"Cloud shadows","summary":"Shadows of passing clouds slide over the land.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0.45,1,1],"help":"the land; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"amount":{"type":"number","default":0.8,"min":0,"max":2},"speed":{"type":"number","default":1,"min":0.1,"max":4},"scale":{"type":"number","default":1,"min":0.3,"max":3},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture (ridges, shorelines, silhouettes) pixel by pixel, so what is outside stays perfectly still; trace the area roughly along them"},"feather":{"type":"number","default":0.05,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"lightning":{"title":"Lightning","summary":"A storm: lightning lights up the clouds in one place now and then.","z":0,"max":1,"options":{"every":{"type":"number","default":25,"min":5,"max":120,"help":"average seconds between strikes"},"amount":{"type":"number","default":1,"min":0,"max":3},"color":{"type":"color","default":"#dfe8ff"}}},"daylight":{"title":"Day and night","summary":"The picture follows the time of day on the computer: a cool dawn, plain day, a golden hour before sunset, a violet dusk and a dark blue night. At night lights glow brighter and stars come out; by day they fade.","z":40,"max":1,"options":{"amount":{"type":"number","default":1,"min":0,"max":1.5},"sunrise":{"type":"number","default":6.5,"min":3,"max":10,"help":"hour of sunrise, 6.5 = 6:30"},"sunset":{"type":"number","default":19,"min":15,"max":23,"help":"hour of sunset"},"night":{"type":"number","default":0.8,"min":0,"max":1,"help":"how dark the night gets"},"cycle":{"type":"number","default":0,"min":0,"max":120,"help":"minutes for a whole day instead of the clock; 0 follows the real time"},"base":{"type":"choice","default":"day","choices":["day","night","dusk"],"help":"the light the picture already shows: a night photo is not darkened further at night but brightened by day"}}},"crt":{"title":"Old screen","summary":"The picture as on an old tube screen or VHS tape: scanlines, color fringes, a slow rolling band, a faint flicker and now and then a glitch that tears a few lines sideways.","z":96,"max":1,"options":{"amount":{"type":"number","default":0.6,"min":0,"max":1.5},"scanlines":{"type":"number","default":0.5,"min":0,"max":1},"fringe":{"type":"number","default":0.5,"min":0,"max":2,"help":"red and blue pulled apart at the edges"},"glitches":{"type":"number","default":3,"min":0,"max":30,"help":"glitches per minute"}}},"glass_rain":{"title":"Rain on glass","summary":"The screen becomes a rainy window: drops sit on the glass and run down, each one a tiny lens that shows the picture sharp and upside down, with the glass between them misted. Whole screen; pairs well with rain, a dim city or a cosy interior.","z":0,"max":1,"options":{"amount":{"type":"number","default":1,"min":0,"max":2},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.4,"max":2.5,"help":"drop size"},"mist":{"type":"number","default":0.6,"min":0,"max":2,"help":"how blurred the picture is between the drops; 0 = clear glass"}}},"fog":{"title":"Fog","summary":"Layers of soft fog drifting sideways through an area.","z":50,"options":{"amount":{"type":"number","default":0.6,"min":0,"max":2},"speed":{"type":"number","default":1,"min":0.1,"max":4},"scale":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#d7dee2"},"area":{"type":"area","default":[0,0.45,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"}}},"snow":{"title":"Snow","summary":"Snowflakes at several depths, swaying in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.2,"min":-2,"max":2},"color":{"type":"color","default":"#ffffff"},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"}}},"rain":{"title":"Rain","summary":"Slanted rain streaks at three depths.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3,"help":"streak length"},"angle":{"type":"number","default":0.12,"min":-0.8,"max":0.8,"help":"slant, negative leans the other way"},"color":{"type":"color","default":"#c3d0dc"},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"}}},"petals":{"title":"Petals","summary":"Cherry blossom petals tumbling down in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.4,"min":-2,"max":2},"color":{"type":"color","default":"#f6c4cf"},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"}}},"leaves":{"title":"Autumn leaves","summary":"Red, orange and yellow leaves tumbling down in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.6,"min":-2,"max":2},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"}}},"fireflies":{"title":"Fireflies","summary":"Glowing points wandering and blinking, for night scenes and fantasy.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#f4e27c"},"area":{"type":"area","default":[0,0.45,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"}}},"embers":{"title":"Embers","summary":"Sparks rising and flickering out, for fires, forges and battle scenes.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#ff8a3d"},"area":{"type":"area","default":[0,0.3,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"}}},"dust":{"title":"Dust motes","summary":"Tiny specks of light floating slowly, for sunbeams and quiet interiors.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#fff2d0"},"area":{"type":"area","default":[0,0,1,1],"help":"where it happens; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"}}},"now_playing":{"title":"Now playing","summary":"The song playing on the computer (Spotify, a browser, any player Windows knows): cover, title, artist and a progress bar, fading away when the music stops.","z":86,"max":1,"user":["cover"],"options":{"amount":{"type":"number","default":0.9,"min":0,"max":1,"help":"opacity"},"x":{"type":"number","default":0.04,"min":0,"max":1,"help":"anchor point, fraction of the screen width"},"y":{"type":"number","default":0.86,"min":0,"max":1,"help":"middle of the block, fraction of the screen height"},"align":{"type":"choice","default":"left","choices":["left","center","right"],"help":"which side of the block sits on x"},"size":{"type":"number","default":1,"min":0.4,"max":3,"help":"1 = the cover is 8 percent of the screen height"},"cover":{"type":"bool","default":true,"label":"album cover"},"progress":{"type":"bool","default":true,"help":"a thin bar with how far the song is, when the player tells"},"color":{"type":"color","default":"","help":"text color; empty is white, with the progress bar in the cover's main color"},"font":{"type":"choice","default":"regular","choices":["light","regular","bold","serif","mono","pixel"]},"shadow":{"type":"number","default":0.5,"min":0,"max":1}}},"visualizer":{"title":"Music visualizer","summary":"Bars that dance to the music playing on the computer (Wallpaper Engine's audio): a row of bars, a ring around a point, or a line. With no music they rest as a thin line of dots. Place it where the picture is calm, often along the bottom or around a moon or sun.","z":84,"max":2,"audio":true,"options":{"style":{"type":"choice","default":"bars","choices":["bars","circle","line"],"help":"bars: a row standing on y; circle: a ring of bars around (x, y); line: a glowing curve"},"x":{"type":"number","default":0.5,"min":0,"max":1,"help":"center, fraction of the screen width"},"y":{"type":"number","default":0.92,"min":0,"max":1,"help":"the line the bars stand on, or the ring's center, fraction of the screen height"},"width":{"type":"number","default":0.5,"min":0.05,"max":1,"help":"fraction of the screen width; for circle the ring's diameter"},"height":{"type":"number","default":0.12,"min":0.02,"max":0.5,"help":"tallest bar, fraction of the screen height"},"count":{"type":"number","default":48,"min":8,"max":128,"help":"number of bars"},"color":{"type":"color","default":"#ffffff"},"amount":{"type":"number","default":0.85,"min":0,"max":1,"help":"opacity"}}},"sound":{"title":"Ambient sound","summary":"Sound that fits the picture, made live and never repeating: rain, a storm (thunder follows the lightning effect), wind, waves, a stream or waterfall, a forest with birds, a night with crickets, a crackling fire, a distant city, a deep space hum. Or the user's own sound file, looped. Wallpaper Engine has no volume control for web wallpapers; this effect's volume slider is the only one.","z":0,"max":3,"options":{"amount":{"type":"number","default":0.35,"min":0,"max":1,"label":"volume","help":"volume"},"kind":{"type":"choice","default":"rain","choices":["rain","storm","wind","waves","stream","forest","night","fire","city","space","file"],"help":"file plays the file option"},"file":{"type":"file","default":"","help":"with kind file: a sound file (mp3, ogg, wav, flac, m4a) as absolute path or URL; it is copied into the project and looped"},"intensity":{"type":"number","default":0.5,"min":0,"max":1,"help":"light rain to downpour, breeze to gale, calm sea to surf"}}},"clock":{"title":"Clock","summary":"The time, and the date below it, over the picture: thin and calm by default, a pixel font for pixel art. The user can switch the date, seconds and the 12-hour format in Wallpaper Engine.","z":85,"max":1,"user":["date","seconds","twelve_hour"],"options":{"amount":{"type":"number","default":0.9,"min":0,"max":1,"help":"opacity"},"x":{"type":"number","default":0.5,"min":0,"max":1,"help":"center of the text, fraction of the screen width"},"y":{"type":"number","default":0.38,"min":0,"max":1,"help":"middle of the time, fraction of the screen height; keep it off faces and the subject"},"size":{"type":"number","default":1,"min":0.3,"max":4,"help":"1 = the time is 11 percent of the screen height"},"color":{"type":"color","default":"#ffffff"},"font":{"type":"choice","default":"light","choices":["light","regular","bold","serif","mono","pixel"],"help":"pixel draws crisp square pixels, for pixel art"},"date":{"type":"bool","default":true,"label":"date","help":"weekday and date below the time, in the user's language"},"seconds":{"type":"bool","default":false,"label":"seconds"},"twelve_hour":{"type":"bool","default":false,"label":"12-hour"},"shadow":{"type":"number","default":0.5,"min":0,"max":1,"help":"soft shadow so it reads on any picture"}}},"tint":{"title":"Color grade","summary":"A soft color wash over everything, optionally breathing slowly.","z":80,"options":{"color":{"type":"color","default":"#ffb36b"},"amount":{"type":"number","default":0.15,"min":0,"max":1},"breathe":{"type":"number","default":0,"min":0,"max":1,"help":"how much the strength rises and falls over about 40 seconds"}}},"vignette":{"title":"Vignette","summary":"Darker edges, plus an optional darker left side so desktop icons stay readable.","z":90,"options":{"amount":{"type":"number","default":0.45,"min":0,"max":1},"left":{"type":"number","default":0.2,"min":0,"max":1,"help":"extra darkening of the left third"}}},"blink":{"title":"Blinking","summary":"The eyes close and open now and then, along the measured shape of each eye. analyze_picture finds eyes and gives their outlines; use those.","z":0,"max":1,"options":{"eyes":{"type":"area","default":[],"help":"the outline of each open eye, one polygon per eye, drawn exactly along the edge of both lids, corner to corner; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"style":{"type":"choice","default":"person","choices":["person","animal"],"help":"person: about every 10 seconds; animal: a slow, long blink every 20"},"every":{"type":"number","default":0,"min":0,"max":120,"help":"average seconds between blinks; 0 for the natural rhythm. Never more often than every 6 seconds"},"lid":{"type":"choice","default":"auto","choices":["auto","skin","fur"],"help":"what the lid is made of: smooth skin or patterned fur; auto follows style"},"amount":{"type":"number","default":1,"min":0,"max":1,"help":"how far the eyes close; 0.5 for sleepy half blinks"}}},"turn":{"title":"Head, ears and tail","summary":"Turns a part of a body a little round the joint it hangs on: a head, an ear, a tail, a paw, or the whole body shifting its weight. Hair and cloth (strands) hanging on it follow late by themselves.","z":0,"max":8,"options":{"area":{"type":"area","default":[0.3,0,0.7,0.4],"help":"the part that turns, traced with a little room around it; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"pivot":{"type":"points","default":[[0.5,0.4]],"help":"one point: the joint it turns round (the neck, the root of an ear or tail, the feet for a whole body)"},"style":{"type":"choice","default":"idle","choices":["idle","look","nod","flick","tail"],"help":"idle: never quite still; look: now and then turns to look; nod: to slow music; flick: an ear twitches every 9 to 22 seconds; tail: swings now and then"},"angle":{"type":"number","default":1.2,"min":0.1,"max":20,"help":"degrees: 0.5 to 1.2 for a human head, 1.5 to 3.5 for an animal head, 9 to 12 for ears, 0.5 for a whole body"},"period":{"type":"number","default":5,"min":0.8,"max":30,"help":"seconds of one idle movement or nod"},"every":{"type":"number","default":0,"min":0,"max":120,"help":"average seconds between looks, flicks or tail swings; 0 for the natural rhythm"},"amount":{"type":"number","default":1,"min":0,"max":2},"map":{"type":"number","default":0,"min":0,"max":24,"help":"filled in by analyze_picture: which of the measured weight maps says how much every place moves; 0 for the area alone"},"feather":{"type":"number","default":0.025,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"strands":{"title":"Hair and cloth","summary":"Hair, a scarf, a cape, a skirt, a mane, long grass: fixed at the root, the free end waves in gusts of wind and lags behind the head it hangs on. One per lock or piece of cloth.","z":0,"max":8,"options":{"area":{"type":"area","default":[0.6,0.2,0.8,0.8],"help":"the lock or cloth; keep it off the face; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"line":{"type":"points","default":[[0.6,0.2],[0.7,0.7]],"help":"two points: where it is fixed, then its free end"},"size":{"type":"number","default":0.014,"min":0.001,"max":0.08,"help":"how far the free end moves, fraction of the picture height: 0.007 calm, 0.014 a breeze, 0.03 wind"},"period":{"type":"number","default":2.8,"min":0.8,"max":12,"help":"seconds of one wave; longer for heavy cloth"},"amount":{"type":"number","default":1,"min":0,"max":2},"map":{"type":"number","default":0,"min":0,"max":24,"help":"filled in by analyze_picture: which of the measured weight maps says how much every place moves; 0 for the area alone"},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"wings":{"title":"Wings","summary":"Wings beat for a while and then glide: dragons, birds, butterflies, angels in the picture itself. One per wing.","z":0,"max":4,"options":{"area":{"type":"area","default":[0.3,0.1,0.45,0.3],"help":"one wing; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"line":{"type":"points","default":[[0.45,0.3],[0.3,0.1]],"help":"two points: the shoulder, then the tip"},"size":{"type":"number","default":0.9,"min":0.1,"max":1.4,"help":"how far the wing folds"},"period":{"type":"number","default":1.9,"min":0.15,"max":6,"help":"seconds of one beat: 1.9 a dragon, 0.8 a large bird, 0.25 a small one"},"amount":{"type":"number","default":1,"min":0,"max":2},"feather":{"type":"number","default":0.004,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"glide":{"title":"Glide","summary":"A cut-out thing leaves its place and floats along a slow path: a flying dragon, a paraglider, an airship, a balloon, a boat. Needs a cutout.","z":0,"max":4,"options":{"at":{"type":"points","default":[[0.5,0.5]],"help":"one point on the thing"},"across":{"type":"number","default":0.04,"min":0,"max":0.3,"help":"how far it drifts to each side, fraction of the width"},"up":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"and up and down, fraction of the height"},"period":{"type":"number","default":40,"min":8,"max":300,"help":"seconds of one round"},"tilt":{"type":"number","default":3,"min":0,"max":20,"help":"degrees it leans into the turn"},"amount":{"type":"number","default":1,"min":0,"max":2}}},"muzzle":{"title":"Nose and mouth","summary":"The nostrils widen as it breathes in and the jaw sinks a little as it breathes out, in time with breathe. For close animals and faces.","z":0,"max":1,"options":{"nose":{"type":"area","default":[],"help":"each nostril, or the tip of the nose; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"jaw":{"type":"area","default":[],"help":"the lower lip and chin, from the mouth line down; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":3}}},"depth_camera":{"title":"Depth camera","summary":"The camera sways slowly and near things move more than far ones, like a scene in 3D. For landscapes, streets and rooms. The depth is measured from the picture.","z":0,"max":1,"options":{"size":{"type":"number","default":0.024,"min":0.002,"max":0.06,"help":"how far near things move, fraction of the picture height"},"amount":{"type":"number","default":1,"min":0,"max":2}}},"liquid":{"title":"Liquid","summary":"The whole surface moves like slow liquid: soap film, marble, molten glass, abstract paint.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0,1,1],"help":"the liquid part; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"speed":{"type":"number","default":1,"min":0.1,"max":4},"amount":{"type":"number","default":1,"min":0,"max":3},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"billow":{"title":"Rolling smoke","summary":"Smoke, steam, dust clouds and nebulae roll and swell where they are, instead of sliding away.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0.5,1,1],"help":"the smoke; leave out towers and people standing in it; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"except":{"type":"area","default":[],"help":"what stands in front and must stay as it is, such as a tower before the sky; same form as area"},"angle":{"type":"number","default":-90,"min":-180,"max":180,"help":"where it drifts in degrees: -90 up, 0 right"},"speed":{"type":"number","default":1,"min":0.1,"max":4},"amount":{"type":"number","default":1,"min":0,"max":3},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture"},"feather":{"type":"number","default":0.02,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"flame":{"title":"Flame","summary":"Fire, rocket exhaust and torches in the picture flicker and lick upwards.","z":0,"max":1,"options":{"area":{"type":"area","default":[0.4,0.4,0.6,0.8],"help":"the flame; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"amount":{"type":"number","default":1,"min":0,"max":3},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture"},"feather":{"type":"number","default":0.01,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"screens":{"title":"Screens","summary":"Screens in the picture are switched on: static on old televisions, or lively light on arcade machines, monitors and signs.","z":0,"max":1,"options":{"area":{"type":"area","default":[0.4,0.4,0.6,0.6],"help":"each screen, exactly inside its frame; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"style":{"type":"choice","default":"lively","choices":["static","lively"]},"amount":{"type":"number","default":0.8,"min":0,"max":1.5},"edges":{"type":"bool","default":false,"help":"snap the edge of the area to the edges in the picture"},"feather":{"type":"number","default":0.003,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"shine":{"title":"Passing light","summary":"A soft light runs over a car, glass, metal or armour every 12 to 24 seconds.","z":0,"max":1,"options":{"area":{"type":"area","default":[0,0,1,1],"help":"the body it runs over; rectangle [left, top, right, bottom], polygon [[x, y], ...] or list of polygons, in fractions of the picture"},"every":{"type":"number","default":0,"min":0,"max":120,"help":"average seconds between two; 0 for the natural rhythm"},"amount":{"type":"number","default":1,"min":0,"max":2},"edges":{"type":"bool","default":true,"help":"snap the edge of the area to the edges in the picture"},"feather":{"type":"number","default":0.01,"min":0,"max":0.2,"help":"soft edge, fraction of the picture width"}}},"birds":{"title":"Flock of birds","summary":"A few birds cross the sky now and then, each flying for itself: they pass each other, beat and glide. With a water effect they are mirrored in it.","z":45,"max":1,"options":{"y":{"type":"number","default":0.2,"min":0,"max":1,"help":"height of their path, fraction of the picture"},"spread":{"type":"number","default":0.08,"min":0,"max":0.5,"help":"how much the path changes from one flock to the next"},"count":{"type":"number","default":7,"min":1,"max":20},"size":{"type":"number","default":0.02,"min":0.004,"max":0.1,"help":"wingspan of a bird, fraction of the width; small is far away"},"speed":{"type":"number","default":1,"min":0.3,"max":2.5,"help":"on top of the pace of the picture"},"every":{"type":"number","default":0,"min":0,"max":300,"help":"average seconds between flocks; 0 for the natural rhythm"},"color":{"type":"color","default":"#1b2026","help":"pick a dark tone from the picture"},"amount":{"type":"number","default":0.85,"min":0,"max":1,"help":"opacity"}}},"vapour":{"title":"Breath and steam","summary":"Breath in cold air, one cloud with each breath out, or steam and smoke rising from a cup, a pot or a chimney.","z":46,"max":2,"options":{"points":{"type":"points","default":[[0.5,0.5]],"help":"[x, y] or [x, y, size]: the mouth or nose, the cup, the chimney"},"style":{"type":"choice","default":"breath","choices":["breath","steam"]},"angle":{"type":"number","default":-90,"min":-180,"max":180,"help":"direction in degrees: -90 up, 0 right, 180 left; breath goes where the nose points"},"wind":{"type":"number","default":0,"min":-3,"max":3,"help":"how the wind bends it; follow smoke already in the picture"},"size":{"type":"number","default":1,"min":0.2,"max":5},"color":{"type":"color","default":"#ffffff"},"amount":{"type":"number","default":1,"min":0,"max":2}}}},"layer":{"summary":"A picture placed over the background, usually a PNG with transparency (a character, a cloud, an airship, a lantern). It can move and play frames.","options":{"x":{"type":"number","default":0.5,"min":-0.5,"max":1.5,"help":"center, fraction of the picture width"},"y":{"type":"number","default":0.5,"min":-0.5,"max":1.5,"help":"center, fraction of the picture height"},"width":{"type":"number","default":0.3,"min":0.01,"max":3,"help":"fraction of the picture width; height follows the picture"},"motion":{"type":"choice","default":"none","choices":["none","bob","float","sway","drift","patrol"],"help":"bob: up and down; float: bob plus a little sideways; sway: rocks around its bottom; drift: crosses the screen and wraps around; patrol: flies back and forth over range, turning around"},"speed":{"type":"number","default":1,"min":-5,"max":5,"help":"negative drifts to the left"},"range":{"type":"number","default":0.02,"min":0,"max":0.5,"help":"size of the motion, fraction of the picture (for patrol: how far it goes each way)"},"depth":{"type":"number","default":0.3,"min":0,"max":1,"help":"how much more than the background it follows the mouse"},"opacity":{"type":"number","default":1,"min":0,"max":1},"flip":{"type":"bool","default":false,"help":"mirror horizontally"},"z":{"type":"number","default":40,"min":0,"max":100,"help":"drawing order among particles and layers: layers 40, fog 50, particles 60, tint 80, vignette 90; the picture and its picture effects are always below"},"frames":{"type":"number","default":1,"min":1,"max":64,"help":"the picture is a horizontal strip of this many animation frames (a turning propeller, a flickering torch)"},"fps":{"type":"number","default":10,"min":1,"max":60,"help":"frames per second of that animation"}}}};
// Promptpaper FX, living motion: people and animals breathe, blink and turn
// their heads, hair and cloth follow the wind, wings beat, smoke rolls.
//
// The picture is bent on a fine grid, the way puppet warp does it: every
// moving part has a weight at each grid point and the graphics card moves the
// points. That costs one textured draw, however many parts there are. The
// result is a texture the scene pass uses in place of the picture, so every
// other effect works on top of it.
//
// Coordinates are fractions of the (cropped) picture; inside, x is multiplied
// by the aspect ratio so angles and lengths are true. Lengths are fractions
// of the picture's height.
(function () {
  'use strict';

  var TAU = Math.PI * 2, PARTS = 12, GRID = 240;

  function rng(a) {
    return function () {
      a |= 0; a = a + 0x6D2B79F5 | 0;
      var t = Math.imul(a ^ a >>> 15, 1 | a);
      t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t;
      return ((t ^ t >>> 14) >>> 0) / 4294967296;
    };
  }
  function clamp(v, lo, hi) { return v < lo ? lo : v > hi ? hi : v; }
  // whether the eyes of a blink effect lie in fur
  function inFur(o) { return o.lid === 'fur' || o.lid === 'auto' && o.style === 'animal'; }
  function ease(a, b, x) { x = clamp((x - a) / (b - a), 0, 1); return x * x * (3 - 2 * x); }
  // smooth noise from -1 to 1 that never repeats
  function drift(t, seed) {
    var i = Math.floor(t), f = t - i;
    function h(n) { return rng(n * 7919 + seed * 104729)() * 2 - 1; }
    f = f * f * (3 - 2 * f);
    return h(i) * (1 - f) + h(i + 1) * f;
  }

  // ---- rhythm ---------------------------------------------------------------
  // Every motion that comes and goes asks here first. A blink every three
  // seconds or two ears twitching at once is what makes an animated picture
  // annoying, so these are floors a wallpaper cannot go under, in real
  // seconds whatever the speed setting: least pause, longest pause, length.
  var LIMITS = {
    blink: [6, 14, 1.05],
    slowblink: [14, 30, 1.7],
    flick: [9, 22, 0.7],
    tail: [7, 18, 1.4],
    look: [10, 24, 5.5],
    flaps: [5, 11, 6],
    shine: [12, 24, 4.5],
    flock: [24, 50, 28],
  };
  // Short, sudden motions keep this many seconds between them.
  var QUIET = 4;

  // Which eyes belong together: every creature blinks in its own time, and has
  // two eyes at most, the nearest ones on the same cut-out. Returns how many
  // creatures there are and numbers their eyes with who.
  function pairs(eyes) {
    var near = [], n = 0;
    eyes.forEach(function (a, i) {
      a.who = -1;
      eyes.slice(0, i).forEach(function (b) {
        var d = Math.hypot(a.E[0] - b.E[0], a.E[1] - b.E[1]), w = Math.hypot(a.E[2], a.E[3]) + Math.hypot(b.E[2], b.E[3]);
        if (a.layer === b.layer && d < 12 * w) near.push([d, a, b]);
      });
    });
    near.sort(function (p, q) { return p[0] - q[0]; }).forEach(function (p) { if (p[1].who < 0 && p[2].who < 0) p[1].who = p[2].who = n++; });
    eyes.forEach(function (e) { if (e.who < 0) e.who = n++; });
    return n;
  }

  function Rhythm(seed, pace) {
    var r = rng(seed), events = {}, busy = 0;
    this.log = [];
    // Progress 0..1 of the running event, or -1 while resting. every is the
    // average pause a wallpaper asked for, frame the length of a frame.
    this.at = function (id, kind, now, every, frame) {
      var L = LIMITS[kind], lo = L[0], hi = L[1];
      if (every > 0) { lo = Math.max(L[0], every * 0.65); hi = Math.max(lo + 1, every * 1.35); }
      // the pace of the scene sets how quick it is, but the fastest phase
      // (a third) always gets four frames: fewer looks like a cut
      var len = Math.max(L[2] / clamp(pace, 0.6, 1.5), 12 * (frame || 0.04));
      var e = events[id];
      if (!e) e = events[id] = { next: now + 1.5 + r() * (kind === 'flock' ? 8 : lo), start: -99, len: len, n: 0 };
      if (now >= e.next) {
        if (now < busy) e.next = busy + r() * 2.5;
        else {
          e.start = now; e.len = len; e.n++;
          this.log.push([+now.toFixed(2), id]);
          if (this.log.length > 500) this.log.shift();
          if (L[2] < 3) busy = now + len + QUIET;
          e.next = now + len + lo + r() * (hi - lo);
        }
      }
      var k = (now - e.start) / e.len;
      return k <= 1 ? k : -1;
    };
    this.count = function (id) { return events[id] ? events[id].n : 0; };
  }

  // One breath: in for 38 percent, out for 47, then a rest; each a little
  // different in length and depth.
  function Breath(rate, seed) {
    var r = rng(seed), start = 0, len = 60 / rate, depth = 1;
    this.phase = 0;
    this.at = function (t) {
      if (t - start > 600) start = t; // after a long pause, do not catch up
      while (t - start > len) { start += len; len = 60 / rate * (0.9 + 0.22 * r()); depth = 0.85 + 0.15 * r(); }
      var k = this.phase = clamp((t - start) / len, 0, 1);
      return depth * (k < 0.38 ? ease(0, 0.38, k) : 1 - ease(0.38, 0.85, k));
    };
  }

  // How far the lids are closed over a blink: down in a third, a moment shut,
  // and up more slowly, as eyelids do.
  function lids(e, slow) {
    if (e < 0) return 0;
    return slow ? ease(0, 0.32, e) * (1 - ease(0.52, 1, e)) : ease(0, 0.33, e) * (1 - ease(0.45, 1, e));
  }

  // The wind everything in a picture shares: it rises, falls and rests.
  function gust(t) { return 0.4 + 0.6 * ease(-0.35, 0.6, drift(t / 7, 3)); }

  // ---- shaders --------------------------------------------------------------
  var VERTEX = [
    'precision highp float;',
    'attribute vec2 a; attribute vec4 w0, w1, w2; attribute float ad; varying vec2 vP;',
    'uniform float uAsp, uTurn; uniform vec4 uP[' + PARTS + '], uQ[' + PARTS + '], uLiq; uniform vec2 uMove, uPivot; uniform vec3 uCam;',
    'vec2 rot(vec2 p, float r) { float c = cos(r), s = sin(r); return vec2(c * p.x - s * p.y, s * p.x + c * p.y); }',
    // how far one part carries the point p; Q.w tells its kind
    'vec2 part(vec2 p, vec4 P, vec4 Q, float w) {',
    '  if (Q.w < 0.5 || abs(w) < 0.002) return vec2(0.0);',
    '  vec2 r = p - P.xy;',
    '  if (Q.w < 1.5) {', // strand: root, root to tip, amplitude, phase, bend
    '    float len = length(P.zw); vec2 dir = P.zw / len, n = vec2(-dir.y, dir.x);',
    '    float s = clamp(dot(r, dir) / len, 0.0, 1.2), c = dot(r, n) / len, ph = Q.y - s * 3.2 + c * 2.1;',
    '    float m = sin(ph) * 0.62 + sin(ph * 1.6 + 1.3 - s * 2.0) * 0.28;',
    '    return (n * (m * Q.x + Q.z) + dir * 0.18 * sin(ph * 0.5) * Q.x) * w * pow(s, 1.35); }',
    '  if (Q.w < 2.5) return rot(r, Q.x * w) - r;', // turn round a pivot
    '  if (Q.w < 3.5) return r * P.zw * Q.x * w;', // swell away from a point
    '  if (Q.w < 4.5) return P.zw * Q.x * w;', // shift
    '  float d = max(0.0, dot(r, P.zw)), k = (0.5 - 0.5 * cos(Q.y - d * Q.z)) * Q.x;', // wing: folds to its shoulder, the tip late
    '  return -P.zw * d * k * w; }',
    'void main() {',
    '  vec2 p = vec2(a.x * uAsp, a.y), d = vec2(0.0);',
    '  for (int i = 0; i < 4; i++) { d += part(p, uP[i], uQ[i], w0[i]); d += part(p, uP[i + 4], uQ[i + 4], w1[i]); d += part(p, uP[i + 8], uQ[i + 8], w2[i]); }',
    '  if (uLiq.x > 0.0) { float t = uLiq.y; vec2 l = vec2(sin(p.y * 7.0 + t) + 0.6 * sin(p.y * 13.0 - t * 1.3 + 2.0 + p.x * 3.0), cos(p.x * 6.0 - t * 0.8) + 0.6 * cos(p.x * 11.0 + t * 1.1 + p.y * 4.0)); d += uLiq.x * l * w2.a; }',
    '  vec2 q = rot(p + d - uPivot, uTurn) + uPivot + uMove + uCam.xy * (ad - 0.35) * uCam.z;',
    // the rim of the picture may be pushed out but never drawn in
    '  if (a.x < 0.0005) q.x = min(q.x, 0.0); if (a.x > 0.9995) q.x = max(q.x, uAsp);',
    '  if (a.y < 0.0005) q.y = min(q.y, 0.0); if (a.y > 0.9995) q.y = max(q.y, 1.0);',
    '  vP = a; gl_Position = vec4(q.x / uAsp * 2.0 - 1.0, q.y * 2.0 - 1.0, 0.0, 1.0);',
    '}',
  ].join('\n');

  var HEAD = [
    'precision highp float; varying vec2 vP; uniform sampler2D uImg, uMatte, uReg; uniform vec4 uCrop; uniform float uCut, uAsp;',
    'vec2 at(vec2 p) { return mix(uCrop.xy, uCrop.zw, clamp(p, 0.0005, 0.9995)); }',
    'vec3 pic(vec2 p) { return texture2D(uImg, at(p)).rgb; }',
    'vec4 cut(vec3 c) { float m = uCut > 0.5 ? texture2D(uMatte, clamp(vP, 0.0005, 0.9995)).r : 1.0; return vec4(min(c, 1.0) * m, m); }',
  ].join('\n');

  var PLAIN = HEAD + 'void main() { gl_FragColor = cut(pic(vP)); }';

  // Places where the surface itself changes: rolling smoke, flames, screens,
  // a light passing over. Only grid cells that have one use this shader.
  var SURFACE = HEAD + [
    'uniform float uT; uniform vec4 uBil, uSur, uShine;', // billow: size, rate, direction; flame, flicker, screen kind, screen strength; light: place, strength
    'float h(vec2 p) { vec3 a = fract(vec3(p.xyx) * 0.1031); a += dot(a, a.yzx + 33.33); return fract((a.x + a.y) * a.z); }',
    'void main() {',
    '  vec4 m = texture2D(uReg, vP); vec3 c = pic(vP); vec2 q = vec2(vP.x * uAsp, vP.y);',
    '#ifdef L_BILLOW',
    '  if (uBil.x > 0.0 && m.r > 0.01) {',
    '    float t = uT * 0.12; vec2 cu = vec2(cos(q.y * 6.1 + t * 0.7 + 1.3 * sin(q.x * 3.7 - t * 0.31)) + 0.55 * cos(q.y * 13.0 - q.x * 5.0 + t * 0.9), -cos(q.x * 5.3 - t * 0.6 + 1.2 * sin(q.y * 4.3 + t * 0.27)) - 0.55 * cos(q.x * 12.0 + q.y * 6.0 - t * 0.8));',
    '    vec2 v = (cu * 0.55 + uBil.zw) * uBil.x * m.r / vec2(uAsp, 1.0); float a = fract(uT * uBil.y), b = fract(a + 0.5);',
    // smoke comes only from smoke: a sample from beyond the edge (a pole, a
    // roof) would leave a ghost of that thing in the sky
    '    vec2 pa = vP - v * (a - 0.5), pb = vP - v * (b - 0.5); float w = abs(2.0 * a - 1.0), ka = (1.0 - w) * smoothstep(0.5, 0.9, texture2D(uReg, pa).r), kb = w * smoothstep(0.5, 0.9, texture2D(uReg, pb).r);',
    '    c = mix(c, pic(pa) * ka + pic(pb) * kb + c * (1.0 - ka - kb), smoothstep(0.0, 0.4, m.r)); }',
    '#endif',
    '#ifdef L_FLAME',
    '  if (uSur.x > 0.0 && m.g > 0.01) { vec2 r = vec2(q.x, q.y - uT * 0.55);',
    '    vec2 d = vec2(sin(r.y * 31.0 + sin(r.x * 40.0) * 1.2) * 0.6 + sin(r.y * 57.0 + 1.7) * 0.4, sin(r.y * 19.0 + r.x * 23.0) * 0.6) * uSur.x;',
    '    vec2 pf = vP + d / vec2(uAsp, 1.0); c = mix(c, mix(c, pic(pf), smoothstep(0.2, 0.7, texture2D(uReg, pf).g)) * uSur.y, m.g); }',
    '#endif',
    '#ifdef L_SCREEN',
    '  if (uSur.z > 0.5 && m.b > 0.01) { float roll = fract(vP.y * 1.6 - uT * 0.09), bar = smoothstep(0.75, 1.0, roll) * (1.0 - smoothstep(0.985, 1.0, roll));',
    '    if (uSur.z < 1.5) { float n = h(floor(vP * vec2(620.0, 350.0)) + vec2(17.0, 59.0) * mod(floor(uT * 20.0), 61.0)); c = mix(c, vec3(0.86, 0.93, 1.0) * (0.18 + 0.75 * n) * (0.92 + 0.16 * bar), m.b * uSur.w); }',
    '    else { float k = floor(vP.x * 11.0), l = dot(c, vec3(0.3, 0.6, 0.1)), w = 0.5 + 0.5 * sin(uT * 0.9 + k * 2.4), s = smoothstep(0.86, 1.0, sin(vP.y * 26.0 - uT * 1.3 + k)); c *= 1.0 + m.b * uSur.w * (0.55 * (w - 0.45) + 1.1 * s * smoothstep(0.05, 0.4, l)); } }',
    '#endif',
    '#ifdef L_SHINE',
    '  if (uShine.y > 0.0) { float x = vP.x + (vP.y - 0.5) * 0.35 - uShine.x, g = exp(-x * x * 60.0), l = dot(c, vec3(0.3, 0.6, 0.1)); c += (c * 1.5 + l * l * vec3(0.9, 1.0, 1.15) * 3.0) * g * uShine.y * m.a; }',
    '#endif',
    '  gl_FragColor = cut(c);',
    '}',
  ].join('\n');

  // One eye. uCurve holds the measured edge of the upper and the lower lid
  // across the eye, so a side view or a tilted eye closes along its own
  // shape, and below it the tone the lid has at each place (eye shadow,
  // shade) against the skin under the eye. The lash line slides down that
  // shape; behind it comes skin taken from around the eye.
  var EYE = HEAD + [
    'uniform sampler2D uCurve; uniform vec4 uE, uF; uniform float uPix;', // center, half axis; height, lash, shut, fur; one pixel
    'float rx, r0; vec2 ax, ay; vec3 near(float y) { vec2 s = uE.xy + ax * r0 + ay * y; return pic(vec2(s.x / uAsp, s.y)); }',
    'void main() {',
    '  vec2 p = vec2(vP.x * uAsp, vP.y), r = p - uE.xy; rx = length(uE.zw); ax = uE.zw / rx; ay = vec2(-ax.y, ax.x); r0 = dot(r, ax);',
    '  float u = r0 / rx, y = dot(r, ay), k = uF.z; vec3 c = pic(vP);',
    '  if (abs(u) < 1.0 && k > 0.001) {',
    '    vec4 cv = texture2D(uCurve, vec2(u * 0.5 + 0.5, 0.25)); float H = uF.x, top = -cv.r * H, bot = cv.g * H, h = bot - top;',
    '    float side = smoothstep(1.0, 0.8, abs(u)), ls = uF.y * (0.3 + 0.7 * side), shut = top + h * (uF.w > 0.5 ? 0.7 : 0.84), lid = mix(top, shut, k), aa = max(uPix, 0.02 * H);',
    '    float room = (uF.w > 0.5 ? 1.5 : 0.42) * H * side + 0.001, y0 = top - ls - room, up = lid - ls;', // y0: where the lid's own skin starts
    '    vec3 skin;',
    '    if (uF.w > 0.5) skin = near(y0 + (y - y0) * room / max(up - y0, 1e-4));', // fur: what lies above slides and stretches down
    '    else { float f = clamp((y - y0) / max(up - y0, 1e-4), 0.0, 1.0); vec3 tone = texture2D(uCurve, vec2(u * 0.5 + 0.5, 0.75)).rgb * 2.0;',
    '      skin = near(bot + 0.18 * H + max(0.0, up - y) * 0.32) * tone * (0.95 + 0.09 * smoothstep(0.0, 0.6, f) - 0.05 * smoothstep(0.75, 1.0, f)); skin = mix(c, skin, smoothstep(0.0, 0.35, f)); }',
    '    vec3 lash = near(y - lid + top);', // the lash line, moved down
    '    float lo = mix(bot, shut + h * 0.02, k * k), under = 0.42 * H * side + 0.001;',
    '    vec3 low = y > lo ? near(bot + (y - lo) * under / max(bot + under - lo, 1e-4)) : c;', // the lower lid comes up a little
    '    vec3 n = mix(c, low, smoothstep(lo - aa, lo + aa, y) * step(y, bot + under));',
    '    n = mix(n, lash, smoothstep(lid + ls * 0.3 + aa, lid + ls * 0.3 - aa, y));',
    '    n = mix(n, skin, smoothstep(up + aa, up - aa, y)); n = mix(c, n, step(y0, y));',
    '    c = mix(c, n, smoothstep(0.0, 0.12, k) * smoothstep(1.0, 0.92, abs(u)));',
    '  }',
    '  gl_FragColor = cut(c);',
    '}',
  ].join('\n');

  // The same with a painted lid: a picture of the place without the eye (left
  // half) and where the eye and its lashes were (right half). Nothing fades:
  // what the picture's own lashes and outlines add to the skin is lifted off
  // it and carried down with the lid, fixed at the corners, and the skin is
  // what they uncover. At rest that gives back the picture itself.
  var LID = HEAD + [
    'uniform sampler2D uCurve, uLid; uniform vec4 uE, uF, uBox, uLash; uniform float uPix;',
    'vec2 lidAt(vec2 p) { vec2 q = clamp((p - uBox.xy) * uBox.zw, 0.0, 1.0); q.x = clamp(q.x * 0.5, 0.003, 0.497); return q; }',
    // the skin at p, and what stood there: all of it, the lashes, the eye
    'void look(vec2 p, float open, out vec3 skin, out vec3 was) { vec2 q = lidAt(p); skin = texture2D(uLid, q).rgb; was = texture2D(uLid, q + vec2(0.5, 0.0)).rgb; if (uLash.a < 0.5) was = vec3(was.r, was.r * (1.0 - open), open); }',
    // how much of the color i is lash, the rest being skin
    'float lashes(vec3 i, vec3 skin) { vec3 g = uLash.rgb - skin; return clamp(dot(i - skin, g) / max(dot(g, g), 0.004), 0.0, 1.0); }',
    // lays the lashes at s over c; on: how much of them takes part. The white
    // of the eye beside a lash is no lash: once the lid moves, only what is
    // dark goes along.
    'vec3 carry(vec3 c, vec2 s, float on) { vec3 f, w; look(s, 0.0, f, w); vec3 i = pic(s); float a = lashes(i, f), r = w.g * on; vec3 q = max(i - (1.0 - a) * f, 0.0); q = mix(q, min(q, a * (uLash.rgb * 1.5 + 0.12)), smoothstep(0.0, 0.1, uF.z)); return r * q + (1.0 - r * a) * c; }',
    'void main() {',
    '  vec2 p = vec2(vP.x * uAsp, vP.y), r = p - uE.xy; float rx = length(uE.zw); vec2 ax = uE.zw / rx, ay = vec2(-ax.y, ax.x);',
    '  float u = dot(r, ax) / rx, y = dot(r, ay), k = uF.z; vec3 c = pic(vP);',
    '  if (k > 0.001) {',
    '    vec3 f, was; vec4 cv = texture2D(uCurve, vec2(clamp(u, -1.0, 1.0) * 0.5 + 0.5, 0.25)); float H = uF.x, in1 = step(abs(u), 1.0), top = -cv.r * H * in1, bot = cv.g * H * in1, h = bot - top, aa = max(uPix, 0.012 * H);',
    // Both lids meet on one smooth line low on the eye. It hangs through as
    // little as a real one, so on a tall drawn eye its ends lie below the
    // corners, and the lashes go down there with it: drop is how far each part
    // of them has to go. The upper lid ends a little past the line, so its
    // lashes lie over the lower one.
    '    vec2 wide = vec2(clamp(u / 1.6, -1.0, 1.0) * 0.5 + 0.5, 0.25); float line0 = (texture2D(uCurve, wide + vec2(0.0, 0.5)).a * 2.0 - 0.5) * H, shut = clamp(line0, top, bot);',
    '    float drop = (texture2D(uCurve, wide).b * 2.0 - 0.5) * H, hang = line0 - drop, past = 0.09 * H * k * k * smoothstep(0.0, 0.5 * H, drop), fall = mix(hang, line0, k) + past;',
    '    float edge = mix(top, shut, k) + past, lo = mix(bot, shut, k * k), mid = (top + bot) * 0.5;',
    '    float open = smoothstep(top - aa, top + aa, y) * smoothstep(bot + aa, bot - aa, y) * step(0.02 * H, h);',
    // the outline may miss a corner of the eye, which goes as it starts to close
    '    float gone = mix(smoothstep(0.0, 0.4, k), 1.0, open), over = smoothstep(edge + aa, edge - aa, y) * gone, under = smoothstep(lo - aa, lo + aa, y) * gone;',
    '    float went = smoothstep(0.0, 0.08 * H, abs(drop) * k);',
    // Where the lashes stood is skin; they are laid back on it below. Where
    // they have not moved both together give the picture itself. The eye stays
    // until a lid covers it.
    '    look(vP, open, f, was); float a = lashes(c, f), g = was.r * (1.0 - was.b), off = mix(went, 1.0, was.b);',
    '    c = mix(c, f, mix(g * (1.02 - a) / (1.02 - g * a), was.r, max(over, under) * off));',
    // The upright outline at the sides of a drawn eye does not hang from the
    // lid: only the line itself goes along, the rest the lid covers.
    '    float drawn = 1.0 - uF.w, pinned = mix(smoothstep(1.0, 0.94, abs(u)), 1.0, drawn), deepest = mix(H, 0.14 * H, k), rim = mix(deepest, mix(H, 0.03 * H, k), drawn);',
    // lower lashes come up with the lower lid, and the line under a drawn iris
    // goes behind the shut one; the upper one goes over them,
    // and its lashes get shorter as they are seen from above
    '    float s = mix(1.0, 0.6, k * smoothstep(0.0, 0.6 * H, h)), yu = hang + (y - fall) / s, yl = y + (bot - lo) * pinned + 0.12 * H * k * k * k * drawn;',
    '    c = carry(c, vP + ay * (yl - y) / vec2(uAsp, 1.0), smoothstep(-aa, aa, yl - max(mid, bot - rim)));',
    '    c = mix(c, f, was.r * over * off * smoothstep(0.0, 0.1, k));',
    // the lid is a ball under skin: lit in its middle, shaded by the lashes.
    // Skin in shadow is a deeper tone of itself, not a gray one.
    '    float v = clamp((y - top) / max(edge - top, 1e-4), 0.0, 1.0), on = open * smoothstep(aa, -aa, y - edge) * k; vec3 deep = f * f / max(max(f.r, max(f.g, f.b)), 0.01) * 0.72;',
    '    c = mix(c, deep, on * (0.34 * exp((y - edge) / (0.12 * H)) + 0.1 * u * u) * (1.0 - 0.5 * uF.w)); c += (1.0 - c) * c * 0.12 * on * (1.0 - u * u) * exp(-pow((v - 0.45) / 0.3, 2.0));',
    // where the lash line has gaps, behind a lock or a glint, a shut lid still
    // ends in one line
    '    float line = min(uF.y * 0.55, 0.07 * rx) * (1.0 - u * u) + 0.6 * aa, dl = abs(y - fall + line * 0.5) - line * 0.5;',
    '    c = mix(c, uLash.rgb, smoothstep(aa, -aa, dl) * smoothstep(0.55, 0.95, k) * smoothstep(1.0, 0.85, abs(u)) * 0.85 * (1.0 - 0.5 * uF.w));',
    // The band of the lashes ends a little above the eye, so skin would show
    // between it and the shut line: what lies close under a dark place of the
    // band is dark too, and so is what is left of the eye below the line.
    '    float full = was.b * smoothstep(fall - aa, fall + aa, y); if (y < fall && y > fall - 0.4 * H && abs(u) < 1.0) for (int j = 1; j < 7; j++) { vec2 at = vP + ay * (hang + (y - 0.03 * H * float(j) - fall) / s - y) / vec2(uAsp, 1.0); vec3 f2, w2; look(at, 0.0, f2, w2); full = max(full, smoothstep(0.35, 0.75, lashes(pic(at), f2) * w2.g) * smoothstep(1.0, 0.85, abs(u))); }',
    '    c = mix(c, uLash.rgb, full * smoothstep(0.7, 1.0, k) * (1.0 - uF.w));',
    '    c = carry(c, vP + ay * (yu - y) / vec2(uAsp, 1.0), smoothstep(aa, -aa, yu - min(mid, hang + deepest)));',
    '  }',
    '  gl_FragColor = cut(c);',
    '}',
  ].join('\n');

  // An eye that a model closed: pictures of it on its way down, side by side,
  // and a mask at the end; below each is the way that leads to it from the one
  // before (red right, green down). uLash.x is how many there are. Both slide
  // along that way while one fades into the other, so the lid moves at every
  // moment, and an open eye is the picture itself.
  var SHUT = HEAD + [
    'uniform sampler2D uLid; uniform vec4 uF, uBox, uLash;',
    // place q of picture i, or with row 1 of the way to it
    'vec3 tile(float i, vec2 q, float row) { q = clamp(q, uLash.yz, 1.0 - uLash.yz); return texture2D(uLid, vec2((i + q.x) / (uLash.x + 1.0), 0.5 * (row + q.y))).rgb; }',
    'void main() {',
    '  vec3 c = pic(vP); vec2 q = clamp((vP - uBox.xy) * uBox.zw, 0.0, 1.0); float n = uLash.x, m = 0.0, k = clamp(uF.z, 0.0, 1.0) * n;',
    '  if (k > 0.001) {',
    '    float i = min(floor(k), n - 1.0), f = k - i; m = tile(n, q, 0.0).r;',
    '    vec2 way = (tile(i, q, 1.0).rg * 255.0 - 128.0) / 127.0 * 0.1 * m;',
    '    vec3 b = tile(i, q + way * (1.0 - f), 0.0), a = i < 0.5 ? pic(vP - way * f / uBox.zw) : tile(i - 1.0, q - way * f, 0.0);',
    '    c = mix(c, mix(a, b, f), m);',
    '  }',
    '  gl_FragColor = cut(c);',
    '}',
  ].join('\n');

  // ---- the moving picture -----------------------------------------------------
  // Effects that live here, and how many one wallpaper may have. The server
  // checks the same limits.
  var LIVE = { blink: 1, breathe: 1, muzzle: 1, turn: 8, strands: 8, wings: 4, glide: 4, depth_camera: 1, liquid: 1, billow: 1, flame: 1, screens: 1, shine: 1 };

  // H: compile, texture, maskOf, polygons, bbox and fileURL from the engine.
  function Live(gl, E, cfg, H) {
    var fx = {}, self = { ready: false }, any = false;
    E.effects.forEach(function (f) { if (LIVE[f.type]) { (fx[f.type] = fx[f.type] || []).push(f); any = true; } });
    if (!any) return null;
    function one(type) { return fx[type] ? fx[type][0] : null; }
    // how much of an effect is on: switches fade instead of jumping
    function level(f, dt) {
      if (!f) return 0;
      f.k = f.k === undefined ? (f.on ? 1 : 0) : f.k + ((f.on ? 1 : 0) - f.k) * Math.min(1, dt * 3);
      return f.k * (f.o.amount === undefined ? 1 : f.o.amount);
    }
    var defs = '';
    [['billow', 'L_BILLOW'], ['flame', 'L_FLAME'], ['screens', 'L_SCREEN'], ['shine', 'L_SHINE']].forEach(function (d) { if (fx[d[0]]) defs += '#define ' + d[1] + '\n'; });
    var NAMES = ['a', 'w0', 'w1', 'w2', 'ad'];
    var progs = { plain: H.compile(gl, VERTEX, PLAIN, NAMES) };
    if (defs) progs.surface = H.compile(gl, VERTEX, defs + SURFACE, NAMES);
    var lidded = (cfg.lids || []).some(function (l) { return !l.steps; }), stepped = (cfg.lids || []).some(function (l) { return l.steps; });
    if (fx.blink) progs.eye = H.compile(gl, VERTEX, EYE, NAMES);
    if (fx.blink && lidded) progs.lid = H.compile(gl, VERTEX, LID, NAMES);
    if (fx.blink && stepped) progs.shut = H.compile(gl, VERTEX, SHUT, NAMES);

    var out = null, plate = null, regions = null, layers = [], eyes = [], asp = 1, crop = E.crop;
    var pics = {}, rest = {}; // loaded pictures: plate, depth, cut0...

    // Load the cut-outs, the filled background and the depth map; a missing
    // one only costs its own effect.
    self.fetch = function () {
      var want = [];
      if (cfg.plate) want.push(['plate', cfg.plate]);
      if (cfg.depth) want.push(['depth', cfg.depth]);
      (cfg.cutouts || []).forEach(function (c, i) { want.push(['cut' + i, c.mask]); });
      (cfg.maps || []).forEach(function (m, i) { want.push(['map' + (i + 1), m]); });
      if (fx.blink) (cfg.lids || []).forEach(function (l, i) { want.push(['lid' + i, l.image]); });
      return Promise.all(want.map(function (w) {
        return new Promise(function (ok) {
          var i = new Image();
          i.onload = function () { pics[w[0]] = i; ok(); };
          i.onerror = function () { console.error('Promptpaper FX: cannot load ' + w[1]); ok(); };
          i.src = H.fileURL(w[1]);
        });
      }));
    };

    // a cut-out or depth map as numbers from 0 to 1; they are made from the
    // cropped picture, so they are used whole
    function greys(img, w, h, channel) {
      var c = document.createElement('canvas'); c.width = w; c.height = h;
      var g = c.getContext('2d');
      g.drawImage(img, 0, 0, w, h);
      var d = g.getImageData(0, 0, w, h).data, o = new Float32Array(w * h);
      for (var i = 0; i < o.length; i++) o[i] = d[i * 4 + (channel || 0)] / 255;
      return o;
    }
    // The weights of an effect: a measured map (128 is no motion, less is the
    // other way) if there is one, else its area with a soft edge.
    function weightsOf(f, area, w, h, feather, channel) {
      var img = pics['map' + f.o.map];
      if (!f.o.map || !img) return H.maskOf(area, w, h, feather);
      var m = greys(img, w, h, channel);
      for (var i = 0; i < m.length; i++) { m[i] = (m[i] * 255 - 128) / 127; if (Math.abs(m[i]) < 0.006) m[i] = 0; }
      return m;
    }
    // where cut-outs stand that keep their place; flyers leave theirs
    self.front = function (w, h) {
      var out = null;
      (cfg.cutouts || []).forEach(function (c, i) {
        if (!pics['cut' + i] || !pics.plate) return;
        var m = greys(pics['cut' + i], w, h), at = sampler(m, w, h);
        if ((fx.glide || []).some(function (f) { var q = (f.o.at || [])[0] || [0.5, 0.5]; return at(q[0], q[1]) > 0.3; })) return;
        out = out || new Float32Array(w * h);
        for (var k = 0; k < m.length; k++) out[k] = Math.max(out[k], Math.min(1, m[k] * 3));
      });
      return out;
    };
    function sampler(m, w, h) {
      return function (x, y) {
        x = clamp(x * w - 0.5, 0, w - 1); y = clamp(y * h - 0.5, 0, h - 1);
        var i = Math.min(w - 2, Math.floor(x)), j = Math.min(h - 2, Math.floor(y)), a = x - i, b = y - j, k = j * w + i;
        return (m[k] * (1 - a) + m[k + 1] * a) * (1 - b) + (m[k + w] * (1 - a) + m[k + w + 1] * a) * b;
      };
    }

    // Build steps, run between frames like the engine's masks. masks gives
    // the snapped region masks (billow, flame, screens, shine) when done.
    self.steps = function () {
      var img = E.image, iw = (crop[2] - crop[0]) * img.naturalWidth, ih = (crop[3] - crop[1]) * img.naturalHeight;
      asp = iw / ih;
      var mw = 640, mh = Math.max(16, Math.round(640 / asp)), steps = [], cuts = [], n = (cfg.cutouts || []).length;
      layers = []; eyes = [];
      var base = { parts: [], cut: null, meshes: null };
      steps.push(function () {
        for (var i = 0; i < n; i++) if (pics['cut' + i] && pics.plate) cuts.push({ mask: greys(pics['cut' + i], mw, mh), layer: { parts: [], cut: 'cut' + i } });
        rest.depth = pics.depth ? sampler(greys(pics.depth, mw, mh), mw, mh) : null;
      });
      // the layer a mask lies on: the cut-out it covers most, else the picture.
      // A lock or ribbon belongs to what its root is fixed to: it is thin, so
      // most of the strip it swings in is background.
      function home(m, root) {
        var best = base, share = 0.4, held = 0.5;
        cuts.forEach(function (c) {
          var a = 0, b = 0;
          for (var i = 0; i < m.length; i += 3) { a += Math.abs(m[i]) * c.mask[i]; b += Math.abs(m[i]); }
          if (!b) return;
          a /= b;
          if (root && a > 0.04) {
            var at = sampler(c.mask, mw, mh), x = root[0] / asp, y = root[1], v = 0;
            for (var k = 0; k < 9; k++) v = Math.max(v, at(clamp(x + (k % 3 - 1) * 0.012, 0, 1), clamp(y + ((k / 3 | 0) - 1) * 0.012 * asp, 0, 1)));
            if (v + a > held + 0.04 && v > 0.5) { held = v + a; share = 1; best = c.layer; return; }
          }
          if (a > share) { share = a; best = c.layer; }
        });
        return best;
      }
      function add(f, kind, area, feather, extra) {
        steps.push(function () {
          var m = kind === 'swell' || kind === 'rise' ? H.maskOf(area, mw, mh, feather) : weightsOf(f, area, mw, mh, feather, extra.channel), layer = home(m, extra.root);
          if (layer.parts.length >= PARTS - (layer === base && fx.liquid ? 1 : 0)) { console.error('Promptpaper FX: too many moving parts on one subject; ' + f.id + ' stays still'); return; }
          var p = { f: f, kind: kind, at: sampler(m, mw, mh) };
          for (var k in extra) p[k] = extra[k];
          layer.parts.push(p);
        });
      }
      function pt(list, i, dflt) { var q = (list || [])[i] || dflt; return [q[0] * asp, q[1]]; }

      (fx.turn || []).forEach(function (f, i) { add(f, 'turn', f.o.area, f.o.feather, { pivot: pt(f.o.pivot, 0, [0.5, 0.5]), n: i }); });
      (fx.strands || []).forEach(function (f, i) { add(f, 'strand', f.o.area, f.o.feather, { root: pt(f.o.line, 0, [0.5, 0.3]), tip: pt(f.o.line, 1, [0.5, 0.6]), n: i, phase: i * 1.9, x: 0, v: 0 }); });
      (fx.wings || []).forEach(function (f, i) { add(f, 'wing', f.o.area, f.o.feather, { root: pt(f.o.line, 0, [0.5, 0.5]), tip: pt(f.o.line, 1, [0.4, 0.4]), n: i, phase: 0, v: 0 }); });
      var br = one('breathe'), mz = one('muzzle');
      if (br && br.o.map && pics['map' + br.o.map]) {
        // measured: shoulders and head rise as one and the chest widens
        add(br, 'lift', null, 0, { dir: [0, -1], channel: 0 });
        add(br, 'lift', null, 0, { dir: [1, 0], channel: 1 });
      }
      if (br && br.o.area.length) {
        H.polygons(br.o.area).slice(0, 4).forEach(function (poly) {
          var b = H.bbox([poly]), an = br.o.anchor, side = an === 'left' || an === 'right';
          add(br, 'swell', [poly], br.o.feather, {
            c: [(an === 'left' ? b[0] : an === 'right' ? b[2] : (b[0] + b[2]) / 2) * asp, an === 'top' ? b[1] : an === 'bottom' ? b[3] : (b[1] + b[3]) / 2],
            w: side ? [1, 0.35] : [0.35, 1], size: 0.03,
          });
        });
        if (br.o.rise && br.o.rise.length) add(br, 'rise', br.o.rise, Math.max(0.05, br.o.feather), {});
      }
      if (mz) {
        if (mz.o.nose && mz.o.nose.length) H.polygons(mz.o.nose).slice(0, 2).forEach(function (poly) {
          var b = H.bbox([poly]);
          add(mz, 'nose', [poly], 0.006, { c: [(b[0] + b[2]) / 2 * asp, (b[1] + b[3]) / 2], w: [1, 0.5], size: 0.1 });
        });
        if (mz.o.jaw && mz.o.jaw.length) { var jb = H.bbox(mz.o.jaw); add(mz, 'jaw', mz.o.jaw, 0.01, { drop: 0.055 * (jb[3] - jb[1]) }); }
      }

      steps.push(function () {
        layers = [base].concat(cuts.map(function (c) { return c.layer; }));
        (fx.glide || []).forEach(function (f) {
          var q = (f.o.at || [])[0] || [0.5, 0.5], best = null, top = 0.3;
          cuts.forEach(function (c) { var v = sampler(c.mask, mw, mh)(q[0], q[1]); if (v > top) { top = v; best = c.layer; } });
          if (best) { best.glide = f; best.pivot = [q[0] * asp, q[1]]; }
          else console.error('Promptpaper FX: ' + f.id + ' has no cut-out at its point, so it stays where it is');
        });
        if (fx.shine) { fx.shine[0].layer = home(H.maskOf(fx.shine[0].o.area, mw, mh, 0.01)); }
      });

      // the grid of every layer: only the cells its cut-out covers
      var gx = GRID, gy = Math.max(8, Math.round(GRID / asp));
      while ((gx + 1) * (gy + 1) > 65000) { gx = Math.floor(gx * 0.9); gy = Math.floor(gy * 0.9); }
      steps.push(function () {
        var liq = one('liquid'), liqAt = liq ? sampler(H.maskOf(liq.o.area, mw, mh, liq.o.feather, null, liq.o.except), mw, mh) : null;
        var surf = ['billow', 'flame', 'screens'].filter(one).map(function (n) { return sampler(H.maskOf(one(n).o.area, mw, mh, 0.02, null, one(n).o.except), mw, mh); });
        function mesh(layer, x0, y0, x1, y1, nx, ny) {
          var v = new Float32Array((nx + 1) * (ny + 1) * 15), k = 0;
          for (var j = 0; j <= ny; j++) for (var i = 0; i <= nx; i++) {
            var x = x0 + (x1 - x0) * i / nx, y = y0 + (y1 - y0) * j / ny;
            v[k] = x; v[k + 1] = y;
            for (var p = 0; p < layer.parts.length; p++) v[k + 2 + p] = layer.parts[p].at(x, y);
            if (liqAt && layer === base) v[k + 13] = liqAt(x, y);
            v[k + 14] = rest.depth ? rest.depth(x, y) : 0;
            k += 15;
          }
          var b = gl.createBuffer(); gl.bindBuffer(gl.ARRAY_BUFFER, b); gl.bufferData(gl.ARRAY_BUFFER, v, gl.STATIC_DRAW);
          return b;
        }
        function index(list) { var b = gl.createBuffer(); gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, b); gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, new Uint16Array(list), gl.STATIC_DRAW); return { b: b, n: list.length }; }
        self.mesh = mesh; self.index = index;
        layers.forEach(function (l) {
          var cover = l.cut ? sampler(cuts.filter(function (c) { return c.layer === l; })[0].mask, mw, mh) : null, plain = [], surface = [];
          for (var j = 0; j < gy; j++) for (var i = 0; i < gx; i++) {
            var hit = !cover, s = false;
            for (var c = 0; c < 9; c++) {
              var x = (i + (c % 3) / 2) / gx, y = (j + Math.floor(c / 3) / 2) / gy;
              if (cover && !hit) hit = cover(x, y) > 0.002;
              if (l === base) for (var q = 0; q < surf.length && !s; q++) s = surf[q](x, y) > 0.004;
            }
            if (!hit) continue;
            var a = j * (gx + 1) + i, tri = [a, a + 1, a + gx + 1, a + 1, a + gx + 2, a + gx + 1], to = s || (fx.shine && fx.shine[0].layer === l) ? surface : plain;
            for (var z = 0; z < 6; z++) to.push(tri[z]);
          }
          l.buf = mesh(l, 0, 0, 1, 1, gx, gy); l.plain = index(plain); l.surface = index(surface);
          l.still = !l.parts.length && !(l === base && (liq || fx.depth_camera)) && !surface.length;
        });
      });

      if (fx.blink) H.polygons(one('blink').o.eyes).slice(0, 6).forEach(function (poly) { steps.push(function () { var e = eye(poly, home); if (e) eyes.push(e); }); });
      steps.push(function () {
        function up(name) {
          if (!pics[name]) return null;
          var t = H.texture(gl, false); gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, pics[name]); return t;
        }
        plate = cuts.length ? up('plate') : null;
        layers.forEach(function (l) { if (l.cut) l.matte = up(l.cut); });
        self.faces = pairs(eyes);
        self.ready = true;
      });
      return steps;

      // Measure one eye from its outline: the corners, the curves of both
      // lids, how thick the lashes are and the tone of the skin.
      function eye(poly, home) {
        var P = poly.map(function (q) { return [q[0] * asp, q[1]]; }), cx = 0, cy = 0, sxx = 0, sxy = 0, syy = 0, i, j;
        var dense = [];
        P.forEach(function (a, i) { var b = P[(i + 1) % P.length]; for (var k = 0; k < 16; k++) dense.push([a[0] + (b[0] - a[0]) * k / 16, a[1] + (b[1] - a[1]) * k / 16]); });
        dense.forEach(function (q) { cx += q[0]; cy += q[1]; }); cx /= dense.length; cy /= dense.length;
        dense.forEach(function (q) { var x = q[0] - cx, y = q[1] - cy; sxx += x * x; sxy += x * y; syy += y * y; });
        // eyes are wider than high; a round one keeps the picture's own level
        var ang = 0.5 * Math.atan2(2 * sxy, sxx - syy), long = Math.sqrt(Math.pow(sxx - syy, 2) + 4 * sxy * sxy) / (sxx + syy);
        ang *= ease(0.28, 0.5, long); if (Math.abs(ang) > 0.8) ang = 0;
        var ax = [Math.cos(ang), Math.sin(ang)], ay = [-ax[1], ax[0]], lo = 1e9, hi = -1e9;
        dense = dense.map(function (q) { var x = q[0] - cx, y = q[1] - cy, u = x * ax[0] + y * ax[1], v = x * ay[0] + y * ay[1]; lo = Math.min(lo, u); hi = Math.max(hi, u); return [u, v]; });
        var mid = (lo + hi) / 2, rx = (hi - lo) / 2 * 1.04; if (rx < 1e-4) return null;
        cx += ax[0] * mid; cy += ax[1] * mid;
        var N = 64, top = [], bot = [];
        for (i = 0; i < N; i++) {
          var u0 = ((i + 0.5) / N * 2 - 1) * rx + mid, t = 1e9, b = -1e9;
          for (j = 0; j < dense.length; j++) { var p = dense[j], q = dense[(j + 1) % dense.length]; if ((p[0] <= u0) !== (q[0] <= u0)) { var v = p[1] + (q[1] - p[1]) * (u0 - p[0]) / (q[0] - p[0]); t = Math.min(t, v); b = Math.max(b, v); } }
          top.push(t > b ? null : t); bot.push(t > b ? null : b);
        }
        // the corners: both lids meet, halfway between the nearest edges
        [top, bot].forEach(function (c) { for (i = 0; i < N; i++) if (c[i] === null) { for (j = 1; j < N; j++) { var g = i < N / 2 ? i + j : i - j; if (top[g] !== null && top[g] !== undefined && bot[g] !== null) { c[i] = (top[g] + bot[g]) / 2; break; } } } });
        function calm(c) { for (var r = 0; r < 5; r++) c = c.map(function (v, i) { return (c[Math.max(0, i - 2)] + c[Math.max(0, i - 1)] + v + c[Math.min(N - 1, i + 1)] + c[Math.min(N - 1, i + 2)]) / 5; }); return c; }
        top = calm(top); bot = calm(bot);
        // however the outline was drawn, the lids meet at the corners
        for (i = 0; i < N; i++) { var uu = (i + 0.5) / N * 2 - 1, half = (top[i] + bot[i]) / 2, room = (bot[i] - top[i]) / 2 * Math.pow(Math.max(0, 1 - Math.pow(Math.abs(uu), 5)), 0.6); top[i] = half - room; bot[i] = half + room; }
        top = calm(top); bot = calm(bot);
        var off = (top[N >> 1] + bot[N >> 1]) / 2, hgt = 1e-4;
        for (i = 0; i < N; i++) { top[i] = Math.min(0, top[i] - off); bot[i] = Math.max(0, bot[i] - off); hgt = Math.max(hgt, -top[i], bot[i]); }
        cx += ay[0] * off; cy += ay[1] * off;
        var open = 0; for (i = 0; i < N; i++) open = Math.max(open, bot[i] - top[i]);

        // read the picture around the eye
        var S = 200, R = rx * 1.6, c = document.createElement('canvas'); c.width = c.height = S;
        var g = c.getContext('2d'), sx = (crop[0] + (cx - R) / asp * (crop[2] - crop[0])) * img.naturalWidth, sy0 = (crop[1] + (cy - R) * (crop[3] - crop[1])) * img.naturalHeight;
        g.drawImage(img, sx, sy0, 2 * R / asp * (crop[2] - crop[0]) * img.naturalWidth, 2 * R * (crop[3] - crop[1]) * img.naturalHeight, 0, 0, S, S);
        var d = g.getImageData(0, 0, S, S).data;
        function px(u, v) { var x = clamp(Math.round((ax[0] * u + ay[0] * v + R) / (2 * R) * S), 0, S - 1), y = clamp(Math.round((ax[1] * u + ay[1] * v + R) / (2 * R) * S), 0, S - 1), k = (y * S + x) * 4; return [d[k], d[k + 1], d[k + 2]]; }
        function lum(q) { return 0.3 * q[0] + 0.6 * q[1] + 0.1 * q[2]; }
        function median(l) { l.sort(function (a, b) { return a - b; }); return l[l.length >> 1] || 0; }
        var under = [[], [], []], above = [[], [], []], lash = [];
        for (i = 10; i < N - 10; i += 3) {
          var ux = ((i + 0.5) / N * 2 - 1) * rx, s, z;
          for (z = 0.2; z < 0.6; z += 0.1) { s = px(ux, bot[i] + z * open); under[0].push(s[0]); under[1].push(s[1]); under[2].push(s[2]); }
          for (z = 0.45; z < 0.8; z += 0.1) { s = px(ux, top[i] - z * open); above[0].push(s[0]); above[1].push(s[1]); above[2].push(s[2]); }
        }
        var U = under.map(median), A = above.map(median), dark = 0.62 * Math.min(lum(U), Math.max(lum(A), lum(U) * 0.6));
        for (i = 10; i < N - 10; i += 3) { var th = 0, x = ((i + 0.5) / N * 2 - 1) * rx; for (z = 0.02; z < 0.6; z += 0.02) if (lum(px(x, top[i] - z * open)) < dark) th = z; else if (z - th > 0.08) break; lash.push(th); }
        var thick = clamp(median(lash) + 0.05, 0.1, 0.42), tone = [[], [], []];
        // the lid's tone across the eye, read just above the lashes. Hair or
        // a brow there would drag it down, so it stays near the median.
        for (i = 0; i < N; i++) {
          var at = clamp((i + 0.5) / N * 2 - 1, -0.86, 0.86), col = [[], [], []], un = [[], [], []];
          for (z = thick + 0.06; z < thick + 0.34; z += 0.04) { s = px(at * rx, top[i] - z * open); for (j = 0; j < 3; j++) col[j].push(s[j]); }
          for (z = 0.2; z < 0.5; z += 0.05) { s = px(at * rx, bot[i] + z * open); for (j = 0; j < 3; j++) un[j].push(s[j]); }
          for (j = 0; j < 3; j++) { var all = clamp(A[j] / Math.max(8, U[j]), 0.6, 1.15); tone[j].push(clamp(median(col[j]) / Math.max(8, median(un[j])), all * 0.78, all * 1.25)); }
        }
        tone = tone.map(calm).map(calm);
        var data = new Uint8Array(N * 8);
        for (i = 0; i < N; i++) {
          data[i * 4] = Math.round(-top[i] / hgt * 255); data[i * 4 + 1] = Math.round(bot[i] / hgt * 255); data[i * 4 + 3] = data[(N + i) * 4 + 3] = 255;
          for (j = 0; j < 3; j++) data[(N + i) * 4 + j] = Math.round(clamp(tone[j][i] * 0.97, 0, 1.99) * 127.5);
        }
        // How far each part of the upper lashes goes down until the eye is shut,
        // from 1.6 half widths left of its middle to 1.6 right of it. Over the
        // eye they hang on the lid's edge; past the corners the line of them is
        // followed outward from there. The second list is where they end up.
        // The rim of an animal's eye is part of its fur: it stays fixed at the
        // corners, and the lids meet on a curve through them.
        function furDrops() {
          var low = Math.min(0.92 * bot[N >> 1], 0.5 * rx), drop = [], line = [], i, u, a, v;
          for (i = 0; i < N; i++) {
            u = ((i + 0.5) / N * 2 - 1) * 1.6; a = Math.abs(u); drop[i] = line[i] = 0; if (a >= 1) continue;
            v = clamp(Math.round((u * 0.5 + 0.5) * N - 0.5), 0, N - 1); line[i] = clamp(low * (1 - u * u), top[v], bot[v]);
            drop[i] = (line[i] - top[v]) * (1 - ease(0.94, 1, a));
          }
          return [drop, line];
        }
        function drops(pic, box) {
          var w = pic.naturalWidth / 2, h = pic.naturalHeight, cv = document.createElement('canvas'); cv.width = w; cv.height = h;
          var g2 = cv.getContext('2d'); g2.drawImage(pic, -w, 0); var m = g2.getImageData(0, 0, w, h).data, n = hgt / 24, over = [], hang = [], i, z;
          function on(u, v) { var x = Math.floor(((cx + ax[0] * u + ay[0] * v) / asp - box[0]) * box[2] * w), y = Math.floor((cy + ax[1] * u + ay[1] * v - box[1]) * box[3] * h); return x >= 0 && y >= 0 && x < w && y < h && m[(y * w + x) * 4 + 1] > 110; }
          function at(i) { return ((i + 0.5) / N * 2 - 1) * 1.6; }
          function topOf(u) { return top[clamp(Math.round((u * 0.5 + 0.5) * N - 0.5), 0, N - 1)]; }
          var thick = [];
          for (i = 0; i < N; i++) if (Math.abs(at(i)) < 0.7) { for (z = topOf(at(i)) - n; on(at(i) * rx, z - n) && z > -3 * hgt; ) z -= n; over[i] = z; hang[i] = topOf(at(i)); thick.push(hang[i] - z); }
          var th = median(thick);
          [1, -1].forEach(function (way) {
            var i = way > 0 ? 0 : N - 1, last, v, best; while (at(i) * way < 0.69 && hang[i + way] !== undefined || hang[i] === undefined) i += way;
            for (last = over[i], i += way; i >= 0 && i < N; i += way) {
              best = null;
              for (v = last - 0.35 * hgt; v < last + 0.5 * hgt; v += n) if (on(at(i) * rx, v)) { best = v; break; }
              if (best === null) break;
              last = best; over[i] = last; hang[i] = last + th;
            }
            for (v = hang[i - way]; i >= 0 && i < N; i += way) hang[i] = v;
          });
          // the line of the shut eye: a shallow bow, as slanted as the lower lid
          // and nowhere above it but near the corners
          var dip = Math.min(bot[N >> 1], 0.24 * rx), su = 0, sg = 0, suu = 0, sug = 0, n2 = 0, rise = 0;
          function under(i) { var u = (i + 0.5) / N * 2 - 1; return [u, bot[i] + dip * u * u]; }
          for (i = N >> 3; i < N - (N >> 3); i++) { var q = under(i); n2++; su += q[0]; sg += q[1]; suu += q[0] * q[0]; sug += q[0] * q[1]; }
          var slant = clamp(sug / suu, -0.3 * hgt, 0.3 * hgt), low = sg / n2;
          for (i = N / 5 | 0; i < N - (N / 5 | 0); i++) { var r = under(i); rise = Math.max(rise, r[1] - low - slant * r[0]); }
          var line = hang.map(function (v, i) { var u = at(i), a = Math.abs(u); return low + rise + slant * clamp(u, -1, 1) - dip * Math.min(u * u, 1 + 0.6 * Math.abs(a - 1)); });
          return [calm(hang.map(function (v, i) { return line[i] - v; })), line];
        }
        // the painted lid of this eye, if there is one
        var lid = null, own = 0, box = null, lash = null, steps = 0, x0, x1, by0, by1;
        (cfg.lids || []).forEach(function (l, i) {
          var b = l.box; if (lid || !pics['lid' + i] || cx / asp < b[0] || cx / asp > b[2] || cy < b[1] || cy > b[3]) return;
          box = [b[0], b[1], 1 / (b[2] - b[0]), 1 / (b[3] - b[1])]; lid = H.texture(gl, false); own = i;
          var n = parseInt(l.lash.slice(1), 16); lash = [(n >> 16) / 255, (n >> 8 & 255) / 255, (n & 255) / 255, l.parts ? 1 : 0];
          if (l.steps) { steps = l.steps; lash = [steps, 0.5 * (steps + 1) / pics['lid' + i].naturalWidth, 1 / pics['lid' + i].naturalHeight, 0]; }
          gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, pics['lid' + i]); x0 = b[0]; x1 = b[2]; by0 = b[1]; by1 = b[3];
        });
        if (lid && !steps) (inFur(fx.blink[0].o) ? furDrops() : drops(pics['lid' + own], box)).forEach(function (l, row) { l.forEach(function (v, i) { data[row ? (N + i) * 4 + 3 : i * 4 + 2] = Math.round(clamp((v / hgt + 0.5) / 2, 0, 1) * 255); }); });
        var tex = H.texture(gl, false); gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, N, 2, 0, gl.RGBA, gl.UNSIGNED_BYTE, data);
        var bx = rx * 1.05 / asp, by = open * 2.4 + Math.abs(ax[1]) * rx, nx = 32, ny = 24, idx = [];
        for (j = 0; j < ny; j++) for (i = 0; i < nx; i++) { var w = j * (nx + 1) + i; idx.push(w, w + 1, w + nx + 1, w + 1, w + nx + 2, w + nx + 1); }
        if (!lid) { x0 = cx / asp - bx - by / asp * 0.1; x1 = cx / asp + bx + by / asp * 0.1; by0 = cy - by; by1 = cy + by; }
        // the eye that shows is the one on the topmost cut-out
        var layer = home(H.maskOf([poly], mw, mh, 0.002));
        cuts.forEach(function (c) { if (sampler(c.mask, mw, mh)(cx / asp, cy) > 0.5) layer = c.layer; });
        return { layer: layer, tex: tex, E: [cx, cy, ax[0] * rx, ax[1] * rx], F: [hgt, thick * open], lid: lid, steps: steps, box: box, lash: lash, buf: self.mesh(layer, Math.max(0, x0), Math.max(0, by0), Math.min(1, x1), Math.min(1, by1), nx, ny), idx: self.index(idx) };
      }
    };

    self.regions = function (tex) { regions = tex; };

    // The texture is as large as the picture on the screen (pixel art: one
    // pixel per texel), so nothing is drawn finer than it is shown.
    self.resize = function () {
      if (out) { gl.deleteTexture(out.tex); gl.deleteFramebuffer(out.fb); out = null; }
      if (!E.imageReady) return;
      var img = E.image, w, h;
      if (E.pixelated) { w = (crop[2] - crop[0]) * img.naturalWidth / E.pixelSize; h = (crop[3] - crop[1]) * img.naturalHeight / E.pixelSize; }
      else { w = E.rest.w; h = E.rest.h; }
      var k = Math.min(1, 4096 / Math.max(w, h));
      out = H.target(gl, Math.max(1, Math.round(w * k)), Math.max(1, Math.round(h * k)), E.pixelated);
    };

    // ---- motion of one frame
    var lastT = 0, lastReal = 0;
    function frame(t) {
      var pace = E.pace, w = t * pace, dt = clamp(t - lastT, 0, 0.1), rdt = clamp(E.real - lastReal, 0, 0.1), R = E.rhythm, step = E.frameInterval / 1000;
      lastT = t; lastReal = E.real;
      var b = E.breath.at(t), wind = gust(w), head = [];
      var kb = level(one('breathe'), rdt), km = level(one('muzzle'), rdt);
      function turnOf(p) {
        var o = p.f.o, id = p.f.id, a = 0, e, T = o.period || 5;
        if (o.style === 'nod') a = ease(0, 0.5, drift(w / 9, 77) + 0.35) * Math.pow(0.5 + 0.5 * Math.sin(w * TAU / T), 1.6) + 0.35 * drift(w / 4, 21); // to a slow beat, with rests
        else if (o.style === 'look') { e = R.at(id, 'look', E.real, o.every, step); a = (e < 0 ? 0 : ease(0, 0.2, e) * (1 - ease(0.72, 1, e)) * (R.count(id) % 2 ? 1 : -0.7)) + 0.18 * drift(w / T, p.n + 20); }
        else if (o.style === 'flick') { e = R.at(id, 'flick', E.real, o.every, step); a = e < 0 ? 0 : Math.sin(e * TAU * 1.5) * Math.pow(1 - e, 1.4); }
        else if (o.style === 'tail') { e = R.at(id, 'tail', E.real, o.every, step); a = (e < 0 ? 0 : Math.sin(e * TAU * 1.5) * Math.pow(1 - e, 1.2)) + 0.25 * drift(w / T, p.n + 60); }
        else a = drift(w / T, p.n + 20) * 0.75 + drift(w / T * 2.3, p.n + 40) * 0.25; // never still, never repeating
        return a * o.angle * Math.PI / 180;
      }
      layers.forEach(function (l) {
        var P = l.P = l.P || new Float32Array(PARTS * 4), Q = l.Q = l.Q || new Float32Array(PARTS * 4);
        Q.fill(0);
        l.parts.forEach(function (p) { if (p.kind === 'turn') p.angle = turnOf(p) * level(p.f, rdt); });
        // how far the turning parts carry a point: hair hangs on the head
        // and follows it late, instead of moving with it like one board
        function carried(x, y) {
          var dx = 0, dy = 0;
          l.parts.forEach(function (p) { if (p.kind !== 'turn' || p.f.o.style === 'flick') return; var a = p.angle * p.at(x / asp, y), rx = x - p.pivot[0], ry = y - p.pivot[1], c = Math.cos(a), s = Math.sin(a); dx += c * rx - s * ry - rx; dy += s * rx + c * ry - ry; });
          return [dx, dy];
        }
        l.parts.forEach(function (p, i) {
          var k = i * 4, o = p.f.o;
          if (p.kind === 'turn') { P.set([p.pivot[0], p.pivot[1], 0, 0], k); Q.set([p.angle, 0, 0, 2], k); }
          else if (p.kind === 'strand') {
            var a = level(p.f, rdt), dx = p.tip[0] - p.root[0], dy = p.tip[1] - p.root[1], len = Math.hypot(dx, dy) || 1e-4, n = [-dy / len, dx / len];
            var c = carried(p.tip[0], p.tip[1]), goal = c[0] * n[0] + c[1] * n[1];
            p.phase += dt * pace * TAU / o.period * (0.75 + 0.35 * wind);
            p.v += ((goal - p.x) * 22 - p.v * 5.5) * dt; p.x += p.v * dt;
            P.set([p.root[0], p.root[1], dx, dy], k);
            Q.set([o.size * a * (0.3 + 0.7 * wind), p.phase, clamp((p.x - goal) * 1.3, -0.3 * len, 0.3 * len) + o.size * a * 0.4 * (wind - 0.7) * (n[0] < 0 ? -1 : 1), 1], k);
          }
          else if (p.kind === 'wing') {
            var e = R.at('wings', 'flaps', E.real, 0, step), wx = p.tip[0] - p.root[0], wy = p.tip[1] - p.root[1], wl = Math.hypot(wx, wy) || 1e-4;
            p.v += ((e >= 0 && e < 0.9 ? 1 : 0) - p.v) * Math.min(1, dt * 1.5); p.phase += dt * pace * TAU / o.period * p.v;
            P.set([p.root[0], p.root[1], wx / wl, wy / wl], k); Q.set([0.5 * o.size * level(p.f, rdt) * (0.35 + 0.65 * p.v), p.phase, 1.2 / wl, 5], k);
          }
          else if (p.kind === 'swell') { P.set([p.c[0], p.c[1], p.w[0], p.w[1]], k); Q.set([p.size * kb * b, 0, 0, 3], k); }
          else if (p.kind === 'lift') { P.set([0, 0, p.dir[0], p.dir[1]], k); Q.set([o.lift * kb * b, 0, 0, 4], k); }
          else if (p.kind === 'rise') { P.set([0, 0, 0, -1], k); Q.set([0.0055 * kb * b, 0, 0, 4], k); }
          else if (p.kind === 'nose') { P.set([p.c[0], p.c[1], p.w[0], p.w[1]], k); Q.set([p.size * km * b, 0, 0, 3], k); }
          else if (p.kind === 'jaw') { P.set([0, 0, 0, 1], k); Q.set([p.drop * km * (0.75 * (1 - b) * ease(0.3, 0.6, E.breath.phase) + 0.25 * (0.5 + 0.5 * drift(w / 6, 91))), 0, 0, 4], k); }
        });
        l.move = [0, 0]; l.turn = 0;
        if (l.glide) {
          var g = l.glide.o, f = TAU / g.period * w, s = level(l.glide, rdt);
          l.move = [Math.sin(f) * g.across * asp * s, (Math.sin(f * 2 + 0.6) * g.up + 0.005 * Math.sin(w * 1.3)) * s]; l.turn = Math.cos(f) * g.tilt * Math.PI / 180 * s;
        }
      });
      return rdt;
    }

    self.draw = function (t, imgTex) {
      if (!self.ready || !out) return null;
      var dt = frame(t), V = E.view, step = E.frameInterval / 1000;
      gl.bindFramebuffer(gl.FRAMEBUFFER, out.fb); gl.viewport(0, 0, out.w, out.h);
      // draw only what the screen shows of the picture
      var x0 = clamp(Math.floor(-V.x / V.w * out.w) - 2, 0, out.w), y0 = clamp(Math.floor(-V.y / V.h * out.h) - 2, 0, out.h);
      gl.enable(gl.SCISSOR_TEST);
      gl.scissor(x0, y0, clamp(Math.ceil((E.W - V.x) / V.w * out.w) + 2, 0, out.w) - x0, clamp(Math.ceil((E.H - V.y) / V.h * out.h) + 2, 0, out.h) - y0);
      gl.disable(gl.BLEND);
      var cam = one('depth_camera'), ck = rest.depth ? level(cam, dt) * (cam ? cam.o.size : 0) : 0, liq = one('liquid'), lk = level(liq, dt);
      var bil = one('billow'), fl = one('flame'), scr = one('screens'), sh = one('shine'), bk = level(bil, dt), fk = level(fl, dt), sk = level(scr, dt), hk = level(sh, dt);
      var w = t * E.pace, shine = sh ? E.rhythm.at('shine', 'shine', E.real, sh.o.every, step) : -1;
      function use(P, l) {
        var u = P.u; gl.useProgram(P.p);
        var from = l === layers[0] && plate ? [0, 0, 1, 1] : crop; // plate, masks and depth hold only the part of the picture that is used
        gl.uniform1f(u.uAsp, asp); gl.uniform4f(u.uCrop, from[0], from[1], from[2], from[3]);
        gl.uniform4fv(u.uP, l.P); gl.uniform4fv(u.uQ, l.Q);
        gl.uniform2f(u.uMove, l.move[0], l.move[1]); gl.uniform1f(u.uTurn, l.turn);
        gl.uniform2f(u.uPivot, l.pivot ? l.pivot[0] : 0, l.pivot ? l.pivot[1] : 0);
        gl.uniform3f(u.uCam, -Math.sin(w * TAU / 42), -0.45 * Math.sin(w * TAU / 57 + 1), ck);
        gl.uniform4f(u.uLiq, l === layers[0] && liq ? 0.016 * lk : 0, liq ? w * 0.3 * liq.o.speed : 0, 0, 0);
        gl.uniform1i(u.uImg, 0); gl.uniform1i(u.uMatte, 1); gl.uniform1i(u.uReg, 2);
        gl.uniform1f(u.uCut, l.matte ? 1 : 0);
        gl.activeTexture(gl.TEXTURE1); gl.bindTexture(gl.TEXTURE_2D, l.matte || imgTex);
        gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, l === layers[0] && plate ? plate : imgTex);
        return u;
      }
      function mesh(buf, idx) {
        gl.bindBuffer(gl.ARRAY_BUFFER, buf);
        [2, 4, 4, 4, 1].reduce(function (at, n, i) { gl.enableVertexAttribArray(i); gl.vertexAttribPointer(i, n, gl.FLOAT, false, 60, at); return at + n * 4; }, 0);
        gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, idx.b); gl.drawElements(gl.TRIANGLES, idx.n, gl.UNSIGNED_SHORT, 0);
      }
      layers.forEach(function (l, i) {
        if (i === 1) { gl.enable(gl.BLEND); gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA); }
        if (l.plain.n) { use(progs.plain, l); mesh(l.buf, l.plain); }
        if (l.surface.n && progs.surface) {
          var u = use(progs.surface, l), rad = bil ? bil.o.angle * Math.PI / 180 : 0;
          gl.activeTexture(gl.TEXTURE2); gl.bindTexture(gl.TEXTURE_2D, regions); gl.activeTexture(gl.TEXTURE0);
          gl.uniform1f(u.uT, w % 16384);
          gl.uniform4f(u.uBil, i || !bil ? 0 : 0.09 * bk, bil ? 0.13 * bil.o.speed : 0, Math.cos(rad) * 0.45, Math.sin(rad) * 0.45);
          gl.uniform4f(u.uSur, i ? 0 : 0.0045 * fk, 1 + (0.05 * drift(t * 5, 31) + 0.03 * drift(t * 1.3, 32)) * Math.min(1, fk), i || !scr || sk < 0.01 ? 0 : scr.o.style === 'static' ? 1 : 2, sk);
          gl.uniform4f(u.uShine, -0.3 + 1.6 * ease(0, 1, Math.max(0, shine)), sh && sh.layer === l && shine >= 0 ? 0.55 * hk : 0, 0, 0);
          mesh(l.buf, l.surface);
        }
        var bl = one('blink');
        if (bl && eyes.length) {
          var slow = bl.o.style === 'animal';
          if (i === 0) {
            var on = level(bl, dt);
            self.shut = [];
            for (var who = 0; who < self.faces; who++) self.shut.push(lids(E.rhythm.at('blink' + (who || ''), slow ? 'slowblink' : 'blink', E.real, bl.o.every, step), slow) * on);
          }
          eyes.forEach(function (e) {
            var shut = E.shut !== undefined ? E.shut : (self.shut || [])[e.who] || 0;
            if (e.layer !== l || shut < 0.002) return;
            var u = use(e.steps ? progs.shut : e.lid ? progs.lid : progs.eye, l);
            if (e.lid) { gl.activeTexture(gl.TEXTURE3); gl.bindTexture(gl.TEXTURE_2D, e.lid); gl.uniform1i(u.uLid, 3); gl.uniform4f(u.uBox, e.box[0], e.box[1], e.box[2], e.box[3]); gl.uniform4f(u.uLash, e.lash[0], e.lash[1], e.lash[2], e.lash[3]); }
            gl.activeTexture(gl.TEXTURE2); gl.bindTexture(gl.TEXTURE_2D, e.tex); gl.uniform1i(u.uCurve, 2); gl.activeTexture(gl.TEXTURE0);
            gl.uniform4f(u.uE, e.E[0], e.E[1], e.E[2], e.E[3]); gl.uniform4f(u.uF, e.F[0], e.F[1], Math.min(1, shut), inFur(bl.o) ? 1 : 0);
            gl.uniform1f(u.uPix, 0.75 / out.h);
            mesh(e.buf, e.idx);
          });
        }
      });
      gl.disable(gl.BLEND); gl.disable(gl.SCISSOR_TEST);
      for (var i = 1; i < 5; i++) gl.disableVertexAttribArray(i);
      return out.tex;
    };
    return self;
  }

  window.PromptpaperLive = { create: Live, limits: LIVE, Rhythm: Rhythm, Breath: Breath, lids: lids, pairs: pairs, gust: gust, drift: drift, ease: ease, rng: rng, LIMITS: LIMITS };
})();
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
      polygons(f.o.area && f.o.area.length ? f.o.area : [0, 0, 1, 1]).forEach(function (poly) {
        poly.forEach(function (pt, i) {
          var x = V.x + pt[0] * V.w, y = V.y + pt[1] * V.h, out = soft * 3 + 2;
          if (pt[0] <= 0) x -= out; else if (pt[0] >= 1) x += out;
          if (pt[1] <= 0) y -= out; else if (pt[1] >= 1) y += out;
          if (i) c.lineTo(x, y); else c.moveTo(x, y);
        });
        c.closePath();
      });
      c.fill();
      if (f.o.except && f.o.except.length) {
        c.globalCompositeOperation = 'destination-out';
        if (soft) c.filter = 'blur(' + Math.max(1, 0.002 * V.w).toFixed(1) + 'px)';
        polygons(f.o.except).forEach(function (poly) {
          c.beginPath();
          poly.forEach(function (pt, i) { c[i ? 'lineTo' : 'moveTo'](V.x + pt[0] * V.w, V.y + pt[1] * V.h); });
          c.closePath();
          c.fill();
        });
      }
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

  var LIVING = window.PromptpaperLive; // live.js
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

  // The pixel art's own pixel size for things drawn over it. Generated or
  // resaved pixel art has blurred, uneven pixels that detectPixelSize
  // rightly refuses to snap to; for drawing over it the average size is
  // enough: the size whose multiples fit the gaps between edges best,
  // compared with what chance would give.
  function roughPixelSize(img) {
    var scale = Math.min(1, 2048 / img.naturalWidth), w = Math.round(img.naturalWidth * scale), rows = 120, c = canvas(w, rows), g = c.getContext('2d'), d;
    var guess = img.naturalWidth / 384;
    try {
      for (var i = 0; i < rows; i++) g.drawImage(img, 0, Math.floor((i + 0.5) * img.naturalHeight / rows), img.naturalWidth, 1, 0, i, w, 1);
      d = g.getImageData(0, 0, w, rows).data;
    } catch (err) { return guess; }
    var gaps = new Float32Array(97), total = 0, step = new Float32Array(w + 4), x, k, n;
    for (k = 0; k < rows; k++) {
      // edges are measured over three samples, as blur spreads them
      step.fill(0);
      for (x = 0; x + 3 < w; x++) {
        var a = (k * w + x) * 4, b = a + 12;
        step[x + 2] = Math.abs(d[b] - d[a]) + Math.abs(d[b + 1] - d[a + 1]) + Math.abs(d[b + 2] - d[a + 2]);
      }
      for (var last = -1, at = 2; at < w; at++) {
        var v = step[at];
        if (v < 40 || v < step[at - 1] || v < step[at - 2] || v < step[at + 1] || v < step[at + 2]) continue;
        var end = at;
        while (end + 1 < w && step[end + 1] === v) end++;
        var middle = (at + end) / 2;
        if (last >= 0 && middle - last >= 2 && middle - last <= 96) { gaps[Math.round(middle - last)]++; total++; }
        last = middle; at = end + 1;
      }
    }
    if (total < 150) return guess;
    var best = 0, top = 0;
    for (var s = 3; s < 40; s += 0.25) {
      var tol = Math.max(0.75, 0.12 * s), hit = 0, all = 0;
      for (n = 2; n <= Math.min(96, 3.5 * s); n++) {
        all += gaps[n];
        if (Math.abs(n - Math.max(1, Math.round(n / s)) * s) <= tol) hit += gaps[n];
      }
      var score = hit / all - Math.min(1, (2 * tol + 1) / s);
      if (all >= 0.3 * total && score > top) { top = score; best = s; }
    }
    return best ? best / scale : guess;
  }

  // Screen pixels per pixel of the art for living overlays; 0 when smooth.
  function artPixel(E) {
    if (!E.pixelated || !E.imageReady) return 0;
    if (!E.roughPixel) {
      // blurred art that was then saved at twice its size has an exact grid
      // of 2 that says nothing about the drawing
      var rough = roughPixelSize(E.image);
      E.roughPixel = E.pixelSize > 1 && rough < 1.6 * E.pixelSize ? E.pixelSize : rough;
    }
    return Math.max(2, E.view.w / Math.max(1, (E.crop[2] - E.crop[0]) * E.image.naturalWidth) * E.roughPixel);
  }

  // Birds cross the sky now and then. Each one flies for itself (steer
  // towards the others, but not into them; own speed, own wingbeat), so they
  // pass each other and the flock keeps changing shape. Speeds follow the
  // pace of the picture. Where the picture has a water effect they are
  // mirrored in it.
  EFFECTS.birds = function (o, E) {
    var rnd = mulberry32(E.seed + 41), birds = [], dir = 1, flight = -1, lead = 0, lane = 0;
    function launch() {
      dir = rnd() < 0.5 ? -1 : 1;
      lane = (rnd() - 0.5) * o.spread;
      birds = [];
      for (var i = 0; i < o.count; i++) {
        var near = rnd();
        birds.push({
          x: -0.04 - 0.16 * rnd(), y: (rnd() - 0.5) * 0.09, vx: 1, vy: 0, near: near, size: 0.72 + 0.5 * near,
          // nearer birds are larger and cross faster; everyone has a mood
          own: 0.88 + 0.16 * near + 0.1 * rnd(), beat: 0.85 + 0.35 * rnd(), phase: rnd() * 9, mood: rnd() * 99, flap: 1, lift: 0,
        });
      }
      lead = 0;
    }
    function wing(ctx, x, y, z, up, bank) {
      var tip = -up * z * 0.62, reach = z * (1 - 0.22 * Math.abs(up));
      ctx.save();
      ctx.translate(x, y); ctx.rotate(bank);
      ctx.beginPath();
      ctx.moveTo(-reach, tip); ctx.quadraticCurveTo(-reach * 0.45, tip * 0.8 - z * 0.17, 0, -z * 0.05);
      ctx.quadraticCurveTo(reach * 0.45, tip * 0.8 - z * 0.17, reach, tip);
      ctx.quadraticCurveTo(reach * 0.4, tip * 0.45 + z * 0.05, z * 0.1, z * 0.13);
      ctx.lineTo(-z * 0.1, z * 0.13);
      ctx.quadraticCurveTo(-reach * 0.4, tip * 0.45 + z * 0.05, -reach, tip);
      ctx.fill();
      ctx.restore();
    }
    // pixel art: seven pixels, the wings in three positions
    function wingPixels(ctx, x, y, g, up, flip) {
      var a = up > 0.3 ? 1 : up > -0.2 ? 0 : -1;
      [[0, 0], [-1, 0], [1, 0], [-2, -a], [2, -a], [-3, -a * 2], [3, -a * 2]].forEach(function (q) { ctx.fillRect(Math.round(x / g + q[0]) * g, Math.round(y / g + q[1] * flip) * g, Math.ceil(g), Math.ceil(g)); });
    }
    return {
      setAmount: function (v) { o.amount = v; },
      update: function (dt, t) {
        var e = E.rhythm.at('birds', 'flock', E.real, o.every, 0.04), n = E.rhythm.count('birds');
        if (n !== flight && e >= 0) { flight = n; launch(); }
        if (!birds.length || !dt) return;
        var pace = E.pace * o.speed, cx = 0, cy = 0, m = birds.length;
        lead += 0.05 * pace * dt;
        birds.forEach(function (b) { cx += b.x / m; cy += b.y / m; });
        birds.forEach(function (b, i) {
          var ax = (cx - b.x) * 0.5 + (b.own - b.vx) * 1.1 + 0.42 * LIVING.drift(t * pace / 3.1, i + b.mood), ay = (cy - b.y) * 0.35 - b.y * 0.12 - b.vy * 0.9 + 0.055 * LIVING.drift(t * pace / 2.6, i + b.mood + 50);
          birds.forEach(function (c) { if (c === b) return; var dx = (b.x - c.x), dy = (b.y - c.y) * 1.6, d2 = dx * dx + dy * dy; if (d2 < 0.0011) { ax += dx / (d2 + 0.0002) * 0.012; ay += dy / (d2 + 0.0002) * 0.0035; } });
          b.vx = clamp(b.vx + ax * dt * pace, 0.62, 1.5); b.vy = clamp(b.vy + ay * dt * pace, -0.16, 0.16);
          b.x += b.vx * 0.05 * pace * dt; b.y += b.vy * 0.05 * pace * dt;
          // climbing birds beat their wings, sinking ones glide
          var work = clamp(0.5 + b.vy * -7 + 0.9 * LIVING.drift(t * pace / 3.7, i + b.mood + 80) + (b.vx > b.own ? 0.25 : 0), 0, 1);
          b.flap += ((work > 0.42 ? 1 : 0) - b.flap) * Math.min(1, dt * 2.5);
          b.phase += dt * TAU * 2.1 * Math.sqrt(pace) * b.beat * (0.35 + 0.65 * b.flap);
        });
        if (birds.every(function (b) { return b.x > 1.12; })) birds = [];
      },
      draw: function (ctx, t) {
        if (!birds.length) return;
        var V = E.view, g = artPixel(E), alpha = clamp(o.amount, 0, 1), water = E.effects.filter(function (f) { return f.type === 'water' && f.on; })[0];
        ctx.fillStyle = o.color || '#1b2026';
        function each(fn) {
          birds.forEach(function (b) {
            var k = dir > 0 ? b.x : 1 - b.x, up = 0.22 * (1 - b.flap) + b.flap * (0.12 + 0.88 * Math.sin(b.phase));
            fn(V.x + k * V.w, o.y + lane + b.y - 0.012 * Math.sin(b.x * 5 + 1), o.size * b.size * V.w * 0.5, up, dir * b.vy * 1.6, b);
          });
        }
        ctx.globalAlpha = alpha;
        each(function (x, y, z, up, bank) { y = V.y + y * V.h; if (g) wingPixels(ctx, x, y, g, up, 1); else wing(ctx, x, y, z, up, bank); });
        if (water) {
          var box = bbox(water.o.area), line = box[1], room = Math.max(0.02, 1 - line);
          ctx.save();
          ctx.beginPath();
          polygons(water.o.area).forEach(function (poly) { poly.forEach(function (q, i) { ctx[i ? 'lineTo' : 'moveTo'](V.x + q[0] * V.w, V.y + q[1] * V.h); }); ctx.closePath(); });
          ctx.clip();
          ctx.globalAlpha = alpha * 0.62;
          each(function (x, y, z, up, bank, b) {
            // a bird too high for the strip of water is drawn nearer the
            // waterline: a true mirror image would lie below the picture
            var depth = line - y, d = depth / (1 + Math.max(0, depth) / (room * 1.1)) * 0.9, wob = Math.sin(t * E.pace * 1.3 + b.phase * 0.02 + b.mood) * 0.0018 * V.w;
            y = V.y + (line + d) * V.h;
            if (g) wingPixels(ctx, x, y, g, up, -1); else { ctx.save(); ctx.translate(x + wob, y); ctx.scale(1, -0.8); wing(ctx, 0, 0, z, up, bank); ctx.restore(); }
          });
          ctx.restore();
        }
        ctx.globalAlpha = 1;
      },
    };
  };

  // Vapour: breath in cold air, one cloud with each breath out, or steam and
  // smoke rising from a cup, a pot or a chimney. Pixel art gets blocky puffs.
  EFFECTS.vapour = function (o, E) {
    var puffs = [], rnd = mulberry32(E.seed + 99), due = 0, sprite = null;
    var rad = o.angle * Math.PI / 180, breath = o.style === 'breath';
    return {
      setAmount: function (v) { o.amount = v; },
      update: function (dt, t) {
        var g = artPixel(E), wind = LIVING.gust(t * E.pace / 1.5), out = !breath || (E.breath.phase > 0.4 && E.breath.phase < 0.66), life = breath ? 2.4 : g ? 7 : 5.5;
        if (breath) E.breath.at(t);
        due -= dt * (g && !breath ? 0.32 : 1);
        while (out && due <= 0) {
          due += breath ? 0.045 : 0.16;
          (o.points || []).forEach(function (p) { puffs.push({ x: p[0] + (rnd() - 0.5) * 0.004, y: p[1] + (rnd() - 0.5) * 0.004, s: (p[2] || 1) * o.size, v: 0.7 + 0.6 * rnd(), a: 0, life: life * (0.7 + 0.6 * rnd()), r: rnd() * 9 }); });
        }
        if (due < 0) due = 0;
        puffs = puffs.filter(function (p) {
          p.a += dt;
          var push = (breath ? 0.046 * Math.exp(-p.a * 1.3) : 0.034) * p.v * p.s;
          p.x += (Math.cos(rad) * push * tall(E) + 0.004 * p.s * Math.sin(p.a * 2 + p.r) + o.wind * 0.006 * wind * (breath ? 0.3 : 0.4 + p.a)) * dt;
          p.y += (Math.sin(rad) * push - (breath ? 0.006 * p.a : 0)) * dt;
          return p.a < p.life;
        });
      },
      draw: function (ctx) {
        var V = E.view, g = artPixel(E);
        if (!sprite) sprite = softPuff(parseColor(o.color));
        puffs.forEach(function (p) {
          var k = p.a / p.life, x = V.x + p.x * V.w, y = V.y + p.y * V.h;
          if (g) {
            var n = Math.round((2 + 7 * Math.sqrt(k)) * Math.sqrt(p.s)), x0 = Math.round(x / g - n / 2), y0 = Math.round(y / g - n / 2), c = parseColor(o.color);
            ctx.globalAlpha = Math.round(5 * clamp(o.amount, 0, 1) * (1 - k)) / 5;
            for (var i = 0; i < n; i++) for (var j = 0; j < n; j++) {
              if (Math.hypot(i - (n - 1) / 2, j - (n - 1) / 2) > n / 2) continue;
              var m = i + j < n - 1 ? 1 : 0.84;
              ctx.fillStyle = rgba([Math.round(c[0] * m), Math.round(c[1] * m), Math.round(c[2] * m)], 1);
              ctx.fillRect((x0 + i) * g, (y0 + j) * g, Math.ceil(g), Math.ceil(g));
            }
            return;
          }
          var z = (breath ? 0.04 : 0.03) * p.s * (0.35 + 1.5 * Math.sqrt(k)) * V.w;
          ctx.globalAlpha = clamp(o.amount * (breath ? 0.95 : 0.35), 0, 1) * LIVING.ease(0, 0.12, k) * Math.pow(1 - k, 1.5);
          ctx.drawImage(sprite, x - z / 2, y - z / 2, z, z);
        });
        ctx.globalAlpha = 1;
      },
    };
  };
  function tall(E) { return E.view.h / Math.max(1, E.view.w); } // a height as a width
  function softPuff(rgb) {
    var c = canvas(64, 64), g = c.getContext('2d'), gr = g.createRadialGradient(32, 32, 0, 32, 32, 32);
    gr.addColorStop(0, rgba(rgb, 0.5)); gr.addColorStop(0.5, rgba(rgb, 0.18)); gr.addColorStop(1, rgba(rgb, 0));
    g.fillStyle = gr; g.fillRect(0, 0, 64, 64);
    return c;
  }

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
    'uniform vec4 uFlowP;',
    'uniform vec4 uSway;',      // strength and speed of sway 1 and 2
    'uniform vec4 uHaze;',      // strength, speed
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
    'uniform vec2 uFlashP;',   // where in the clouds it strikes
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
    '#if defined(FX_AURORA)',
    '  float aw = mc.g * uAur.x, s = t * uAur.y, ax = p.x * uPx.x / uPx.y;',
    '  if (uAur.z > 0.5 && aw > 0.001)',
    '    d += aw * vec2(0.034 * (fbm(vec2(ax * 2.2 + s * 0.11, p.y * 1.4 - s * 0.05)) - 0.47), 0.016 * (noise(vec2(ax * 5.0 - s * 0.16, s * 0.12)) - 0.5));',
    '#endif',
    // a pixel only moves if the pixel it shows also belongs to a moving
    // area, so nothing is dragged in from outside the mask
    '  vec2 q = p - d;',
    '#if defined(FX_SWAY) || defined(FX_HAZE) || defined(FX_AURORA)',
    '  if (dot(d, d) > 0.0) { vec4 sb = texture2D(uB, snap(q)), sc = texture2D(uC, snap(q));',
    '    float inside = sb.r * step(0.001, uSway.x) + sb.g * step(0.001, uSway.z) + sc.r * step(0.001, uHaze.x) + sc.g * step(0.5, uAur.z) * step(0.001, uAur.x);',
    '    q = p - d * smoothstep(0.0, 0.5, inside); }',
    '#endif',
    '  vec3 col = pic(q);',
    '#if defined(FX_FLOW)',
    '  for (int i = 0; i < FX_NF; i++) {',
    '    float w = ma[i] * uFlowK[i];',
    '    if (w > 0.002) {',
    '      float at = t / uFlowP[i] + noise(p * 5.0 + float(i) * 3.0) * 0.5, ph = fract(at);',
    '      vec2 v = uFlow[i] * uFlowP[i];',
    '      float k = 1.0 - abs(2.0 * ph - 1.0);',
    // every run starts a little elsewhere, while it cannot be seen: with
    // the same two runs over and over, a waterfall repeats every 2 s. The
    // number of the run wraps so that it fits into SHADER_PERIOD
    '      float r1 = noise(vec2(mod(floor(at), 64.0) * 7.0 + 0.5, float(i) * 5.0 + 0.5)), r2 = noise(vec2(mod(floor(at + 0.5), 64.0) * 7.0 + 0.5, float(i) * 5.0 + 90.5));',
    '      vec2 s1 = q - v * (ph - 0.5 + 0.7 * (r1 - 0.5)), s2 = q - v * (fract(ph + 0.5) - 0.5 + 0.7 * (r2 - 0.5));',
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
    '    float surge = fbm(vec2(ax * 1.9 - s * 0.16, p.y * 1.2 + s * 0.05));',
    // it swells freely but fades by a third at most: darker than the clouds
    // beside it, it would leave their edges as black outlines
    '    float wave = aw * (0.2 * (rays - 0.5) + 1.5 * (surge - 0.47));',
    '    if (wave < 0.0) wave = -0.33 * (1.0 - exp(wave / 0.33));',
    '    col *= 1.0 + glowing * wave;',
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
    // the clouds around the strike light up, the ground hardly
    '  if (uFlash > 0.001) {',
    '    float fd = length((p - uFlashP) * vec2(1.0, 1.3)), near = 0.16 + 0.84 * exp(-fd * fd * 5.0);',
    '    col += uFlash * near * (col * 1.1 + uFlashC * 0.1);',
    '  }',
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
    // ripples and glints get wider towards the viewer: their phase is the sum
    // of the density from the waterline down, so they never fold back
    '    float down = p.y - uWaterBox.y, fr = (300.0 - 115.0 * depth) * down / uWater.z, fg = (900.0 - 325.0 * depth) * down;',
    '    float s = uT * uWater.y, amp = uWater.x * (0.3 + 1.5 * depth);',
    '    vec2 r = vec2(0.0022 * amp * (sin(fr + s * 1.6 + noise(p * vec2(6.0, 40.0) + s * 0.2) * 4.0) + 0.5 * sin(fr * 0.37 - s + p.x * 7.0)),',
    '                  0.0012 * amp * sin(fr * 0.5 + p.x * 11.0 + s * 1.1));',
    '#ifdef FX_PIX',
    '    r = floor(r * uTex + 0.5) / uTex;',
    '#endif',
    '    vec3 wc = sc(su + r / uScale);',
    '    if (uWater.w > 0.5) {',
    '      vec2 m = vec2(p.x, 2.0 * uWaterBox.y - p.y) + r * vec2(1.0, 2.5);',
    '      wc = mix(wc, sc((m - uOffset) / uScale) * vec3(0.78, 0.84, 0.95), uWater2.y * mix(0.85, 0.55, depth));',
    '    }',
    '    float g = pow(noise(vec2(p.x * 140.0, fg) + vec2(s * 0.6, -s * 0.25)), 10.0);',
    // foam is white already, and above the waterline nothing glitters
    '    float wl = lum(wc);',
    '    wc += uGlint * g * uWater2.x * (0.25 + 2.0 * wl) * (1.0 - 0.9 * smoothstep(0.55, 0.85, wl)) * smoothstep(0.0, 0.004, down);',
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
    // light adds little where the picture is bright already: a pale sky or
    // white clouds must keep their shapes
    '    col += texture2D(uGlow, vec2(vUv.x, 1.0 - vUv.y)).rgb * (1.0 - 0.85 * smoothstep(0.4, 0.9, lum(col)));',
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
  var PICTURE_SLOTS = { flow: 4, sway: 2, water: 1, stars: 1, haze: 1, aurora: 1, cloud_shadows: 1, lights: 2, light_rays: 1, bloom: 1, lightning: 1, glass_rain: 1, daylight: 1, crt: 1 };

  function compile(gl, vs, fs, attributes) {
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
    (attributes || ['a']).forEach(function (name, i) { gl.bindAttribLocation(p, i, name); });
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

  function target(gl, w, h, nearest) {
    var tex = texture(gl, nearest);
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
  function maskOf(area, mw, mh, feather, anchor, except) {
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
    if (except && except.length) {
      g.filter = 'blur(' + Math.max(0.5, 0.002 * mw) + 'px)';
      g.fillStyle = '#000';
      polygons(except).forEach(function (poly) {
        g.beginPath();
        poly.forEach(function (pt, i) { g[i ? 'lineTo' : 'moveTo'](pt[0] * mw, pt[1] * mh); });
        g.closePath();
        g.fill();
      });
    }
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
  // multiple of every flow period, so flows continue seamlessly; anything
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

    var imgTex = texture(gl, px), masks = [texture(gl, px), texture(gl, px), texture(gl, px), texture(gl, px)];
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
    // people, animals, smoke and depth: a broken one costs only itself
    var living = null;
    try {
      living = window.PromptpaperLive.create(gl, E, cfg, { compile: compile, texture: texture, target: target, maskOf: maskOf, polygons: polygons, bbox: bbox, fileURL: fileURL });
    } catch (err) {
      console.error('Promptpaper FX: living motion is off: ' + err.message);
    }

    // Masks: A = flow 1-4, B = sway 1-2, water, stars, C = haze, aurora,
    // cloud shadows, D = where living surfaces change (see live.js).
    // The work is a list of steps; load runs them between frames.
    function maskSteps() {
      var img = E.image;
      var iw = (E.crop[2] - E.crop[0]) * img.naturalWidth / E.pixelSize, ih = (E.crop[3] - E.crop[1]) * img.naturalHeight / E.pixelSize;
      // Masks are as sharp as the picture: one mask pixel per picture pixel
      // up to 2048 (pixel art: exactly one per texel).
      var k = Math.min(1, 2048 / Math.max(iw, ih));
      var mw = Math.max(16, Math.round(iw * k)), mh = Math.max(16, Math.round(ih * k));
      var G = null, steps = [], snap = false;
      var chans = [[null, null, null, null], [null, null, null, null], [null, null, null, null], [null, null, null, null]];
      function mask(c, j, f, anchor) {
        steps.push(function () { chans[c][j] = maskOf(f.o.area, mw, mh, f.o.feather, anchor, f.o.except); });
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
      if (living) ['billow', 'flame', 'screens', 'shine'].forEach(function (type, i) { if (first(type)) mask(3, i, first(type)); });
      // people and animals that were cut out stand before the water
      if (w && living) steps.push(function () {
        var front = living.front(mw, mh);
        if (front) for (var i = 0, m = chans[1][2]; i < m.length; i++) m[i] *= 1 - front[i];
      });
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
        if (living) living.regions(masks[3]);
      });
      return living ? steps.concat(living.steps()) : steps;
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
      var steps, run = ++building;
      ready = false;
      function next() {
        if (run !== building || gl.isContextLost()) return;
        var t0 = now();
        while (steps.length && now() - t0 < 12) steps.shift()();
        if (steps.length) return setTimeout(next, 0);
        ready = true;
        readyAt = -1;
      }
      if (!living) { steps = maskSteps(); return next(); }
      living.fetch().then(function () { if (run === building) { steps = maskSteps(); next(); } });
    }

    function resize() {
      [scene, glow, mist].forEach(function (r) { if (r) { gl.deleteTexture(r.tex); gl.deleteFramebuffer(r.fb); } });
      scene = target(gl, E.W, E.H);
      glow = target(gl, Math.max(1, E.W >> 1), Math.max(1, E.H >> 1));
      mist = target(gl, Math.max(1, E.W >> 2), Math.max(1, E.H >> 2));
      if (living) living.resize();
    }

    var lightsU = new Float32Array(128), lightsC = new Float32Array(96);
    var flowU = new Float32Array(8), flowK = new Float32Array(4), flowP = new Float32Array([4, 4, 4, 4]);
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

      // ---- what lives in the picture, drawn into a picture of its own
      var moved = living ? living.draw(t, imgTex) : null;
      if (living) {
        gl.bindBuffer(gl.ARRAY_BUFFER, buf);
        gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0);
        gl.viewport(0, 0, E.W, E.H);
      }

      // ---- scene
      var P = progs.scene, u = P.u;
      gl.useProgram(P.p);
      gl.bindFramebuffer(gl.FRAMEBUFFER, scene.fb);
      gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, moved || imgTex);
      gl.activeTexture(gl.TEXTURE1); gl.bindTexture(gl.TEXTURE_2D, masks[0]);
      gl.activeTexture(gl.TEXTURE2); gl.bindTexture(gl.TEXTURE_2D, masks[1]);
      gl.activeTexture(gl.TEXTURE3); gl.bindTexture(gl.TEXTURE_2D, masks[2]);
      gl.uniform1i(u.uImg, 0); gl.uniform1i(u.uA, 1); gl.uniform1i(u.uB, 2); gl.uniform1i(u.uC, 3);
      gl.uniform2f(u.uScale, scale[0], scale[1]);
      gl.uniform2f(u.uOffset, offset[0], offset[1]);
      gl.uniform2f(u.uPx, V.w, V.h);
      gl.uniform2f(u.uTex, iw, ih);
      if (moved) gl.uniform4f(u.uCrop, 0, 0, 1, 1);
      else gl.uniform4f(u.uCrop, E.crop[0], E.crop[1], E.crop[2], E.crop[3]);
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
        // clouds that start over every 4 s only pulse: slow things get the
        // time to go somewhere (powers of two, for SHADER_PERIOD)
        flowP[i] = sp > 0.02 ? 4 : sp > 0.01 ? 8 : 16;
      });
      gl.uniform2fv(u.uFlow, flowU);
      gl.uniform4fv(u.uFlowK, flowK);
      gl.uniform4fv(u.uFlowP, flowP);

      var sw = byType.sway || [], s0 = live(sw[0]), s1 = live(sw[1]);
      gl.uniform4f(u.uSway, s0 ? s0.amount : 0, s0 ? s0.speed : 1, s1 ? s1.amount : 0, s1 ? s1.speed : 1);
      var hz = live(first('haze'));
      gl.uniform4f(u.uHaze, hz ? hz.amount : 0, hz ? hz.speed : 1, 0, 0);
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
          flash.start = t; flash.x = 0.15 + 0.7 * strikes(); flash.y = 0.05 + 0.2 * strikes();
          E.strikes = (E.strikes || 0) + 1; // thunder in the sound effect follows
          flash.next = t + lt.every * (0.5 + strikes());
        }
        var k = t - flash.start;
        // a strike and one longer after-glow: more than two flashes a second
        // would be a strobe, which is unpleasant and can trigger seizures
        if (k < 1.9) fl = (k < 0.2 ? 0.6 * Math.sin(k / 0.2 * Math.PI) : 0) + (k > 0.5 ? Math.exp(-(k - 0.5) * 3.5) * clamp((k - 0.5) / 0.12, 0, 1) : 0);
        var lc = rgb01(lt.color);
        gl.uniform3f(u.uFlashC, lc[0], lc[1], lc[2]);
        gl.uniform2f(u.uFlashP, flash.x || 0.5, flash.y || 0.1);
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
  Object.keys(PICTURE_SLOTS).concat(['drift', 'parallax'], Object.keys(window.PromptpaperLive.limits)).forEach(function (type) {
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
      // the pace all living things share, seconds that ignore the speed
      // setting (pauses between blinks), one rhythm and one breath
      pace: cfg.pace || 1, real: 0, rhythm: new LIVING.Rhythm((cfg.seed || 1) * 31 + 7, cfg.pace || 1), breath: null,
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
    var lungs = E.effects.filter(function (f) { return f.type === 'breathe'; })[0];
    E.breath = new LIVING.Breath(lungs ? lungs.o.rate : 13, (cfg.seed || 1) + 11);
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
      // carry what is left over: a 144 Hz screen would make 18 fps of 20
      last = Math.max(last + E.frameInterval, now - E.frameInterval);
      var dt = prevT ? Math.min(0.1, (now - prevT) / 1000) : 0;
      prevT = now;
      E.real += dt;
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
        if (f.o && (needsMask(f.o.area) || (f.o.except && f.o.except.length))) drawMasked(f, ctx, t, E);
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
