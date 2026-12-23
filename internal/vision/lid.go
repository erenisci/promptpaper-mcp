package vision

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"

	"golang.org/x/image/draw"
)

// Lid is what an eye looks like when it is shut: the skin or fur that takes
// its place, painted from what is around it, and where it covers the eye.
// The engine slides the lashes over it.
type Lid struct {
	Box  Box
	Skin *image.RGBA // the place Box with the eye gone
	Mask *Mask       // which part of it was the eye
	Lash string      // color of the lashes
	// Thick is how thick the lash line is, as a part of the eye's width.
	Thick float64
	// Outline is the opening, corrected where the first one missed a part.
	Outline []Point
}

// Image puts the skin and the mask side by side, as the engine reads them.
func (l *Lid) Image() image.Image {
	w, h := l.Skin.Rect.Dx(), l.Skin.Rect.Dy()
	out := image.NewRGBA(image.Rect(0, 0, 2*w, h))
	draw.Draw(out, l.Skin.Rect, l.Skin, image.Point{}, draw.Src)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8(min(max(l.Mask.A[y*w+x], 0), 1)*255 + 0.5)
			out.SetRGBA(w+x, y, color.RGBA{v, v, v, 255})
		}
	}
	return out
}

// Lid makes the closed lid of an eye with this outline. Skin is mixed from
// the skin around the eye; fur, which has a pattern, is painted by a model.
// keep, if given, tells which places it must not cover, such as the brow;
// sure means the outline was confirmed and needs no completing.
func (e *Engine) Lid(img *image.RGBA, outline []Point, fur, sure bool, keep func(p Point) bool) (*Lid, error) {
	W, H := float64(img.Rect.Dx()), float64(img.Rect.Dy())
	x0, y0, x1, y1 := span(outline)
	const side = 512
	half := 1.5 * (x1 - x0) * W
	cx, cy := (x0+x1)/2*W, (y0+y1)/2*H
	r := image.Rect(int(cx-half), int(cy-half), int(cx+half), int(cy+half))
	k := side / float64(r.Dx())
	ring := make([]Point, len(outline))
	for i, p := range outline {
		ring[i] = Point{(p[0]*W - float64(r.Min.X)) * k, (p[1]*H - float64(r.Min.Y)) * k}
	}
	place := func(x, y float64) Point { return Point{(float64(r.Min.X) + x/k) / W, (float64(r.Min.Y) + y/k) / H} }
	free := &Mask{W: side, H: side, A: make([]float32, side*side)}
	for i := range free.A {
		if keep == nil || !keep(place(float64(i%side)+0.5, float64(i/side)+0.5)) {
			free.A[i] = 1
		}
	}
	c := newCloseEye(scaled(img, r, side, side), ring, free)
	l := &Lid{Outline: outline}
	if !fur && !sure {
		l.Outline = nil
		full := c.complete()
		c = newCloseEye(c.look, full, free)
		for _, p := range full {
			l.Outline = append(l.Outline, place(p[0], p[1]))
		}
		l.Outline = simplify(l.Outline, (x1-x0)*0.006, 28)
	}
	mask := c.whole()
	l.Lash, l.Thick = c.lashes(mask)
	skin := c.mix(mask)
	if !fur && c.halo(mask, skin) {
		skin = c.mix(mask)
	}
	if fur {
		var err error
		if skin, err = e.paint(c.look, mask.A); err != nil {
			return nil, err
		}
	}
	mask.blur(5)
	mask.blur(5)
	// not even the soft edge may lie on the brow
	free.shrink(2)
	free.blur(1)
	for i, v := range free.A {
		mask.A[i] = min(mask.A[i], v)
	}
	bb, _ := bounds(mask, 0.004)
	const pad = 6
	at := image.Rect(int(bb[0]*side)-pad, int(bb[1]*side)-pad, int(bb[2]*side)+pad, int(bb[3]*side)+pad).Intersect(image.Rect(0, 0, side, side))
	l.Skin = image.NewRGBA(image.Rect(0, 0, at.Dx(), at.Dy()))
	l.Mask = &Mask{W: at.Dx(), H: at.Dy(), A: make([]float32, at.Dx()*at.Dy())}
	draw.Draw(l.Skin, l.Skin.Rect, skin, at.Min, draw.Src)
	for y := 0; y < at.Dy(); y++ {
		copy(l.Mask.A[y*at.Dx():(y+1)*at.Dx()], mask.A[(y+at.Min.Y)*side+at.Min.X:])
	}
	a, b := place(float64(at.Min.X), float64(at.Min.Y)), place(float64(at.Max.X), float64(at.Max.Y))
	l.Box = Box{a[0], a[1], b[0], b[1]}
	return l, nil
}

