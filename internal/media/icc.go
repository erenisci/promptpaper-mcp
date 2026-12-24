package media

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"image"
	"image/draw"
	"io"
	"math"
)

// Phones and cameras save colors in larger color spaces (Display P3, Adobe
// RGB) and say so in an ICC profile. Browsers, and so web wallpapers, follow
// the profile; Go's decoders ignore it. Everything made from the decoded
// picture (backgrounds, eyelids, measured colors) would then not match the
// picture it is drawn over, so pictures are converted to sRGB when read.

// profileOf finds the ICC profile in the bytes of a JPEG or PNG file; nil
// if there is none.
func profileOf(data []byte) []byte {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8}):
		return jpegProfile(data)
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return pngProfile(data)
	}
	return nil
}

func jpegProfile(data []byte) []byte {
	const name = "ICC_PROFILE\x00"
	parts := map[byte][]byte{}
	for i := 2; i+4 <= len(data) && data[i] == 0xFF; {
		kind := data[i+1]
		if kind == 0xFF { // padding
			i++
			continue
		}
		if kind == 0xDA || kind == 0xD9 { // the picture itself begins
			break
		}
		n := int(binary.BigEndian.Uint16(data[i+2:]))
		if n < 2 || i+2+n > len(data) {
			break
		}
		if s := data[i+4 : i+2+n]; kind == 0xE2 && len(s) > len(name)+2 && string(s[:len(name)]) == name {
			parts[s[len(name)]] = s[len(name)+2:]
		}
		i += 2 + n
	}
	var out []byte
	for k := 1; k <= len(parts); k++ {
		p, ok := parts[byte(k)]
		if !ok {
			return nil
		}
		out = append(out, p...)
	}
	return out
}

func pngProfile(data []byte) []byte {
	for i := 8; i+12 <= len(data); {
		n, kind := int(binary.BigEndian.Uint32(data[i:])), string(data[i+4:i+8])
		if n < 0 || n > len(data)-i-12 || kind == "IDAT" {
			return nil
		}
		if kind == "iCCP" {
			body := data[i+8 : i+8+n]
			z := bytes.IndexByte(body, 0)
			if z < 0 || z+2 > len(body) {
				return nil
			}
			r, err := zlib.NewReader(bytes.NewReader(body[z+2:]))
			if err != nil {
				return nil
			}
			out, err := io.ReadAll(io.LimitReader(r, 4<<20))
			if err != nil {
				return nil
			}
			return out
		}
		i += 12 + n
	}
	return nil
}

// colorSpace is what a simple RGB profile says: how each channel becomes
// light, and what the three lights look like (in XYZ, D50).
type colorSpace struct {
	light [3][256]float64
	xyz   [3][3]float64
}

// readSpace reads a profile made of three curves and three colors, the kind
// all cameras, phones and paint programs write; ok is false for others.
func readSpace(p []byte) (s colorSpace, ok bool) {
	if len(p) < 132 || string(p[16:20]) != "RGB " || string(p[20:24]) != "XYZ " {
		return s, false
	}
	n := int(binary.BigEndian.Uint32(p[128:]))
	tag := func(name string) []byte {
		for i := 0; i < n && 132+12*(i+1) <= len(p); i++ {
			t := p[132+12*i:]
			at, size := int(binary.BigEndian.Uint32(t[4:])), int(binary.BigEndian.Uint32(t[8:]))
			if string(t[:4]) == name && at >= 0 && size >= 0 && at <= len(p) && size <= len(p)-at {
				return p[at : at+size]
			}
		}
		return nil
	}
	if tag("A2B0") != nil { // tables win over the simple description
		return s, false
	}
	for c, name := range []string{"r", "g", "b"} {
		x := tag(name + "XYZ")
		if len(x) < 20 || string(x[:4]) != "XYZ " {
			return s, false
		}
		for k := range 3 {
			s.xyz[c][k] = fixed16(x[8+4*k:])
		}
		f := curve(tag(name + "TRC"))
		if f == nil {
			return s, false
		}
		for v := range 256 {
			s.light[c][v] = f(float64(v) / 255)
		}
	}
	return s, true
}

