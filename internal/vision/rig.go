package vision

import (
	"image"
	"image/color"
	"math"
)

// A body is made of parts that keep their shape and joints that give. A soft
// edge around a hand-drawn area knows nothing of that: it bent faces against
// their own hair and let shoulders ripple with a lock that lay on them. So
// the weight of every motion is worked out from what the parts are: 1 on what
// moves, 0 on what stays, and between them the smoothest passage there is
// (Laplace's equation), which can only lie where a joint is.

// maxStrain is how much a motion may stretch the picture anywhere. More is
// seen as rubber.
const maxStrain = 0.18

const rigWide = 400 // columns of a weight map

// rig works out weight maps for one character.
type rig struct {
	w, h int
	asp  float64
	in   []bool // on the character
	// cut means that the character is cut out of the picture: it moves over
	// what is behind it, so its outline may move.
	cut bool
}

func newRig(m *Mask, asp float64, cut bool) *rig {
	r := &rig{w: rigWide, h: max(16, int(math.Round(rigWide/asp))), asp: asp, cut: cut}
	r.in = make([]bool, r.w*r.h)
	for i := range r.in {
		// antlers and tails are thinner than a cell
		p, most := r.at(i), float32(0)
		for k := range 9 {
			most = max(most, m.At(p[0]+float64(k%3-1)/3/float64(r.w), p[1]+float64(k/3-1)/3/float64(r.h)))
		}
		r.in[i] = most > 0.5
	}
	return r
}

// at is the place of a cell in fractions of the picture, true the same with
// lengths that are equal in both directions (fractions of the height).
func (r *rig) at(i int) Point {
	return Point{(float64(i%r.w) + 0.5) / float64(r.w), (float64(i/r.w) + 0.5) / float64(r.h)}
}

func (r *rig) true(p Point) Point { return Point{p[0] * r.asp, p[1]} }

func (r *rig) mask() *Mask { return &Mask{W: r.w, H: r.h, A: make([]float32, r.w*r.h)} }

// neck is where a head sits on its body.
type neck struct {
	chin Point   // in true lengths
	down Point   // from the head to the body, length 1
	size float64 // of the head, as a part of the picture's height
	// hair tells what goes with the head although it is far from the face:
	// hair, a hat.
	hair   func(p Point) bool
	others []neck // the other heads in the picture
	// animal: the body may lie right behind the head and beside it, so only
	// the neck, down to the joint, goes along in part.
	animal bool
	joint  float64 // how far down the pivot is, in sizes
}

// spot gives a place seen from the head: t from the chin down and l to the
// side, in sizes of the head.
func (n neck) spot(p Point) (t, l float64) {
	x, y := p[0]-n.chin[0], p[1]-n.chin[1]
	return (x*n.down[0] + y*n.down[1]) / n.size, (y*n.down[0] - x*n.down[1]) / n.size
}

// head is the weight of a turn of the head. Everything on the head goes along
// as one piece: face, hair, hat, headphones, antlers. The body stays, and the
// neck gives. Hair that hangs down goes from one to the other by itself.
func (r *rig) head(n neck) *Mask {
	m := r.mask()
	state := make([]byte, len(m.A)) // 0 outside, 1 free, 2 fixed
	horns := r.horns(n)
	for i, in := range r.in {
		if !in {
			continue
		}
		p := r.at(i)
		t, l := n.spot(r.true(p))
		far, side := math.Hypot(t+0.6, l), math.Abs(l)
		hair := n.hair != nil && n.hair(p)
		state[i] = 1
		switch {
		case n.nearer(r.true(p)) > 0.25:
			state[i] = 2 // somebody else
		case horns[i]:
			state[i], m.A[i] = 2, 1
		case n.nearer(r.true(p)) > -0.15:
			// where two heads touch the passage lies between them
		case n.animal:
			// the muzzle of a horse is longer than its head is wide
			if c := math.Hypot(t+0.45, l); c < 0.62 || t < -0.2 && side < 0.75 && c < 2.2 {
				state[i], m.A[i] = 2, 1
			} else if c > 1.15 && (side > 0.9 || t < 0) || t > n.joint+0.4 {
				state[i] = 2
			}
		case t < -0.05 && (far < 1.1 || side < 1.3 && t < -0.9 && far < 3 || hair && far < 2.4):
			state[i], m.A[i] = 2, 1
		case !hair && (t > 0.8 || t > 0.4 && side > 0.6 || far > 1.9 && t > -0.3):
			state[i] = 2
		}
	}
	r.settle(m, state)
	r.beyond(m, min(0.35*n.size, 0.12))
	return m
}

