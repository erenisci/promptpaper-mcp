package vision

import (
	"fmt"
	"image"
	"math"

	"golang.org/x/image/draw"
)

// Eye is one measured eye.
type Eye struct {
	Outline []Point `json:"outline"`
	// Quality is how sure the outline is, 0 to 1.
	Quality float64 `json:"quality"`
	// Closed eyes must not blink.
	Closed bool `json:"closed,omitempty"`
}

// Eye outlines the eye around c. half is half its width as a fraction of the
// picture's width. Both may be a little off: it centers on what it found and
// looks again.
func (e *Engine) Eye(img image.Image, c Point, half float64) (*Eye, error) {
	asp := float64(img.Bounds().Dx()) / float64(img.Bounds().Dy())
	at, h := c, half
	var eye *Eye
	for look := 0; look < 2; look++ {
		found, err := e.lookAtEye(img, at, h)
		if err != nil {
			if eye != nil {
				break
			}
			return nil, err
		}
		if eye != nil && found.Quality < eye.Quality-0.08 {
			break
		}
		eye = found
		x0, y0, x1, y1 := span(eye.Outline)
		to, wide := Point{(x0 + x1) / 2, (y0 + y1) / 2}, (x1-x0)/2
		moved := math.Hypot(to[0]-at[0], (to[1]-at[1])/asp) / h
		if moved < 0.1 && math.Abs(wide/h-1) < 0.1 {
			break
		}
		// something else than the eye that was pointed at
		if math.Hypot(to[0]-c[0], (to[1]-c[1])/asp) > 0.8*half || wide > 1.8*half || wide < 0.5*half {
			break
		}
		at, h = to, wide
	}
	return eye, nil
}

func (e *Engine) lookAtEye(img image.Image, c Point, half float64) (*Eye, error) {
	b := img.Bounds()
	W, H := float64(b.Dx()), float64(b.Dy())
	hw := half * W // in pixels
	if hw < 3 {
		return nil, fmt.Errorf("the eye at [%.3f, %.3f] is only %.0f pixels wide in this picture: too small to blink", c[0], c[1], 2*hw)
	}
	x, y := c[0]*W, c[1]*H
	// a close look: the eye fills a third of the width
	r := image.Rect(int(x-3.2*hw), int(y-2.4*hw), int(x+3.2*hw), int(y+2.4*hw)).Add(b.Min)
	at := func(dx, dy float64) Point { return Point{(x + dx*hw) / W, (y + dy*hw) / H} }
	var best *Eye
	top := math.Inf(-1)
	// how far the eye is open is unknown: try three heights
	for _, open := range []float64{0.4, 0.6, 0.85} {
		a, z := at(-1.15, -open), at(1.15, open)
		m, q, err := e.segment(img, r, []Point{c, at(-0.55, 0.08), at(0.55, 0.08)}, []Point{at(0, -open-0.75), at(0, open+0.75)}, &Box{a[0], a[1], z[0], z[1]})
		if err != nil {
			return nil, err
		}
		m = m.resized(512, 384)
		// spurs thinner than a tenth of the eye are lashes
		clean := &Mask{W: m.W, H: m.H, A: append([]float32(nil), m.A...)}
		clean.shrink(8)
		clean.grow(8)
		if clean.Cover() < 0.002 {
			clean = m
		}
		ring := hull(clean)
		if len(ring) < 4 {
			continue
		}
		bb, _ := bounds(clean, 0.5)
		wide := (bb[2] - bb[0]) * float64(r.Dx()) / (2 * hw)
		tall := (bb[3] - bb[1]) * float64(r.Dy()) / (2 * hw)
		score := q - 0.35*math.Abs(math.Log(max(wide, 0.01)))
		if score <= top {
			continue
		}
		top = score
		line := make([]Point, len(ring))
		for i, p := range ring {
			line[i] = Point{(float64(r.Min.X-b.Min.X) + p[0]*float64(r.Dx())) / W, (float64(r.Min.Y-b.Min.Y) + p[1]*float64(r.Dy())) / H}
		}
		best = &Eye{Outline: simplify(line, half*0.012, 28), Quality: math.Round(max(0, min(1, score))*100) / 100, Closed: tall < 0.16*wide}
	}
	if best == nil {
		return nil, fmt.Errorf("no eye found at [%.3f, %.3f]", c[0], c[1])
	}
	return best, nil
}

// Face is a drawn face: where its features are, and how sure that is.
type Face struct {
	// Chin, Left and Right are the lowest point and the sides of the face;
	// Brow is between the brows, Nose its tip, Mouth the middle of the lips.
	Chin, Left, Right, Brow, Nose, Mouth Point
	// Width in fractions of the picture's width.
	Width float64
	// Eyes holds the center and half width of both.
	Eyes    [2]Point
	EyeHalf [2]float64
	Score   float64
}

