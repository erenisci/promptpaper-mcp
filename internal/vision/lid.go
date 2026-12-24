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
	Mask *Mask       // which part of it was the eye with its lashes
	// Eye is what the lids cover, Lashes where the lashes and the outline
	// are, which the lids carry along.
	Eye, Lashes *Mask
	Lash        string // color of the lashes
	// Thick is how thick the lash line is, as a part of the eye's width.
	Thick float64
	// Outline is the opening, corrected where the first one missed a part.
	Outline []Point
	// Across means that a lock of hair hangs in front of the eye.
	Across bool
	// Steps are pictures of the closing eye, from open to shut, when a model
	// drew it. Then Mask tells where they replace the picture, and the rest
	// is empty.
	Steps []*image.RGBA
	// Ways leads from each picture to the next: from the picture itself to
	// the first step, from there to the second, and so on.
	Ways []*flow
}

// Image puts the skin and the masks side by side, as the engine reads them:
// all of it in red, the lashes in green, the eye in blue. Steps lie in a row,
// the mask at the end, and below each the way that leads to it.
func (l *Lid) Image() image.Image {
	if n := len(l.Steps); n > 0 {
		w, h := l.Mask.W, l.Mask.H
		out := image.NewRGBA(image.Rect(0, 0, (n+1)*w, 2*h))
		for i, s := range l.Steps {
			draw.Draw(out, s.Rect.Add(image.Pt(i*w, 0)), s, image.Point{}, draw.Src)
			draw.Draw(out, s.Rect.Add(image.Pt(i*w, h)), l.Ways[i].picture(w, h), image.Point{}, draw.Src)
		}
		draw.Draw(out, image.Rect(n*w, 0, (n+1)*w, h), l.Mask.Image(), image.Point{}, draw.Src)
		return out
	}
	w, h := l.Skin.Rect.Dx(), l.Skin.Rect.Dy()
	out := image.NewRGBA(image.Rect(0, 0, 2*w, h))
	draw.Draw(out, l.Skin.Rect, l.Skin, image.Point{}, draw.Src)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := func(m *Mask) uint8 { return uint8(min(max(m.A[y*w+x], 0), 1)*255 + 0.5) }
			out.SetRGBA(w+x, y, color.RGBA{v(l.Mask), v(l.Lashes), v(l.Eye), 255})
		}
	}
	return out
}

