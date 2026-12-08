package capture

import (
	"bytes"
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
	flat, _ := fromBGRA([]byte{1, 2, 3, 0, 1, 2, 3, 99}, 2, 1)
	if !IsBlank(flat) {
		t.Fatal("uniform image should be blank")
	}
	varied, _ := fromBGRA([]byte{1, 2, 3, 0, 1, 2, 4, 0}, 2, 1)
	if IsBlank(varied) {
		t.Fatal("varied image should not be blank")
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
