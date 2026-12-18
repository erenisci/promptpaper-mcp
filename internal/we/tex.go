package we

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// Wallpaper Engine keeps scene textures in its own .tex container. The
// editor stores imported pictures as the encoded JPEG or PNG file inside
// it, with smaller copies for the mip levels:
//
//	"TEXV0005\0" "TEXI0001\0"
//	i32 format (0 = RGBA8888), i32 flags (2 = clamp), i32 texW, texH (each
//	rounded up to a power of two), i32 imgW, imgH, u32 average color (R, G,
//	B, A bytes)
//	"TEXB0003\0" i32 image count (1), i32 image format (FreeImage id:
//	2 = JPEG, 13 = PNG; -1 = raw pixels)
//	i32 mip count, per mip: i32 w, h, i32 lz4 (0), i32 raw size (0 for an
//	encoded file), i32 byte count, bytes
//
// This is what the editor wrote in every Workshop scene studied; Wallpaper
// Engine reads such files without the editor.

const (
	texFlagPoint = 1 // no interpolation: pixel art stays crisp
	texFlagClamp = 2
	texJPEG      = 2
	texPNG       = 13
	// the shorter side of the smallest mip stays at or above this (the
	// editor stops at 240x135 for 1920x1080)
	texMinMip = 128
)

// TexInfo is the header of a .tex file.
type TexInfo struct {
	Format, Flags            int
	TexW, TexH, ImgW, ImgH   int
	Color                    color.NRGBA
	ImageFormat, Mips, Bytes int
}

// ScenePixelated reports whether the scene in dir was built as pixel art:
// its background is drawn without interpolation.
func ScenePixelated(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "materials", "background.tex"))
	if err != nil {
		return false
	}
	info, _, err := ReadTex(data)
	return err == nil && info.Flags&texFlagPoint != 0
}

// TexOptions changes how EncodeTexWith stores a picture.
type TexOptions struct {
	Mips     bool // smaller copies for mip levels (opaque pictures only)
	Lossless bool // always PNG: masks and flow maps need exact values
	Point    bool // sample without interpolation (pixel art)
}

// EncodeTex wraps a picture in a .tex. Opaque pictures are stored as JPEG
// (quality 92) and get mip levels down to about 128 px; pictures with
// transparency are stored as PNG. mips false stores one level (masks).
func EncodeTex(img image.Image, mips bool) ([]byte, error) {
	return EncodeTexWith(img, TexOptions{Mips: mips})
}

// EncodeTexWith is EncodeTex with all options.
func EncodeTexWith(img image.Image, o TexOptions) ([]byte, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 {
		return nil, errors.New("empty image")
	}
	rgba := toNRGBA(img)
	opaque := rgba.Opaque() && !o.Lossless
	imgFmt := texPNG
	if opaque {
		imgFmt = texJPEG
	}
	mips := o.Mips
	flags := texFlagClamp
	if o.Point {
		flags |= texFlagPoint
		mips = false // halving would blur the pixels again
	}

	var levels [][]byte
	var sizes [][2]int
	cur := rgba
	for {
		var buf bytes.Buffer
		var err error
		if opaque {
			err = jpeg.Encode(&buf, cur, &jpeg.Options{Quality: 95})
		} else {
			err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, cur)
		}
		if err != nil {
			return nil, err
		}
		levels = append(levels, buf.Bytes())
		cw, ch := cur.Bounds().Dx(), cur.Bounds().Dy()
		sizes = append(sizes, [2]int{cw, ch})
		if !mips || !opaque || min(cw, ch)/2 < texMinMip {
			break
		}
		cur = halve(cur)
	}

	var out bytes.Buffer
	str := func(s string) { out.WriteString(s); out.WriteByte(0) }
	i32 := func(v int) { binary.Write(&out, binary.LittleEndian, int32(v)) }
	str("TEXV0005")
	str("TEXI0001")
	i32(0) // RGBA8888
	i32(flags)
	i32(pow2(w))
	i32(pow2(h))
	i32(w)
	i32(h)
	avg := average(rgba)
	out.Write([]byte{avg.R, avg.G, avg.B, avg.A})
	str("TEXB0003")
	i32(1)
	i32(imgFmt)
	i32(len(levels))
	for k, data := range levels {
		i32(sizes[k][0])
		i32(sizes[k][1])
		i32(0) // not lz4 compressed
		i32(0) // raw size: unused for an encoded file
		i32(len(data))
		out.Write(data)
	}
	return out.Bytes(), nil
}

