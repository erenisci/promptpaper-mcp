package media

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

// adobeRGB is a profile like the one cameras write for Adobe RGB (1998).
func adobeRGB() []byte {
	be := binary.BigEndian
	xyz := func(v ...float64) []byte {
		b := append([]byte("XYZ "), 0, 0, 0, 0)
		for _, x := range v {
			b = be.AppendUint32(b, uint32(int32(x*65536)))
		}
		return b
	}
	gamma := append([]byte("curv\x00\x00\x00\x00\x00\x00\x00\x01"), 0x02, 0x33, 0, 0)
	tags := []struct {
		name string
		data []byte
	}{
		{"rXYZ", xyz(0.60974, 0.31111, 0.01947)}, {"gXYZ", xyz(0.20528, 0.62567, 0.06087)}, {"bXYZ", xyz(0.14919, 0.06322, 0.74457)},
		{"rTRC", gamma}, {"gTRC", gamma}, {"bTRC", gamma},
	}
	p := make([]byte, 128)
	copy(p[16:], "RGB XYZ ")
	p = be.AppendUint32(p, uint32(len(tags)))
	at := len(p) + 12*len(tags)
	var body []byte
	for _, t := range tags {
		p = append(p, t.name...)
		p = be.AppendUint32(be.AppendUint32(p, uint32(at+len(body))), uint32(len(t.data)))
		body = append(body, t.data...)
	}
	return append(p, body...)
}

// withSegment puts a segment right after the start of a JPEG.
func withSegment(file []byte, kind byte, data []byte) []byte {
	n := len(data) + 2
	out := append([]byte{0xFF, 0xD8, 0xFF, kind, byte(n >> 8), byte(n)}, data...)
	return append(out, file[2:]...)
}

func jpegOf(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func save(t *testing.T, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.jpg")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func near(a, b color.Color, by int) bool {
	x, y := color.NRGBAModel.Convert(a).(color.NRGBA), color.NRGBAModel.Convert(b).(color.NRGBA)
	d := func(p, q uint8) bool { return int(p)-int(q) <= by && int(q)-int(p) <= by }
	return d(x.R, y.R) && d(x.G, y.G) && d(x.B, y.B)
}

// The expected colors are what Little CMS makes of the same values.
func TestColorProfile(t *testing.T) {
	for _, c := range [][2]color.NRGBA{
		{{161, 135, 100, 255}, {172, 136, 98, 255}},
		{{155, 179, 213, 255}, {145, 180, 215, 255}},
		{{128, 128, 128, 255}, {128, 128, 128, 255}},
	} {
		img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
		for i := range 256 {
			img.SetNRGBA(i%16, i/16, c[0])
		}
		file := jpegOf(t, img)
		tagged := save(t, withSegment(file, 0xE2, append([]byte("ICC_PROFILE\x00\x01\x01"), adobeRGB()...)))
		got, err := decodeLimited(tagged)
		if err != nil {
			t.Fatal(err)
		}
		if !near(got.At(8, 8), c[1], 3) {
			t.Errorf("%v became %v, want %v", c[0], got.At(8, 8), c[1])
		}
		plain, err := decodeLimited(save(t, file))
		if err != nil {
			t.Fatal(err)
		}
		if !near(plain.At(8, 8), c[0], 2) {
			t.Errorf("without a profile %v became %v", c[0], plain.At(8, 8))
		}
	}
}

// Broken profiles and notes must leave the picture as it is, not crash.
func TestBrokenProfile(t *testing.T) {
	whole := adobeRGB()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for n := 0; n <= len(whole); n += 3 {
		toSRGB(img, whole[:n])
		turnIn(whole[:n])
	}
	for i := range whole {
		bad := bytes.Clone(whole)
		bad[i] = 0xFF
		toSRGB(img, bad)
	}
}

func TestTurnedPhoto(t *testing.T) {
	// upright: red top left, green top right, blue bottom left
	red, green, blue, white := color.NRGBA{220, 30, 30, 255}, color.NRGBA{30, 200, 30, 255}, color.NRGBA{30, 30, 220, 255}, color.NRGBA{240, 240, 240, 255}
	up := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := range 32 {
		for x := range 64 {
			up.SetNRGBA(x, y, [][]color.NRGBA{{red, green}, {blue, white}}[y/16][x/32])
		}
	}
	// where a corner of the upright picture lies in the file, per note
	lies := map[int]func(x, y int) (int, int){
		1: func(x, y int) (int, int) { return x, y },
		2: func(x, y int) (int, int) { return 63 - x, y },
		3: func(x, y int) (int, int) { return 63 - x, 31 - y },
		4: func(x, y int) (int, int) { return x, 31 - y },
		5: func(x, y int) (int, int) { return y, x },
		6: func(x, y int) (int, int) { return y, 63 - x },
		7: func(x, y int) (int, int) { return 31 - y, 63 - x },
		8: func(x, y int) (int, int) { return 31 - y, x },
	}
	for turn, at := range lies {
		w, h := 64, 32
		if turn >= 5 {
			w, h = h, w
		}
		in := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range 32 {
			for x := range 64 {
				fx, fy := at(x, y)
				in.SetNRGBA(fx, fy, up.NRGBAAt(x, y))
			}
		}
		note := []byte("Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00")
		note[6+8+2+9] = byte(turn)
		p := save(t, withSegment(jpegOf(t, in), 0xE1, note))
		check := func(img image.Image) {
			t.Helper()
			b := img.Bounds()
			if b.Dx() != 64 || b.Dy() != 32 {
				t.Fatalf("note %d: %v, want 64x32", turn, b)
			}
			for _, c := range []struct {
				x, y int
				want color.NRGBA
			}{{8, 8, red}, {56, 8, green}, {8, 26, blue}, {56, 26, white}} {
				if !near(img.At(c.x, c.y), c.want, 25) {
					t.Errorf("note %d: %d,%d is %v, want %v", turn, c.x, c.y, img.At(c.x, c.y), c.want)
				}
			}
		}
		got, err := decodeLimited(p)
		if err != nil {
			t.Fatal(err)
		}
		check(got)
		if info, err := Inspect(p); err != nil || info.Width != 64 || info.Height != 32 {
			t.Errorf("note %d: Inspect says %dx%d, %v", turn, info.Width, info.Height, err)
		}
		// the project's copy is written upright, so no reader can differ
		if changed, err := Shrink(p, nil, 3840); err != nil || changed != (turn != 1) {
			t.Errorf("note %d: Shrink = %v, %v", turn, changed, err)
		}
		data, _ := os.ReadFile(p)
		again, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if turn != 1 {
			check(again)
		}
	}
}
