package we

import (
	"fmt"
	"image"
	"math"
	"sort"
	"strings"
)

// Mouse parallax is done by SceneScripts of our own instead of Wallpaper
// Engine's camera parallax: that one cannot be switched off while the
// wallpaper runs and always crops the picture for its movement. Ours
// follows a "Mouse parallax" switch in the settings, off by default: off,
// the picture covers the screen exactly; on, layers shift against the
// mouse by up to shift(depth) of the canvas and covering layers grow just
// enough that their edges never show, easing in and out of either state.
type placer struct {
	W, H   float64
	on     bool
	amount float64
	mouse  float64
	delay  float64
	key    string // the switch's user property
}

func newPlacer(w, h int, par *SceneParallax, key string) placer {
	p := placer{W: float64(w), H: float64(h), mouse: 0.5, delay: 0.1, key: key}
	if par != nil {
		p.on, p.amount = true, par.amount()
		if par.Mouse > 0 {
			p.mouse = par.Mouse
		}
		if par.Delay > 0 {
			p.delay = par.Delay
		}
	}
	return p
}

// shift is how far a layer of this depth moves each way with the mouse, as
// a fraction of the canvas.
func (p placer) shift(depth float64) float64 {
	if !p.on {
		return 0
	}
	return 0.25 * p.amount * depth * math.Max(1, p.mouse/0.5)
}

// grow is how much a covering layer of this depth is enlarged while the
// parallax is on, so its edges stay off screen.
func (p placer) grow(depth float64) float64 {
	if m := p.shift(depth); m > 0 {
		return 1 + 2*m + 0.004
	}
	return 1
}

// cover is the scale that makes a pw x ph picture cover the canvas.
func (p placer) cover(pw, ph int) float64 {
	return math.Max(p.W/float64(pw), p.H/float64(ph))
}

// placed is where an object is meant to appear: its center on the canvas
// in px (y down).
type placed struct {
	x, y  float64
	W, H  float64
	w, h  float64 // shown size, for the background
	texel float64 // shown size of one texture pixel, for the background
}

func (p placer) place(x, y float64) placed {
	return placed{x: x, y: y, W: p.W, H: p.H}
}

// origin is the scene.json origin (y up) that shows the object at x, y.
func (o placed) origin() string {
	return vec(o.x, o.H-o.y, 0)
}

// script is the start of every SceneScript that moves an object: follow()
// eases px, py (the mouse shift, canvas px, y up) and pg (the growth) to
// where the switch and the mouse say. Without parallax they stay 0, 0, 1.
func (p placer) script(depth, grow float64) string {
	if !p.on {
		return "'use strict';\nvar px = 0, py = 0, pg = 1;\nfunction follow() {}\n"
	}
	return fmt.Sprintf("'use strict';\n"+
		"export var scriptProperties = createScriptProperties()\n"+
		"\t.addCheckbox({ name: 'on', label: 'Mouse parallax', value: false })\n"+
		"\t.finish();\n"+
		"var PW = %g, PH = %g, PM = %g, PG = %g, PR = %g;\n"+
		"var px = 0, py = 0, pg = 1;\n"+
		"function follow() {\n"+
		"\tvar on = scriptProperties.on, c = input.cursorWorldPosition;\n"+
		// a cursor off the wallpaper (another screen) is far outside the canvas
		"\tvar mx = Math.max(0, Math.min(1, c.x / PW)) - 0.5, my = Math.max(0, Math.min(1, c.y / PH)) - 0.5;\n"+
		"\tvar a = Math.min(1, engine.frametime * PR);\n"+
		"\tpx += ((on ? -mx * 2 * PM * PW : 0) - px) * a;\n"+
		"\tpy += ((on ? -my * 2 * PM * PH : 0) - py) * a;\n"+
		"\tpg += ((on ? PG : 1) - pg) * a;\n"+
		"}\n", p.W, p.H, round5(p.shift(depth)), round5(grow), round5(1/math.Max(0.02, p.delay)))
}

// bind is the scene.json value of a scripted property.
func (p placer) bind(code string, value any) map[string]any {
	props := map[string]any{}
	if p.on {
		props["on"] = map[string]any{"user": p.key, "value": false}
	}
	return map[string]any{"script": code, "scriptproperties": props, "value": value}
}

