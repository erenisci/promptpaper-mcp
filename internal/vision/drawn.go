package vision

import (
	"image"
	"image/color"
	"math"
	"sort"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/vector"
)

// Drawn eyes are closed the way an illustrator would: the eye with all its
// lines is wiped off the skin, and the lid's edge is one clean stroke in the
// color and strength of the picture's own lashes, which comes down and
// flattens. Moving the drawn lashes themselves tore them wherever a fold, a
// lock or a tip hung on to them.

const (
	drawnSide  = 768 // pixels of the upright look at one eye
	drawnWide  = 256 // how wide the eye is in it
	drawnSteps = 8   // pictures of a blink
	drawnLine  = 160 // points of a lid's edge
)

// inked is an upright look at one eye and what is known about it. Lengths
// are in its pixels, colors 0 to 255.
type inked struct {
	look  [3][]float32
	clean [3][]float32 // the look without the eye
	where []float32    // the part that changes when the eye closes
	hair  []float32    // 1 where hair lies
	in    []bool       // inside the opening
	far   []float32    // how far from the opening
	ink   []float32    // how much of the lashes' color a place has
	over  []float32    // the part of it beyond the lash line: folds and tips
	from  []Point      // the outline of the opening in the picture
	ring  []Point      // and in the look
	wide  float64
	skin  [3]float64
	lash  [3]float64
	open  []Point   // edge of the upper lid, left to right
	shut  []Point   // the same places when the eye is shut
	thick []float64 // of the lash line along it
	runs  int       // single lashes counted over the lash line
	outer bool      // the outer corner is on the right
	soft  float64   // blur of the picture's own lines
	put   f64.Aff3  // from the picture to the look
}

// inked looks at one eye of a drawn face, with the outline of its opening.
// tilt is the angle of the face, right tells whether the eye's outer corner is
// on the right; keep tells where the brow is and hair how sure the map of the
// head is of hair, if there is one.
func (e *Engine) inked(img *image.RGBA, outline []Point, tilt float64, right bool, keep func(p Point) bool, hair func(p Point) float32) *inked {
	const N = drawnSide
	W, H := float64(img.Rect.Dx()), float64(img.Rect.Dy())
	x0, y0, x1, y1 := span(outline)
	cx, cy := (x0+x1)/2*W, (y0+y1)/2*H
	cos, sin := math.Cos(tilt), math.Sin(tilt)
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, p := range outline {
		u := (p[0]*W-cx)*cos + (p[1]*H-cy)*sin
		lo, hi = min(lo, u), max(hi, u)
	}
	k := drawnWide / max(hi-lo, 1)
	d := &inked{from: outline, outer: right, soft: min(max(0.32*k, 0.8), 2.6)}
	d.put = f64.Aff3{cos * k, sin * k, N/2 - k*(cos*cx+sin*cy), -sin * k, cos * k, N/2 - k*(cos*cy-sin*cx)}
	look := image.NewRGBA(image.Rect(0, 0, N, N))
	if k < 0.7 {
		draw.ApproxBiLinear.Transform(look, d.put, img, img.Rect, draw.Src, nil)
	}
	draw.CatmullRom.Transform(look, d.put, img, img.Rect, draw.Src, nil)
	for c := range d.look {
		d.look[c] = make([]float32, N*N)
		for i := range d.look[c] {
			d.look[c][i] = float32(look.Pix[4*i+c])
		}
	}
	for _, p := range outline {
		X, Y := p[0]*W, p[1]*H
		d.ring = append(d.ring, Point{d.put[0]*X + d.put[1]*Y + d.put[2], d.put[3]*X + d.put[4]*Y + d.put[5]})
	}
	brow, sure := make([]bool, N*N), make([]float32, N*N)
	for y := range N {
		for x := range N {
			dx, dy := (float64(x)+0.5-N/2)/k, (float64(y)+0.5-N/2)/k
			p := Point{(cx + dx*cos - dy*sin) / W, (cy + dx*sin + dy*cos) / H}
			brow[y*N+x] = keep != nil && keep(p)
			if hair != nil {
				sure[y*N+x] = hair(p)
			}
		}
	}
	d.study(brow, sure)
	return d
}

// study finds out all about the eye, where the brow is and how sure the map of
// the head is of hair.
func (d *inked) study(brow []bool, sure []float32) {
	d.opening()
	d.wipe(brow, sure)
	d.edge()
}

// opening measures how far every place is from the ring.
func (d *inked) opening() {
	const N = drawnSide
	fill := stroke(d.ring)
	d.in = make([]bool, N*N)
	for i, v := range fill {
		d.in[i] = v > 0.5
	}
	d.far = distances(d.in, N)
	x0, _, x1, _ := span(d.ring)
	d.wide = x1 - x0
}

// off is how far a color is from the skin's.
func (d *inked) off(of *[3][]float32, i int) float64 {
	m := 0.0
	for c := range 3 {
		m = max(m, math.Abs(float64(of[c][i])-d.skin[c]))
	}
	return m
}

