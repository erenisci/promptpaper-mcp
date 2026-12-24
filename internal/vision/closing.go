package vision

import (
	"image"
	"math"
)

// How far the eye is shut in the pictures made between open and shut. Fewer
// of them jump: a lid moves a third of its way between two.
var closingSteps = []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1}

// In a blink the upper lid does the moving and comes down onto the lower one.
// Models like to draw the lids meeting in the middle of the eye; downTo is
// how much of the opening the upper lid covers here instead.
const downTo = 0.85

// The upper lid's edge rises by this much a column at most.
const steepest = 2

// beside is how far the change goes on at the sides of an eye, in widths of
// the eye: painted lashes and wings of eyeliner reach that far.
const beside = 0.6

// closing makes the way from an open eye to a shut one: the lid of the shut
// picture is pushed up into the opening and comes down step by step, with its
// lashes hanging from its edge over what is still open. line is the opening in
// pixels of both pictures. The mask tells where the steps replace the picture;
// guard, if given, marks what they must leave alone, such as the brow.
func closing(open, shut *image.RGBA, line []Point, guard func(x, y float64) bool) ([]*image.RGBA, *Mask) {
	n := open.Rect.Dx()
	const cols = 65
	xs, top, bot := edges(line, cols)
	w, high, low := xs[cols-1]-xs[0], math.Inf(1), math.Inf(-1)
	for i := range xs {
		high, low = min(high, top[i]), max(low, bot[i])
	}
	H := max(low-high, 4)
	drawn := lashLine(shut, xs, high, H)
	// the drawn line, bent down in the middle until it rests on the lower lid
	rest, count := 0.0, 0.0
	for i := cols * 2 / 5; i <= cols*3/5; i++ {
		u := (xs[i]-xs[0])/w*2 - 1
		rest += top[i] + downTo*(bot[i]-top[i]) - drawn(u)
		count++
	}
	rest = min(max(rest/count, 0), 0.6*H)
	// most in the middle, fading beyond the corners, so the line has no kink
	lower := func(u float64) float64 { return rest * math.Exp(-u*u) }
	lum := luminance(shut)
	soft := &Mask{W: n, H: n, A: append([]float32(nil), lum.A...)}
	soft.soften(2, 1)

	steps := make([]*image.RGBA, len(closingSteps))
	for i := range steps {
		steps[i] = image.NewRGBA(open.Rect)
		copy(steps[i].Pix, open.Pix)
	}
	mask := &Mask{W: n, H: n, A: make([]float32, n*n)}
	left, right, reach := xs[0]-beside*w, xs[cols-1]+beside*w, max(0.5*H, 0.3*w)
	above, below := high-reach, low+0.45*w
	soften := func(v, from, to float64) float64 {
		t := min(max((v-from)/(to-from), 0), 1)
		return t * t * (3 - 2*t)
	}
	// where the lash line is in the shut picture, where it comes to rest, and
	// the upper edge of the open eye
	from0, to0 := max(0, int(left)), min(n, int(right)+1)
	wasAt, restAt, topAt := make([]float64, n), make([]float64, n), make([]float64, n)
	for x := from0; x < to0; x++ {
		u := (float64(x)-xs[0])/w*2 - 1
		at := min(max((u+1)/2*(cols-1), 0), cols-1)
		i := min(int(at), cols-2)
		f := at - float64(i)
		was := drawn(min(max(u, -1), 1))
		line := was + lower(u)
		t := min(top[i]*(1-f)+top[i+1]*f, line-0.02*H)
		t = line - (line-t)*soften(math.Abs(u), 1.35, 0.9) // beside the eye nothing moves
		wasAt[x], restAt[x], topAt[x] = was, line, t
	}
	// a drawn eye may end in a wall at its corner; pulled down that steeply,
	// the lash line falls apart
	for x := from0 + 1; x < to0; x++ {
		topAt[x] = max(topAt[x], topAt[x-1]-steepest)
	}
	for x := to0 - 2; x >= from0; x-- {
		topAt[x] = max(topAt[x], topAt[x+1]-steepest)
	}
	for x := from0; x < to0; x++ {
		fx := float64(x)
		was, line := wasAt[x], restAt[x]
		// the skin above the line stretches with it
		t := min(topAt[x], was-2*(line-was)-1)
		tall := was - t
		side := soften(fx, left, left+0.2*w) * soften(fx, right, right-0.2*w)
		skin := soft.pixel(fx, was+0.19*w)
		for y := max(0, int(above)); y < min(n, int(below)+1); y++ {
			fy := float64(y)
			// nothing is known beyond the square
			rim := min(soften(fx, 2, 16), soften(float64(n)-fx, 2, 16), soften(fy, 2, 16), soften(float64(n)-fy, 2, 16))
			m := rim * side * soften(fy, above, above+0.6*reach) * soften(fy, below, below-0.2*w)
			if m <= 0 {
				continue
			}
			mask.A[y*n+x] = float32(m)
			for k, step := range steps {
				how := closingSteps[k]
				edge := t + (line-t)*how
				from := fy
				if fy >= edge {
					// the lashes hang from the edge; the skin below them
					// stays where it is
					from = fy - (edge-was)*soften(fy-edge, 0.75*w, 0.3*w)
				} else if fy >= t {
					from = t + (fy-t)*tall/max(edge-t, 0.5)
				}
				lid := pixelAt(shut, fx, from)
				if how < 1 {
					// under the edge the open eye goes on, behind the lashes
					shade := 1.0
					if from > was {
						shade = float64(lum.pixel(fx, from)) / max(float64(skin), 0.02)
						near := soften(from-was, 0.4*w, 0.25*w)
						shade = 1 - (1-min(max(shade, 0), 1))*near*soften(shade, 0.92, 0.72)
					}
					aa := max(1, 0.02*H)
					on := soften(fy, edge+aa, edge-aa)
					o := open.Pix[y*open.Stride+4*x:]
					end := soften(how, 0.65, 1)
					for c := range 3 {
						v := lid[c]*on + float64(o[c])*shade*(1-on)
						lid[c] = v*(1-end) + lid[c]*end
					}
				}
				p := step.Pix[y*step.Stride+4*x:]
				for c := range 3 {
					p[c] = uint8(min(max(lid[c], 0), 255) + 0.5)
				}
			}
		}
	}
	if guard != nil {
		off := &Mask{W: n, H: n, A: make([]float32, n*n)}
		for i, v := range mask.A {
			if v > 0 && guard(float64(i%n)+0.5, float64(i/n)+0.5) {
				off.A[i] = 1
			}
		}
		off.soften(3, 3)
		for i := range mask.A {
			mask.A[i] *= 1 - min(1, 1.6*off.A[i])
		}
	}
	return steps, mask
}

