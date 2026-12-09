// Promptpaper FX (MIT). Generated: catalog followed by the engine.
window.PromptpaperFXCatalog = {"effects":{"drift":{"title":"Slow zoom","summary":"Ken Burns: the image slowly zooms in and out around the focus point.","z":0,"options":{"zoom":{"type":"number","default":0.06,"min":0,"max":0.3,"help":"how far it zooms, 0.06 = 6 percent"},"period":{"type":"number","default":60,"min":10,"max":600,"help":"seconds for one zoom in and out"}}},"parallax":{"title":"Mouse parallax","summary":"The image and layers shift a little with the mouse; layers with more depth move more.","z":0,"options":{"strength":{"type":"number","default":0.015,"min":0,"max":0.06,"help":"fraction of the screen width the image may move"}}},"water":{"title":"Water ripples","summary":"Ripples the water in the picture (lakes, seas, rivers). Set area to where the water is on screen; the edges blend softly.","z":0,"options":{"area":{"type":"area","default":[0,0.7,1,1],"help":"where the water is on screen; the top is the far shore"},"feather":{"type":"number","default":0.04,"min":0,"max":0.3,"help":"width of the soft edge, fraction of the screen"},"strength":{"type":"number","default":1,"min":0,"max":4},"scale":{"type":"number","default":1,"min":0.3,"max":3,"help":"wave length"},"speed":{"type":"number","default":1,"min":0.1,"max":4}}},"stars":{"title":"Stars","summary":"Twinkling stars in a dark sky area.","z":5,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"twinkle":{"type":"number","default":1,"min":0,"max":2},"color":{"type":"color","default":"#ffffff"},"area":{"type":"area","default":[0,0,1,0.4]}}},"light_rays":{"title":"Light rays","summary":"Soft god rays fanning out from a light source, slowly breathing.","z":20,"options":{"x":{"type":"number","default":0.75,"min":-0.5,"max":1.5,"help":"light source, fraction of the screen width"},"y":{"type":"number","default":-0.1,"min":-0.5,"max":1.5,"help":"light source, fraction of the screen height"},"aim_x":{"type":"number","default":0.5,"min":-0.5,"max":1.5,"help":"where the middle ray points, fraction of the screen width"},"aim_y":{"type":"number","default":0.7,"min":-0.5,"max":1.5,"help":"where the middle ray points, fraction of the screen height"},"length":{"type":"number","default":0.8,"min":0.1,"max":2,"help":"how far the rays reach, as a fraction of the screen diagonal"},"amount":{"type":"number","default":0.6,"min":0,"max":2},"spread":{"type":"number","default":0.7,"min":0.1,"max":2,"help":"width of the fan in radians"},"count":{"type":"number","default":7,"min":2,"max":16},"speed":{"type":"number","default":1,"min":0.1,"max":4},"color":{"type":"color","default":"#fff1c9"}}},"fog":{"title":"Fog","summary":"Layers of soft fog drifting sideways through an area.","z":50,"options":{"amount":{"type":"number","default":0.6,"min":0,"max":2},"speed":{"type":"number","default":1,"min":0.1,"max":4},"scale":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#d7dee2"},"area":{"type":"area","default":[0,0.45,1,1]}}},"snow":{"title":"Snow","summary":"Snowflakes at several depths, swaying in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.2,"min":-2,"max":2},"color":{"type":"color","default":"#ffffff"},"area":{"type":"area","default":[0,0,1,1]}}},"rain":{"title":"Rain","summary":"Slanted rain streaks at three depths.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3,"help":"streak length"},"angle":{"type":"number","default":0.12,"min":-0.8,"max":0.8,"help":"slant, negative leans the other way"},"color":{"type":"color","default":"#c3d0dc"},"area":{"type":"area","default":[0,0,1,1]}}},"petals":{"title":"Petals","summary":"Cherry blossom petals tumbling down in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.4,"min":-2,"max":2},"color":{"type":"color","default":"#f6c4cf"},"area":{"type":"area","default":[0,0,1,1]}}},"leaves":{"title":"Autumn leaves","summary":"Red, orange and yellow leaves tumbling down in the wind.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"wind":{"type":"number","default":0.6,"min":-2,"max":2},"area":{"type":"area","default":[0,0,1,1]}}},"fireflies":{"title":"Fireflies","summary":"Glowing points wandering and blinking, for night scenes and fantasy.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#f4e27c"},"area":{"type":"area","default":[0,0.45,1,1]}}},"embers":{"title":"Embers","summary":"Sparks rising and flickering out, for fires, forges and battle scenes.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#ff8a3d"},"area":{"type":"area","default":[0,0.3,1,1]}}},"dust":{"title":"Dust motes","summary":"Tiny specks of light floating slowly, for sunbeams and quiet interiors.","z":60,"options":{"amount":{"type":"number","default":1,"min":0,"max":4},"speed":{"type":"number","default":1,"min":0.1,"max":4},"size":{"type":"number","default":1,"min":0.3,"max":3},"color":{"type":"color","default":"#fff2d0"},"area":{"type":"area","default":[0,0,1,1]}}},"tint":{"title":"Color grade","summary":"A soft color wash over everything, optionally breathing slowly.","z":80,"options":{"color":{"type":"color","default":"#ffb36b"},"amount":{"type":"number","default":0.15,"min":0,"max":1},"breathe":{"type":"number","default":0,"min":0,"max":1,"help":"how much the strength rises and falls over about 40 seconds"}}},"vignette":{"title":"Vignette","summary":"Darker edges, plus an optional darker left side so desktop icons stay readable.","z":90,"options":{"amount":{"type":"number","default":0.45,"min":0,"max":1},"left":{"type":"number","default":0.2,"min":0,"max":1,"help":"extra darkening of the left third"}}}},"layer":{"summary":"A picture placed over the background, usually a PNG with transparency (a character, a cloud, a lantern, a logo). It can move.","options":{"x":{"type":"number","default":0.5,"min":-0.5,"max":1.5,"help":"center, fraction of the screen width"},"y":{"type":"number","default":0.5,"min":-0.5,"max":1.5,"help":"center, fraction of the screen height"},"width":{"type":"number","default":0.3,"min":0.01,"max":3,"help":"fraction of the screen width; height follows the picture"},"motion":{"type":"choice","default":"none","choices":["none","bob","float","sway","drift"],"help":"bob: up and down; float: bob plus a little sideways; sway: rocks around its bottom; drift: crosses the screen and wraps around"},"speed":{"type":"number","default":1,"min":-5,"max":5,"help":"negative drifts to the left"},"range":{"type":"number","default":0.02,"min":0,"max":0.5,"help":"size of the motion"},"depth":{"type":"number","default":0.3,"min":0,"max":1,"help":"how much more than the background it follows the mouse"},"opacity":{"type":"number","default":1,"min":0,"max":1},"flip":{"type":"bool","default":false,"help":"mirror horizontally"},"z":{"type":"number","default":40,"min":0,"max":100,"help":"drawing order: stars 5, light rays 20, layers 40, fog 50, particles 60, tint 80, vignette 90"}}}};
// Promptpaper FX: animates a still picture for Wallpaper Engine.
// One Canvas 2D, no WebGL and no dependencies. Usage:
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

  function areaPx(o, E) {
    var a = o.area || [0, 0, 1, 1];
    return { x: a[0] * E.W, y: a[1] * E.H, w: (a[2] - a[0]) * E.W, h: (a[3] - a[1]) * E.H };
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

  EFFECTS.snow = function (o, E) {
    var sprite = glowSprite(parseColor(o.color), true);
    return falling(o, E, 220, function (rnd, A) {
      var z = Math.pow(rnd(), 1.5);
      return { x: A.x + rnd() * A.w, y: 0, z: z, r: (1.3 + 3.4 * z) * o.size * E.scale, vy: (22 + 75 * z) * E.scale, ph: rnd() * TAU, sw: 6 + 20 * z };
    }, function (p, dt, t) {
      p.y += p.vy * o.speed * dt;
      p.x += (o.wind * 45 * (0.3 + p.z) * E.scale + Math.cos(t * 0.8 + p.ph) * p.sw * 0.5 * E.scale) * dt;
    }, function (ctx, parts) {
      for (var i = 0; i < parts.length; i++) {
        var p = parts[i];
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
      var alpha = [0.1, 0.2, 0.34], width = [0.8, 1.1, 1.5];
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
    var sprite = glowSprite(parseColor(o.color), false);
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
        for (var i = 0; i < parts.length; i++) {
          var p = parts[i], a = alphaOf(p, t);
          if (a <= 0.01) continue;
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

  EFFECTS.stars = function (o, E) {
    var parts = [], rgb = parseColor(o.color), rnd = mulberry32(E.seed + 5);
    var sprite = glowSprite(rgb, true);
    var fx = {
      resize: function (keep) {
        var A = areaPx(o, E);
        var n = countFor(160, o, A, E);
        if (!keep || parts.length > n) parts.length = keep ? n : 0;
        for (var i = parts.length; i < n; i++) {
          var big = Math.pow(rnd(), 4);
          parts.push({ x: A.x + rnd() * A.w, y: A.y + rnd() * A.h, r: (0.7 + 2.2 * big) * o.size * E.scale, a: 0.35 + 0.65 * rnd(), f: 0.1 + rnd() * 0.5, ph: rnd() * TAU });
        }
      },
      draw: function (ctx, t) {
        ctx.globalCompositeOperation = 'lighter';
        for (var i = 0; i < parts.length; i++) {
          var p = parts[i];
          var tw = 1 - o.twinkle * 0.5 * (0.5 + 0.5 * Math.sin(t * p.f * TAU + p.ph));
          ctx.globalAlpha = p.a * tw;
          ctx.drawImage(sprite, p.x - p.r, p.y - p.r, p.r * 2, p.r * 2);
        }
        ctx.globalCompositeOperation = 'source-over';
        ctx.globalAlpha = 1;
      },
      setAmount: function (v) { o.amount = v; fx.resize(true); },
    };
    return fx;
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

  EFFECTS.light_rays = function (o, E) {
    var rgb = parseColor(o.color), tex = null, ox, oy, pad;
    function build() {
      pad = 0.3;
      var w = E.W * (1 + pad * 2), h = E.H * (1 + pad * 2);
      tex = canvas(w, h);
      var g = tex.getContext('2d');
      ox = o.x * E.W + E.W * pad;
      oy = o.y * E.H + E.H * pad;
      var base = Math.atan2(E.H * pad + o.aim_y * E.H - oy, E.W * pad + o.aim_x * E.W - ox);
      var reach = Math.hypot(E.W, E.H) * o.length;
      var rnd = mulberry32(E.seed + 31);
      g.filter = 'blur(' + Math.round(22 * E.scale) + 'px)';
      for (var i = 0; i < o.count; i++) {
        var a = base + o.spread * (i / Math.max(1, o.count - 1) - 0.5) + (rnd() - 0.5) * o.spread * 0.15;
        var half = (0.02 + rnd() * 0.035) * (0.5 + o.spread);
        var grad = g.createRadialGradient(ox, oy, 0, ox, oy, reach * (0.6 + rnd() * 0.4));
        grad.addColorStop(0, rgba(rgb, 0.45));
        grad.addColorStop(0.3, rgba(rgb, 0.2));
        grad.addColorStop(0.65, rgba(rgb, 0.06));
        grad.addColorStop(1, rgba(rgb, 0));
        g.fillStyle = grad;
        g.beginPath();
        g.moveTo(ox, oy);
        g.lineTo(ox + Math.cos(a - half) * reach, oy + Math.sin(a - half) * reach);
        g.lineTo(ox + Math.cos(a + half) * reach, oy + Math.sin(a + half) * reach);
        g.fill();
      }
    }
    return {
      resize: build,
      draw: function (ctx, t) {
        var s = t * o.speed;
        ctx.globalCompositeOperation = 'screen';
        var parts = [[0.6, 0.11, 0.018], [0.4, -0.07, 0.026]];
        for (var i = 0; i < parts.length; i++) {
          var breathe = 0.7 + 0.3 * Math.sin(s * parts[i][1] * TAU / 2 + i * 2);
          ctx.globalAlpha = Math.min(1, o.amount * parts[i][0] * breathe);
          var ang = Math.sin(s * parts[i][1]) * parts[i][2];
          ctx.setTransform(Math.cos(ang), Math.sin(ang), -Math.sin(ang), Math.cos(ang), o.x * E.W, o.y * E.H);
          ctx.drawImage(tex, -ox, -oy);
        }
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        ctx.globalCompositeOperation = 'source-over';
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

  // drift, parallax and water change how the background is drawn; the
  // engine reads their options directly.
  EFFECTS.drift = EFFECTS.parallax = EFFECTS.water = function () {
    return { base: true, setAmount: function () {} };
  };

  // ---- layers --------------------------------------------------------------

  // A project path such as "assets/village #2.jpg" as a URL: '#', '?' and
  // '%' are legal in file names but end or change a URL. Full URLs pass.
  function fileURL(p) {
    if (/^[a-z][a-z0-9+.-]*:/i.test(p)) return p;
    return String(p).split('/').map(encodeURIComponent).join('/');
  }

  function makeLayer(spec, E) {
    var o = withDefaults(spec, CATALOG.layer.options);
    var img = new Image();
    var L = { o: o, img: img, ready: false, z: o.z, on: true, id: o.id || 'layer' };
    img.onload = function () { L.ready = true; };
    img.onerror = function () { console.error('Promptpaper FX: cannot load layer ' + o.image); };
    img.src = fileURL(o.image);
    L.draw = function (ctx, t) {
      if (!L.ready) return;
      var w = o.width * E.W, h = w * img.naturalHeight / img.naturalWidth;
      var cx = o.x * E.W, cy = o.y * E.H, rot = 0, s = t * o.speed;
      if (o.motion === 'bob') cy += Math.sin(s * 0.8) * o.range * E.H;
      else if (o.motion === 'float') { cy += Math.sin(s * 0.6) * o.range * E.H; cx += Math.sin(s * 0.37 + 1) * o.range * E.W * 0.6; }
      else if (o.motion === 'sway') rot = Math.sin(s * 0.7) * o.range * 2;
      else if (o.motion === 'drift') {
        var span = E.W + w;
        cx = ((o.x * E.W + w / 2 + t * o.speed * E.W * 0.01) % span + span) % span - w / 2;
      }
      var par = E.parallax;
      if (par) { cx -= E.mouse.x * par * E.W * (1 + o.depth * 2); cy -= E.mouse.y * par * E.H * (1 + o.depth * 2); }
      ctx.globalAlpha = o.opacity;
      var c = Math.cos(rot), sn = Math.sin(rot), fl = o.flip ? -1 : 1;
      // sway rocks around the bottom center, everything else around the center
      var px = cx, py = o.motion === 'sway' ? cy + h / 2 : cy, dy = o.motion === 'sway' ? -h : -h / 2;
      ctx.setTransform(c * fl, sn * fl, -sn, c, px, py);
      ctx.drawImage(img, -w / 2, dy, w, h);
      ctx.setTransform(1, 0, 0, 1, 0, 0);
      ctx.globalAlpha = 1;
    };
    return L;
  }

  // ---- engine --------------------------------------------------------------

  function start(cfg) {
    cfg = cfg || {};
    var view = document.createElement('canvas');
    view.style.cssText = 'position:fixed;left:0;top:0;width:100%;height:100%;display:block';
    document.body.appendChild(view);
    var ctx = view.getContext('2d', { alpha: false });
    if (cfg.pixelated) view.style.imageRendering = 'pixelated';

    var E = {
      W: 0, H: 0, scale: 1, seed: cfg.seed || 1, speed: 1, frameInterval: 1000 / 30,
      mouse: { x: 0, y: 0, tx: 0, ty: 0 }, parallax: 0,
      focus: cfg.focus || [0.5, 0.5], background: cfg.background || '#0b0f12', crop: cfg.crop || [0, 0, 1, 1],
      image: null, imageReady: false, effects: [], layers: [], drawables: [], stats: { frames: 0 },
    };
    var base = {};

    if (cfg.image) {
      E.image = new Image();
      E.image.onload = function () { E.imageReady = true; };
      E.image.onerror = function () { console.error('Promptpaper FX: cannot load ' + cfg.image); };
      E.image.src = fileURL(cfg.image);
    }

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
      fx.on = true;
      E.effects.push(fx);
      if (fx.base) base[spec.type] = fx;
    });
    (cfg.layers || []).forEach(function (spec, i) {
      var L = makeLayer(spec, E);
      if (!spec.id) L.id = 'layer_' + (i + 1);
      E.layers.push(L);
    });
    E.drawables = E.effects.filter(function (f) { return !f.base; }).concat(E.layers);
    E.drawables.sort(function (a, b) { return a.z - b.z; });

    // Wallpaper Engine settings: global speed, FPS limit, and per effect a
    // toggle named like the effect id plus <id>_amount.
    var prev = window.wallpaperPropertyListener || {};
    window.wallpaperPropertyListener = {
      applyUserProperties: function (p) {
        if (p.speed) E.speed = p.speed.value;
        E.effects.forEach(function (f) {
          if (p[f.id]) f.on = !!p[f.id].value;
          if (p[f.id + '_amount'] && f.setAmount) f.setAmount(p[f.id + '_amount'].value);
        });
        if (prev.applyUserProperties) prev.applyUserProperties(p);
      },
      applyGeneralProperties: function (p) {
        if (p.fps) E.frameInterval = 1000 / Math.max(10, p.fps);
        if (prev.applyGeneralProperties) prev.applyGeneralProperties(p);
      },
      setPaused: function (paused) { if (prev.setPaused) prev.setPaused(paused); },
    };

    addEventListener('mousemove', function (e) {
      E.mouse.tx = (e.clientX / innerWidth) * 2 - 1;
      E.mouse.ty = (e.clientY / innerHeight) * 2 - 1;
    });

    function resize() {
      // render at most 1920 wide: 4K screens cost the same as 1080p
      E.scale = Math.min(1, 1920 / Math.max(innerWidth, innerHeight * 16 / 9));
      E.W = view.width = Math.max(1, Math.round(innerWidth * E.scale));
      E.H = view.height = Math.max(1, Math.round(innerHeight * E.scale));
      E.effects.forEach(function (f) { if (f.resize) f.resize(); });
    }
    addEventListener('resize', resize);
    resize();

    function on(type) { return base[type] && base[type].on ? base[type].o : null; }

    function drawBackground(t) {
      ctx.imageSmoothingEnabled = !cfg.pixelated; // keep pixel art crisp
      ctx.fillStyle = E.background;
      ctx.fillRect(0, 0, E.W, E.H);
      var drift = on('drift'), par = on('parallax'), water = on('water');
      E.parallax = par ? par.strength : 0;
      var img = E.image;
      if (!E.imageReady) return;
      // crop: the part of the picture to use, e.g. without a scanned border
      var cx0 = E.crop[0] * img.naturalWidth, cy0 = E.crop[1] * img.naturalHeight;
      var iw = (E.crop[2] - E.crop[0]) * img.naturalWidth, ih = (E.crop[3] - E.crop[1]) * img.naturalHeight;
      var zoom = 1 + E.parallax * 2.2 + (water ? 0.02 : 0);
      if (drift) zoom *= 1 + drift.zoom * (0.5 - 0.5 * Math.cos(TAU * t / drift.period));
      var k = Math.max(E.W / iw, E.H / ih) * zoom, dw = iw * k, dh = ih * k;
      var x = (E.W - dw) * E.focus[0] - E.mouse.x * E.parallax * E.W;
      var y = (E.H - dh) * E.focus[1] - E.mouse.y * E.parallax * E.H;
      x = clamp(x, E.W - dw, 0);
      y = clamp(y, E.H - dh, 0);
      ctx.drawImage(img, cx0, cy0, iw, ih, x, y, dw, dh);
      if (water) drawWater(img, x, y, k, water, t, cx0, cy0, iw, ih);
    }

    // Redraw the water as thin horizontal strips, each shifted by a sum of
    // waves that grow toward the viewer, into a buffer whose edges are then
    // faded out so the ripples blend into the shore.
    var waterBuf = null, waterCtx = null;
    function drawWater(img, x, y, k, w, t, cx0, cy0, iw, ih) {
      var a = w.area || [0, 0.7, 1, 1];
      var top = Math.round(a[1] * E.H), bottom = Math.round(a[3] * E.H);
      var left = Math.round(a[0] * E.W), right = Math.round(a[2] * E.W);
      var bw = Math.max(1, right - left), bh = Math.max(1, bottom - top);
      if (!waterBuf || waterBuf.width !== bw || waterBuf.height !== bh) {
        waterBuf = canvas(bw, bh);
        waterCtx = waterBuf.getContext('2d');
      }
      var g = waterCtx;
      g.imageSmoothingEnabled = !cfg.pixelated; // same as the picture around it
      g.globalCompositeOperation = 'source-over';
      g.clearRect(0, 0, bw, bh);
      var strip = Math.max(2, Math.round(2 * E.scale)), s = t * w.speed;
      for (var sy = top; sy < bottom; sy += strip) {
        var d = (sy - top) / Math.max(1, bottom - top);
        var amp = w.strength * (0.6 + 4.5 * d) * E.scale;
        var len = w.scale * (0.6 + 2.2 * d);
        var dx = amp * (0.6 * Math.sin(sy * 0.11 / len - s * 1.4) + 0.4 * Math.sin(sy * 0.037 / len + s * 0.8));
        var dy = amp * 0.35 * Math.sin(sy * 0.07 / len + s * 1.1);
        var srcX = cx0 + clamp((left - x - dx) / k, 0, iw - bw / k);
        var srcY = cy0 + clamp((sy - y + dy) / k, 0, ih - strip / k);
        g.drawImage(img, srcX, srcY, bw / k, strip / k, 0, sy - top, bw, strip);
      }
      // soft edges: fade the sides and the far shore
      var f = Math.max(1, (w.feather || 0) * E.W);
      g.globalCompositeOperation = 'destination-in';
      var hx = g.createLinearGradient(0, 0, bw, 0);
      var fx0 = a[0] > 0 ? Math.min(0.5, f / bw) : 0, fx1 = a[2] < 1 ? Math.min(0.5, f / bw) : 0;
      hx.addColorStop(0, fx0 ? 'rgba(0,0,0,0)' : '#000');
      hx.addColorStop(fx0, '#000');
      hx.addColorStop(1 - fx1, '#000');
      hx.addColorStop(1, fx1 ? 'rgba(0,0,0,0)' : '#000');
      g.fillStyle = hx;
      g.fillRect(0, 0, bw, bh);
      var vy = g.createLinearGradient(0, 0, 0, bh);
      vy.addColorStop(0, 'rgba(0,0,0,0)');
      vy.addColorStop(Math.min(0.5, f / bh), '#000');
      vy.addColorStop(1, '#000');
      g.fillStyle = vy;
      g.fillRect(0, 0, bw, bh);
      ctx.drawImage(waterBuf, left, top);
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
      drawBackground(t);
      for (var i = 0; i < E.drawables.length; i++) {
        var f = E.drawables[i];
        if (!f.on) continue;
        if (f.update) f.update(dt, t);
        if (f.draw) f.draw(ctx, t, E);
      }
      E.stats.frames++;
    }
    requestAnimationFrame(frame);
    return E;
  }

  window.PromptpaperFX = { start: start, effects: Object.keys(EFFECTS), version: 1 };
})();
