// Package capture grabs the pixels of a window so Claude can see the
// wallpaper it built. The Win32 part lives in capture_windows.go; the
// pixel helpers here are plain Go and testable on any OS.
package capture

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"time"
)

// ErrUnsupported is returned on platforms without a window capture backend.
var ErrUnsupported = errors.New("window capture is only supported on Windows")

// ErrWindowNotFound is returned when no window with the title shows up in time.
var ErrWindowNotFound = errors.New("window not found")

// Options controls a capture.
type Options struct {
	Title   string        // exact window title to look for
	Timeout time.Duration // how long to wait for the window to appear
	Delay   time.Duration // extra wait after it appears, so the page can render
	// UntilDrawn keeps looking, for at most this long after Delay, while the
	// frame is still blank; once it draws, Delay (at most 3 s) passes again
	// before the capture. A scene preview opened right after another one
	// closed sometimes starts drawing seconds late (seen up to a quarter of
	// back-to-back captures; none with a pause in between).
	UntilDrawn time.Duration

	// Offscreen moves the window outside the visible desktop as soon as it
	// appears, so it does not cover the user's work while rendering.
	Offscreen bool
	// Close closes the window after the capture.
	Close bool
	// Again, when set, takes a second frame this long after the first, for
	// Motion.
	Again time.Duration
	// GiveBack is the window that was in front before the preview opened
	// (from Foreground). Wallpaper Engine activates its preview window, which
	// can minimize a full-screen game; focus goes back to GiveBack once the
	// window is out of the way and again after it closes.
	GiveBack uintptr
	// MuteSince, when set, mutes the sound of processes from the window
	// owner's folder that started at or after this time: the preview's own
	// renderer. Set it just before opening the window.
	MuteSince time.Time
}

// fromBGRA converts a top-down 32-bit BGRA buffer (what GetDIBits returns)
// into an opaque RGBA image. Alpha from GDI is undefined, so it is forced to 255.
func fromBGRA(buf []byte, w, h int) (*image.RGBA, error) {
	if w <= 0 || h <= 0 || len(buf) < w*h*4 {
		return nil, errors.New("bitmap buffer does not match its size")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h*4; i += 4 {
		img.Pix[i+0] = buf[i+2]
		img.Pix[i+1] = buf[i+1]
		img.Pix[i+2] = buf[i+0]
		img.Pix[i+3] = 255
	}
	return img, nil
}

// BlankThreshold is the luminance standard deviation below which a frame
// counts as blank. Calibrated on real captures: a page that failed to draw
// (background plus faint texture) measured 0.5, the sparsest real wallpaper 7.9.
const BlankThreshold = 2.0

// Contrast returns the standard deviation of luminance (0-255) over the
// image, sampled on every second pixel in both directions.
func Contrast(img *image.RGBA) float64 {
	var sum, sq, n float64
	b := img.Rect
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		row := img.Pix[(y-b.Min.Y)*img.Stride:]
		for x := 0; x < b.Dx(); x += 2 {
			p := row[x*4 : x*4+3]
			l := 0.2126*float64(p[0]) + 0.7152*float64(p[1]) + 0.0722*float64(p[2])
			sum += l
			sq += l * l
			n++
		}
	}
	if n == 0 {
		return 0
	}
	mean := sum / n
	return math.Sqrt(math.Max(0, sq/n-mean*mean))
}

// IsBlank reports whether the frame is (nearly) a single flat color, which
// usually means the page had not rendered yet or a script failed.
func IsBlank(img *image.RGBA) bool {
	return Contrast(img) < BlankThreshold
}

// EncodeJPEG encodes an image as JPEG, used for Wallpaper Engine preview images.
func EncodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EncodePNG encodes an image as PNG with default compression.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// MotionThreshold is the per-channel difference (0-255) below which a pixel
// counts as still. It ignores video noise and the sub-pixel shift a slow zoom
// makes between two frames well under a second apart.
const MotionThreshold = 14