// nearer is by how many head sizes a place is nearer to another head than to
// this one, below 0 if this one is the nearest.
func (n neck) nearer(p Point) float64 {
	d := func(n neck) float64 { t, l := n.spot(p); return math.Hypot(t+0.5, l) }
	by := math.Inf(-1)
	for _, o := range n.others {
		if v := d(o); v < 2.5 {
			by = max(by, d(n)-v)
		}
	}
	return by
}

// horns finds what sticks out of a head as thin things do: antlers, ears, a
// feather. A back behind the head is not thin, and the edge of a round head
// does not stick out.
func (r *rig) horns(n neck) []bool {
	k := max(2, int(0.13*n.size*float64(r.h)))
	thick := r.mask()
	for i, in := range r.in {
		if in {
			thick.A[i] = 1
		}
	}
	thick.shrink(k)
	thick.grow(k)
	above := func(i int) bool { t, _ := n.spot(r.true(r.at(i))); return r.in[i] && t < -0.35 }
	off := spread(r.w, r.h, func(i int) bool { return thick.A[i] > 0.5 }, func(int) bool { return true })
	thin := func(i int) bool { return above(i) && thick.A[i] < 0.5 }
	root := spread(r.w, r.h, func(i int) bool {
		t, l := n.spot(r.true(r.at(i)))
		return r.in[i] && math.Hypot(t+0.5, l) < 0.6
	}, func(i int) bool {
		t, l := n.spot(r.true(r.at(i)))
		return thin(i) || r.in[i] && math.Hypot(t+0.5, l) < 1.1
	})
	tip := spread(r.w, r.h, func(i int) bool { return thin(i) && off[i] > 0.6*float64(k) }, thin)
	out := make([]bool, len(r.in))
	for i := range out {
		out[i] = thin(i) && tip[i] < 1.5*float64(k) && !math.IsInf(root[i], 1)
	}
	return out
}

// lift is how a breath moves people: with it the shoulders rise and the head
// on them, all as one, less and less down to the waist, and the chest widens a
// little. A place moves by up times the lift upwards and by wide to the side,
// both from -1 to 1.
func (r *rig) lift(people []neck) (up, wide *Mask, lift float64) {
	up, wide = r.mask(), r.mask()
	own := make([]*Mask, len(people)) // who every place belongs to
	most := 0.0
	for k, n := range people {
		own[k] = r.mask()
		most = max(most, n.size)
		for i := range own[k].A {
			p, best := r.true(r.at(i)), true
			// from the middle of the chest, so an arm is not somebody else's
			d := func(n neck) float64 {
				t, l := n.spot(p)
				return math.Hypot(l, max(0, math.Abs(t-0.6)-1.2))
			}
			for j, o := range people {
				best = best && (j == k || d(n) <= d(o))
			}
			if best {
				own[k].A[i] = 1
			}
		}
		if len(people) > 1 {
			for range 3 {
				own[k].blur(max(1, int(0.1*n.size*float64(r.h))))
			}
		}
	}
	for k, n := range people {
		// where the body leaves the picture it must stand still, or the
		// picture's edge would show
		end := 2.8
		for i := 0; i < 2*r.w; i++ {
			edge := i%r.w + i/r.w*(r.h-1)*r.w
			if t, l := n.spot(r.true(r.at(edge))); r.in[edge] && math.Abs(l) < 1.2 && t > 0.3 {
				end = min(end, t)
			}
		}
		if end < 0.7 {
			continue // only a head can be seen
		}
		// a small body under a big head: its feet stand on the ground
		feet := 0.0
		for i, in := range r.in {
			if t, l := n.spot(r.true(r.at(i))); in && math.Abs(l) < 1.2 {
				feet = max(feet, t)
			}
		}
		end = min(end, 0.7*feet)
		still := 0.35 * end
		for i := range up.A {
			t, l := n.spot(r.true(r.at(i)))
			part := float64(own[k].A[i]) * n.size / most
			v := part * (1 - smooth(min(still, 0.7), end, t)) * min(1, end/1.6)
			chest := part * smooth(0.1, 0.8, t) * (1 - smooth(min(1.2, 0.6*end), end, t))
			side := 0.4 * chest * max(-1, min(1, l/1.3))
			up.A[i] += float32(n.down[1]*v - n.down[0]*side)
			wide.A[i] += float32(-n.down[0]*v - n.down[1]*side)
		}
	}
	r.beyond(up, 0.35*most)
	r.beyond(wide, 0.35*most)
	return up, wide, min(max(0.036*most, 0.003), 0.012)
}