// follow makes a still object follow the mouse. A covering layer and what
// lies on it (patches, stars) grow with the layer: their places spread
// from the canvas center as much as its size does, and with scale the
// object's own size grows too. snap > 0 keeps pixel art on whole texels.
func (p placer) follow(obj map[string]any, at placed, depth float64, cover, scale bool, snap float64) {
	if !p.on {
		return
	}
	g := 1.0
	if cover {
		g = p.grow(depth)
	}
	head := p.script(depth, g) + fmt.Sprintf("var BX = %g, BY = %g, SNAP = %g;\n", round5(at.x), round5(at.H-at.y), round5(snap))
	pos := head + "export function update(value) {\n" +
		"\tfollow();\n" +
		"\tvar x = PW / 2 + (BX - PW / 2) * pg + px, y = PH / 2 + (BY - PH / 2) * pg + py;\n" +
		"\tif (SNAP > 0) { x = Math.round(x / SNAP) * SNAP; y = Math.round(y / SNAP) * SNAP; }\n" +
		"\tvalue.x = x;\n\tvalue.y = y;\n\treturn value;\n}\n"
	obj["origin"] = p.bind(pos, obj["origin"])
	if scale && g != 1 {
		size := p.script(depth, g) + "var SX, SY;\n" +
			"export function init(value) {\n\tSX = value.x;\n\tSY = value.y;\n\treturn value;\n}\n" +
			"export function update(value) {\n\tfollow();\n\tvalue.x = SX * pg;\n\tvalue.y = SY * pg;\n\treturn value;\n}\n"
		obj["scale"] = p.bind(size, obj["scale"])
	}
}

// switchBinding makes visible follow a bool user property live.
func switchBinding(key string) map[string]any {
	const code = "'use strict';\n" +
		"export var scriptProperties = createScriptProperties()\n" +
		"\t.addCheckbox({ name: 'on', label: 'On', value: true })\n" +
		"\t.finish();\n" +
		"export function update(value) {\n\treturn scriptProperties.on;\n}\n"
	return map[string]any{
		"script":           code,
		"scriptproperties": map[string]any{"on": map[string]any{"user": key, "value": true}},
		"value":            true,
	}
}

// addMotion gives a layer the same motions animate_image layers have, as
// SceneScripts (they run every frame inside Wallpaper Engine). dw, dh is
// the layer's size on the canvas.
// snap > 0 moves the layer in steps of that many canvas px. The layer also
// follows the mouse while the parallax is on.
func addMotion(obj map[string]any, l SceneLayer, at placed, dw, dh float64, w, h int, snap float64, pl placer) {
	speed, rng := l.Speed, l.Range
	if speed == 0 {
		speed = 1
	}
	if rng == 0 {
		rng = 0.02
	}
	// room beyond the edges so a drifting layer wraps unseen, also when the
	// mouse has moved it
	pad := pl.shift(l.Depth) * float64(w)
	head := fmt.Sprintf("var X = %g, Y = %g, CW = %d, CH = %d, DW = %g, DH = %g, SPEED = %g, RANGE = %g, SNAP = %g, PAD = %g;\n",
		round5(at.x), round5(at.y), w, h, round5(dw), round5(dh), speed, rng, round5(snap), round5(pad))
	still := "'use strict';\n" + head
	var move string
	switch l.Motion {
	case "bob":
		move = "y += Math.sin(s * 0.8) * RANGE * CH;"
	case "float":
		move = "y += Math.sin(s * 0.6) * RANGE * CH; x += Math.sin(s * 0.37 + 1) * RANGE * CW * 0.6;"
	case "drift":
		move = "var span = CW + DW + 2 * PAD; x = ((X + DW / 2 + PAD + t * SPEED * CW * 0.01) % span + span) % span - DW / 2 - PAD;"
	case "patrol":
		move = "var om = 0.01 * Math.abs(SPEED) / Math.max(0.02, RANGE); x += Math.sin(t * om) * RANGE * CW; y += Math.sin(t * 0.8) * 0.004 * CH;"
	case "sway":
		// rock around the bottom center
		move = "var r = Math.sin(s * 0.7) * RANGE * 2; x -= Math.sin(r) * DH / 2; y += (1 - Math.cos(r)) * DH / 2;"
	}
	pos := pl.script(l.Depth, 1) + head + "export function update(value) {\n" +
		"\tfollow();\n" +
		"\tvar t = engine.runtime, s = t * SPEED, x = X, y = Y;\n" +
		"\t" + move + "\n" +
		"\tx += px;\n\ty -= py;\n" +
		"\tif (SNAP > 0) { x = Math.round(x / SNAP) * SNAP; y = Math.round(y / SNAP) * SNAP; }\n" +
		"\tvalue.x = x;\n\tvalue.y = CH - y;\n\treturn value;\n}\n"
	obj["origin"] = pl.bind(pos, obj["origin"])
	switch l.Motion {
	case "sway":
		rot := still + "export function update(value) {\n" +
			"\tvar s = engine.runtime * SPEED;\n" +
			"\tvalue.z = -Math.sin(s * 0.7) * RANGE * 2 * 180 / Math.PI;\n\treturn value;\n}\n"
		obj["angles"] = map[string]any{"script": rot, "scriptproperties": map[string]any{}, "value": obj["angles"]}
	case "patrol":
		// turn to face the way it goes
		face := still + "export function update(value) {\n" +
			"\tvar t = engine.runtime, om = 0.01 * Math.abs(SPEED) / Math.max(0.02, RANGE);\n" +
			"\tvar f = Math.cos(t * om) >= 0 ? 1 : -1;\n" +
			"\tif (SPEED < 0) f = -f;\n" +
			"\tvalue.x = Math.abs(value.x) * f" + map[bool]string{true: " * -1", false: ""}[l.Flip] + ";\n\treturn value;\n}\n"
		obj["scale"] = map[string]any{"script": face, "scriptproperties": map[string]any{}, "value": obj["scale"]}
	}
}

