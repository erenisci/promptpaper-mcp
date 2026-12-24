package media

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"os"
	"strconv"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// Shape is one marked part of a picture for RegionMap: polygons, points or
// both, in fractions of the (cropped) picture.
type Shape struct {
	Label    string
	Polygons [][][2]float64
	Points   [][2]float64
	// Hollow draws the outline without a tint, for large things that others
	// lie on.
	Hollow bool
}

// palette for shapes, bright enough to read over any picture
var shapeColors = []color.RGBA{
	{255, 92, 92, 255}, {80, 200, 255, 255}, {255, 210, 60, 255}, {120, 255, 140, 255},
	{230, 120, 255, 255}, {255, 150, 60, 255}, {90, 255, 230, 255}, {255, 255, 255, 255},
}

// decodeLimited opens and decodes an image, refusing huge ones. Its colors
// are sRGB and it stands upright, as a browser shows it.
func decodeLimited(path string) (image.Image, error) {
	w, h, turn, err := sizeOf(path)
	if err != nil {
		return nil, fmt.Errorf("not a supported image (png, jpeg, gif, webp, bmp): %w", err)
	}
	if w*h > maxDecodePixels {
		return nil, fmt.Errorf("image is too large to open (%dx%d, %d megapixels; the limit is %d): use a smaller copy, 7680 pixels wide is plenty for a 4K screen",
			w, h, w*h/1_000_000, maxDecodePixels/1_000_000)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return upright(toSRGB(src, profileOf(data)), turn), nil
}

// scaled returns the part of src inside crop (fractions; nil = all),
// scaled to at most maxSide.
func scaled(src image.Image, crop []float64, maxSide int) *image.RGBA {
	return scaledTo(src, crop, maxSide, false)
}

// scaledTo is scaled; with grow a part smaller than maxSide is enlarged to
// it (up to 8 times), so a zoomed region is big enough to read.
func scaledTo(src image.Image, crop []float64, maxSide int, grow bool) *image.RGBA {
	b := src.Bounds()
	r := b
	if len(crop) == 4 {
		r = image.Rect(
			b.Min.X+int(crop[0]*float64(b.Dx())), b.Min.Y+int(crop[1]*float64(b.Dy())),
			b.Min.X+int(crop[2]*float64(b.Dx())), b.Min.Y+int(crop[3]*float64(b.Dy())))
	}
	w, h := fit(r.Dx(), r.Dy(), maxSide)
	if grow && w < maxSide && h < maxSide {
		k := math.Min(8, float64(maxSide)/float64(max(w, h)))
		w, h = max(1, int(float64(w)*k)), max(1, int(float64(h)*k))
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, r, draw.Src, nil)
	return dst
}

func encodeJPEG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GridThumbnail is Thumbnail with a coordinate grid, so a model can name
// places in the picture as fractions. Coordinates are fractions of the
// picture after crop (nil: the whole picture), the frame animate_image
// uses. zoom ([left, top, right, bottom] in those fractions, nil: all of
// it) enlarges a part; the grid then gets finer, down to thousandths, so
// an edge can be traced to the pixel.
func GridThumbnail(path string, crop, zoom []float64, maxSide int) ([]byte, error) {
	src, err := decodeLimited(path)
	if err != nil {
		return nil, err
	}
	view := []float64{0, 0, 1, 1}
	if len(zoom) == 4 {
		view = zoom
	}
	c := []float64{0, 0, 1, 1}
	if len(crop) == 4 {
		c = crop
	}
	cw, ch := c[2]-c[0], c[3]-c[1]
	abs := []float64{c[0] + view[0]*cw, c[1] + view[1]*ch, c[0] + view[2]*cw, c[1] + view[3]*ch}
	dst := scaledTo(src, abs, maxSide, len(zoom) == 4)
	gridIn(dst, view)
	return encodeJPEG(dst)
}

// RegionMap draws shapes over the cropped picture, each in its own color
// with its label, and the grid, so a model can check that every effect
// lies on the thing it is meant for.
func RegionMap(path string, crop []float64, maxSide int, shapes []Shape) ([]byte, error) {
	src, err := decodeLimited(path)
	if err != nil {
		return nil, err
	}
	return RegionMapOf(src, crop, maxSide, shapes)
}

// RegionMapOf is RegionMap for a picture already in memory.
func RegionMapOf(src image.Image, crop []float64, maxSide int, shapes []Shape) ([]byte, error) {
	dst := scaled(src, crop, maxSide)
	// darken a little so the colors read
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.RGBA{0, 0, 0, 70}), image.Point{}, draw.Over)
	grid(dst)
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	for i, s := range shapes {
		c := shapeColors[i%len(shapeColors)]
		fill := color.RGBA{c.R / 3, c.G / 3, c.B / 3, 85}
		lx, ly, n := 0.0, 0.0, 0.0
		for _, poly := range s.Polygons {
			if len(poly) < 3 {
				continue
			}
			if !s.Hollow {
				r := vector.NewRasterizer(int(w), int(h))
				r.MoveTo(float32(poly[0][0]*w), float32(poly[0][1]*h))
				for _, pt := range poly[1:] {
					r.LineTo(float32(pt[0]*w), float32(pt[1]*h))
				}
				r.ClosePath()
				r.Draw(dst, dst.Bounds(), image.NewUniform(fill), image.Point{})
			}
			for j := range poly {
				a, b := poly[j], poly[(j+1)%len(poly)]
				line(dst, a[0]*w, a[1]*h, b[0]*w, b[1]*h, c, 2)
				lx += a[0]
				ly += a[1]
				n++
			}
		}
		for _, pt := range s.Points {
			x, y := pt[0]*w, pt[1]*h
			for a := 0.0; a < 2*math.Pi; a += 0.3 {
				line(dst, x+6*math.Cos(a), y+6*math.Sin(a), x+6*math.Cos(a+0.3), y+6*math.Sin(a+0.3), c, 2)
			}
			lx += pt[0]
			ly += pt[1]
			n++
		}
		if n > 0 {
			label(dst, int(lx/n*w)-len(s.Label)*7/2, int(ly/n*h)+4, s.Label, c)
		}
	}
	return encodeJPEG(dst)
}