// wipe finds what belongs to the eye and paints skin over it.
func (d *inked) wipe(brow []bool, sure []float32) {
	const N = drawnSide
	_, y0, _, y1 := span(d.ring)
	w := float32(d.wide)
	// the skin is the commonest color under the eye
	var under [][3]float64
	for y := int((y0 + y1) / 2); y < N; y += 5 {
		for x := 0; x < N; x += 5 {
			if i := y*N + x; d.far[i] > 0.12*w && d.far[i] < 0.5*w && sure[i] < 0.3 {
				under = append(under, [3]float64{float64(d.look[0][i]), float64(d.look[1][i]), float64(d.look[2][i])})
			}
		}
	}
	apart := func(a, b [3]float64) float64 {
		return math.Abs(a[0]-b[0]) + math.Abs(a[1]-b[1]) + math.Abs(a[2]-b[2])
	}
	var same [][3]float64
	for i := 0; i < len(under); i += max(1, len(under)/160) {
		var near [][3]float64
		for _, q := range under {
			if apart(q, under[i]) < 24 {
				near = append(near, q)
			}
		}
		if len(near) > len(same) {
			same = near
		}
	}
	var spread []float64
	for c := range 3 {
		var l []float64
		for _, q := range same {
			l = append(l, q[c])
		}
		if len(l) > 0 {
			d.skin[c] = middleOf(l, 0.5)
		}
	}
	for _, q := range same {
		spread = append(spread, max(math.Abs(q[0]-d.skin[0]), math.Abs(q[1]-d.skin[1]), math.Abs(q[2]-d.skin[2])))
	}
	top, low := max(d.skin[0], d.skin[1], d.skin[2]), min(d.skin[0], d.skin[1], d.skin[2])
	odd := 14.0 // from here on a color is not this skin
	if len(spread) > 0 {
		odd = min(max(10+3.5*middleOf(spread, 0.5), 14), 0.3*max(top, 60))
	}
	bright := max(luma(d.skin), 30)
	var calm [3][]float32
	for c := range calm {
		calm[c] = gauss(d.look[c], N, 1)
	}
	hair := d.hairs(&calm, sure, odd)

	// white beside the outline belongs to the eye
	white := make([]bool, N*N)
	for i := range white {
		r, g, b := float64(calm[0][i]), float64(calm[1][i]), float64(calm[2][i])
		white[i] = d.in[i] || !hair[i] && !brow[i] && d.far[i] < 0.3*w &&
			min(r, g, b) > low+max(0.45*odd, 8) && luma([3]float64{r, g, b}) > 1.02*bright && max(r, g, b)-min(r, g, b) < 0.8*(top-low)+4
	}
	white = touching(white, d.in, N)
	thin := 0.035 * w
	white = within(shrunk(white, thin, N), thin, N)
	n, m := 0, 0
	for i, v := range white {
		if d.in[i] {
			m++
		}
		if v || d.in[i] {
			n++
		}
	}
	if float64(n) > 1.03*float64(m) {
		all := &Mask{W: N, H: N, A: make([]float32, N*N)}
		for i, v := range white {
			if v || d.in[i] {
				all.A[i] = 1
			}
		}
		d.ring = nil
		for _, p := range hull(all) {
			d.ring = append(d.ring, Point{p[0] * N, p[1] * N})
		}
		d.opening()
		w = float32(d.wide)
		_, y0, _, y1 = span(d.ring)
	}

	// lines are darker than what is around them
	const small = N / 4
	l := &Mask{W: small, H: small, A: make([]float32, small*small)}
	line := make([]float32, N*N)
	for i := range line {
		line[i] = float32(bright)
		if !d.in[i] {
			line[i] = float32(luma([3]float64{float64(calm[0][i]), float64(calm[1][i]), float64(calm[2][i])}))
		}
		l.A[i/N/4*small+i%N/4] += line[i] / 16
	}
	r := int(0.15 * w / 4)
	l.grow(r)
	l.shrink(r)
	l.blur(1)
	dark := make([]bool, N*N)
	for i := range dark {
		if d.far[i] > 0.5*w || hair[i] || brow[i] {
			continue
		}
		o := d.off(&calm, i)
		around := float64(l.At((float64(i%N)+0.5)/N, (float64(i/N)+0.5)/N))
		dark[i] = o > 0.6*odd && around-float64(line[i]) > 0.07*bright ||
			o > 1.3*odd && (d.far[i] < 0.05*w || d.far[i] < 0.16*w && float64(i/N) < (y0+y1)/2)
	}
	// what hangs together with the eye, and lines over it
	dark = within(dark, 2, N)
	gone := make([]bool, N*N)
	for i, v := range dark {
		gone[i] = v || d.far[i] < 0.05*w
	}
	gone = touching(gone, d.in, N)
	for i, v := range dark {
		gone[i] = (gone[i] || v && d.far[i] < 0.42*w && float64(i/N) < (y0+y1)/2) && (!hair[i] || d.far[i] < 0.05*w)
	}

	bw := gauss(ones(within(brow, 2, N)), N, 3)
	d.hair = gauss(ones(hair), N, 1.2)
	d.where = gauss(ones(within(gone, 3, N)), N, 2)
	for i := range d.where {
		v := d.where[i] * (1 - step(d.far[i], 0.36*w, 0.52*w)) * (1 - step(bw[i], 0.1, 0.6))
		if d.far[i] > 0.02*w {
			v *= d.bald(i)
		}
		if d.in[i] {
			v = 1
		}
		d.where[i] = v
	}
	d.paint(gone, brow, hair, sure, max(1.6*odd, 0.2*top))
}

// bald is 0 where hair lies, softly.
func (d *inked) bald(i int) float32 { return 1 - min(max(1.6*d.hair[i]-0.3, 0), 1) }

