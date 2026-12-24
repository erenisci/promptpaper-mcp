package vision

import (
	"image"
	"math"
)

// A closing eye is a few pictures, and fading from one to the next shows both
// lash lines or jumps. What lies between them is motion: between finds where
// every place of one picture has gone in the next, and the engine slides both
// along that way while it changes over.

// flowReach is the longest way between two pictures, as a part of their size.
const flowReach = 0.1

// flow is a way for every pixel, in pixels.
type flow struct {
	w, h int
	x, y []float32
}

type plane struct {
	w, h int
	v    []float32
}

func (p *plane) at(x, y float32) float32 {
	x, y = min(max(x, 0), float32(p.w-1)), min(max(y, 0), float32(p.h-1))
	i, j := min(int(x), max(p.w-2, 0)), min(int(y), max(p.h-2, 0))
	fx, fy, r, d := x-float32(i), y-float32(j), min(1, p.w-1), p.w*min(1, p.h-1)
	o := j*p.w + i
	return (p.v[o]*(1-fx)+p.v[o+r]*fx)*(1-fy) + (p.v[o+d]*(1-fx)+p.v[o+d+r]*fx)*fy
}

func (p *plane) resized(w, h int) *plane {
	out := &plane{w, h, make([]float32, w*h)}
	kx, ky := float32(p.w)/float32(w), float32(p.h)/float32(h)
	for y := range h {
		for x := range w {
			out.v[y*w+x] = p.at((float32(x)+0.5)*kx-0.5, (float32(y)+0.5)*ky-0.5)
		}
	}
	return out
}

// grays is a picture as a pyramid, each level half the size of the one before.
func grays(m *image.RGBA, w, h int) []*plane {
	s := scaled(m, m.Rect, w, h)
	p := &plane{w, h, make([]float32, w*h)}
	for i := range p.v {
		p.v[i] = 0.3*float32(s.Pix[4*i]) + 0.59*float32(s.Pix[4*i+1]) + 0.11*float32(s.Pix[4*i+2])
	}
	soft := &Mask{W: w, H: h, A: p.v}
	soft.blur(1)
	p.v = soft.A
	all := []*plane{p}
	for p.w >= 24 && p.h >= 24 && len(all) < 5 {
		soft := &Mask{W: p.w, H: p.h, A: append([]float32(nil), p.v...)}
		soft.blur(1)
		p = (&plane{p.w, p.h, soft.A}).resized(p.w/2, p.h/2)
		all = append(all, p)
	}
	return all
}

// between finds the way from a to b, seen from the middle of it: what is at
// p - way/2 in a is at p + way/2 in b. It is as smooth as skin is (Horn and
// Schunck), so an iris that goes under the lid does not tear it.
func between(a, b *image.RGBA) *flow {
	w := min(192, a.Rect.Dx())
	h := max(1, w*a.Rect.Dy()/a.Rect.Dx())
	from, to := grays(a, w, h), grays(b, w, h)
	const (
		stiff = 12 * 12
		rest  = 0.9985 / 4 // plain skin far from the lid stays where it is
	)
	f := &flow{}
	for l := len(from) - 1; l >= 0; l-- {
		p, q := from[l], to[l]
		n := p.w * p.h
		if f.w == 0 {
			f = &flow{p.w, p.h, make([]float32, n), make([]float32, n)}
		} else {
			kx, ky := float32(p.w)/float32(f.w), float32(p.h)/float32(f.h)
			f = &flow{p.w, p.h, (&plane{f.w, f.h, f.x}).resized(p.w, p.h).v, (&plane{f.w, f.h, f.y}).resized(p.w, p.h).v}
			for i := range f.x {
				f.x[i], f.y[i] = f.x[i]*kx, f.y[i]*ky
			}
		}
		pa, pb := &plane{p.w, p.h, make([]float32, n)}, &plane{p.w, p.h, make([]float32, n)}
		gx, gy, gt := make([]float32, n), make([]float32, n), make([]float32, n)
		for range 6 {
			for y := range p.h {
				for x := range p.w {
					i := y*p.w + x
					pa.v[i] = p.at(float32(x)-f.x[i]/2, float32(y)-f.y[i]/2)
					pb.v[i] = q.at(float32(x)+f.x[i]/2, float32(y)+f.y[i]/2)
				}
			}
			for y := range p.h {
				for x := range p.w {
					i := y*p.w + x
					l, r, u, d := i-min(x, 1), i+min(p.w-1-x, 1), i-p.w*min(y, 1), i+p.w*min(p.h-1-y, 1)
					gx[i] = (pa.v[r] + pb.v[r] - pa.v[l] - pb.v[l]) / 4
					gy[i] = (pa.v[d] + pb.v[d] - pa.v[u] - pb.v[u]) / 4
					gt[i] = pb.v[i] - pa.v[i] - gx[i]*f.x[i] - gy[i]*f.y[i]
				}
			}
			for range 40 {
				for y := range p.h {
					for x := range p.w {
						i := y*p.w + x
						l, r, u, d := i-min(x, 1), i+min(p.w-1-x, 1), i-p.w*min(y, 1), i+p.w*min(p.h-1-y, 1)
						mx, my := (f.x[l]+f.x[r]+f.x[u]+f.x[d])*rest, (f.y[l]+f.y[r]+f.y[u]+f.y[d])*rest
						k := (gx[i]*mx + gy[i]*my + gt[i]) / (stiff + gx[i]*gx[i] + gy[i]*gy[i])
						f.x[i], f.y[i] = mx-gx[i]*k, my-gy[i]*k
					}
				}
			}
		}
	}
	return f
}

// picture writes the ways as colors, w by h pixels: red to the right, green
// down, 128 for none and flowReach of the size at the ends.
func (f *flow) picture(w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	x, y := (&plane{f.w, f.h, f.x}).resized(w, h), (&plane{f.w, f.h, f.y}).resized(w, h)
	code := func(v float32, size int) uint8 {
		return uint8(min(max(math.Round(float64(v)/float64(size)/flowReach*127), -127), 127) + 128)
	}
	for i := range x.v {
		out.Pix[4*i], out.Pix[4*i+1], out.Pix[4*i+2], out.Pix[4*i+3] = code(x.v[i], f.w), code(y.v[i], f.h), 128, 255
	}
	return out
}