// Lid makes the closed lid of an eye with this outline. Skin is mixed from
// the skin around the eye; fur, which has a pattern, is painted by a model.
// keep, if given, tells which places it must not cover, such as the brow;
// sure means the outline was confirmed and needs no completing.
// skinned, if given, tells whether a color can be the skin of this face.
func (e *Engine) Lid(img *image.RGBA, outline []Point, fur, sure bool, keep func(p Point) bool, skinned func(c [3]float64) bool) (*Lid, error) {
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
	// the map of the head is coarse, and its steps would show at the lid
	free.blur(3)
	for i, v := range free.A {
		free.A[i] = float32(math.Round(float64(v)))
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
	if skinned != nil && !skinned(c.skin) {
		return nil, errNoSkin
	}
	mask := c.whole(fur)
	lash, hex, thick := c.lashes(mask)
	l.Lash, l.Thick = hex, thick
	skin := c.mix(mask)
	if fur {
		var err error
		// the rim of the eye must be gone too, or its color, often black, runs
		// into the fur
		wide := &Mask{W: side, H: side, A: append([]float32(nil), mask.A...)}
		wide.grow(int(0.22*c.hw) + 2)
		if skin, err = e.paint(c.look, wide.A); err != nil {
			return nil, err
		}
		c.furry(skin, wide)
	}
	if !fur && c.halo(mask, skin) {
		skin = c.mix(mask)
	}
	if !fur && c.shaded(mask) {
		skin = c.mix(mask)
	}
	eye, still := c.parts(mask, skin, lash)
	l.Eye = eye
	if c.wide != nil && !fur {
		l.Outline = nil
		for _, p := range c.wide {
			l.Outline = append(l.Outline, place(p[0], p[1]))
		}
		l.Outline = simplify(l.Outline, (x1-x0)*0.006, 28)
	}
	if !fur {
		l.Across = c.across(mask)
	}
	if !fur {
		still.grow(3)
		for i := range eye.A {
			mask.A[i] = min(mask.A[i], 1-still.A[i])
		}
		// round corners instead of steps
		mask.blur(4)
		for i, v := range eye.A {
			on := v
			if mask.A[i] > 0.5 {
				on = 1
			}
			mask.A[i] = on * c.free.A[i]
		}
		// what does not hang together with the eye stays in its place
		c.pieces(func(i int) bool { return mask.A[i] > 0 }, func(part []int) {
			for _, i := range part {
				if eye.A[i] > 0 {
					return
				}
			}
			for _, i := range part {
				mask.A[i] = 0
			}
		})
		skin = c.mix(mask)
	}
	mask.blur(3)
	mask.blur(3)
	// not even the soft edge may lie on the brow
	free.shrink(2)
	free.blur(1)
	for i, v := range free.A {
		mask.A[i] = min(mask.A[i], v)
	}
	// lashes and outline: everything else, up to a little over the edge of
	// the eye, so that no seam opens between them
	inner := &Mask{W: side, H: side, A: append([]float32(nil), l.Eye.A...)}
	inner.shrink(3)
	l.Lashes = &Mask{W: side, H: side, A: make([]float32, side*side)}
	for i, v := range inner.A {
		l.Lashes.A[i] = min(mask.A[i], 1-v)
	}
	l.Lashes.blur(1)
	l.Eye.blur(1)
	bb, _ := bounds(mask, 0.004)
	const pad = 6
	at := image.Rect(int(bb[0]*side)-pad, int(bb[1]*side)-pad, int(bb[2]*side)+pad, int(bb[3]*side)+pad).Intersect(image.Rect(0, 0, side, side))
	l.Skin = image.NewRGBA(image.Rect(0, 0, at.Dx(), at.Dy()))
	draw.Draw(l.Skin, l.Skin.Rect, skin, at.Min, draw.Src)
	l.Mask, l.Eye, l.Lashes = mask.part(at), l.Eye.part(at), l.Lashes.part(at)
	a, b := place(float64(at.Min.X), float64(at.Min.Y)), place(float64(at.Max.X), float64(at.Max.Y))
	l.Box = Box{a[0], a[1], b[0], b[1]}
	return l, nil
}

// part is the rectangle r of a mask.
func (m *Mask) part(r image.Rectangle) *Mask {
	out := &Mask{W: r.Dx(), H: r.Dy(), A: make([]float32, r.Dx()*r.Dy())}
	for y := 0; y < out.H; y++ {
		copy(out.A[y*out.W:(y+1)*out.W], m.A[(y+r.Min.Y)*m.W+r.Min.X:])
	}
	return out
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
	band *Mask   // the thick part of the lash line, if there is one
	wide []Point // the outline with what lies beside it, if that is much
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
	// what only a thin bridge joined to the eye is a shadow beside it
	c.pieces(func(i int) bool { return m.A[i] > 0 }, func(part []int) {
		for _, i := range part {
			if c.base.A[i] > 0 {
				return
			}
		}
		for _, i := range part {
			m.A[i] = 0
		}
	})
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
func (c *closeEye) whole(fur bool) *Mask {
	m := c.reach(0.18, 0.34, 0.18, 0.12, func(q [3]float64) bool { return c.distance(q) > c.far })
	var fold *Mask
	if !fur {
		fold = c.tails(m)
	}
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
			if fold != nil {
				m.A[i] = min(m.A[i], 1-fold.A[i])
			}
		}
	}
	return m
}