// flowMap paints flows into a flow map for waterflow: red and green hold
// where each pixel samples from (0.5 = still). The picture moves against
// the sampling direction, so a flow toward angle a stores -(cos a, sin a).
func flowMap(flows []SceneFlow, w, h int) *image.NRGBA {
	k := math.Min(1, 1024/float64(max(w, h)))
	mw, mh := max(16, int(math.Round(float64(w)*k))), max(16, int(math.Round(float64(h)*k)))
	vx, vy := make([]float64, mw*mh), make([]float64, mw*mh)
	for _, f := range flows {
		feather := f.Feather
		if feather == 0 {
			feather = 0.02
		}
		amt := f.Amount
		if amt == 0 {
			amt = 1
		}
		m := polygonMask(f.Area, mw, mh, feather)
		a := f.Angle * math.Pi / 180
		dx, dy := -math.Cos(a)*amt, -math.Sin(a)*amt
		for i, c := range m.Pix {
			cf := float64(c) / 255
			vx[i] += dx * cf
			vy[i] += dy * cf
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, mw, mh))
	for i := range vx {
		x, y := vx[i], vy[i]
		if l := math.Hypot(x, y); l > 1 {
			x, y = x/l, y/l
		}
		p := img.Pix[i*4:]
		p[0] = uint8(math.Round(127 + x*127))
		p[1] = uint8(math.Round(127 + y*127))
		p[2], p[3] = 0, 255
	}
	return img
}