func fixed16(b []byte) float64 { return float64(int32(binary.BigEndian.Uint32(b))) / 65536 }

// curve reads a tone curve; nil if it is not one it knows.
func curve(t []byte) func(v float64) float64 {
	if len(t) < 12 {
		return nil
	}
	switch string(t[:4]) {
	case "curv":
		n := int(binary.BigEndian.Uint32(t[8:]))
		switch {
		case n == 0:
			return func(v float64) float64 { return v }
		case n < 0 || n > (len(t)-12)/2:
			return nil
		case n == 1:
			g := float64(binary.BigEndian.Uint16(t[12:])) / 256
			return func(v float64) float64 { return math.Pow(v, g) }
		}
		at := func(i int) float64 { return float64(binary.BigEndian.Uint16(t[12+2*i:])) / 65535 }
		return func(v float64) float64 {
			x := v * float64(n-1)
			i := min(int(x), n-2)
			return at(i) + (at(i+1)-at(i))*(x-float64(i))
		}
	case "para":
		kind := int(binary.BigEndian.Uint16(t[8:]))
		if kind > 4 {
			return nil
		}
		count := []int{1, 3, 4, 5, 7}[kind]
		if len(t) < 12+4*count {
			return nil
		}
		q := [7]float64{}
		for i := range count {
			q[i] = fixed16(t[12+4*i:])
		}
		g, a, b, c, d, e, f := q[0], q[1], q[2], q[3], q[4], q[5], q[6]
		switch kind {
		case 0:
			a, d = 1, -1
		case 1, 2:
			if a == 0 {
				return nil
			}
			e, f = c, c // the curve sits on c; below its start it is just c
			c, d = 0, -b/a
			if kind == 1 {
				e, f = 0, 0
			}
		case 3:
			e, f = 0, 0
		}
		return func(v float64) float64 {
			if v >= d {
				return math.Pow(max(a*v+b, 0), g) + e
			}
			return c*v + f
		}
	}
	return nil
}

// fromXYZ turns XYZ (D50) into the light of sRGB's three channels.
var fromXYZ = [3][3]float64{
	{3.1338561, -1.6168667, -0.4906146},
	{-0.9787684, 1.9161415, 0.0334540},
	{0.0719453, -0.2289914, 1.4052427},
}

// toSRGB converts a picture with the given profile to sRGB. A picture that
// already is sRGB, or whose profile it cannot read, comes back unchanged.
func toSRGB(src image.Image, profile []byte) image.Image {
	if _, gray := src.(*image.Gray); gray || profile == nil {
		return src
	}
	s, ok := readSpace(profile)
	if !ok {
		return src
	}
	var m [3][3]float64 // from the light of its channels to that of sRGB's
	for i := range 3 {
		for c := range 3 {
			for k := range 3 {
				m[i][c] += fromXYZ[i][k] * s.xyz[c][k]
			}
		}
	}
	const steps = 4096
	var shade [steps + 1]uint8
	for i := range shade {
		v := float64(i) / steps
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		shade[i] = uint8(v*255 + 0.5)
	}
	convert := func(r, g, b uint8) (out [3]uint8) {
		lr, lg, lb := s.light[0][r], s.light[1][g], s.light[2][b]
		for i := range 3 {
			out[i] = shade[int(min(max(m[i][0]*lr+m[i][1]*lg+m[i][2]*lb, 0), 1)*steps+0.5)]
		}
		return out
	}
	// is it sRGB under another name?
	far := 0
	for _, c := range [][3]uint8{{200, 60, 40}, {50, 180, 70}, {40, 70, 190}, {128, 128, 128}, {230, 180, 150}} {
		o := convert(c[0], c[1], c[2])
		for i := range 3 {
			far = max(far, int(o[i])-int(c[i]), int(c[i])-int(o[i]))
		}
	}
	if far <= 2 {
		return src
	}
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	draw.Draw(dst, b, src, b.Min, draw.Src)
	for i := 0; i+3 < len(dst.Pix); i += 4 {
		o := convert(dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2])
		copy(dst.Pix[i:], o[:])
	}
	return dst
}