// Closeups puts enlarged parts of a picture side by side, up to four in a
// row, with the outlines on them, to judge what is too small to see in the
// whole picture. Boxes and outlines are in fractions of the picture.
func Closeups(src image.Image, boxes [][4]float64, outlines [][][2]float64) ([]byte, error) {
	const side, gap = 300, 6
	cols := min(len(boxes), 4)
	if cols == 0 {
		return nil, errors.New("no closeups")
	}
	rows := (len(boxes) + cols - 1) / cols
	dst := image.NewRGBA(image.Rect(0, 0, cols*(side+gap)-gap, rows*(side+gap)-gap))
	b := src.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	green := color.RGBA{60, 255, 90, 255}
	for i, box := range boxes {
		x0, y0 := i%cols*(side+gap), i/cols*(side+gap)
		cw, ch := (box[2]-box[0])*w, (box[3]-box[1])*h
		k := side / max(cw, ch, 1)
		tile := image.Rect(x0, y0, x0+int(cw*k), y0+int(ch*k))
		from := image.Rect(int(box[0]*w), int(box[1]*h), int(box[2]*w), int(box[3]*h)).Add(b.Min)
		xdraw.CatmullRom.Scale(dst, tile, src, from, xdraw.Src, nil)
		sub := dst.SubImage(tile).(*image.RGBA)
		for _, poly := range outlines {
			for j := range poly {
				p, q := poly[j], poly[(j+1)%len(poly)]
				line(sub, float64(x0)+(p[0]-box[0])*w*k, float64(y0)+(p[1]-box[1])*h*k, float64(x0)+(q[0]-box[0])*w*k, float64(y0)+(q[1]-box[1])*h*k, green, 1)
			}
		}
		label(dst, x0+6, y0+16, strconv.Itoa(i+1), green)
	}
	return encodeJPEG(dst)
}

func grid(dst *image.RGBA) { gridIn(dst, []float64{0, 0, 1, 1}) }

