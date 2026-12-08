// Package media handles the user's own material: finding image, video and
// audio files on this computer, describing them, making small previews the
// model can look at, and downloading files from a URL.
package media

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	// decoders register themselves with the image package
	_ "image/gif"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Kinds of media files.
const (
	KindImage = "image"
	KindVideo = "video"
	KindAudio = "audio"
	KindFont  = "font"
	KindOther = "other"
)

var kindByExt = map[string]string{
	".jpg": KindImage, ".jpeg": KindImage, ".png": KindImage, ".gif": KindImage,
	".webp": KindImage, ".bmp": KindImage, ".svg": KindImage,
	".mp4": KindVideo, ".webm": KindVideo, ".m4v": KindVideo, ".mov": KindVideo,
	".avi": KindVideo, ".wmv": KindVideo, ".mkv": KindVideo,
	".mp3": KindAudio, ".ogg": KindAudio, ".wav": KindAudio, ".flac": KindAudio, ".m4a": KindAudio,
	".ttf": KindFont, ".otf": KindFont, ".woff": KindFont, ".woff2": KindFont,
}

// Kind classifies a file by its extension.
func Kind(path string) string {
	if k, ok := kindByExt[strings.ToLower(filepath.Ext(path))]; ok {
		return k
	}
	return KindOther
}

// Info describes one media file.
type Info struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`
	Bytes    int64     `json:"bytes"`
	Modified time.Time `json:"modified"`
	Width    int       `json:"width,omitempty"`
	Height   int       `json:"height,omitempty"`
}

// Inspect returns size and kind of a file, plus pixel dimensions for raster images.
func Inspect(path string) (Info, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Info{}, err
	}
	if st.IsDir() {
		return Info{}, fmt.Errorf("%s is a folder, not a file", path)
	}
	info := Info{Path: path, Name: filepath.Base(path), Kind: Kind(path), Bytes: st.Size(), Modified: st.ModTime()}
	if info.Kind == KindImage && !strings.EqualFold(filepath.Ext(path), ".svg") {
		f, err := os.Open(path)
		if err != nil {
			return info, err
		}
		defer f.Close()
		if cfg, _, err := image.DecodeConfig(f); err == nil {
			info.Width, info.Height = cfg.Width, cfg.Height
		}
	}
	return info, nil
}

// maxDecodePixels refuses to decode images that would need huge amounts of memory.
const maxDecodePixels = 80_000_000

// Thumbnail decodes an image and returns a JPEG no larger than maxSide on
// its longest side. JPEG keeps photos small enough to send to the model.
func Thumbnail(path string, maxSide int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, fmt.Errorf("not a supported image (png, jpeg, gif, webp, bmp): %w", err)
	}
	if cfg.Width*cfg.Height > maxDecodePixels {
		return nil, fmt.Errorf("image is too large to preview (%dx%d)", cfg.Width, cfg.Height)
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, err
	}
	src, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	w, h := fit(cfg.Width, cfg.Height, maxSide)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// fit scales w x h down so the longest side is at most maxSide.
func fit(w, h, maxSide int) (int, int) {
	if maxSide <= 0 || (w <= maxSide && h <= maxSide) {
		return w, h
	}
	if w >= h {
		return maxSide, max(1, h*maxSide/w)
	}
	return max(1, w*maxSide/h), maxSide
}

// FindOptions filters Find.
type FindOptions struct {
	Kind     string // image, video, audio, font; empty means any media
	Query    string // case-insensitive substring of the file name
	Limit    int    // default 20
	MaxDepth int    // folders below each root to search, default 2
}

// skipDirs are folders that never hold the user's own media.
var skipDirs = map[string]bool{
	"node_modules": true, "appdata": true, "$recycle.bin": true, "windows": true,
}

// Find lists media files under roots, newest first.
func Find(roots []string, opts FindOptions) []Info {
	if opts.Limit <= 0 {
		opts.Limit = 20
	}
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 2
	}
	query := strings.ToLower(opts.Query)
	seen := map[string]bool{}
	var out []Info
	for _, root := range roots {
		root = filepath.Clean(root)
		base := strings.Count(root, string(filepath.Separator))
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil // unreadable entries are skipped, not fatal
			}
			name := d.Name()
			if d.IsDir() {
				if p != root && (strings.HasPrefix(name, ".") || skipDirs[strings.ToLower(name)] ||
					strings.Count(p, string(filepath.Separator))-base > opts.MaxDepth) {
					return filepath.SkipDir
				}
				return nil
			}
			kind := Kind(name)
			if kind == KindOther || (opts.Kind != "" && kind != opts.Kind) {
				return nil
			}
			if query != "" && !strings.Contains(strings.ToLower(name), query) {
				return nil
			}
			key := strings.ToLower(p)
			if seen[key] {
				return nil
			}
			seen[key] = true
			if fi, err := d.Info(); err == nil {
				out = append(out, Info{Path: p, Name: name, Kind: kind, Bytes: fi.Size(), Modified: fi.ModTime()})
			}
			return nil
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Modified.After(out[j].Modified) })
	if len(out) > opts.Limit {
		out = out[:opts.Limit]
	}
	return out
}

// DefaultRoots returns the folders where people usually keep media:
// Desktop, Downloads, Pictures, Videos and Music, including OneDrive copies.
func DefaultRoots() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var roots []string
	for _, base := range []string{home, filepath.Join(home, "OneDrive")} {
		for _, sub := range []string{"Desktop", "Downloads", "Pictures", "Videos", "Music"} {
			p := filepath.Join(base, sub)
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				roots = append(roots, p)
			}
		}
	}
	return roots
}