// closeEye is a close look at one eye: 512 pixels square, the eye a third of
// it wide.
type closeEye struct {
	look *image.RGBA
	ring []Point
	base *Mask // inside the outline
	free *Mask // where the lid may be: not on the brow
	hw   float64
	skin [3]float64
	far  float64 // from here on a color is not skin
	dark float64 // brightness of the lashes
}

func newCloseEye(look *image.RGBA, ring []Point, free *Mask) *closeEye {
	w, h := look.Rect.Dx(), look.Rect.Dy()
	x0, _, x1, _ := span(ring)
	c := &closeEye{look: look, ring: ring, free: free, hw: (x1 - x0) / 2, base: &Mask{W: w, H: h, A: make([]float32, w*h)}}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if contains(ring, float64(x)+0.5, float64(y)+0.5) {
				c.base.A[y*w+x] = 1
			}
		}
	}
	// the skin's color, from under the eye
	var under [3][]float64
	for x := int(x0 + 0.25*(x1-x0)); x < int(x1-0.25*(x1-x0)); x += 2 {
		low := h - 1
		for low >= 0 && c.base.A[low*w+x] == 0 {
			low--
		}
		for d := 0.2; low >= 0 && d < 0.55; d += 0.05 {
			q := c.at(x, low+int(d*c.hw))
			for i := range under {
				under[i] = append(under[i], q[i])
			}
		}
	}
	for i, l := range under {
		c.skin[i] = middleOf(append([]float64(nil), l...), 0.5)
	}
	c.plain(&under)
	c.far = 0.55 * max(c.skin[0], c.skin[1], c.skin[2], 24)
	// even skin tells more: in flat drawings the white of the eye is close to
	// pale skin
	var off []float64
	for i := range under[0] {
		off = append(off, c.distance([3]float64{under[0][i], under[1][i], under[2][i]}))
	}
	c.far = min(c.far, 45+3*middleOf(off, 0.6))
	var lum []float64
	for i, v := range c.base.A {
		if v > 0 {
			lum = append(lum, luma(c.at(i%w, i/w)))
		}
	}
	c.dark = min(middleOf(lum, 0.1), 0.6*luma(c.skin))
	return c
}

// plain replaces the color under the eye by the one most of the cheek has, if
// that is another one: a drawn blush right below the eye is not the skin.
func (c *closeEye) plain(under *[3][]float64) {
	x0, _, x1, y1 := span(c.ring)
	var cheek [][3]float64
	for y := y1 + 0.1*c.hw; y < y1+1.1*c.hw; y += 4 {
		for x := x0 - 0.4*c.hw; x < x1+0.4*c.hw; x += 4 {
			if int(x) >= 0 && int(y) < c.base.H && int(x) < c.base.W {
				cheek = append(cheek, c.at(int(x), int(y)))
			}
		}
	}
	near := func(q [3]float64) (n int) {
		for _, p := range cheek {
			if math.Abs(p[0]-q[0])+math.Abs(p[1]-q[1])+math.Abs(p[2]-q[2]) < 18 {
				n++
			}
		}
		return n
	}
	best, most := c.skin, 0
	for i := 0; i < len(cheek); i += 5 {
		if n := near(cheek[i]); n > most {
			best, most = cheek[i], n
		}
	}
	// even color, clearly more of it, and a skin's step away: not hair
	if most < len(cheek)/3 || 2*most < 3*near(c.skin) || c.distance(best) > 0.5*max(c.skin[0], c.skin[1], c.skin[2]) {
		return
	}
	*under = [3][]float64{}
	for _, p := range cheek {
		if math.Abs(p[0]-best[0])+math.Abs(p[1]-best[1])+math.Abs(p[2]-best[2]) < 18 {
			for i := range under {
				under[i] = append(under[i], p[i])
			}
		}
	}
	for i, l := range under {
		c.skin[i] = middleOf(append([]float64(nil), l...), 0.5)
	}
}

func middleOf(l []float64, part float64) float64 {
	if len(l) == 0 {
		return 0
	}
	sort.Float64s(l)
	return l[int(part*float64(len(l)-1))]
}

func luma(c [3]float64) float64 { return 0.3*c[0] + 0.6*c[1] + 0.1*c[2] }