// tails adds the ends of the lash line. A drawn one goes on past the corners
// of the eye, and left behind they would hang in the air above a shut lid.
// What goes on farther is the outline of a lock or the fold above the eye;
// there only the thick band is added. It returns those lines, which have to
// stay whole: a lid that takes a piece of one along breaks it.
func (c *closeEye) tails(m *Mask) *Mask {
	w, h := m.W, m.H
	limit := c.dark + 0.35*max(luma(c.skin)-c.dark, 10)
	dark := func(i int) bool { return c.free.A[i] > 0 && luma(c.at(i%w, i/w)) < limit }
	straight := c.spread(func(i int) bool { return c.base.A[i] > 0 }, func(int) bool { return true })
	joined := c.spread(func(i int) bool { return m.A[i] > 0 && dark(i) }, dark)
	more := func(i int) bool { return m.A[i] == 0 && !math.IsInf(joined[i], 1) }
	thick, out := &Mask{W: w, H: h, A: make([]float32, w*h)}, &Mask{W: w, H: h, A: make([]float32, w*h)}
	for i := range thick.A {
		if !math.IsInf(joined[i], 1) {
			thick.A[i] = 1
		}
	}
	thin := max(2, int(0.06*c.hw))
	thick.shrink(thin)
	thick.grow(thin)
	c.band = thick
	c.pieces(more, func(part []int) {
		far := 0.0
		for _, i := range part {
			far = max(far, straight[i])
		}
		for _, i := range part {
			if far < 0.8*c.hw && float64(len(part)) < 0.4*c.hw*c.hw {
				m.A[i] = 1
			} else {
				out.A[i] = 1
			}
		}
	})
	// of a longer one the thick part comes along, and what is too small to be
	// a line of its own
	for _, kind := range []struct {
		thick     float32
		far, size float64
	}{{1, 0.8, 9}, {0, 1.4, 0.03}} {
		c.pieces(func(i int) bool { return out.A[i] > 0 && thick.A[i] == kind.thick }, func(part []int) {
			far := 0.0
			for _, i := range part {
				far = max(far, straight[i])
			}
			if far < kind.far*c.hw && float64(len(part)) < kind.size*c.hw*c.hw {
				for _, i := range part {
					m.A[i], out.A[i] = 1, 0
				}
			}
		})
	}
	// they may have begun inside the mask
	line := func(i int) bool { return thick.A[i] == 0 && straight[i] > 0.12*c.hw && !math.IsInf(joined[i], 1) }
	for i, d := range c.spread(func(i int) bool { return out.A[i] > 0 }, line) {
		if !math.IsInf(d, 1) {
			out.A[i] = 1
		}
	}
	out.grow(max(2, thin/2))
	return out
}

