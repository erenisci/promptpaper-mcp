package media

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"io"
	"os"
)

// Phones save every photo the way the sensor sees it and note how to turn
// it. Browsers follow the note, Go's decoders do not, so an area pointed at
// in the picture would land somewhere else.

// turnOf reads that note from the bytes of a JPEG: 1 is upright, 2 to 8
// are the other ways a picture can lie.
func turnOf(data []byte) int {
	if !bytes.HasPrefix(data, []byte{0xFF, 0xD8}) {
		return 1
	}
	for i := 2; i+4 <= len(data) && data[i] == 0xFF; {
		kind := data[i+1]
		if kind == 0xFF {
			i++
			continue
		}
		if kind == 0xDA || kind == 0xD9 {
			break
		}
		n := int(binary.BigEndian.Uint16(data[i+2:]))
		if n < 2 || i+2+n > len(data) {
			break
		}
		if s := data[i+4 : i+2+n]; kind == 0xE1 && bytes.HasPrefix(s, []byte("Exif\x00\x00")) {
			return turnIn(s[6:])
		}
		i += 2 + n
	}
	return 1
}

func turnIn(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var o binary.ByteOrder = binary.BigEndian
	if t[0] == 'I' {
		o = binary.LittleEndian
	}
	at := int64(o.Uint32(t[4:]))
	if at+2 > int64(len(t)) {
		return 1
	}
	for i, n := at+2, int64(o.Uint16(t[at:])); n > 0 && i+12 <= int64(len(t)); i, n = i+12, n-1 {
		if o.Uint16(t[i:]) == 0x0112 {
			if v := int(o.Uint16(t[i+8:])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

// upright turns a picture the way its note says.
func upright(src image.Image, turn int) image.Image {
	if turn < 2 || turn > 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	in := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(in, in.Rect, src, b.Min, draw.Src)
	W, H := w, h
	if turn >= 5 {
		W, H = h, w
	}
	out := image.NewNRGBA(image.Rect(0, 0, W, H))
	for y := range H {
		for x := range W {
			sx, sy := x, y
			switch turn {
			case 2:
				sx = w - 1 - x
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sy = h - 1 - y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			copy(out.Pix[y*out.Stride+x*4:][:4], in.Pix[sy*in.Stride+sx*4:][:4])
		}
	}
	return out
}

// sizeOf reads how large the picture at path is when it stands upright, and
// how it lies in the file.
func sizeOf(path string) (w, h, turn int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, 1, err
	}
	defer f.Close()
	head, err := io.ReadAll(io.LimitReader(f, 256<<10)) // the notes come first
	if err != nil {
		return 0, 0, 1, err
	}
	cfg, _, err := image.DecodeConfig(io.MultiReader(bytes.NewReader(head), f))
	if err != nil {
		return 0, 0, 1, err
	}
	if turn = turnOf(head); turn >= 5 {
		return cfg.Height, cfg.Width, turn, nil
	}
	return cfg.Width, cfg.Height, turn, nil
}