func (c *closeEye) at(x, y int) [3]float64 {
	w, h := c.look.Rect.Dx(), c.look.Rect.Dy()
	p := c.look.Pix[min(max(y, 0), h-1)*c.look.Stride+min(max(x, 0), w-1)*4:]
	return [3]float64{float64(p[0]), float64(p[1]), float64(p[2])}
}

// distance of a color from the skin
func (c *closeEye) distance(q [3]float64) float64 {
	return math.Abs(q[0]-c.skin[0]) + math.Abs(q[1]-c.skin[1]) + math.Abs(q[2]-c.skin[2])
}

// reach grows the outline over neighbours that pass, no farther than the
// given parts of half the eye's width.
func (c *closeEye) reach(left, up, right, down float64, pass func(q [3]float64) bool) *Mask {
	w, h := c.base.W, c.base.H
	// the room is an ellipse, so where it ends in hair or a brow there is no
	// straight cut
	x0, y0, x1, y1 := span(c.ring)
	cx, cy := (x0+x1+(right-left)*c.hw)/2, (y0+y1+(down-up)*c.hw)/2
	rx, ry := (x1-x0+(left+right)*c.hw)/2, (y1-y0+(up+down)*c.hw)/2
	room := func(x, y int) bool {
		return math.Pow((float64(x)-cx)/rx, 2)+math.Pow((float64(y)-cy)/ry, 2) < 1
	}
	out := &Mask{W: w, H: h, A: append([]float32(nil), c.base.A...)}
	var queue []int
	for i, v := range out.A {
		if v > 0 {
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		i := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		x, y := i%w, i/w
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			a, b := x+d[0], y+d[1]
			if a < 0 || b < 0 || a >= w || b >= h {
				continue
			}
			if j := b*w + a; out.A[j] == 0 && c.free.A[j] > 0 && room(a, b) && pass(c.at(a, b)) {
				out.A[j] = 1
				queue = append(queue, j)
			}
		}
	}
	return out
}

// complete is the outline with the parts of the iris and the white it
// missed: what hangs together with it and is neither skin nor lash.
func (c *closeEye) complete() []Point {
	m := c.reach(0.25, 0.35, 0.25, 0.1, func(q [3]float64) bool {
		return c.distance(q) > c.far && luma(q) > c.dark+0.22*max(luma(c.skin)-c.dark, 20)
	})
	n := max(3, int(0.09*c.hw))
	m.shrink(n)
	m.grow(n)
	for i, v := range c.base.A {
		m.A[i] = max(m.A[i], v)
	}
	ring := hull(m)
	for i := range ring {
		ring[i][0] *= float64(m.W)
		ring[i][1] *= float64(m.H)
	}
	return ring
}

// whole is everything that belongs to the open eye, lashes too, but not the
// brow or the hair that may touch them.
func (c *closeEye) whole() *Mask {
	m := c.reach(0.18, 0.34, 0.18, 0.12, func(q [3]float64) bool { return c.distance(q) > c.far })
	// a bay between the eye and its lashes belongs to the eye
	bay := int(0.12 * c.hw)
	m.grow(max(3, int(0.06*c.hw)) + bay)
	m.shrink(bay)
	// the edge is softened later: leave room for that before the brow
	free := &Mask{W: m.W, H: m.H, A: append([]float32(nil), c.free.A...)}
	free.shrink(8)
	for i, v := range free.A {
		if c.base.A[i] == 0 {
			m.A[i] = min(m.A[i], v)
		}
	}
	return m
}

// lashes measures the dark line over the opening.
func (c *closeEye) lashes(m *Mask) (hex string, thick float64) {
	var list [3][]float64
	limit := c.dark + 0.35*max(luma(c.skin)-c.dark, 10)
	n := 0.0
	x0, _, x1, _ := span(c.ring)
	for x := int(x0 + 0.15*(x1-x0)); x < int(x1-0.15*(x1-x0)); x++ {
		top := 0
		for top < m.H && c.base.A[top*m.W+x] == 0 {
			top++
		}
		for y := max(0, top-int(0.5*c.hw)); y < min(m.H, top+int(0.2*c.hw)); y++ {
			if q := c.at(x, y); m.A[y*m.W+x] > 0 && luma(q) < limit {
				n++
				for i := range list {
					list[i] = append(list[i], q[i])
				}
			}
		}
	}
	q := [3]float64{0.4 * c.skin[0], 0.3 * c.skin[1], 0.3 * c.skin[2]}
	if len(list[0]) > 40 {
		for i := range q {
			q[i] = min(middleOf(list[i], 0.35), 0.75*c.skin[i])
		}
	}
	thick = min(max(n/(0.7*(x1-x0))/(x1-x0)*0.7, 0.04), 0.08)
	return fmt.Sprintf("#%02x%02x%02x", int(q[0]), int(q[1]), int(q[2])), math.Round(thick*1000) / 1000
}