// hairs tells hair beside the eye from lashes: by the map of the head and the
// hair's colors, and by its size, for lines are thin.
func (d *inked) hairs(calm *[3][]float32, sure []float32, odd float64) []bool {
	const N = drawnSide
	w := float32(d.wide)
	var known [][3]float32
	seen := 0 // where the map knows hair, if there is a map at all
	for _, v := range sure {
		if v > 0.5 {
			seen++
		}
	}
	mapped := seen > N*N/200
	for i := 0; i < N*N; i += 97 {
		if sure[i] > 0.9 {
			known = append(known, [3]float32{calm[0][i], calm[1][i], calm[2][i]})
		}
	}
	if len(known) < 12 {
		known = nil
	}
	alike := func(of [][3]float32, i int, most float64) bool { // to one color in twelve
		n := 0
		for _, q := range of {
			if float64(max(abs32(calm[0][i]-q[0]), abs32(calm[1][i]-q[1]), abs32(calm[2][i]-q[2]))) < most {
				n++
			}
		}
		return n > len(of)/12
	}
	// Beside the eye the map decides alone: the tip of a lash that stays on hair
	// is not seen, skin painted over hair is.
	x0, _, x1, _ := span(d.ring)
	beside := func(i int) bool {
		x := float64(i%N) + 0.5
		return x < x0-0.02*d.wide || x > x1+0.02*d.wide
	}
	other, out := make([]bool, N*N), make([]bool, N*N)
	for i := range other {
		if d.in[i] {
			continue
		}
		off := d.off(calm, i)
		other[i] = off > 1.3*odd
		if beside(i) && sure[i] > 0.5 && off > odd {
			out[i] = true
			continue
		}
		if known == nil || sure[i] < 0.35 || off < odd || d.far[i] < 0.1*w && sure[i] < 0.85 || d.far[i] < 0.36*w && sure[i] < 0.6 {
			continue
		}
		out[i] = alike(known, i, min(off, 50))
	}
	r := 0.13 * w
	core := shrunk(other, r, N)
	var deep [][3]float32
	for i, v := range core {
		core[i] = v && (d.far[i] > 0.36*w || !mapped && beside(i) && d.far[i] > 0.16*w) // nearer it may be a bold lash line
		if core[i] && i%31 == 0 {
			deep = append(deep, [3]float32{calm[0][i], calm[1][i], calm[2][i]})
		}
	}
	thick := within(core, r+3, N)
	for i, v := range thick {
		out[i] = out[i] || v && other[i] && d.far[i] > 0.12*w && (!mapped || sure[i] > 0.2) && alike(deep, i, 40)
	}
	out = within(shrunk(out, 2, N), 2, N)
	// hair goes on beyond the eye, the wing of a lash line ends
	beyond := make([]bool, N*N)
	for i, v := range out {
		beyond[i] = v && d.far[i] > 0.6*w && d.far[i] < 0.64*w
	}
	return touching(out, beyond, N)
}

// paint fills what is gone with the skin around it, smoothly, and lays the
// grain of the skin below the eye over it.
func (d *inked) paint(gone, brow, hair []bool, sure []float32, most float64) {
	const N = drawnSide
	w := float32(d.wide)
	open := within(gone, 2, N)
	b, h := within(brow, 3, N), within(hair, 5, N)
	known := make([]bool, N*N)
	for i := range known {
		known[i] = !open[i] && !b[i] && !h[i] && d.far[i] < 0.8*w && sure[i] < 0.3 && d.off(&d.look, i) < most
	}
	// where a lash lies over hair, hair comes out from under it
	mane := make([]bool, N*N)
	for i := range mane {
		mane[i] = sure[i] > 0.6 && !open[i] && !b[i] && !d.in[i]
	}
	skin, _ := d.spread(known)
	under, some := d.spread(mane)
	edge := gauss(ones(flip(known)), N, 2)
	grain := d.grain(known)
	for c := range 3 {
		d.clean[c] = make([]float32, N*N)
		for i, v := range d.look[c] {
			x, y := (float64(i%N)+0.5)/N, (float64(i/N)+0.5)/N
			p := skin[c].At(x, y) + grain[i]
			if t := step(sure[i], 0.35, 0.65); some && t > 0 && !d.in[i] {
				p += (under[c].At(x, y) - p) * t
			}
			d.clean[c][i] = v + (p-v)*min(2*edge[i], 1)
		}
	}
}

// spread carries the colors of the known places smoothly over all others, and
// tells whether there were enough of them.
func (d *inked) spread(known []bool) (res [3]*Mask, enough bool) {
	const (
		N     = drawnSide
		small = N / 4
	)
	count, fixed, n := make([]float32, small*small), make([]bool, small*small), 0
	for i, v := range known {
		if v {
			count[i/N/4*small+i%N/4]++
		}
	}
	for i, v := range count {
		if fixed[i] = v >= 8; fixed[i] {
			n++
		}
	}
	for c := range res {
		f := &Mask{W: small, H: small, A: make([]float32, small*small)}
		for i, v := range known {
			if v {
				f.A[i/N/4*small+i%N/4] += d.look[c][i]
			}
		}
		for i := range f.A {
			if fixed[i] {
				f.A[i] /= count[i]
			} else {
				f.A[i] = float32(d.skin[c])
			}
		}
		smoothInto(f, fixed)
		f.blur(1)
		res[c] = f
	}
	return res, n > 60
}