// strand is the weight of a lock or a cloth that swings by size. Only what
// moves tells: not the shoulder it lies on, not the face beside it. It grows
// with the distance from everything that stays, so slowly that nothing is
// stretched; a lock that lies on the body all along hardly moves at all.
func (r *rig) strand(moves func(p Point) bool, size float64) (m *Mask, most float32) {
	m = r.mask()
	is, own := make([]bool, len(m.A)), make([]bool, len(m.A))
	for i := range is {
		if r.cut && !r.in[i] {
			is[i] = true // nothing there holds it
			continue
		}
		own[i] = moves(r.at(i))
		is[i] = own[i]
	}
	// single cells are noise, in the lock as well as beside it
	calm := r.mask()
	for i, v := range is {
		if v {
			calm.A[i] = 1
		}
	}
	calm.blur(1)
	d := spread(r.w, r.h, func(i int) bool { return calm.A[i] < 0.5 }, func(int) bool { return true })
	// beside a lock that is cut out nothing holds it, but the background is
	// not part of it either
	near := spread(r.w, r.h, func(i int) bool { return own[i] && calm.A[i] >= 0.5 }, func(int) bool { return true })
	// the grid is as wide as the picture: one step in true lengths
	step := r.asp / float64(r.w)
	for i := range m.A {
		m.A[i] = float32(min(1, d[i]*step*maxStrain/size) * (1 - smooth(3, 8, near[i])))
		if near[i] == 0 {
			most = max(most, m.A[i])
		}
	}
	m.blur(2)
	return m, most
}

// settle fills the free places with the smoothest passage between the fixed
// ones. Outside the character nothing counts.
func (r *rig) settle(m *Mask, state []byte) {
	var free []int
	for i, s := range state {
		if s == 1 {
			free = append(free, i)
		}
	}
	const over = 1.9
	for range 900 {
		most := float32(0)
		for _, i := range free {
			x, y := i%r.w, i/r.w
			sum, n := float32(0), float32(0)
			if x > 0 && state[i-1] > 0 {
				sum, n = sum+m.A[i-1], n+1
			}
			if x < r.w-1 && state[i+1] > 0 {
				sum, n = sum+m.A[i+1], n+1
			}
			if y > 0 && state[i-r.w] > 0 {
				sum, n = sum+m.A[i-r.w], n+1
			}
			if y < r.h-1 && state[i+r.w] > 0 {
				sum, n = sum+m.A[i+r.w], n+1
			}
			if n == 0 {
				continue
			}
			step := over * (sum/n - m.A[i])
			m.A[i] += step
			most = max(most, step, -step)
		}
		if most < 2e-4 {
			return
		}
	}
}

// beyond carries the weights of the character's edge on outside of it, down
// to nothing over the width band (true length), so the soft edge of a cut-out
// moves with it and a character that is not cut out drags its surroundings
// gently.
func (r *rig) beyond(m *Mask, band float64) {
	d := spread(r.w, r.h, func(i int) bool { return r.in[i] }, func(int) bool { return true })
	far := max(4, band*float64(r.w)/r.asp)
	state := make([]byte, len(m.A))
	for i := range state {
		switch {
		case r.in[i]:
			state[i] = 2
		case d[i] < far:
			state[i], m.A[i] = 1, 0
		default:
			state[i], m.A[i] = 2, 0
		}
	}
	r.settle(m, state)
}

// strain is the most a turn of one radian around a pivot (true lengths) would
// stretch the character with these weights.
func (r *rig) strain(m *Mask, pivot Point) float64 {
	step := r.asp / float64(r.w)
	var list []float64
	for i := range m.A {
		if x, y := i%r.w, i/r.w; r.in[i] && x < r.w-1 && y < r.h-1 && r.in[i+1] && r.in[i+r.w] {
			p := r.true(r.at(i))
			g := math.Hypot(float64(m.A[i+1]-m.A[i]), float64(m.A[i+r.w]-m.A[i])) / step
			if g > 1e-3 {
				list = append(list, g*math.Hypot(p[0]-pivot[0], p[1]-pivot[1]))
			}
		}
	}
	return middleOf(list, 0.98) // a few cells at a touching hand do not count
}

func smooth(a, b, x float64) float64 {
	x = min(max((x-a)/(b-a), 0), 1)
	return x * x * (3 - 2*x)
}

// weights puts one or two maps into a picture: from 0 (black) over no motion
// (128) to 1 (white), the first in red, the second in green.
func weights(a, b *Mask) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, a.W, a.H))
	v := func(m *Mask, i int) uint8 {
		if m == nil {
			return 128
		}
		return uint8(128 + 127*min(max(float64(m.A[i]), -1), 1) + 0.5)
	}
	for i := range a.A {
		out.SetRGBA(i%a.W, i/a.W, color.RGBA{v(a, i), v(b, i), 128, 255})
	}
	return out
}
