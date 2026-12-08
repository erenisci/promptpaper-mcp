package capture

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestFromBGRA(t *testing.T) {
	// two pixels: pure blue and pure red, in BGRA with junk alpha
	buf := []byte{255, 0, 0, 7, 0, 0, 255, 0}
	img, err := fromBGRA(buf, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0, 0, 255, 255, 255, 0, 0, 255}
	if !bytes.Equal(img.Pix, want) {
		t.Fatalf("Pix = %v, want %v", img.Pix, want)
	}
	if _, err := fromBGRA(buf, 3, 1); err == nil {
		t.Fatal("short buffer was accepted")
	}
}

func TestIsBlank(t *testing.T) {
	const w, h = 64, 64
	flat := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(flat.Pix); i += 4 {
		flat.Pix[i], flat.Pix[i+1], flat.Pix[i+2], flat.Pix[i+3] = 17, 19, 24, 255
	}
	if !IsBlank(flat) {
		t.Fatal("uniform image should be blank")
	}

	// faint texture on a flat background still counts as blank
	textured := image.NewRGBA(flat.Rect)
	copy(textured.Pix, flat.Pix)
	for i := 0; i < len(textured.Pix); i += 4 * 7 {
		textured.Pix[i] += 3
	}
	if !IsBlank(textured) {
		t.Fatalf("faint texture should be blank, contrast %.2f", Contrast(textured))
	}

	// a dark gradient is a real (if quiet) picture
	gradient := image.NewRGBA(flat.Rect)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := gradient.PixOffset(x, y)
			v := uint8(10 + x/2)
			gradient.Pix[o], gradient.Pix[o+1], gradient.Pix[o+2], gradient.Pix[o+3] = v, v, v+5, 255
		}
	}
	if IsBlank(gradient) {
		t.Fatalf("gradient should not be blank, contrast %.2f", Contrast(gradient))
	}
}

func TestEncodePNG(t *testing.T) {
	img, _ := fromBGRA([]byte{10, 20, 30, 0}, 1, 1)
	data, err := EncodePNG(img)
	if err != nil {
		t.Fatal(err)
	}
	back, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := back.At(0, 0).RGBA()
	if r>>8 != 30 || g>>8 != 20 || b>>8 != 10 {
		t.Fatalf("round trip color = %d %d %d", r>>8, g>>8, b>>8)
	}
}