// grain is the fine texture of the skin, mirrored into the places that are not
// known at the first known skin below them.
func (d *inked) grain(known []bool) []float32 {
	const N = drawnSide
	l, out := make([]float32, N*N), make([]float32, N*N)
	for i := range l {
		l[i] = float32(luma([3]float64{float64(d.look[0][i]), float64(d.look[1][i]), float64(d.look[2][i])}))
	}
	soft := gauss(l, N, 4)
	for x := range N {
		low := N
		for y := N - 1; y >= 0; y-- {
			i := y*N + x
			if known[i] {
				low = y
				continue
			}
			if j := (2*low-y)*N + x; low < N && 2*low-y < N && known[j] {
				if g := l[j] - soft[j]; abs32(g) < 10 { // more is a line
					out[i] = g
				}
			}
		}
	}
	return out
}

// edge finds the line of the upper lid, its lashes, and where it lies when the
// eye is shut.
func (d *inked) edge() {
	const (
		N = drawnSide
		n = drawnLine
	)
	w := d.wide
	upper, lower := d.sides()
	d.open = calmLine(evenly(upper, n), 7)
	low := calmLine(evenly(lower, n), 7)
	first, last := d.open[0], d.open[n-1]
	// the lashes have the darkest color right above it
	type spot struct {
		l float64
		i int
	}
	var near []spot
	for i := range d.in {
		x, y := float64(i%N)+0.5, float64(i/N)+0.5
		if d.far[i] > 1 && float64(d.far[i]) < 0.14*w && d.hair[i] < 0.3 && y < heightAt(d.open, x)+2 {
			near = append(near, spot{luma([3]float64{float64(d.look[0][i]), float64(d.look[1][i]), float64(d.look[2][i])}), i})
		}
	}
	sort.Slice(near, func(a, b int) bool { return near[a].l < near[b].l })
	near = near[:len(near)/8+min(1, len(near))]
	for c := range 3 {
		var l []float64
		for _, s := range near {
			l = append(l, float64(d.look[c][s.i]))
		}
		d.lash[c] = d.skin[c] * 0.3
		if len(l) > 0 {
			d.lash[c] = middleOf(l, 0.5)
		}
	}
	d.ink, d.over = make([]float32, N*N), make([]float32, N*N)
	at, away := make([]int, N*N), make([]float64, N*N)
	above := make([]bool, N*N)
	deep := make([][]float64, n) // ink by distance, for every place on the line
	const ring = 2.0
	rings := int(0.45 * w / ring)
	count := make([][]float64, n)
	for i := range deep {
		deep[i], count[i] = make([]float64, rings), make([]float64, rings)
	}
	for i := range d.in {
		if d.in[i] || d.where[i] <= 0 {
			continue
		}
		var dot, long float64
		for c := range 3 {
			g := d.lash[c] - float64(d.clean[c][i])
			dot += (float64(d.look[c][i]) - float64(d.clean[c][i])) * g
			long += g * g
		}
		d.ink[i] = float32(min(max(dot/max(long, 200), 0), 1))
		x, y := float64(i%N)+0.5, float64(i/N)+0.5
		best := math.Inf(1)
		for j, p := range d.open {
			if v := (p[0]-x)*(p[0]-x) + (p[1]-y)*(p[1]-y); v < best {
				best, at[i] = v, j
			}
		}
		away[i] = math.Sqrt(best)
		switch {
		case x < first[0]+2:
			above[i] = y < first[1]+0.1*w
		case x > last[0]-2:
			above[i] = y < last[1]+0.1*w
		default:
			above[i] = y < (heightAt(d.open, x)+heightAt(low, x))/2
		}
		if r := int(away[i] / ring); above[i] && r < rings {
			for j := max(0, at[i]-2); j <= min(n-1, at[i]+2); j++ {
				deep[j][r] += float64(d.ink[i])
				count[j][r]++
			}
		}
	}
	from, to := make([]float64, n), make([]float64, n)
	for j := range n {
		seen := false
		for r := range rings {
			if count[j][r] == 0 {
				continue
			}
			v := float64(r) * ring
			if deep[j][r]/count[j][r] > 0.45 {
				if !seen {
					from[j], seen = v, true
				}
				to[j] = v + ring
			} else if seen && v > to[j]+0.03*w || v > 0.13*w {
				break
			}
		}
	}
	even := func(l []float64) []float64 {
		out := make([]float64, n)
		for j := range out {
			out[j] = middleOf(append([]float64(nil), l[max(0, j-6):min(n, j+7)]...), 0.5)
		}
		for range 3 {
			out = calmed(out, 6)
		}
		return out
	}
	from, to = even(from), even(to)
	usual := middleOf(append([]float64(nil), to...), 0.5) // more is a shadow that hangs on the line
	for j := range to {
		to[j] = min(to[j], 2*usual+0.02*w)
	}
	d.thick = make([]float64, n)
	moved := make([]Point, n)
	for j, p := range d.open {
		d.thick[j] = min(max(to[j]-from[j], 0.015*w), 0.13*w)
		a, b := d.open[max(0, j-1)], d.open[min(n-1, j+1)]
		l := max(math.Hypot(b[0]-a[0], b[1]-a[1]), 1e-6)
		moved[j] = Point{p[0] + from[j]*(b[1]-a[1])/l, p[1] - from[j]*(b[0]-a[0])/l}
	}
	d.open = calmLine(moved, 5)
	for i, a := range d.ink {
		if a > 0 && above[i] {
			end := float64(min(at[i], n-1-at[i])) / (n - 1)
			reach := max(to[at[i]]+0.02*w, 0.12*w*(1-ease(0, 0.12, end)))
			d.over[i] = float32(ease(1, 1.7, away[i]/reach))
		}
	}
	// single lashes are short dark runs right over the line
	run := 0
	for j := range n + 1 {
		hit := false
		if j < n {
			if r := int((to[j] + 0.05*w) / ring); r < rings && count[j][r] > 0 {
				hit = deep[j][r]/count[j][r] > 0.38
			}
		}
		if hit {
			run++
			continue
		}
		if run > 0 && run < n*14/100 {
			d.runs++
		}
		run = 0
	}
	d.rest(low)
}