// edges is the upper and the lower edge of an outline at n places from its
// left to its right end.
func edges(line []Point, n int) (xs, top, bot []float64) {
	x0, _, x1, _ := span(line)
	xs, top, bot = make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range xs {
		// a hair inside, where both edges exist
		x := x0 + (x1-x0)*(0.002+0.996*float64(i)/float64(n-1))
		xs[i], top[i], bot[i] = x, math.Inf(1), math.Inf(-1)
		for j, a := range line {
			b := line[(j+1)%len(line)]
			if (a[0]-x)*(b[0]-x) > 0 || a[0] == b[0] {
				continue
			}
			y := a[1] + (x-a[0])/(b[0]-a[0])*(b[1]-a[1])
			top[i], bot[i] = min(top[i], y), max(bot[i], y)
		}
	}
	calm(top)
	return xs, top, bot
}

// calm takes the corners out of a measured edge.
func calm(v []float64) {
	for range 3 {
		last := v[0]
		for i := 1; i < len(v)-1; i++ {
			last, v[i] = v[i], (last+2*v[i]+v[i+1])/4
		}
	}
}

// lashLine finds where the lids meet in the picture of the shut eye: the
// smoothest dark path from corner to corner. It takes -1 to 1.
func lashLine(shut *image.RGBA, xs []float64, high, H float64) func(u float64) float64 {
	const rows = 90
	w := xs[len(xs)-1] - xs[0]
	around, line := luminance(shut), luminance(shut)
	around.soften(w*0.05, H*0.35+3)
	line.soften(1.2, 1.2)
	y := func(r int) float64 { return high + (0.2+1.1*float64(r)/(rows-1))*H }
	dark, most := make([][]float64, len(xs)), 1e-6
	for i, x := range xs {
		dark[i] = make([]float64, rows)
		for r := range rows {
			dark[i][r] = max(0, float64(around.pixel(x, y(r))-line.pixel(x, y(r))))
			most = max(most, dark[i][r])
		}
	}
	cost, back := make([]float64, rows), make([][]int, len(xs))
	for r := range cost {
		cost[r] = 1 - dark[0][r]/most
	}
	for i := 1; i < len(xs); i++ {
		next := make([]float64, rows)
		back[i] = make([]int, rows)
		for r := range rows {
			best := math.Inf(1)
			for d := -4; d <= 4; d++ {
				if q := r + d; q >= 0 && q < rows && cost[q]+0.012*float64(d*d) < best {
					best, back[i][r] = cost[q]+0.012*float64(d*d), q
				}
			}
			next[r] = best + 1 - dark[i][r]/most
		}
		cost = next
	}
	r := 0
	for q, c := range cost {
		if c < cost[r] {
			r = q
		}
	}
	us, ys, ws := make([]float64, len(xs)), make([]float64, len(xs)), make([]float64, len(xs))
	for i := len(xs) - 1; i >= 0; i-- {
		us[i], ys[i], ws[i] = (xs[i]-xs[0])/w*2-1, y(r), dark[i][r]/most+0.05
		if i > 0 {
			r = back[i][r]
		}
	}
	c := fit(us, ys, ws, 4)
	return func(u float64) float64 {
		v := 0.0
		for i := len(c) - 1; i >= 0; i-- {
			v = v*u + c[i]
		}
		return v
	}
}

