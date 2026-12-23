package vision

import (
	"math"
	"sort"
)

// Outlines traces the parts of a mask as polygons, largest first, at most
// max of them and none smaller than a fiftieth of the largest.
func Outlines(m *Mask, max int) [][]Point {
	seen := make([]bool, len(m.A))
	type part struct {
		size int
		line []Point
	}
	var parts []part
	for i := range m.A {
		if m.A[i] <= 0.5 || seen[i] {
			continue
		}
		size := 0
		stack := []int{i}
		seen[i] = true
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++
			x, y := p%m.W, p/m.W
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				a, b := x+d[0], y+d[1]
				if a < 0 || b < 0 || a >= m.W || b >= m.H {
					continue
				}
				if q := b*m.W + a; !seen[q] && m.A[q] > 0.5 {
					seen[q] = true
					stack = append(stack, q)
				}
			}
		}
		// i is the first pixel of the part in reading order: its top left
		if size >= 9 {
			parts = append(parts, part{size, m.trace(i%m.W, i/m.W)})
		}
	}
	sort.SliceStable(parts, func(a, b int) bool { return parts[a].size > parts[b].size })
	var out [][]Point
	for _, p := range parts {
		if len(out) == max || p.size*50 < parts[0].size {
			break
		}
		if line := simplify(p.line, 0.0016, 60); len(line) >= 3 {
			out = append(out, line)
		}
	}
	return out
}

// Holes traces what a mask leaves out inside itself, such as a swimmer in
// the sea, at most max of them; specks do not count.
func Holes(m *Mask, max int) [][]Point {
	out := &Mask{W: m.W, H: m.H, A: make([]float32, len(m.A))}
	seen := make([]bool, len(m.A))
	for i := range m.A {
		if m.A[i] > 0.5 || seen[i] {
			continue
		}
		inside := true
		part := []int{i}
		seen[i] = true
		for n := 0; n < len(part); n++ {
			x, y := part[n]%m.W, part[n]/m.W
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				a, b := x+d[0], y+d[1]
				if a < 0 || b < 0 || a >= m.W || b >= m.H {
					inside = false
					continue
				}
				if q := b*m.W + a; !seen[q] && m.A[q] <= 0.5 {
					seen[q] = true
					part = append(part, q)
				}
			}
		}
		if inside && len(part)*4000 >= len(m.A) {
			for _, p := range part {
				out.A[p] = 1
			}
		}
	}
	return Outlines(out, max)
}

// trace walks round a part along the edges between pixels, starting at the
// top left corner of its first pixel.
func (m *Mask) trace(x, y int) []Point {
	in := func(x, y int) bool { return x >= 0 && y >= 0 && x < m.W && y < m.H && m.A[y*m.W+x] > 0.5 }
	// directions: right, down, left, up; the part stays on the right hand
	dx, dy := [4]int{1, 0, -1, 0}, [4]int{0, 1, 0, -1}
	x0, y0, d := x, y, 0
	var out []Point
	for n := 0; n < 4*len(m.A); n++ {
		out = append(out, Point{float64(x) / float64(m.W), float64(y) / float64(m.H)})
		x, y = x+dx[d], y+dy[d]
		// the pixels ahead of the new corner, left and right of the way
		var l, r bool
		switch d {
		case 0:
			l, r = in(x, y-1), in(x, y)
		case 1:
			l, r = in(x, y), in(x-1, y)
		case 2:
			l, r = in(x-1, y), in(x-1, y-1)
		case 3:
			l, r = in(x-1, y-1), in(x, y-1)
		}
		if l && r {
			d = (d + 3) % 4
		} else if !r {
			d = (d + 1) % 4
		}
		if x == x0 && y == y0 {
			break
		}
	}
	return out
}

// simplify keeps the points that matter (Douglas and Peucker) and loosens
// the tolerance until at most limit are left.
func simplify(line []Point, eps float64, limit int) []Point {
	if len(line) < 4 {
		return line
	}
	// split the ring at the point farthest from its start
	far, best := 0, 0.0
	for i, p := range line {
		if d := math.Hypot(p[0]-line[0][0], p[1]-line[0][1]); d > best {
			far, best = i, d
		}
	}
	ring := append(append([]Point{}, line...), line[0])
	for {
		keep := make([]bool, len(ring))
		keep[0], keep[far], keep[len(ring)-1] = true, true, true
		var cut func(a, b int)
		cut = func(a, b int) {
			at, top := -1, eps
			for i := a + 1; i < b; i++ {
				if d := distance(ring[i], ring[a], ring[b]); d > top {
					at, top = i, d
				}
			}
			if at > 0 {
				keep[at] = true
				cut(a, at)
				cut(at, b)
			}
		}
		cut(0, far)
		cut(far, len(ring)-1)
		var out []Point
		for i := 0; i < len(ring)-1; i++ {
			if keep[i] {
				out = append(out, Point{round(ring[i][0]), round(ring[i][1])})
			}
		}
		if len(out) <= limit {
			return out
		}
		eps *= 1.5
	}
}

func distance(p, a, b Point) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	n := math.Hypot(dx, dy)
	if n == 0 {
		return math.Hypot(p[0]-a[0], p[1]-a[1])
	}
	return math.Abs(dx*(p[1]-a[1])-dy*(p[0]-a[0])) / n
}

func round(v float64) float64 { return math.Round(v*1e5) / 1e5 }

// hull is the convex outline of the mask: eyes are convex, and spurs along
// a lash line are not part of them.
func hull(m *Mask) []Point {
	var pts [][2]int
	for y := 0; y < m.H; y++ {
		a, b := -1, -1
		for x := 0; x < m.W; x++ {
			if m.A[y*m.W+x] > 0.5 {
				if a < 0 {
					a = x
				}
				b = x + 1
			}
		}
		if a >= 0 {
			pts = append(pts, [2]int{a, y}, [2]int{b, y}, [2]int{a, y + 1}, [2]int{b, y + 1})
		}
	}
	sort.Slice(pts, func(i, j int) bool {
		return pts[i][0] < pts[j][0] || (pts[i][0] == pts[j][0] && pts[i][1] < pts[j][1])
	})
	half := func(pts [][2]int) [][2]int {
		var h [][2]int
		for _, p := range pts {
			for len(h) > 1 {
				a, b := h[len(h)-2], h[len(h)-1]
				if (b[0]-a[0])*(p[1]-a[1])-(b[1]-a[1])*(p[0]-a[0]) > 0 {
					break
				}
				h = h[:len(h)-1]
			}
			h = append(h, p)
		}
		return h[:max(0, len(h)-1)]
	}
	ring := half(pts)
	back := make([][2]int, len(pts))
	for i, p := range pts {
		back[len(pts)-1-i] = p
	}
	ring = append(ring, half(back)...)
	out := make([]Point, len(ring))
	for i, p := range ring {
		out[i] = Point{float64(p[0]) / float64(m.W), float64(p[1]) / float64(m.H)}
	}
	return out
}