// rest is the line of the shut eye: near the lower lid, a little bowed, and a
// bit longer on the outside.
func (d *inked) rest(low []Point) {
	w := d.wide
	n := len(d.open)
	first, last := d.open[0], d.open[n-1]
	from, to := first[0], last[0]
	if d.outer {
		to += 0.05 * w
	} else {
		from -= 0.05 * w
	}
	mid := (from + to) / 2
	top := heightAt(d.open, mid)
	_, y0, _, y1 := span(d.ring)
	level := top + 0.86*(heightAt(low, mid)-top)
	tilt := 0.7 * min(max(last[1]-first[1], -0.22*w), 0.22*w)
	bow := min(0.11*w, 0.35*(y1-y0))
	d.shut = make([]Point, n)
	for i, p := range d.open {
		m := d.along(i)
		m = 0.5*m + 0.5*(p[0]-first[0])/max(last[0]-first[0], 1)
		d.shut[i] = Point{from + (to-from)*m, level + tilt*(m-0.5) - bow*(2*m-1)*(2*m-1)}
	}
}

func (d *inked) along(i int) float64 { return float64(i) / float64(len(d.open)-1) }

// line is the edge of the lid when the eye is shut to the part k.
func (d *inked) line(k float64) []Point {
	c := make([]Point, len(d.open))
	for i, p := range d.open {
		c[i] = Point{p[0] + k*(d.shut[i][0]-p[0]), p[1] + k*(d.shut[i][1]-p[1])}
	}
	return c
}

// sides splits the ring at its left and right end.
func (d *inked) sides() (upper, lower []Point) {
	r := evenly(append(append([]Point(nil), d.ring...), d.ring[0]), 400)
	r = r[:len(r)-1]
	a, b := 0, 0
	for i, p := range r {
		if p[0] < r[a][0] {
			a = i
		}
		if p[0] > r[b][0] {
			b = i
		}
	}
	walk := func(from, to int) (l []Point) {
		for i := from; ; i = (i + 1) % len(r) {
			if l = append(l, r[i]); i == to {
				return l
			}
		}
	}
	mean := func(l []Point) (s float64) {
		for _, p := range l {
			s += p[1] / float64(len(l))
		}
		return s
	}
	one, two := walk(a, b), walk(b, a)
	for i, j := 0, len(two)-1; i < j; i, j = i+1, j-1 {
		two[i], two[j] = two[j], two[i]
	}
	if mean(one) < mean(two) {
		return one, two
	}
	return two, one
}

// frame draws the eye shut to the part k; lashes tells whether single ones
// grow from the line.
func (d *inked) frame(k float64, lashes bool) [3][]float32 {
	const N = drawnSide
	w, n := d.wide, len(d.open)
	c := d.line(k)
	lid := gauss(stroke(append(append([]Point{{-9, c[0][1]}}, c...), Point{N, c[n-1][1]}, Point{N, -9}, Point{-9, -9})), N, 1)
	below := float32(ease(0.72, 1, k)) // what is left under the line
	fade := float32(1 - ease(0.05, 0.6, k))
	x := func(i int) float64 { // from the nose outwards
		if d.outer {
			return d.along(i)
		}
		return 1 - d.along(i)
	}
	// the lid's edge
	middle := append([]float64(nil), d.thick[n/5:n-n/5]...)
	usual := min(max(middleOf(middle, 0.6), 0.028*w), 0.075*w)
	now := ease(0.1, 0.85, k)
	full := make([]float64, n)
	for i := range full {
		end := min(d.along(i), 1-d.along(i))
		shut := usual * (0.18 + 0.82*ease(0, 0.55, x(i))) * math.Pow(1-ease(0.86, 1, x(i)), 0.7)
		full[i] = now*shut + (1-now)*d.thick[i]*math.Pow(min(1, 9*end), 0.6)
	}
	at := func(v float64) int { // the place v of the way out
		if d.outer {
			return int(v * float64(n-1))
		}
		return int((1 - v) * float64(n-1))
	}
	out := 1.0
	if !d.outer {
		out = -1
	}
	shapes := [][]Point{ribbon(c, full, 0.25)}
	i, end := at(0.86), c[at(1)]
	shapes = append(shapes, tip(Point{c[i][0], c[i][1] - 0.4*full[i]}, Point{end[0] + out*0.1*w, end[1]}, 1.15*full[i], w))
	if grown := ease(0.3, 0.9, k); lashes && grown > 0 {
		i, j := at(0.74), at(0.58)
		shapes = append(shapes,
			tip(c[i], Point{c[i][0] + out*0.12*w*grown, c[i][1] + 0.07*w*grown}, 0.75*usual, w),
			tip(c[j], Point{c[j][0] + out*0.08*w*grown, c[j][1] + 0.06*w*grown}, 0.6*usual, w))
	}
	edge := make([]float32, N*N)
	for _, s := range shapes {
		for i, v := range stroke(s) {
			edge[i] = max(edge[i], v)
		}
	}
	reach := gauss(ones(within(flags(edge), 2, N)), N, 1.5)
	edge = gauss(edge, N, d.soft)
	// a faint fold over it
	fold, thin := make([]Point, n), make([]float64, n)
	for i, p := range c {
		m := d.along(i)
		fold[i] = Point{(c[0][0]+c[n-1][0])/2 + 0.86*(p[0]-(c[0][0]+c[n-1][0])/2), p[1] - 0.17*w*(0.55+0.45*math.Sin(math.Pi*math.Pow(x(i), 0.8)))}
		thin[i] = 0.012 * w * math.Pow(math.Sin(math.Pi*m), 0.7)
	}
	crease := gauss(stroke(ribbon(fold, thin, 1)), N, d.soft)
	line := float32(0.34 * ease(0.5, 1, k))

	var res [3][]float32
	for ch := range res {
		res[ch] = make([]float32, N*N)
		copy(res[ch], d.look[ch])
	}
	shade := [3]float64{0.12, 0.16, 0.184}
	deep := ease(0, 0.4, k)
	for y := range N {
		for px := range N {
			i := y*N + px
			z := max(d.where[i], reach[i]*d.bald(i))
			if z <= 0 {
				continue
			}
			X, Y := float64(px)+0.5, float64(y)+0.5
			// the lid is round: a little shade over its edge
			dim := 0.0
			if up := heightAt(c, X) - Y; up > 0 && up < 0.5*w {
				dim = deep * math.Exp(-up/(0.07*w)) * ease(c[0][0]-0.05*w, c[0][0]+0.15*w, X) * (1 - ease(c[n-1][0]-0.15*w, c[n-1][0]+0.05*w, X))
			}
			cover := max(d.beside(i, k, lid[i]), below)
			for ch := range 3 {
				o, p := d.look[ch][i], d.clean[ch][i]
				v := o + (p-o)*cover
				v += d.over[i] * fade * d.ink[i] * (o - p) * cover
				v *= float32(1 - shade[ch]*dim)
				v += (0.6*float32(d.lash[ch]) + 0.4*p - v) * crease[i] * line
				v += (float32(d.lash[ch]) - v) * edge[i]
				res[ch][i] = o + (min(max(v, 0), 255)-o)*z
			}
		}
	}
	return res
}

