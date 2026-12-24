package vision

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

const (
	drawingModel = "drawing.onnx"
	// sharpSide is the longest side of a sharpened drawing, readSide what the
	// model looks at. It draws everything four times as large; coming back to
	// 4K from there smooths every line. Drawings larger than readSide that
	// need sharpening hold no more detail than that anyway.
	sharpSide = 3840
	readSide  = 1920
	sharpen4  = 4
	// one tile at a time keeps the memory small; the model sees a bit more
	// than it draws, so tiles meet without a seam
	tileSide = 176
	tilePad  = 16
	// toneCell is how large the places are, in pixels of the finished
	// picture, whose average color stays as it was
	toneCell = 96
)

// Sharpen draws a soft, small or badly compressed drawing again in 4K, with
// clean lines, and keeps its colors. Results are kept in the user's cache:
// it returns the file as well.
func (e *Engine) Sharpen(img *image.RGBA) (*image.RGBA, string, error) {
	base, err := studiesDir()
	if err != nil {
		return nil, "", err
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s|%d|%v|", drawingModel, sharpSide, img.Rect)
	h.Write(img.Pix)
	kept := filepath.Join(filepath.Dir(base), "sharpened", hex.EncodeToString(h.Sum(nil))[:20]+".png")
	if old, err := readPNG(kept); err == nil {
		return old, kept, nil
	}
	s, err := e.session(drawingModel)
	if err != nil {
		return nil, "", err
	}
	out, err := sharpenWith(img, func(tile *image.RGBA) (*image.RGBA, error) {
		w, h := tile.Rect.Dx(), tile.Rect.Dy()
		res, err := s.run([]tensor{{"input", []int64{1, 3, int64(h), int64(w)}, planes(tile, [3]float32{}, [3]float32{255, 255, 255})}}, []string{"output"})
		if err != nil {
			return nil, err
		}
		return fromPlanes(res[0].data, w*sharpen4, h*sharpen4)
	})
	if err != nil {
		return nil, "", err
	}
	if err := os.MkdirAll(filepath.Dir(kept), 0o755); err != nil {
		return nil, "", err
	}
	part := kept + ".part"
	if err := WritePNG(part, out); err != nil {
		return nil, "", err
	}
	return out, kept, os.Rename(part, kept)
}

// sharpenWith cuts the picture into tiles, has each drawn four times as
// large and puts them together at the size a wallpaper needs.
func sharpenWith(img *image.RGBA, enlarge func(*image.RGBA) (*image.RGBA, error)) (*image.RGBA, error) {
	W, H := img.Rect.Dx(), img.Rect.Dy()
	k := min(1, readSide/float64(max(W, H)))
	w, h := max(1, int(float64(W)*k+0.5)), max(1, int(float64(H)*k+0.5))
	in := scaled(img, img.Rect, w, h)
	big := image.NewRGBA(image.Rect(0, 0, w*sharpen4, h*sharpen4))
	for y := 0; y < h; y += tileSide {
		for x := 0; x < w; x += tileSide {
			r := image.Rect(x-tilePad, y-tilePad, x+tileSide+tilePad, y+tileSide+tilePad).Intersect(in.Rect)
			t, err := enlarge(scaled(in, r, r.Dx(), r.Dy()))
			if err != nil {
				return nil, err
			}
			if t.Rect.Dx() != r.Dx()*sharpen4 || t.Rect.Dy() != r.Dy()*sharpen4 {
				return nil, fmt.Errorf("the model drew %v for a tile of %v", t.Rect.Size(), r.Size())
			}
			n := min(tileSide, w-x) * sharpen4 * 4
			for v := 0; v < min(tileSide, h-y)*sharpen4; v++ {
				from := t.Pix[t.PixOffset((x-r.Min.X)*sharpen4, (y-r.Min.Y)*sharpen4+v):]
				copy(big.Pix[big.PixOffset(x*sharpen4, y*sharpen4+v):], from[:n])
			}
		}
	}
	// from the size of the original, so a picture that is 4K already keeps
	// its size to the pixel and an analysis of it still fits
	o := min(sharpSide, float64(sharpen4*max(w, h))) / float64(max(W, H))
	out := scaled(big, big.Rect, max(1, int(float64(W)*o+0.5)), max(1, int(float64(H)*o+0.5)))
	keepTone(out, in)
	return out, nil
}

// keepTone gives every place of the picture the average color it has in the
// other one, so that only the lines change.
func keepTone(img, like *image.RGBA) {
	W, H := img.Rect.Dx(), img.Rect.Dy()
	w, h := max(1, (W+toneCell/2)/toneCell), max(1, (H+toneCell/2)/toneCell)
	a, b := averages(img, w, h), averages(like, w, h)
	var d [3]*Mask
	for c := range d {
		d[c] = &Mask{W: w, H: h, A: make([]float32, w*h)}
		for i := range d[c].A {
			d[c].A[i] = float32(b[i][c] - a[i][c])
		}
	}
	for y := 0; y < H; y++ {
		row := img.Pix[y*img.Stride:]
		for x := 0; x < W; x++ {
			u, v := (float64(x)+0.5)/float64(W), (float64(y)+0.5)/float64(H)
			for c := range d {
				row[x*4+c] = uint8(min(max(float32(row[x*4+c])+d[c].At(u, v), 0), 255) + 0.5)
			}
		}
	}
}

// averages gives the mean color of each of w by h cells of a picture.
func averages(img *image.RGBA, w, h int) [][3]float64 {
	W, H := img.Rect.Dx(), img.Rect.Dy()
	out, n := make([][3]float64, w*h), make([]float64, w*h)
	for y := 0; y < H; y++ {
		row := img.Pix[y*img.Stride:]
		for x := 0; x < W; x++ {
			i := y*h/H*w + x*w/W
			n[i]++
			for c := 0; c < 3; c++ {
				out[i][c] += float64(row[x*4+c])
			}
		}
	}
	for i := range out {
		for c := range out[i] {
			out[i][c] /= max(n[i], 1)
		}
	}
	return out
}

// fromPlanes is the picture a model answers with, in 0 to 1.
func fromPlanes(data []float32, w, h int) (*image.RGBA, error) {
	if len(data) != 3*w*h {
		return nil, fmt.Errorf("the model answered with %d numbers instead of %d", len(data), 3*w*h)
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		for c := 0; c < 3; c++ {
			out.Pix[i*4+c] = uint8(min(max(data[c*w*h+i], 0), 1)*255 + 0.5)
		}
		out.Pix[i*4+3] = 255
	}
	return out, nil
}

func readPNG(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	out := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(out, out.Rect, img, img.Bounds().Min, draw.Src)
	return out, nil
}