// Motion compares two frames of the same size and returns a map of what moved:
// the second frame dimmed to grey, with moving pixels painted red (brighter =
// moved more), and the share of pixels that moved (0-1).
func Motion(a, b *image.RGBA) (*image.RGBA, float64, error) {
	if a.Rect.Size() != b.Rect.Size() {
		return nil, 0, errors.New("frames differ in size")
	}
	w, h := a.Rect.Dx(), a.Rect.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	moved := 0
	for y := 0; y < h; y++ {
		pa := a.Pix[y*a.Stride:]
		pb := b.Pix[y*b.Stride:]
		po := out.Pix[y*out.Stride:]
		for x := 0; x < w; x++ {
			i := x * 4
			d := 0
			for c := 0; c < 3; c++ {
				v := int(pa[i+c]) - int(pb[i+c])
				if v < 0 {
					v = -v
				}
				if v > d {
					d = v
				}
			}
			grey := uint8((int(pb[i])*54 + int(pb[i+1])*183 + int(pb[i+2])*19) >> 8 / 3)
			po[i], po[i+1], po[i+2], po[i+3] = grey, grey, grey, 255
			if d >= MotionThreshold {
				moved++
				r := 120 + 4*d
				if r > 255 {
					r = 255
				}
				po[i], po[i+1], po[i+2] = uint8(r), grey/2, grey/2
			}
		}
	}
	return out, float64(moved) / float64(w*h), nil
}

// Visible motion is measured the way the Workshop research measured the
// previews of popular wallpapers: both frames shrunk to 160x90 by averaging,
// and a cell counts as moving when its brightness changes by 18 or more.
// Grain, flicker of single pixels and the edges of a slow zoom average out,
// so what is left is motion a person notices at a glance.
const (
	visibleW, visibleH = 160, 90
	visibleThreshold   = 18
)

// VisibleMotion returns the share of the frame that visibly moves between
// a and b, overall and in its left third, where desktop icons sit.
func VisibleMotion(a, b *image.RGBA) (all, left float64) {
	if a.Rect.Size() != b.Rect.Size() || a.Rect.Dx() < visibleW || a.Rect.Dy() < visibleH {
		return 0, 0
	}
	ca, cb := cells(a), cells(b)
	moved, movedLeft := 0, 0
	for i := range ca {
		d := 0.0
		for c := 0; c < 3; c++ {
			v := ca[i][c] - cb[i][c]
			if v < 0 {
				v = -v
			}
			d += v * [3]float64{0.299, 0.587, 0.114}[c]
		}
		if d >= visibleThreshold {
			moved++
			if i%visibleW < visibleW/3 {
				movedLeft++
			}
		}
	}
	return float64(moved) / float64(len(ca)), float64(movedLeft) / float64(visibleH*(visibleW/3))
}

// cells averages img over a visibleW x visibleH grid.
func cells(img *image.RGBA) [][3]float64 {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	out := make([][3]float64, visibleW*visibleH)
	n := make([]int, len(out))
	for y := 0; y < h; y++ {
		row := img.Pix[y*img.Stride:]
		cy := y * visibleH / h
		for x := 0; x < w; x++ {
			k := cy*visibleW + x*visibleW/w
			out[k][0] += float64(row[x*4])
			out[k][1] += float64(row[x*4+1])
			out[k][2] += float64(row[x*4+2])
			n[k]++
		}
	}
	for k := range out {
		for c := 0; c < 3; c++ {
			out[k][c] /= float64(n[k])
		}
	}
	return out
}

// JudgeMotion compares visible motion with what popular Workshop wallpapers
// do. The numbers come from the animated previews of the most subscribed and
// trending all-ages wallpapers in 18 Workshop tags (2,232 previews, December
// 2026): in Landscape, Nature, Relaxing and Fantasy the middle half move 0.2
// to 8 percent of the frame (median 1 to 4); in Anime, Music, Abstract and
// Pixel art 2 to 39 percent (median 9 to 15). About 80 percent of popular
// landscapes keep the left third calm.
func JudgeMotion(all, left float64) string {
	var s string
	switch {
	case all < 0.002:
		s = "Hardly anything moves visibly at a glance. Popular scenic wallpapers move about 1 to 4 percent of the frame (light, water, weather, a few particles): if the effects are too faint to notice, raise their amount."
	case all <= 0.08:
		s = "The amount of visible motion is in the range of popular scenic wallpapers (Landscape, Nature, Relaxing, Fantasy move 0.2 to 8 percent of the frame)."
	case all <= 0.25:
		s = "Lively: like popular anime, pixel art and game wallpapers. For a calm landscape or a photo this is busy; check that each moving part earns its place."
	default:
		s = "Most of the frame moves. Only music and abstract wallpapers usually go this far; for a picture it reads as restless. Lower the amounts or remove an effect unless the user asked for it."
	}
	if left > 0.15 && left > all*1.3 {
		s += " The left third, where desktop icons sit, moves more than the rest; most popular wallpapers keep it calm."
	}
	return s
}