// beside is how far the lid covers a place: on it, wholly; beside the eye there
// is no lid, and the ends of the lashes leave their place bit by bit.
func (d *inked) beside(i int, k float64, lid float32) float32 {
	x := float64(i%drawnSide) + 0.5
	out := max(d.open[0][0]-x, x-d.open[len(d.open)-1][0])
	if d.in[i] || out <= 0 {
		return lid
	}
	t := float32(ease(0, 0.12*d.wide, out))
	return lid*(1-t) + float32(ease(-0.05, 0.5, k))*t
}

// lid cuts the frames of a blink out for the engine. The way from each to the
// next is known: the lid's edge moves, the rest stays.
func (d *inked) lid(lashes bool, W, H float64) *Lid {
	const N = drawnSide
	back := shutPlace(d.put).inverse()
	// the box around all that changes
	c := d.line(1)
	x0, y0, x1, y1 := float64(N), float64(N), 0.0, 0.0
	for i, v := range d.where {
		if v > 0.004 {
			x, y := float64(i%N), float64(i/N)
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	x0, x1 = min(x0, c[0][0]-0.14*d.wide)-6, max(x1, c[len(c)-1][0]+0.14*d.wide)+6
	_, _, _, low := span(c)
	y0, y1 = y0-6, max(y1, low+0.1*d.wide)+6
	bx0, by0, bx1, by1 := math.Inf(1), math.Inf(1), 0.0, 0.0
	for _, p := range []Point{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}} {
		x, y := back.at(p[0], p[1])
		bx0, by0, bx1, by1 = min(bx0, x), min(by0, y), max(bx1, x), max(by1, y)
	}
	bx0, by0, bx1, by1 = max(0, bx0), max(0, by0), min(W, bx1), min(H, by1)
	l := &Lid{Outline: d.from, Lash: "#000000", Box: Box{bx0 / W, by0 / H, bx1 / W, by1 / H}}
	full := math.Hypot(d.put[0], d.put[1])
	k := min(full, 1.5, 440/(bx1-bx0)) // more than the picture has would only flicker when drawn small
	tw, th := max(8, int((bx1-bx0)*k)), max(8, int((by1-by0)*k))
	from := make([]Point, tw*th) // where each pixel lies in the look
	for i := range from {
		X, Y := bx0+(float64(i%tw)+0.5)/float64(tw)*(bx1-bx0), by0+(float64(i/tw)+0.5)/float64(th)*(by1-by0)
		u, v := shutPlace(d.put).at(X, Y)
		from[i] = Point{u / N, v / N}
	}
	take := func(a []float32) []float32 {
		if full > 1.3*k {
			a = gauss(a, N, 0.42*full/k)
		}
		m := &Mask{W: N, H: N, A: a}
		out := make([]float32, tw*th)
		for i, p := range from {
			if p[0] >= 0 && p[1] >= 0 && p[0] < 1 && p[1] < 1 {
				out[i] = m.At(p[0], p[1])
			}
		}
		return out
	}
	mask := make([]float32, N*N)
	for s := 1; s <= drawnSteps; s++ {
		f := d.frame(float64(s)/drawnSteps, lashes)
		for i := range mask {
			for ch := range 3 {
				if abs32(f[ch][i]-d.look[ch][i]) > 1.5 {
					mask[i] = 1
				}
			}
		}
		var t [3][]float32
		for ch := range t {
			t[ch] = take(f[ch])
		}
		p := image.NewRGBA(image.Rect(0, 0, tw, th))
		for i := range from {
			p.SetRGBA(i%tw, i/tw, color.RGBA{uint8(t[0][i] + 0.5), uint8(t[1][i] + 0.5), uint8(t[2][i] + 0.5), 255})
		}
		l.Steps = append(l.Steps, p)
		l.Ways = append(l.Ways, d.way(float64(s-1)/drawnSteps, float64(s)/drawnSteps, from, tw, th, [2]float64{(bx1 - bx0), (by1 - by0)}))
	}
	soft := &Mask{W: N, H: N, A: mask}
	soft.grow(3)
	l.Mask = &Mask{W: tw, H: th, A: take(gauss(soft.A, N, 1.5))}
	for i := range from { // nothing may show at the edge of the tile
		e := min(i%tw, tw-1-i%tw, i/tw, th-1-i/tw)
		l.Mask.A[i] *= min(float32(e)/4, 1)
	}
	return l
}

// way is how the lid's edge gets from the part a to the part b.
func (d *inked) way(a, b float64, from []Point, tw, th int, size [2]float64) *flow {
	const N = drawnSide
	f := &flow{tw, th, make([]float32, tw*th), make([]float32, tw*th)}
	half := d.line((a + b) / 2)
	n := len(half)
	ca, cb := d.line(a), d.line(b)
	scale := math.Hypot(d.put[0], d.put[1])
	cos, sin := d.put[0]/scale, d.put[1]/scale
	w := d.wide
	for i, p := range from {
		x, y := p[0]*N, p[1]*N
		if x < half[0][0]-0.3*w || x > half[n-1][0]+0.3*w {
			continue
		}
		j := sort.Search(n-1, func(j int) bool { return half[j][0] >= x })
		dx, dy := cb[j][0]-ca[j][0], cb[j][1]-ca[j][1]
		v := heightAt(half, x) - y // above the edge
		long := 0.2 * w
		if v < 0 {
			long = 0.05 * w
		}
		g := math.Exp(-v * v / long / long)
		if x < half[0][0] {
			g *= math.Exp(-(half[0][0] - x) / (0.1 * w))
		} else if x > half[n-1][0] {
			g *= math.Exp(-(x - half[n-1][0]) / (0.1 * w))
		}
		dx, dy = dx*g/scale, dy*g/scale
		f.x[i] = float32((dx*cos - dy*sin) / size[0] * float64(tw))
		f.y[i] = float32((dx*sin + dy*cos) / size[1] * float64(th))
	}
	return f
}

// ---- shapes ----

// stroke fills a shape, with smooth edges.
func stroke(shape []Point) []float32 {
	const N = drawnSide
	r := vector.NewRasterizer(N, N)
	r.DrawOp = draw.Src
	for i, p := range shape {
		x, y := float32(min(max(p[0], 0), N)), float32(min(max(p[1], 0), N))
		if i == 0 {
			r.MoveTo(x, y)
		} else {
			r.LineTo(x, y)
		}
	}
	r.ClosePath()
	m := image.NewAlpha(image.Rect(0, 0, N, N))
	r.Draw(m, m.Rect, image.Opaque, image.Point{})
	out := make([]float32, N*N)
	for i, v := range m.Pix {
		out[i] = float32(v) / 255
	}
	return out
}

// ribbon is a line as thick as thick on its upper side, and a part of that on
// the lower one.
func ribbon(line []Point, thick []float64, lower float64) []Point {
	n := len(line)
	up, down := make([]Point, n), make([]Point, n)
	for i, p := range line {
		a, b := line[max(0, i-1)], line[min(n-1, i+1)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		l := max(math.Hypot(dx, dy), 1e-6)
		dx, dy = dx/l, dy/l
		up[i] = Point{p[0] + dy*thick[i], p[1] - dx*thick[i]}
		down[n-1-i] = Point{p[0] - dy*thick[i]*lower, p[1] + dx*thick[i]*lower}
	}
	return append(up, down...)
}

// tip is a single lash that starts thick at a and ends in a point at b.
func tip(a, b Point, thick, w float64) []Point {
	const n = 24
	mid := Point{(a[0] + b[0]) / 2, (a[1]+b[1])/2 + 0.018*w}
	line, wide := make([]Point, n), make([]float64, n)
	for i := range line {
		t := float64(i) / (n - 1)
		for c := range 2 {
			line[i][c] = (1-t)*(1-t)*a[c] + 2*t*(1-t)*mid[c] + t*t*b[c]
		}
		wide[i] = thick / 2 * math.Pow(1-t, 0.8)
	}
	return ribbon(line, wide, 1)
}

// evenly puts n points along a line.
func evenly(line []Point, n int) []Point {
	long := make([]float64, len(line))
	for i := 1; i < len(line); i++ {
		long[i] = long[i-1] + math.Hypot(line[i][0]-line[i-1][0], line[i][1]-line[i-1][1])
	}
	out, j := make([]Point, n), 1
	for i := range out {
		t := long[len(long)-1] * float64(i) / float64(n-1)
		for j < len(line)-1 && long[j] < t {
			j++
		}
		f := (t - long[j-1]) / max(long[j]-long[j-1], 1e-9)
		out[i] = Point{line[j-1][0] + f*(line[j][0]-line[j-1][0]), line[j-1][1] + f*(line[j][1]-line[j-1][1])}
	}
	return out
}

// calmLine smooths a line and keeps its ends.
func calmLine(line []Point, s int) []Point {
	n := len(line)
	at := func(i, c int) float64 {
		if i < 0 {
			return 2*line[0][c] - line[-i][c]
		} else if i >= n {
			return 2*line[n-1][c] - line[2*n-2-i][c]
		}
		return line[i][c]
	}
	out := make([]Point, n)
	for i := range out {
		sum := 0.0
		for j := -3 * s; j <= 3*s; j++ {
			g := math.Exp(-float64(j*j) / float64(2*s*s))
			sum += g
			out[i][0] += g * at(i+j, 0)
			out[i][1] += g * at(i+j, 1)
		}
		out[i][0], out[i][1] = out[i][0]/sum, out[i][1]/sum
	}
	return out
}

func calmed(l []float64, r int) []float64 {
	out := make([]float64, len(l))
	for i := range l {
		a, b := max(0, i-r), min(len(l), i+r+1)
		for _, v := range l[a:b] {
			out[i] += v / float64(b-a)
		}
	}
	return out
}

// heightAt is the y of a line that runs from left to right.
func heightAt(line []Point, x float64) float64 {
	n := len(line)
	if x <= line[0][0] {
		return line[0][1]
	}
	j := sort.Search(n, func(j int) bool { return line[j][0] >= x })
	if j == n {
		return line[n-1][1]
	}
	a, b := line[j-1], line[j]
	return a[1] + (b[1]-a[1])*min(max((x-a[0])/max(b[0]-a[0], 1e-9), 0), 1)
}

// ---- fields of w by w pixels ----

func ones(b []bool) []float32 {
	out := make([]float32, len(b))
	for i, v := range b {
		if v {
			out[i] = 1
		}
	}
	return out
}

func flags(a []float32) []bool {
	out := make([]bool, len(a))
	for i, v := range a {
		out[i] = v > 0.02
	}
	return out
}

func flip(b []bool) []bool {
	out := make([]bool, len(b))
	for i, v := range b {
		out[i] = !v
	}
	return out
}

// within is all that lies up to r from the places in b.
func within(b []bool, r float32, w int) []bool {
	out := make([]bool, len(b))
	for i, v := range distances(b, w) {
		out[i] = v <= r
	}
	return out
}

// shrunk is all of b that lies deeper than r in it.
func shrunk(b []bool, r float32, w int) []bool { return flip(within(flip(b), r, w)) }

// distances measures from every place to the nearest one in b (Felzenszwalb
// and Huttenlocher).
func distances(b []bool, w int) []float32 {
	const far = 1e9
	h := len(b) / w
	d := make([]float64, len(b))
	for i, v := range b {
		if !v {
			d[i] = far
		}
	}
	pass := func(n int, at func(i int) int) {
		f, v, z := make([]float64, n), make([]int, n), make([]float64, n+1)
		for i := range f {
			f[i] = d[at(i)]
		}
		k := 0
		z[0], z[1] = -far, far
		for q := 1; q < n; q++ {
			s := ((f[q] + float64(q*q)) - (f[v[k]] + float64(v[k]*v[k]))) / float64(2*q-2*v[k])
			for k > 0 && s <= z[k] {
				k--
				s = ((f[q] + float64(q*q)) - (f[v[k]] + float64(v[k]*v[k]))) / float64(2*q-2*v[k])
			}
			if s <= z[k] {
				v[0] = q
				continue
			}
			k++
			v[k], z[k], z[k+1] = q, s, far
		}
		k = 0
		for q := range n {
			for z[k+1] < float64(q) {
				k++
			}
			d[at(q)] = float64((q-v[k])*(q-v[k])) + f[v[k]]
		}
	}
	for x := range w {
		pass(h, func(i int) int { return i*w + x })
	}
	for y := range h {
		pass(w, func(i int) int { return y*w + i })
	}
	out := make([]float32, len(b))
	for i, v := range d {
		out[i] = float32(math.Sqrt(v))
	}
	return out
}

// touching keeps the parts of b that hang together with a place in seed.
func touching(b, seed []bool, w int) []bool {
	out := make([]bool, len(b))
	var todo []int
	for i, v := range seed {
		if v {
			out[i], todo = true, append(todo, i)
		}
	}
	for len(todo) > 0 {
		i := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for _, j := range [4]int{i - w, i + w, i - 1, i + 1} {
			if j < 0 || j >= len(b) || (j == i-1 && i%w == 0) || (j == i+1 && j%w == 0) || out[j] || !b[j] {
				continue
			}
			out[j], todo = true, append(todo, j)
		}
	}
	return out
}

// gauss blurs a field.
func gauss(a []float32, w int, s float64) []float32 {
	r := int(math.Ceil(2.6 * s))
	k := make([]float32, 2*r+1)
	sum := float32(0)
	for i := range k {
		k[i] = float32(math.Exp(-float64((i-r)*(i-r)) / (2 * s * s)))
		sum += k[i]
	}
	for i := range k {
		k[i] /= sum
	}
	h := len(a) / w
	mid, out := make([]float32, len(a)), make([]float32, len(a))
	for y := range h {
		row := a[y*w : (y+1)*w]
		for x := range w {
			v := float32(0)
			for i, g := range k {
				v += g * row[min(max(x+i-r, 0), w-1)]
			}
			mid[y*w+x] = v
		}
	}
	for y := range h {
		for i, g := range k {
			row := mid[min(max(y+i-r, 0), h-1)*w:][:w]
			to := out[y*w:][:w]
			for x, v := range row {
				to[x] += g * v
			}
		}
	}
	return out
}

func abs32(v float32) float32 { return max(v, -v) }

func ease(a, b, x float64) float64 {
	t := min(max((x-a)/(b-a), 0), 1)
	return t * t * (3 - 2*t)
}