// halo adds the soft fringe of the lashes and the fold to m: what lies right
// beside it and is still off the skin that would take its place. Left out,
// it stays behind as a ring around the closed lid. What is far from skin
// is hair or the wing of the lashes and stays.
func (c *closeEye) halo(m *Mask, skin *image.RGBA) bool {
	const rounds = 5
	off := max(7, 0.09*c.far)
	free := &Mask{W: m.W, H: m.H, A: append([]float32(nil), c.free.A...)}
	free.shrink(8)
	near := max(2, int(0.05*c.hw))
	added := false
	for range rounds {
		wide := &Mask{W: m.W, H: m.H, A: append([]float32(nil), m.A...)}
		wide.grow(near)
		for i, v := range wide.A {
			if v == 0 || m.A[i] > 0 || free.A[i] == 0 {
				continue
			}
			q, p := c.at(i%m.W, i/m.W), skin.Pix[i*4:]
			if d := math.Abs(q[0]-float64(p[0])) + math.Abs(q[1]-float64(p[1])) + math.Abs(q[2]-float64(p[2])); d > off && d < 0.8*c.far {
				m.A[i], added = 1, true
			}
		}
	}
	if c.crumbs(m, skin, free, off) {
		added = true
	}
	// no pinholes and no hairs on the edge
	m.grow(3)
	m.shrink(3)
	return added
}

// crumbs adds the small leftovers around m that hang on nothing: a piece of
// the fold, the tip of a lash. Hair, the brow and the wing of the lashes are
// larger or go on outside.
func (c *closeEye) crumbs(m *Mask, skin *image.RGBA, free *Mask, off float64) bool {
	around := &Mask{W: m.W, H: m.H, A: append([]float32(nil), m.A...)}
	around.grow(int(0.35 * c.hw))
	odd := make([]bool, len(m.A))
	for i, v := range m.A {
		if v == 0 {
			q, p := c.at(i%m.W, i/m.W), skin.Pix[i*4:]
			odd[i] = math.Abs(q[0]-float64(p[0]))+math.Abs(q[1]-float64(p[1]))+math.Abs(q[2]-float64(p[2])) > 1.5*off
		}
	}
	added := false
	most := int(0.07 * c.hw * c.hw)
	for start := range odd {
		if !odd[start] || around.A[start] == 0 {
			continue
		}
		part, inside := []int{start}, true
		odd[start] = false
		for n := 0; n < len(part); n++ {
			x, y := part[n]%m.W, part[n]/m.W
			inside = inside && around.A[part[n]] > 0 && free.A[part[n]] > 0
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				a, b := x+d[0], y+d[1]
				if a < 0 || b < 0 || a >= m.W || b >= m.H {
					continue
				}
				if j := b*m.W + a; odd[j] {
					odd[j] = false
					part = append(part, j)
				}
			}
		}
		if inside && len(part) <= most {
			added = true
			for _, i := range part {
				for b := max(0, i/m.W-3); b <= min(m.H-1, i/m.W+3); b++ {
					for a := max(0, i%m.W-3); a <= min(m.W-1, i%m.W+3); a++ {
						if j := b*m.W + a; free.A[j] > 0 {
							m.A[j] = 1
						}
					}
				}
			}
		}
	}
	return added
}

