package media

import (
	"fmt"
	"image"
	"math"
	"sort"
)

// Spot is a small light in a picture: a lit window, a lamp, a lantern. X and
// Y are fractions of the (cropped) picture, the frame animate_image uses.
type Spot struct {
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Color    string  `json:"color" jsonschema:"the light's own color, for the lights effect"`
	Strength float64 `json:"strength" jsonschema:"how much brighter than its surroundings, 0 to 1"`
}

// LightSpots finds small lights: points much brighter than the area around
// them, strongest first. Broad bright areas (a sky, snow, a lit wall) are
// not spots; a light has to stand out within about 1% of the picture.
func LightSpots(path string, crop []float64, limit int) ([]Spot, error) {
	src, err := decodeLimited(path)
	if err != nil {
		return nil, err
	}
	return lightSpots(scaled(src, crop, 1536), limit), nil
}

func lightSpots(img *image.RGBA, limit int) []Spot {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 8 || h < 8 {
		return nil
	}
	lum := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := img.PixOffset(b.Min.X+x, b.Min.Y+y)
			p := img.Pix[i : i+3 : i+3]
			lum[y*w+x] = 0.299*float64(p[0]) + 0.587*float64(p[1]) + 0.114*float64(p[2])
		}
	}
	// surroundings: a box mean from an integral image
	r := max(4, max(w, h)/128)
	sum := make([]float64, (w+1)*(h+1))
	for y := 0; y < h; y++ {
		row := 0.0
		for x := 0; x < w; x++ {
			row += lum[y*w+x]
			sum[(y+1)*(w+1)+x+1] = sum[y*(w+1)+x+1] + row
		}
	}
	box := func(x0, y0, x1, y1 int) float64 {
		x0, y0, x1, y1 = max(0, x0), max(0, y0), min(w, x1), min(h, y1)
		if x1 <= x0 || y1 <= y0 {
			return 0
		}
		s := sum[y1*(w+1)+x1] - sum[y0*(w+1)+x1] - sum[y1*(w+1)+x0] + sum[y0*(w+1)+x0]
		return s / float64((x1-x0)*(y1-y0))
	}
	// A light is brighter than its surroundings on every side; the edge of
	// a bright area (snow, a lit wall, the sky) is not, on one side.
	around := func(x, y int) float64 {
		return max(box(x-r, y-r, x+r+1, y-1), box(x-r, y+2, x+r+1, y+r+1),
			box(x-r, y-r, x-1, y+r+1), box(x+2, y-r, x+r+1, y+r+1))
	}
	type cand struct {
		x, y  int
		score float64
	}
	var cs []cand
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			l := lum[y*w+x]
			if l < 170 {
				continue
			}
			if s := l - around(x, y); s >= 50 {
				cs = append(cs, cand{x, y, s})
			}
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].score > cs[j].score })
	var out []Spot
	var taken []cand
	for _, c := range cs {
		if len(out) >= limit {
			break
		}
		near := false
		for _, t := range taken {
			if abs(t.x-c.x) <= r && abs(t.y-c.y) <= r {
				near = true
				break
			}
		}
		if near {
			continue
		}
		taken = append(taken, c)
		// the light's color: its brightest pixel nearby
		bi, bl := img.PixOffset(b.Min.X+c.x, b.Min.Y+c.y), -1.0
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				x, y := c.x+dx, c.y+dy
				if x >= 0 && y >= 0 && x < w && y < h && lum[y*w+x] > bl {
					bl, bi = lum[y*w+x], img.PixOffset(b.Min.X+x, b.Min.Y+y)
				}
			}
		}
		out = append(out, Spot{
			X:        round3((float64(c.x) + 0.5) / float64(w)),
			Y:        round3((float64(c.y) + 0.5) / float64(h)),
			Color:    fmt.Sprintf("#%02x%02x%02x", img.Pix[bi], img.Pix[bi+1], img.Pix[bi+2]),
			Strength: round3(math.Min(1, c.score/205)),
		})
	}
	return out
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
