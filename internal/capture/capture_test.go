package capture

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"strings"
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

func TestMotion(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 4, 2))
	b := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for i := range a.Pix {
		a.Pix[i], b.Pix[i] = 100, 100
	}
	// one pixel moved a lot, one by less than the threshold
	b.Pix[0] = 200
	b.Pix[4] = 100 + MotionThreshold - 1
	m, share, err := Motion(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if share != 1.0/8 {
		t.Errorf("share = %v, want 1/8", share)
	}
	if r, g := m.Pix[0], m.Pix[1]; r <= g {
		t.Errorf("moved pixel not red: %v", m.Pix[0:4])
	}
	if m.Pix[4] != m.Pix[5] {
		t.Errorf("still pixel not grey: %v", m.Pix[4:8])
	}
	if _, _, err := Motion(a, image.NewRGBA(image.Rect(0, 0, 2, 2))); err == nil {
		t.Error("frames of different size should fail")
	}
}

func TestVisibleMotion(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 320, 180))
	b := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for i := range a.Pix {
		a.Pix[i], b.Pix[i] = 80, 80
	}
	// a block on the right changes a lot (visible); single pixels everywhere
	// change too, but average out in their cells
	for y := 0; y < 90; y++ {
		for x := 240; x < 320; x++ {
			b.Pix[y*b.Stride+x*4] = 255
			b.Pix[y*b.Stride+x*4+1] = 255
		}
	}
	for y := 100; y < 180; y += 2 {
		b.Pix[y*b.Stride] = 255
	}
	all, left := VisibleMotion(a, b)
	if math.Abs(all-0.125) > 0.01 {
		t.Errorf("all = %v, want 1/8 (a quarter of the width over half the height)", all)
	}
	if left != 0 {
		t.Errorf("left = %v, want 0", left)
	}
	if all, _ := VisibleMotion(a, image.NewRGBA(image.Rect(0, 0, 10, 10))); all != 0 {
		t.Error("frames of different size should give 0")
	}
}

func TestJudgeMotion(t *testing.T) {
	for _, tc := range []struct {
		all, left float64
		want      string
	}{
		{0.0005, 0, "Hardly anything"},
		{0.02, 0, "in the range of popular scenic"},
		{0.15, 0, "Lively"},
		{0.5, 0.5, "Most of the frame"},
		{0.03, 0.3, "left third"},
	} {
		if got := JudgeMotion(tc.all, tc.left); !strings.Contains(got, tc.want) {
			t.Errorf("JudgeMotion(%v, %v) = %q, want it to mention %q", tc.all, tc.left, got, tc.want)
		}
	}
}