// ReadTex parses a .tex header and returns the first (largest) mip level as
// stored: the JPEG or PNG file for pictures written by EncodeTex or the editor.
func ReadTex(data []byte) (TexInfo, []byte, error) {
	var info TexInfo
	r := bytes.NewReader(data)
	str := func() (string, error) {
		var s []byte
		for {
			c, err := r.ReadByte()
			if err != nil {
				return "", err
			}
			if c == 0 {
				return string(s), nil
			}
			s = append(s, c)
		}
	}
	i32 := func() (int, error) {
		var v int32
		err := binary.Read(r, binary.LittleEndian, &v)
		return int(v), err
	}
	fail := func(what string) (TexInfo, []byte, error) {
		return info, nil, fmt.Errorf("not a texture Wallpaper Engine wrote: %s", what)
	}
	if s, err := str(); err != nil || s != "TEXV0005" {
		return fail("missing TEXV0005")
	}
	if _, err := str(); err != nil {
		return fail("header")
	}
	vals := make([]int, 6)
	for k := range vals {
		v, err := i32()
		if err != nil {
			return fail("header")
		}
		vals[k] = v
	}
	info.Format, info.Flags, info.TexW, info.TexH, info.ImgW, info.ImgH = vals[0], vals[1], vals[2], vals[3], vals[4], vals[5]
	var c [4]byte
	if _, err := r.Read(c[:]); err != nil {
		return fail("color")
	}
	info.Color = color.NRGBA{c[0], c[1], c[2], c[3]}
	cont, err := str()
	if err != nil || len(cont) != 8 || cont[:4] != "TEXB" {
		return fail("missing TEXB")
	}
	version := int(cont[7] - '0')
	if _, err := i32(); err != nil { // image count
		return fail("image count")
	}
	info.ImageFormat = -1
	if version >= 3 {
		if info.ImageFormat, err = i32(); err != nil {
			return fail("image format")
		}
	}
	if version >= 4 {
		if _, err := i32(); err != nil {
			return fail("header")
		}
	}
	if info.Mips, err = i32(); err != nil || info.Mips < 1 {
		return fail("mip count")
	}
	for k := 0; k < 4; k++ { // w, h, lz4, raw size
		if _, err := i32(); err != nil {
			return fail("mip header")
		}
	}
	n, err := i32()
	if err != nil || n < 0 || n > r.Len() {
		return fail("mip size")
	}
	info.Bytes = n
	first := make([]byte, n)
	if _, err := r.Read(first); err != nil {
		return fail("mip data")
	}
	return info, first, nil
}

// DecodeTex returns the picture in a .tex that stores a JPEG or PNG file.
func DecodeTex(data []byte) (image.Image, error) {
	info, first, err := ReadTex(data)
	if err != nil {
		return nil, err
	}
	switch info.ImageFormat {
	case texJPEG:
		return jpeg.Decode(bytes.NewReader(first))
	case texPNG:
		return png.Decode(bytes.NewReader(first))
	}
	return nil, fmt.Errorf("texture stores image format %d, only JPEG and PNG can be read back", info.ImageFormat)
}

func pow2(n int) int {
	p := 1
	for p < n {
		p <<= 1
	}
	return p
}

func toNRGBA(img image.Image) *image.NRGBA {
	if n, ok := img.(*image.NRGBA); ok && n.Rect.Min == (image.Point{}) {
		return n
	}
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, img, b.Min, draw.Src)
	return out
}

// halve scales a picture to half size by averaging 2x2 blocks.
func halve(src *image.NRGBA) *image.NRGBA {
	w, h := src.Rect.Dx()/2, src.Rect.Dy()/2
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var s [4]int
			for dy := 0; dy < 2; dy++ {
				o := src.PixOffset(2*x, 2*y+dy)
				for k := 0; k < 8; k++ {
					s[k%4] += int(src.Pix[o+k])
				}
			}
			d := dst.PixOffset(x, y)
			for k := 0; k < 4; k++ {
				dst.Pix[d+k] = uint8((s[k] + 2) / 4)
			}
		}
	}
	return dst
}

// average is the mean color of the visible pixels, which Wallpaper Engine
// shows while the texture loads.
func average(img *image.NRGBA) color.NRGBA {
	var r, g, b, a, n int
	step := 1 + img.Rect.Dx()*img.Rect.Dy()/65536
	for i := 0; i+3 < len(img.Pix); i += 4 * step {
		al := int(img.Pix[i+3])
		r += int(img.Pix[i]) * al
		g += int(img.Pix[i+1]) * al
		b += int(img.Pix[i+2]) * al
		a += al
		n++
	}
	if a == 0 {
		return color.NRGBA{0, 0, 0, 0}
	}
	return color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / n)}
}

// sharpen applies an unsharp mask to an opaque picture: each channel moves
// away from its 3x3 blur (weights 1 2 1) by amount.
func sharpen(src *image.NRGBA, amount float64) *image.NRGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	at := func(x, y, c int) float64 {
		x, y = clampInt(x, 0, w-1), clampInt(y, 0, h-1)
		return float64(src.Pix[y*src.Stride+x*4+c])
	}
	k := [3]float64{1, 2, 1}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := y*dst.Stride + x*4
			for c := 0; c < 3; c++ {
				var blur float64
				for j := -1; j <= 1; j++ {
					for i := -1; i <= 1; i++ {
						blur += k[i+1] * k[j+1] * at(x+i, y+j, c)
					}
				}
				v := at(x, y, c)
				dst.Pix[o+c] = uint8(math.Round(math.Max(0, math.Min(255, v+amount*(v-blur/16)))))
			}
			dst.Pix[o+3] = src.Pix[y*src.Stride+x*4+3]
		}
	}
	return dst
}

