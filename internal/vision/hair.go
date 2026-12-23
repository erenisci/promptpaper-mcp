package vision

import (
	"image"
	"math"
	"sort"
)

// The map of a head ends a little below the chin, and it takes a headphone or
// a collar for hair now and then. Hair goes on to the waist. So what surely is
// hair teaches how the hair of this picture looks, in color and in how finely
// it is streaked, and from there it is followed down over the character. A
// smooth jacket of nearly the same color is not hair.

const learnt = 260 // places the look of hair is learnt from

// look is a place as hair is told by: brightness, two colors, streaks.
type look [4]float32

func (a look) off(b look) float64 {
	s := 0.0
	for i := range a {
		s += float64(a[i]-b[i]) * float64(a[i]-b[i])
	}
	return math.Sqrt(s)
}

// looks measures every cell of a grid as wide as a weight map.
func looks(img *image.RGBA, w, h int) []look {
	small := scaled(img, img.Rect, w, h)
	lum := &Mask{W: w, H: h, A: make([]float32, w*h)}
	out := make([]look, w*h)
	for i := range out {
		p := small.Pix[i*4:]
		r, g, b := float32(p[0]), float32(p[1]), float32(p[2])
		l := 0.3*r + 0.6*g + 0.1*b
		lum.A[i] = l
		// color weighs more than light: locks have shadows
		out[i] = look{0.45 * l, 1.3 * (r - g), 0.9 * ((r+g)/2 - b), 0}
	}
	soft := &Mask{W: w, H: h, A: append([]float32(nil), lum.A...)}
	soft.blur(2)
	streak := &Mask{W: w, H: h, A: make([]float32, w*h)}
	for i := range streak.A {
		// dark hair is streaked as finely, only darker
		streak.A[i] = float32(math.Abs(float64(lum.A[i]-soft.A[i]))) / (soft.A[i] + 25)
	}
	streak.blur(2)
	for i := range out {
		out[i][3] = min(streak.A[i], 0.12) * 700
	}
	return out
}

// nearest is the mean distance to the few likest of a list; own is a place to
// leave out, or -1.
func nearest(q look, list []look, own int) float64 {
	const few = 4
	best := [few]float64{}
	for i := range best {
		best[i] = math.Inf(1)
	}
	for i, p := range list {
		if i == own {
			continue
		}
		d := q.off(p)
		for k := range best {
			if d < best[k] {
				copy(best[k+1:], best[k:few-1])
				best[k] = d
				break
			}
		}
	}
	return (best[0] + best[1] + best[2] + best[3]) / few
}

// followHair is all the hair of a head on the character m, on a grid as wide
// as a weight map. nil means that the head's map shows too little hair to
// learn from; sure is false if much of what the map shows was not found
// again, so the rest will be missing too. With shown, the hair is learnt from
// the places it accepts instead, and the map, which may be nil then, only
// tells what is no hair.
func followHair(img *image.RGBA, m *Mask, ft *Features, shown func(p Point) bool) (all *Mask, sure bool) {
	if m == nil || ft == nil && shown == nil {
		return nil, false
	}
	other := func(p Point) bool { return ft != nil && ft.At(notHair, p) > 0.6 }
	w := rigWide
	h := max(16, int(math.Round(float64(w)*float64(img.Rect.Dy())/float64(img.Rect.Dx()))))
	cells := looks(img, w, h)
	at := func(i int) Point {
		return Point{(float64(i%w) + 0.5) / float64(w), (float64(i/w) + 0.5) / float64(h)}
	}
	on := make([]bool, w*h)
	var hair, not []int
	var sees *Mask
	if shown == nil {
		sees = ft.hair()
	}
	for i := range on {
		p := at(i)
		on[i] = m.At(p[0], p[1]) > 0.5
		if !on[i] {
			continue
		}
		if other(p) {
			not = append(not, i)
			continue
		}
		if shown != nil {
			if shown(p) {
				hair = append(hair, i)
			}
			continue
		}
		x, y := ft.view.find(p[0]*ft.w, p[1]*ft.h)
		if x > 0.02 && y > 0.02 && x < 0.98 && y < 0.98 && sees.At(x, y) > 0.9 && ft.At(partHair, p) > 0.4 {
			hair = append(hair, i)
		}
	}
	// a few specks beside a whole face are not the hair of that head
	if len(hair) < 40 || shown == nil && len(hair) < len(not)/20 {
		return nil, false
	}
	seen := append([]int(nil), hair...)
	// streaked hair has no smooth places, and what is far darker than the
	// rest is a shadow at best: both may be headphones or a collar
	var streaks, lights []float64
	for _, i := range hair {
		streaks = append(streaks, float64(cells[i][3]))
		lights = append(lights, float64(cells[i][0]))
	}
	least := 0.4 * middleOf(streaks, 0.5)
	dark := 0.4 * middleOf(lights, 0.5)
	rest := hair[:0]
	for _, i := range hair {
		if float64(cells[i][3]) >= least && float64(cells[i][0]) >= dark {
			rest = append(rest, i)
		}
	}
	hair = rest
	pick := func(from []int) []look {
		var out []look
		for k := 0; k < min(learnt, len(from)); k++ {
			out = append(out, cells[from[k*len(from)/min(learnt, len(from))]])
		}
		return out
	}
	know, others := pick(hair), pick(not)
	// what looks unlike the rest of the hair was no hair
	type odd struct {
		at look
		d  float64
	}
	var rank []odd
	for i, q := range know {
		rank = append(rank, odd{q, nearest(q, know, i)})
	}
	sort.Slice(rank, func(i, j int) bool { return rank[i].d < rank[j].d })
	rank = rank[:len(rank)*85/100]
	know = know[:0]
	for _, o := range rank {
		know = append(know, o.at)
	}
	limit := max(1.5*rank[len(rank)-1].d, 9)
	is := &Mask{W: w, H: h, A: make([]float32, w*h)}
	for i := range on {
		if !on[i] {
			continue
		}
		d := nearest(cells[i], know, -1)
		if d < limit && float64(cells[i][0]) >= dark && float64(cells[i][3]) > 0.7*least && (len(others) == 0 || d < nearest(cells[i], others, -1)) {
			is.A[i] = 1
		}
	}
	for _, i := range hair {
		is.A[i] = 1
	}
	is.blur(2) // a shadow between two locks is hair too
	starts := map[int]bool{}
	for _, i := range hair {
		starts[i] = true
	}
	reach := spread(w, h, func(i int) bool { return starts[i] && is.A[i] > 0.5 }, func(i int) bool { return on[i] && is.A[i] > 0.45 })
	for i := range is.A {
		is.A[i] = 0
		if !math.IsInf(reach[i], 1) {
			is.A[i] = 1
		}
	}
	// smooth places in the middle of it, and the gaps between locks
	is.grow(3)
	is.shrink(3)
	for i := range is.A {
		if !on[i] || other(at(i)) {
			is.A[i] = 0
		}
	}
	found := 0
	for _, i := range seen {
		if is.A[i] > 0 {
			found++
		}
	}
	return is, found > len(seen)*6/10
}