// fit is the polynomial of a degree closest to the points, by weight.
func fit(x, y, weight []float64, degree int) []float64 {
	n := degree + 1
	a := make([][]float64, n)
	for i := range a {
		a[i] = make([]float64, n+1)
	}
	pow := make([]float64, n)
	for k := range x {
		pow[0] = 1
		for i := 1; i < n; i++ {
			pow[i] = pow[i-1] * x[k]
		}
		for i := range n {
			for j := range n {
				a[i][j] += weight[k] * weight[k] * pow[i] * pow[j]
			}
			a[i][n] += weight[k] * weight[k] * pow[i] * y[k]
		}
	}
	for i := range n {
		p := i
		for j := i + 1; j < n; j++ {
			if math.Abs(a[j][i]) > math.Abs(a[p][i]) {
				p = j
			}
		}
		a[i], a[p] = a[p], a[i]
		if math.Abs(a[i][i]) < 1e-12 {
			continue
		}
		for j := range n {
			if j != i {
				f := a[j][i] / a[i][i]
				for k := i; k <= n; k++ {
					a[j][k] -= f * a[i][k]
				}
			}
		}
	}
	c := make([]float64, n)
	for i := range c {
		if math.Abs(a[i][i]) >= 1e-12 {
			c[i] = a[i][n] / a[i][i]
		}
	}
	return c
}