func (c *closeEye) lashes(m *Mask) (col [3]float64, hex string, thick float64) {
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
	return q, fmt.Sprintf("#%02x%02x%02x", int(q[0]), int(q[1]), int(q[2])), math.Round(thick*1000) / 1000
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

// shaded takes the shadow of a hat or of hair out of m. It is as dark as the
// lashes and touches them, but no lash line is that tall. The line itself, the
// thick dark band along the eye, stays.
func (c *closeEye) shaded(m *Mask) bool {
	x0, _, x1, _ := span(c.ring)
	var tall []float64
	for x := int(x0 + 0.2*(x1-x0)); x < int(x1-0.2*(x1-x0)); x++ {
		n, top := 0.0, 0
		for top < m.H && c.base.A[top*m.W+x] == 0 {
			top++
		}
		for y := top - 1; y >= 0 && m.A[y*m.W+x] > 0; y-- {
			n++
		}
		tall = append(tall, n)
	}
	if middleOf(tall, 0.5) < 0.35*c.hw {
		return false
	}
	band := &Mask{W: m.W, H: m.H, A: append([]float32(nil), c.band.A...)}
	band.grow(max(2, int(0.05*c.hw)))
	for i, d := range c.spread(func(i int) bool { return c.base.A[i] > 0 }, func(int) bool { return true }) {
		over := float64(i%m.W) > x0 && float64(i%m.W) < x1
		if d > 0.16*c.hw && (band.A[i] == 0 || over && d > 0.42*c.hw) {
			m.A[i] = 0
		}
	}
	return true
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

// parts looks at what m covers. eye is the opening with what the outline
// missed of it: it hangs together with the opening and has its colors. still
// is what must not go along with the lashes: the fold over the lid, a thin
// line that runs along the eye without touching it, and hair, which has a
// color neither skin nor lashes nor the eye have and goes on outside.
func (c *closeEye) parts(m *Mask, skin *image.RGBA, lash [3]float64) (eye, still *Mask) {
	w, h := c.base.W, c.base.H
	eye = &Mask{W: w, H: h, A: append([]float32(nil), c.base.A...)}
	still = &Mask{W: w, H: h, A: make([]float32, w*h)}
	// how much lash there is at a place, and how far its color is from any mix
	kind := func(i int) (part, off float64) {
		q, p := c.at(i%w, i/w), skin.Pix[i*4:]
		var g, d [3]float64
		gg, dg := 0.0, 0.0
		for n := range g {
			g[n], d[n] = lash[n]-float64(p[n]), q[n]-float64(p[n])
			gg, dg = gg+g[n]*g[n], dg+d[n]*g[n]
		}
		part = min(max(dg/max(gg, 100), 0), 1)
		for n := range g {
			off += math.Abs(d[n] - part*g[n])
		}
		return part, off
	}
	// the colors of the eye, in coarse steps
	shade := func(q [3]float64) int { return int(q[0])/24*121 + int(q[1])/24*11 + int(q[2])/24 }
	colors, all := map[int]int{}, 0
	for i, v := range c.base.A {
		if v > 0 {
			colors[shade(c.at(i%w, i/w))]++
			all++
		}
	}
	likeEye, dark, strange := make([]bool, w*h), make([]bool, w*h), make([]bool, w*h)
	for i := range likeEye {
		part, off := kind(i)
		q := c.at(i%w, i/w)
		own := 200*colors[shade(q)] > all
		dark[i] = part > 0.2 && off < 0.6*c.far
		if c.base.A[i] > 0 {
			dark[i] = part > 0.55 && off < 0.6*c.far
			continue
		}
		likeEye[i] = part < 0.5 && (m.A[i] > 0 && off > 0.4*c.far && own || c.white(q))
		strange[i] = off > 0.9*c.far && !own
	}
	inside := func(i int) bool { return c.base.A[i] > 0 }
	straight := c.spread(inside, func(int) bool { return true })
	// a drawn iris has a line around it, and the white goes on behind that
	for i, d := range c.spread(inside, func(i int) bool { return likeEye[i] || dark[i] && straight[i] < 0.2*c.hw }) {
		if likeEye[i] && d < 0.3*c.hw && d <= 1.4*straight[i]+3 {
			eye.A[i] = 1
		}
	}
	eye.shrink(2) // no hairs on its edge
	eye.grow(2)
	for i, v := range c.base.A {
		eye.A[i] = max(eye.A[i], v)
	}
	c.widen(eye, func(i int) bool { return m.A[i] > 0 && dark[i] })
	// the dark rim inside the outline is lash line, as far as it hangs
	// together with the one outside
	edge := c.spread(func(i int) bool { return eye.A[i] == 0 }, func(int) bool { return true })
	rimmed := c.spread(func(i int) bool { return eye.A[i] == 0 && dark[i] }, func(i int) bool { return eye.A[i] > 0 && dark[i] })
	for i, d := range rimmed {
		if eye.A[i] > 0 && d < 0.13*c.hw && edge[i] < 0.1*c.hw {
			eye.A[i] = 0
		}
	}
	// lines beyond the lash line
	rim := 0.1 * c.hw
	c.pieces(func(i int) bool {
		return c.base.A[i] == 0 && dark[i] && straight[i] > rim && straight[i] < 0.9*c.hw && (c.band == nil || c.band.A[i] == 0)
	}, func(part []int) {
		// for every column its length there and whether it stands on the lashes
		var tall, foot [1024]int
		wide, on := 0, 0
		for _, i := range part {
			x := i % w
			if tall[x]++; tall[x] == 1 {
				wide++
			}
			if straight[i] < rim+2 {
				if foot[x]++; foot[x] == 1 {
					on++
				}
			}
		}
		if float64(wide) > 0.5*c.hw && 5*on < 2*wide && float64(len(part)) < 0.14*c.hw*float64(wide) {
			for _, i := range part {
				still.A[i] = 1
			}
		}
	})
	c.pieces(func(i int) bool { return strange[i] }, func(part []int) {
		out := false
		for _, i := range part {
			out = out || straight[i] > 0.9*c.hw
		}
		if out && float64(len(part)) > 0.05*c.hw*c.hw {
			for _, i := range part {
				still.A[i] = 1
			}
		}
	})
	// drawn hair has a dark line around it, which stays with it
	for i, d := range c.spread(func(i int) bool { return still.A[i] > 0 && strange[i] }, func(i int) bool { return dark[i] }) {
		if d < 0.08*c.hw && straight[i] > 0.1*c.hw {
			still.A[i] = 1
		}
	}
	return eye, still
}

// white tells whether a color can be the white of the eye: as light as the
// skin and paler.
func (c *closeEye) white(q [3]float64) bool {
	chroma := func(q [3]float64) float64 { return max(q[0], q[1], q[2]) - min(q[0], q[1], q[2]) }
	return luma(q) > 0.97*luma(c.skin) && chroma(q) < 0.6*chroma(c.skin) && c.distance(q) > 0.6*c.far
}

// widen takes the parts of the eye that lie beside the outline into it, so
// that the lids reach over them: what the outline missed, and the upright
// strokes that drawn eyes have at their sides. A wing at the corner is no
// such stroke and stays outside.
func (c *closeEye) widen(eye *Mask, dark func(i int) bool) {
	full := &Mask{W: eye.W, H: eye.H, A: append([]float32(nil), eye.A...)}
	n := max(3, int(0.05*c.hw))
	full.shrink(n) // not its thin edges
	full.grow(n)
	x0, y0, x1, y1 := span(c.ring)
	for _, side := range [2]int{-1, 1} {
		x := int(x0)
		if side > 0 {
			x = int(x1)
		}
		for n := 0; n < int(0.22*c.hw) && x >= 0 && x < eye.W; n, x = n+1, x+side {
			from, to, tall := 0, 0, 0
			for y := max(0, int(y0)); y < min(eye.H, int(y1)); y++ {
				if i := y*eye.W + x; dark(i) || eye.A[i] > 0 {
					if tall++; tall == 1 {
						from = y
					}
					to = y
				}
			}
			if float64(tall) < 0.3*(y1-y0) {
				break
			}
			for y := from; y <= to; y++ {
				full.A[y*eye.W+x] = 1
			}
		}
	}
	more, all := 0.0, 0.0
	for i, v := range c.base.A {
		all += float64(v)
		if v == 0 && full.A[i] > 0 {
			more++
		}
		full.A[i] = max(full.A[i], v)
	}
	if more < 0.04*all {
		return
	}
	c.wide = hull(full)
	for i := range c.wide {
		c.wide[i][0] *= float64(eye.W)
		c.wide[i][1] *= float64(eye.H)
	}
}

// across tells whether a lock of hair hangs in front of the eye: a thin line
// that leaves it at its lower edge and goes on down, and one over it that
// goes on up. Lower lashes are short, shadows are no lines, and the outline
// of the face does not lead away from the middle of the eye.
func (c *closeEye) across(m *Mask) bool {
	w, h := m.W, m.H
	var soft [3]*Mask
	for n := range soft {
		soft[n] = &Mask{W: w, H: h, A: make([]float32, w*h)}
		for i := range soft[n].A {
			soft[n].A[i] = float32(c.look.Pix[i*4+n])
		}
		soft[n].blur(max(3, int(0.1*c.hw)))
	}
	line := make([]bool, w*h)
	for i := range line {
		d := 0.0
		for n := range soft {
			d += math.Abs(float64(c.look.Pix[i*4+n]) - float64(soft[n].A[i]))
		}
		line[i] = d > 0.15*c.far
	}
	x0, _, x1, _ := span(c.ring)
	long, side := int(0.6*c.hw), int(0.4*c.hw)
	// follows the line from the edge of the eye at column x, up or down
	leads := func(x, step int) bool {
		y := h / 2
		for y > 0 && y < h-1 && m.A[y*w+x] > 0 {
			y += step
		}
		from, to := x, x // where the line is in this row
		for n := 0; n < long; n++ {
			if y += step; y < 0 || y >= h {
				return false
			}
			a, b := -1, -1
			for q := max(0, from-2); q <= min(w-1, to+2); q++ {
				if line[y*w+q] {
					if a < 0 {
						a = q
					}
					b = q
				}
			}
			if a < 0 || b-a > side || a < x-side || b > x+side {
				return n > long*9/10
			}
			from, to = a, b
		}
		return true
	}
	below, above := 0, 0
	for x := int(x0 + 0.2*(x1-x0)); x < int(x1-0.2*(x1-x0)); x++ {
		if leads(x, 1) {
			below++
		}
		if leads(x, -1) {
			above++
		}
	}
	return below > 1 && above > 1
}

// pieces calls each for every group of places that hang together.
func (c *closeEye) pieces(in func(i int) bool, each func(part []int)) {
	w, h := c.base.W, c.base.H
	seen := make([]bool, w*h)
	for start := range seen {
		if seen[start] || !in(start) {
			continue
		}
		part := []int{start}
		seen[start] = true
		for n := 0; n < len(part); n++ {
			x, y := part[n]%w, part[n]/w
			for b := max(0, y-1); b <= min(h-1, y+1); b++ {
				for a := max(0, x-1); a <= min(w-1, x+1); a++ {
					if j := b*w + a; !seen[j] && in(j) {
						seen[j] = true
						part = append(part, j)
					}
				}
			}
		}
		each(part)
	}
}

func (c *closeEye) spread(start, pass func(i int) bool) []float64 {
	return spread(c.base.W, c.base.H, start, pass)
}

// spread is how far every place is from the ones that start, in pixels,
// going only where pass lets it.
func spread(w, h int, start, pass func(i int) bool) []float64 {
	out := make([]float64, w*h)
	for i := range out {
		out[i] = math.Inf(1)
		if start(i) {
			out[i] = 0
		}
	}
	step := func(i, x, y int, d float64) bool {
		if x < 0 || y < 0 || x >= w || y >= h {
			return false
		}
		if v := out[y*w+x] + d; v < out[i]-1e-9 {
			out[i] = v
			return true
		}
		return false
	}
	const slant = math.Sqrt2
	for changed, round := true, 0; changed && round < 12; round++ {
		changed = false
		for i := 0; i < w*h; i++ {
			if x, y := i%w, i/w; out[i] > 0 && pass(i) {
				changed = step(i, x-1, y, 1) || changed
				changed = step(i, x, y-1, 1) || changed
				changed = step(i, x-1, y-1, slant) || changed
				changed = step(i, x+1, y-1, slant) || changed
			}
		}
		for i := w*h - 1; i >= 0; i-- {
			if x, y := i%w, i/w; out[i] > 0 && pass(i) {
				changed = step(i, x+1, y, 1) || changed
				changed = step(i, x, y+1, 1) || changed
				changed = step(i, x+1, y+1, slant) || changed
				changed = step(i, x-1, y+1, slant) || changed
			}
		}
	}
	return out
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

// furry gives painted fur the hairs that grow above the eye: enlarged, the
// model's own ones show the grid it paints in.
func (c *closeEye) furry(fur *image.RGBA, m *Mask) {
	w, h := m.W, m.H
	var soft, real [3]*Mask
	for n := range soft {
		soft[n], real[n] = &Mask{W: w, H: h, A: make([]float32, w*h)}, &Mask{W: w, H: h, A: make([]float32, w*h)}
		for i := range soft[n].A {
			real[n].A[i] = float32(c.look.Pix[i*4+n])
			soft[n].A[i] = real[n].A[i]
			if m.A[i] > 0 {
				soft[n].A[i] = float32(fur.Pix[i*4+n])
			}
		}
		for range 3 {
			soft[n].blur(5)
		}
	}
	// the upper edge of the eye, smooth and never inside it: hairs mirrored at
	// a ragged edge turn into the grain of wood
	first := make([]int, w)
	last := h
	for x := range first {
		for first[x] < h && m.A[first[x]*w+x] == 0 {
			first[x]++
		}
		last = min(last, first[x])
	}
	edge := make([]float64, w)
	near := max(4, w/20)
	for x := range edge {
		lowest := h
		for d := max(0, x-near); d <= min(w-1, x+near); d++ {
			lowest = min(lowest, first[d])
		}
		if lowest == h {
			lowest = last
		}
		edge[x] = float64(lowest)
	}
	for range 3 {
		from := append([]float64(nil), edge...)
		for x := range edge {
			var sum float64
			n := 0
			for d := max(0, x-near/2); d <= min(w-1, x+near/2); d++ {
				sum, n = sum+from[d], n+1
			}
			edge[x] = sum / float64(n)
		}
	}
	for x := 0; x < w; x++ {
		top := int(edge[x])
		for y := top; y < h; y++ {
			i := y*w + x
			if m.A[i] == 0 {
				continue
			}
			// mirrored at the upper edge; back and forth where the fur above
			// is shorter than the eye is high
			up := y - top
			if room := max(top-1, 1); up/room%2 == 0 {
				up %= room
			} else {
				up = room - 1 - up%room
			}
			j := max(top-1-up, 0)*w + x
			for n := range soft {
				hair := float32(0)
				if m.A[j] == 0 {
					hair = 0.7 * min(max(real[n].A[j]-soft[n].A[j], -20), 20)
				}
				fur.Pix[i*4+n] = uint8(min(max(soft[n].A[i]+hair, 0), 255))
			}
		}
	}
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
