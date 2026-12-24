package media

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

// ShrinkSide is the longest side a wallpaper picture needs: 4K. Larger
// pictures only take longer to decode and upload to the GPU when the
// wallpaper starts (a 22 megapixel photo kept Wallpaper Engine's window
// empty for over 3 seconds).
const ShrinkSide = 3840

// Shrink scales the JPEG or PNG at path down in place so that the part
// given by crop ([left, top, right, bottom] fractions; nil for all of it)
// is at most maxSide on its longest side, and turns a photo that lies on
// its side in the file. It reports whether it changed the
// file. Other formats, and pictures already small enough, are left alone.
func Shrink(path string, crop []float64, maxSide int) (bool, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return false, nil
	}
	if _, err := os.Stat(path); err != nil {
		return false, err
	}
	fw, fh, turn, err := sizeOf(path)
	if err != nil {
		return false, nil // not ours to judge; the engine or checkImage will say
	}
	cw, ch := CroppedSize(fw, fh, crop)
	k := min(1, float64(maxSide)/max(cw, ch))
	if k >= 1 && turn == 1 || fw*fh > maxDecodePixels {
		return false, nil
	}
	src, err := decodeLimited(path)
	if err != nil {
		return false, err
	}
	w, h := max(1, int(float64(fw)*k+0.5)), max(1, int(float64(fh)*k+0.5))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	if ext == ".png" {
		err = png.Encode(&buf, dst)
	} else {
		err = jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 92})
	}
	if err != nil {
		return false, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return false, err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return false, fmt.Errorf("replacing %s: %w", filepath.Base(path), err)
	}
	return true, nil
}