// mix fills the eye with the skin around it. The color at the edge is the
// face's own color there and runs smoothly across, so the lid has no border;
// the fine grain of the skin below the eye is laid over it.
func (c *closeEye) mix(m *Mask) *image.RGBA {
	const small = 256
	step := m.W / small
	sure := &Mask{W: small, H: small, A: make([]float32, small*small)}
	var known, ch [3]*Mask
	for i := range ch {
		known[i] = &Mask{W: small, H: small, A: make([]float32, small*small)}
		ch[i] = &Mask{W: small, H: small, A: make([]float32, small*small)}
	}
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if i := y*m.W + x; m.A[i] > 0 || c.free.A[i] == 0 {
				continue
			}
			// hair and brows beside the eye give no color; darker skin does
			q := c.at(x, y)
			d := c.distance(q) / (0.6 * c.far)
			like := float32(math.Exp(-d * d))
			k := y/step*small + x/step
			sure.A[k] += like
			for n := range known {
				known[n].A[k] += like * float32(q[n])
			}
		}
	}
	// one stray pixel must not pull a streak across the lid
	sure.blur(3)
	for n := range known {
		known[n].blur(3)
	}
	fixed := make([]bool, small*small)
	least := 0.35 * float32(step*step)
	for i := range fixed {
		x, y := i%small*step, i/small*step
		fixed[i] = sure.A[i] > least && m.A[y*m.W+x] == 0
		for n := range ch {
			ch[n].A[i] = float32(c.skin[n])
			if fixed[i] {
				ch[n].A[i] = known[n].A[i] / sure.A[i]
			}
		}
	}
	for _, f := range ch {
		smoothInto(f, fixed)
	}
	out := image.NewRGBA(c.look.Rect)
	grain := c.grain(m)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			fx, fy := (float64(x)+0.5)/float64(m.W), (float64(y)+0.5)/float64(m.H)
			g := grain(x, y)
			v := func(n int) uint8 { return uint8(min(max(float64(ch[n].At(fx, fy))+g, 0), 255) + 0.5) }
			out.SetRGBA(x, y, color.RGBA{v(0), v(1), v(2), 255})
		}
	}
	return out
}

// smoothInto spreads the fixed values over the rest without a step anywhere
// (Laplace's equation, solved by successive over-relaxation).
func smoothInto(f *Mask, fixed []bool) {
	const over = 1.94
	for round := 0; round < 400; round++ {
		most := float32(0)
		for y := 0; y < f.H; y++ {
			for x := 0; x < f.W; x++ {
				i := y*f.W + x
				if fixed[i] {
					continue
				}
				l, r, u, d := i-1, i+1, i-f.W, i+f.W
				if x == 0 {
					l = r
				} else if x == f.W-1 {
					r = l
				}
				if y == 0 {
					u = d
				} else if y == f.H-1 {
					d = u
				}
				step := over * ((f.A[l]+f.A[r]+f.A[u]+f.A[d])/4 - f.A[i])
				f.A[i] += step
				most = max(most, step, -step)
			}
		}
		if most < 0.02 {
			break
		}
	}
}

// grain returns the fine texture for a place on the lid: brightness that the
// skin right under the eye has on top of its smooth color.
func (c *closeEye) grain(m *Mask) func(x, y int) float64 {
	l := &Mask{W: m.W, H: m.H, A: make([]float32, m.W*m.H)}
	for i := range l.A {
		l.A[i] = float32(luma(c.at(i%m.W, i/m.W)))
	}
	soft := &Mask{W: m.W, H: m.H, A: append([]float32(nil), l.A...)}
	soft.blur(3)
	return func(x, y int) float64 {
		i := y*m.W + x
		if m.A[i] == 0 {
			return 0
		}
		// mirrored at the lower edge of the eye
		low := y
		for low < m.H && m.A[low*m.W+x] > 0 {
			low++
		}
		j := min(2*low-y+6, m.H-1)*m.W + x
		if m.A[j] > 0 || c.distance(c.at(j%m.W, j/m.W)) > 0.5*c.far {
			return 0
		}
		return min(max(float64(l.A[j]-soft.A[j]), -5), 5)
	}
}

// contains reports whether a point lies in a polygon.
func contains(ring []Point, x, y float64) bool {
	in := false
	for i, j := 0, len(ring)-1; i < len(ring); j, i = i, i+1 {
		a, b := ring[i], ring[j]
		if (a[1] > y) != (b[1] > y) && x < (b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

// Share is the part of an area that lies on a thing, 0 to 1.
func Share(area, thing [][]Point) float64 {
	in := func(polys [][]Point, x, y float64) bool {
		for _, p := range polys {
			if contains(p, x, y) {
				return true
			}
		}
		return false
	}
	const n = 80
	all, on := 0, 0
	for j := 0; j < n; j++ {
		for i := 0; i < n; i++ {
			x, y := (float64(i)+0.5)/n, (float64(j)+0.5)/n
			if in(area, x, y) {
				all++
				if in(thing, x, y) {
					on++
				}
			}
		}
	}
	return float64(on) / float64(max(all, 1))
}
