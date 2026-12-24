package media

import (
	"image"
	"math"
	"sort"
)

// BusySpots finds up to n places with the most lines in them, apart from
// each other, to judge the detail of a picture by. They are square boxes in
// fractions of the picture, a twelfth of it wide.
func BusySpots(img *image.RGBA, n int) [][4]float64 {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	side := max(8, w/12)
	type spot struct {
		x, y int
		busy float64
	}
	var all []spot
	for y := 0; y+side <= h; y += side {
		for x := 0; x+side <= w; x += side {
			sum, step := 0.0, max(1, side/64)
			for v := y; v+step < y+side; v += step {
				for u := x; u+step < x+side; u += step {
					i, r, d := img.PixOffset(u, v), img.PixOffset(u+step, v), img.PixOffset(u, v+step)
					sum += math.Abs(float64(img.Pix[i+1])-float64(img.Pix[r+1])) + math.Abs(float64(img.Pix[i+1])-float64(img.Pix[d+1]))
				}
			}
			all = append(all, spot{x, y, sum})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].busy > all[j].busy })
	var out [][4]float64
	var taken []spot
next:
	for _, s := range all {
		if len(out) == n {
			break
		}
		for _, t := range taken {
			if max(s.x-t.x, t.x-s.x) <= side && max(s.y-t.y, t.y-s.y) <= side {
				continue next
			}
		}
		taken = append(taken, s)
		out = append(out, [4]float64{float64(s.x) / float64(w), float64(s.y) / float64(h), float64(s.x+side) / float64(w), float64(s.y+side) / float64(h)})
	}
	if len(out) == 0 {
		out = [][4]float64{{0, 0, 1, 1}}
	}
	return out
}