// leftOut reports whether one of the points names this eye: it is nearer to
// it than to the other one, and within half a face of it.
func (f *Face) leftOut(eye int, not [][]float64) bool {
	for _, p := range not {
		far := func(q Point) float64 { return math.Hypot(p[0]-q[0], p[1]-q[1]) }
		if d := far(f.Eyes[eye]); d < far(f.Eyes[1-eye]) && d < 0.5*f.Width {
			return true
		}
	}
	return false
}

// Face finds the features of the face around c, about size wide (fraction of
// the picture's width). It looks again after centering on what it found, so
// a rough place is enough.
func (e *Engine) Face(img image.Image, c Point, size float64) (*Face, error) {
	const side = 256
	s, err := e.session("face.onnx")
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	W, H := float64(b.Dx()), float64(b.Dy())
	x, y, half := c[0]*W, c[1]*H, size*W*0.625
	var best *Face
	for look := 0; look < 4; look++ {
		if half < 8 {
			return nil, fmt.Errorf("the face at [%.3f, %.3f] is too small", c[0], c[1])
		}
		r := image.Rect(int(x-half), int(y-half), int(x+half), int(y+half)).Add(b.Min)
		out, err := s.run([]tensor{{"img", []int64{1, 3, side, side}, planes(scaled(img, r, side, side), imageMean, imageStd)}}, []string{"heatmap"})
		if err != nil {
			return nil, err
		}
		n, h, w := int(out[0].shape[1]), int(out[0].shape[2]), int(out[0].shape[3])
		if n != 28 {
			return nil, fmt.Errorf("the face model gave %d points, not 28", n)
		}
		var pts [28]Point // in pixels of the picture
		score, x0, y0, x1, y1 := 0.0, math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for i := range pts {
			map1 := out[0].data[i*w*h : (i+1)*w*h]
			k := 0
			for j, v := range map1 {
				if v > map1[k] {
					k = j
				}
			}
			px, py := float64(k%w), float64(k/w)
			if a, b := k%w, k/w; a > 0 && a < w-1 && b > 0 && b < h-1 {
				px += 0.25 * sign(map1[k+1]-map1[k-1])
				py += 0.25 * sign(map1[k+w]-map1[k-w])
			}
			pts[i] = Point{x - half + (px+0.5)/float64(w)*2*half, y - half + (py+0.5)/float64(h)*2*half}
			score += float64(map1[k]) / 28
			x0, x1, y0, y1 = min(x0, pts[i][0]), max(x1, pts[i][0]), min(y0, pts[i][1]), max(y1, pts[i][1])
		}
		if best == nil || score > best.Score {
			at := func(p Point) Point { return Point{round(p[0] / W), round(p[1] / H)} }
			mid := func(a, b int) Point { return Point{(pts[a][0] + pts[b][0]) / 2, (pts[a][1] + pts[b][1]) / 2} }
			f := &Face{Score: math.Round(score*100) / 100, Left: at(pts[0]), Chin: at(pts[2]), Right: at(pts[4]), Brow: at(mid(7, 8)), Nose: at(pts[23]), Mouth: at(mid(24, 26)), Width: math.Abs(pts[4][0]-pts[0][0]) / W}
			for i, q := range [2][4]int{{11, 13, 12, 15}, {17, 19, 18, 21}} {
				c := mid(q[0], q[1])
				f.Eyes[i] = at(Point{c[0], (pts[q[2]][1] + pts[q[3]][1]) / 2})
				f.EyeHalf[i] = math.Abs(pts[q[1]][0]-pts[q[0]][0]) / 2 / W
			}
			best = f
		}
		// center on the face found and look again
		nx, ny, nh := (x0+x1)/2, (y0+y1)/2, max(x1-x0, y1-y0)*0.7
		if math.Abs(nx-x)+math.Abs(ny-y)+math.Abs(nh-half) < 0.04*half {
			break
		}
		x, y, half = nx, ny, nh
	}
	if best.Score < 0.35 {
		return nil, fmt.Errorf("no clear face at [%.3f, %.3f] (it scored %.2f): give the middle of the face and its width, or name its eyes one by one as kind eye", c[0], c[1], best.Score)
	}
	return best, nil
}

func sign(v float32) float64 {
	if v > 0 {
		return 1
	} else if v < 0 {
		return -1
	}
	return 0
}

func span(line []Point) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range line {
		x0, y0, x1, y1 = min(x0, p[0]), min(y0, p[1]), max(x1, p[0]), max(y1, p[1])
	}
	return
}

// Flatten draws a picture without transparency for the models.
func Flatten(img image.Image) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, image.Black, image.Point{}, draw.Src)
	draw.Draw(out, out.Rect, img, b.Min, draw.Over)
	return out
}