// sameColors takes out the slow drift of colors a painted copy has against
// the picture, judged where near does not say that things changed. It returns
// how far the two are apart there.
func sameColors(img, copyOf *image.RGBA, near func(x, y float64) bool) float64 {
	n := img.Rect.Dx()
	weight, diff := &Mask{W: n, H: n, A: make([]float32, n*n)}, [3]*Mask{}
	for c := range diff {
		diff[c] = &Mask{W: n, H: n, A: make([]float32, n*n)}
	}
	far, count := 0.0, 0.0
	for i := range weight.A {
		if near(float64(i%n)+0.5, float64(i/n)+0.5) {
			continue
		}
		most := 0.0
		for c := range diff {
			d := float64(img.Pix[4*i+c]) - float64(copyOf.Pix[4*i+c])
			diff[c].A[i], most = float32(d), max(most, math.Abs(d)/255)
		}
		weight.A[i] = float32(math.Exp(-most * most / 0.0081))
		far, count = far+most, count+1
	}
	for c := range diff {
		for i, v := range weight.A {
			diff[c].A[i] *= v
		}
		diff[c].soften(0.05*float64(n), 0.05*float64(n))
	}
	weight.soften(0.05*float64(n), 0.05*float64(n))
	for i, v := range weight.A {
		for c := range diff {
			p := &copyOf.Pix[4*i+c]
			*p = uint8(min(max(float64(*p)+float64(diff[c].A[i]/(v+1e-4)), 0), 255) + 0.5)
		}
	}
	return far / max(count, 1)
}

func luminance(m *image.RGBA) *Mask {
	out := &Mask{W: m.Rect.Dx(), H: m.Rect.Dy()}
	out.A = make([]float32, out.W*out.H)
	for i := range out.A {
		p := m.Pix[4*i:]
		out.A[i] = (0.3*float32(p[0]) + 0.6*float32(p[1]) + 0.1*float32(p[2])) / 255
	}
	return out
}

// pixel reads between pixels; x and y are pixel numbers.
func (m *Mask) pixel(x, y float64) float32 {
	x, y = min(max(x, 0), float64(m.W)-1.001), min(max(y, 0), float64(m.H)-1.001)
	i, j := int(x), int(y)
	f, g := float32(x-float64(i)), float32(y-float64(j))
	a := m.A[j*m.W+i:]
	return (a[0]*(1-f)+a[1]*f)*(1-g) + (a[m.W]*(1-f)+a[m.W+1]*f)*g
}

func pixelAt(m *image.RGBA, x, y float64) (out [3]float64) {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	x, y = min(max(x, 0), float64(w)-1.001), min(max(y, 0), float64(h)-1.001)
	i, j := int(x), int(y)
	f, g := x-float64(i), y-float64(j)
	p := m.Pix[j*m.Stride+4*i:]
	for c := range out {
		out[c] = (float64(p[c])*(1-f)+float64(p[c+4])*f)*(1-g) + (float64(p[m.Stride+c])*(1-f)+float64(p[m.Stride+c+4])*f)*g
	}
	return out
}

// soften blurs like a bell curve of these widths, by averaging three times.
func (m *Mask) soften(sx, sy float64) {
	pass := func(n, count, gap, jump int, s float64) {
		r := int(math.Round((math.Sqrt(4*s*s+1) - 1) / 2))
		if r < 1 {
			if s < 0.5 {
				return
			}
			r = 1
		}
		row := make([]float32, n)
		for l := range count {
			for range 3 {
				at := func(i int) float32 { return m.A[l*jump+min(max(i, 0), n-1)*gap] }
				sum := float32(0)
				for i := -r; i <= r; i++ {
					sum += at(i)
				}
				for i := range n {
					row[i] = sum / float32(2*r+1)
					sum += at(i+r+1) - at(i-r)
				}
				for i, v := range row {
					m.A[l*jump+i*gap] = v
				}
			}
		}
	}
	pass(m.W, m.H, 1, m.W, sx)
	pass(m.H, m.W, m.W, 1, sy)
}