// starField writes a particle system of our own: small soft points that
// appear, shine and fade at random places inside an area of the
// background, like stars twinkling. Boxes cut from the area along
// horizontal bands are its emitters.
// texel is the size of one pixel-art pixel on the canvas, 0 for pictures.
func starField(dir string, n int, st SceneStars, bg placed, depth float64, H int, texel float64) (map[string]any, error) {
	count := st.Count
	if count == 0 {
		count = 40
	}
	size := st.Size
	if size == 0 {
		size = 3
	}
	speed := st.Speed
	if speed == 0 {
		speed = 1
	}
	r, g, b := 1.0, 1.0, 1.0
	if st.Color != "" {
		r, g, b = hexRGB(st.Color)
	}
	life := 5 / speed
	// picture fractions -> canvas px (y down)
	toCanvas := func(fx, fy float64) (float64, float64) {
		return bg.x + (fx-0.5)*bg.w, bg.y + (fy-0.5)*bg.h
	}
	type box struct{ x0, x1, y0, y1 float64 }
	var boxes []box
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, poly := range st.Area {
		for _, pt := range poly {
			minY, maxY = math.Min(minY, pt[1]), math.Max(maxY, pt[1])
		}
	}
	const bands = 12
	for i := 0; i < bands; i++ {
		y0 := minY + (maxY-minY)*float64(i)/bands
		y1 := minY + (maxY-minY)*float64(i+1)/bands
		mid := (y0 + y1) / 2
		for _, poly := range st.Area {
			var xs []float64
			for j := range poly {
				a, c := poly[j], poly[(j+1)%len(poly)]
				if (a[1] <= mid) != (c[1] <= mid) {
					xs = append(xs, a[0]+(mid-a[1])/(c[1]-a[1])*(c[0]-a[0]))
				}
			}
			sort.Float64s(xs)
			for j := 0; j+1 < len(xs); j += 2 {
				ax, ay := toCanvas(xs[j], y0)
				bx, by := toCanvas(xs[j+1], y1)
				ax, bx = math.Max(ax, 0), math.Min(bx, bg.W)
				ay, by = math.Max(ay, 0), math.Min(by, bg.H)
				if bx-ax > 2 && by-ay > 1 {
					boxes = append(boxes, box{ax, bx, ay, by})
				}
			}
		}
	}
	if len(boxes) == 0 {
		return nil, fmt.Errorf("stars[%d]: the area is outside the screen", n)
	}
	total := 0.0
	for _, bx := range boxes {
		total += (bx.x1 - bx.x0) * (bx.y1 - bx.y0)
	}
	var emitters []any
	id := 10
	for _, bx := range boxes {
		cx, cy := (bx.x0+bx.x1)/2, (bx.y0+bx.y1)/2
		ox, oy := cx-bg.W/2, bg.H/2-cy
		share := (bx.x1 - bx.x0) * (bx.y1 - bx.y0) / total
		emitters = append(emitters, map[string]any{
			"id": id, "name": "boxrandom", "origin": vec(ox, oy, 0),
			"distancemax": vec((bx.x1-bx.x0)/2, (bx.y1-bx.y0)/2, 0), "distancemin": "0 0 0",
			"rate": round5(float64(count) / life * share),
		})
		id++
	}
	// our own sprite: Wallpaper Engine's halo is mostly soft glow, so a few
	// px of it showed as a 1 px speck
	px := size * float64(H) / 1080
	sprite, lo, hi := softStar(), px*0.6*2.5, px*1.5*2.5
	if texel > 0 {
		sprite, lo, hi = pixelStar(), 3*texel, 3*texel
	}
	tex, err := EncodeTexWith(sprite, TexOptions{Lossless: true, Point: texel > 0})
	if err != nil {
		return nil, err
	}
	if err := writeOwned(dir, "materials/promptpaper/star.tex", tex); err != nil {
		return nil, err
	}
	col := fmt.Sprintf("%.0f %.0f %.0f", r*255, g*255, b*255)
	system := map[string]any{
		"maxcount":  count*2 + 8,
		"starttime": life * 2, // the sky is already full when the wallpaper opens
		"material":  "materials/promptpaper/stars.json",
		"emitter":   emitters,
		"initializer": []any{
			map[string]any{"id": 1, "name": "lifetimerandom", "min": life * 0.6, "max": life * 1.4},
			map[string]any{"id": 2, "name": "sizerandom", "min": round5(lo), "max": round5(hi)},
			map[string]any{"id": 3, "name": "colorrandom", "min": col, "max": col},
			map[string]any{"id": 4, "name": "alpharandom", "min": 0.45, "max": 1},
		},
		"operator": []any{map[string]any{"id": 5, "name": "alphafade", "fadeintime": 0.35, "fadeouttime": 0.45}},
		"renderer": []any{map[string]any{"id": 6, "name": "sprite"}},
		"flags":    0,
	}
	name := fmt.Sprintf("particles/promptpaper/stars%d.json", n+1)
	if err := writeOwnedJSON(dir, name, system); err != nil {
		return nil, err
	}
	mat := map[string]any{"passes": []any{map[string]any{
		"blending": "additive", "cullmode": "nocull", "depthtest": "disabled", "depthwrite": "disabled",
		"shader": "genericparticle", "textures": []any{"promptpaper/star"},
	}}}
	if err := writeOwnedJSON(dir, "materials/promptpaper/stars.json", mat); err != nil {
		return nil, err
	}
	return map[string]any{
		"name": strings.TrimSuffix(name[len("particles/promptpaper/"):], ".json"), "particle": name,
		"origin": vec(bg.W/2, bg.H/2, 0), "scale": "1.00000 1.00000 1.00000",
		"angles": "0.00000 0.00000 0.00000", "parallaxDepth": vec2(depth, depth),
	}, nil
}

// softStar is a round point with a faint glow; the bright core fills about
// the middle 40% of the sprite.
func softStar() *image.NRGBA {
	const n = 32
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := (float64(x)+0.5)/n-0.5, (float64(y)+0.5)/n-0.5
			r2 := (dx*dx + dy*dy) * 4 // 1 at the edge's middle
			a := math.Exp(-r2*18) + 0.18*math.Exp(-r2*4)
			a = math.Max(0, math.Min(1, a)*(1-math.Min(1, r2)))
			img.Pix[(y*n+x)*4+0], img.Pix[(y*n+x)*4+1], img.Pix[(y*n+x)*4+2] = 255, 255, 255
			img.Pix[(y*n+x)*4+3] = uint8(math.Round(a * 255))
		}
	}
	return img
}

// pixelStar is a 3x3 plus: a bright center and dimmer arms, for pixel art.
func pixelStar() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 3))
	for i, a := range []uint8{0, 120, 0, 120, 255, 120, 0, 120, 0} {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = 255, 255, 255, a
	}
	return img
}