// resize scales a picture to w x h: area averaging (with premultiplied
// alpha, so transparent edges do not darken) or, for pixel art, nearest.
func resize(src *image.NRGBA, w, h int, nearest bool) *image.NRGBA {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if nearest {
		for y := 0; y < h; y++ {
			sy := min(sh-1, (2*y+1)*sh/(2*h))
			for x := 0; x < w; x++ {
				sx := min(sw-1, (2*x+1)*sw/(2*w))
				copy(dst.Pix[y*dst.Stride+x*4:y*dst.Stride+x*4+4], src.Pix[sy*src.Stride+sx*4:])
			}
		}
		return dst
	}
	// weights of source pixels for each destination pixel along one axis
	type tap struct {
		i int
		w float64
	}
	taps := func(n, sn int) [][]tap {
		out := make([][]tap, n)
		k := float64(sn) / float64(n)
		for d := 0; d < n; d++ {
			a, b := float64(d)*k, float64(d+1)*k
			if k < 1 { // enlarging: a one-pixel window around the center
				c := (float64(d) + 0.5) * k
				a, b = c-0.5, c+0.5
			}
			for i := int(math.Floor(a)); float64(i) < b; i++ {
				lo, hi := math.Max(a, float64(i)), math.Min(b, float64(i+1))
				if hi > lo {
					out[d] = append(out[d], tap{clampInt(i, 0, sn-1), hi - lo})
				}
			}
		}
		return out
	}
	tx, ty := taps(w, sw), taps(h, sh)
	// horizontal pass into premultiplied floats
	mid := make([]float64, w*sh*4)
	for y := 0; y < sh; y++ {
		row := src.Pix[y*src.Stride:]
		for x, ts := range tx {
			var r, g, b, a, sum float64
			for _, t := range ts {
				p := row[t.i*4:]
				al := float64(p[3]) / 255
				r += float64(p[0]) * al * t.w
				g += float64(p[1]) * al * t.w
				b += float64(p[2]) * al * t.w
				a += al * t.w
				sum += t.w
			}
			m := mid[(y*w+x)*4:]
			m[0], m[1], m[2], m[3] = r/sum, g/sum, b/sum, a/sum
		}
	}
	for y, ts := range ty {
		for x := 0; x < w; x++ {
			var r, g, b, a, sum float64
			for _, t := range ts {
				m := mid[(t.i*w+x)*4:]
				r += m[0] * t.w
				g += m[1] * t.w
				b += m[2] * t.w
				a += m[3] * t.w
				sum += t.w
			}
			r, g, b, a = r/sum, g/sum, b/sum, a/sum
			p := dst.Pix[y*dst.Stride+x*4:]
			if a > 0 {
				p[0], p[1], p[2] = uint8(math.Round(math.Min(255, r/a))), uint8(math.Round(math.Min(255, g/a))), uint8(math.Round(math.Min(255, b/a)))
			}
			p[3] = uint8(math.Round(a * 255))
		}
	}
	return dst
}

// PixelSize is how many image pixels one pixel of the art covers: pixel art
// is often saved scaled up (4x, 8x) to stay crisp. Color changes along
// sampled rows and columns all fall on multiples of that size; a photo
// gives 1. fx.js detects it the same way in the browser.
func PixelSize(img image.Image) int {
	src := toNRGBA(img)
	w, h := src.Rect.Dx(), src.Rect.Dy()
	const n = 24
	at := func(x, y int) [4]uint8 {
		i := y*src.Stride + x*4
		return [4]uint8{src.Pix[i], src.Pix[i+1], src.Pix[i+2], src.Pix[i+3]}
	}
	var xs, ys []int
	for k := 0; k < n; k++ {
		y := int((float64(k) + 0.5) * float64(h) / n)
		for x := 1; x < w; x++ {
			if at(x, y) != at(x-1, y) {
				xs = append(xs, x)
			}
		}
		x := int((float64(k) + 0.5) * float64(w) / n)
		for y := 1; y < h; y++ {
			if at(x, y) != at(x, y-1) {
				ys = append(ys, y)
			}
		}
	}
	if len(xs)+len(ys) < 20 {
		return 1
	}
	for size := 32; size >= 2; size-- {
		if w%size != 0 || h%size != 0 {
			continue
		}
		bad := 0
		for _, x := range xs {
			if x%size != 0 {
				bad++
			}
		}
		for _, y := range ys {
			if y%size != 0 {
				bad++
			}
		}
		if float64(bad) <= float64(len(xs)+len(ys))*0.002 {
			return size
		}
	}
	return 1
}

// unscale takes every size-th pixel: pixel art saved scaled up back on its
// own grid.
func unscale(src *image.NRGBA, size int) *image.NRGBA {
	w, h := src.Rect.Dx()/size, src.Rect.Dy()/size
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s := (y*size+size/2)*src.Stride + (x*size+size/2)*4
			copy(dst.Pix[(y*w+x)*4:(y*w+x)*4+4], src.Pix[s:s+4])
		}
	}
	return dst
}