// gridIn draws lines at round fractions of the picture over dst, which
// shows the part view = [left, top, right, bottom] of it. The step is the
// largest of 0.1, 0.05, 0.02, 0.01, 0.005, 0.002, 0.001 that still gives
// about eight lines or more across the wider side.
func gridIn(dst *image.RGBA, view []float64) {
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	span := math.Max(view[2]-view[0], view[3]-view[1])
	step, decimals := 0.1, 1
	for _, s := range []struct {
		step float64
		dec  int
	}{{0.1, 1}, {0.05, 2}, {0.02, 2}, {0.01, 2}, {0.005, 3}, {0.002, 3}, {0.001, 3}} {
		step, decimals = s.step, s.dec
		if span/s.step >= 8 {
			break
		}
	}
	c := color.RGBA{255, 255, 255, 255}
	first := func(v float64) float64 { return math.Floor(v/step+1e-9)*step + step }
	for v := first(view[0]); v < view[2]-1e-9; v += step {
		x := (v - view[0]) / (view[2] - view[0]) * w
		dashed(dst, x, 0, x, h, c)
		label(dst, int(x)-10, 12, strconv.FormatFloat(v, 'f', decimals, 64), c)
	}
	for v := first(view[1]); v < view[3]-1e-9; v += step {
		y := (v - view[1]) / (view[3] - view[1]) * h
		dashed(dst, 0, y, w, y, c)
		label(dst, 3, int(y)+4, strconv.FormatFloat(v, 'f', decimals, 64), c)
	}
}

// label writes text with a dark outline so it reads on any background.
func label(dst *image.RGBA, x, y int, s string, c color.RGBA) {
	for _, o := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {1, 1}} {
		d := font.Drawer{Dst: dst, Src: image.NewUniform(color.RGBA{0, 0, 0, 255}), Face: basicfont.Face7x13, Dot: fixed.P(x+o[0], y+o[1])}
		d.DrawString(s)
	}
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: basicfont.Face7x13, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

func blend(dst *image.RGBA, x, y int, c color.RGBA, a float64) {
	if !(image.Point{x, y}.In(dst.Bounds())) {
		return
	}
	o := dst.RGBAAt(x, y)
	mix := func(p, q uint8) uint8 { return uint8(float64(p)*(1-a) + float64(q)*a) }
	dst.SetRGBA(x, y, color.RGBA{mix(o.R, c.R), mix(o.G, c.G), mix(o.B, c.B), 255})
}

func line(dst *image.RGBA, x0, y0, x1, y1 float64, c color.RGBA, width int) {
	n := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		x, y := int(x0+(x1-x0)*t), int(y0+(y1-y0)*t)
		for dx := 0; dx < width; dx++ {
			for dy := 0; dy < width; dy++ {
				blend(dst, x+dx, y+dy, c, 1)
			}
		}
	}
}

func dashed(dst *image.RGBA, x0, y0, x1, y1 float64, c color.RGBA) {
	n := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for i := 0; i <= n; i++ {
		if i/4%2 == 1 {
			continue
		}
		t := float64(i) / float64(n)
		blend(dst, int(x0+(x1-x0)*t), int(y0+(y1-y0)*t), c, 0.55)
	}
}

// Load decodes a picture, keeps the part inside crop ([left, top, right,
// bottom] fractions; nil for all of it) and scales it down so its longest
// side is at most maxSide. Transparency is kept.
func Load(path string, crop []float64, maxSide int) (image.Image, error) {
	src, err := decodeLimited(path)
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	if len(crop) != 4 && max(b.Dx(), b.Dy()) <= maxSide {
		return src, nil
	}
	return scaled(src, crop, maxSide), nil
}

// LoadWhole decodes a whole picture, crop not applied, scaled down just
// enough that the part inside crop is at most maxSide on its longest side
// and the whole picture at most limit. A crop applied later then keeps its
// detail, and can still be changed.
func LoadWhole(path string, crop []float64, maxSide, limit int) (image.Image, error) {
	src, err := decodeLimited(path)
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	cw, ch := CroppedSize(b.Dx(), b.Dy(), crop)
	side := min(float64(maxSide)*float64(max(b.Dx(), b.Dy()))/max(cw, ch, 1), float64(limit))
	if float64(max(b.Dx(), b.Dy())) <= side {
		return src, nil
	}
	return scaled(src, nil, int(side)), nil
}
