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
