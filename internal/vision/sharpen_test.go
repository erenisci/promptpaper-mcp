package vision

import (
	"image"
	"testing"
)

// drawn is a picture with a soft ramp and a hard line.
func drawn(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8(40 + 160*x/w)
			if x > w/2 && x < w/2+20 {
				v = 10
			}
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = v, uint8(200*y/h), 90, 255
		}
	}
	return img
}

func TestSharpenPutsTilesTogether(t *testing.T) {
	for _, size := range [][4]int{{700, 300, 2800, 1200}, {2400, 320, 3840, 512}, {90, 60, 360, 240}, {3840, 411, 3840, 411}} {
		img := drawn(size[0], size[1])
		tiles := 0
		out, err := sharpenWith(img, func(tile *image.RGBA) (*image.RGBA, error) {
			tiles++
			if tile.Rect.Dx() > tileSide+2*tilePad || tile.Rect.Dy() > tileSide+2*tilePad {
				t.Fatalf("tile of %v", tile.Rect)
			}
			// a model that enlarges and shifts all colors
			big := scaled(tile, tile.Rect, tile.Rect.Dx()*sharpen4, tile.Rect.Dy()*sharpen4)
			for i := range big.Pix {
				if i%4 != 3 {
					big.Pix[i] = uint8(min(int(big.Pix[i])+12, 255))
				}
			}
			return big, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if out.Rect.Dx() != size[2] || out.Rect.Dy() != size[3] {
			t.Fatalf("%v became %v", size, out.Rect)
		}
		// the picture itself, enlarged: no seam, no shifted color
		want, worst := scaled(img, img.Rect, size[2], size[3]), 0
		for y := 0; y < size[3]; y += 3 {
			for x := 0; x < size[2]; x += 3 {
				if near := size[2] / 2; x > near-90 && x < near+20*size[2]/size[0]+90 {
					continue // the line, which scaling twice softens
				}
				i := out.PixOffset(x, y)
				for c := 0; c < 3; c++ {
					worst = max(worst, abs(int(out.Pix[i+c])-int(want.Pix[i+c])))
				}
			}
		}
		if worst > 6 {
			t.Errorf("%v: %d tiles, off by up to %d", size, tiles, worst)
		}
	}
}

func TestSharpenRefusesOddTiles(t *testing.T) {
	if _, err := sharpenWith(drawn(80, 80), func(tile *image.RGBA) (*image.RGBA, error) { return tile, nil }); err == nil {
		t.Error("a tile that was not enlarged was taken")
	}
	if _, err := fromPlanes(make([]float32, 10), 4, 4); err == nil {
		t.Error("too few numbers were taken")
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
