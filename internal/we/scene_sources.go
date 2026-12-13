package we

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// A scene keeps the pictures it was built from in sources/, so a rebuild
// starts from them instead of the textures, which are scaled to the screen
// and stored as JPEG: rebuilding from those lost a little each time and
// could not take a new crop or a larger layer.
const sourcesDir = "sources"

// Source is a layer's picture as given (scaled to at most 3840 px for
// photos) and the crop applied to it.
type Source struct {
	Image image.Image
	Crop  []float64
	// Lossless stores the picture as PNG: pixel art, transparency and
	// pictures that already went through one lossy step.
	Lossless bool
	// Kept marks a source read back from the project: its file stays as it
	// is, so it is never encoded twice.
	Kept bool
	file string
}

type sourceEntry struct {
	File string    `json:"file"`
	Crop []float64 `json:"crop,omitempty"`
}

func readSourceIndex(dir string) map[string]sourceEntry {
	index := map[string]sourceEntry{}
	data, err := os.ReadFile(filepath.Join(dir, sourcesDir, "sources.json"))
	if err == nil {
		_ = json.Unmarshal(data, &index)
	}
	return index
}

// LoadSource reads back the picture a layer was built from; ok is false
// when the scene does not have it (built before sources were kept).
func LoadSource(dir, name string) (src Source, ok bool, err error) {
	e, found := readSourceIndex(dir)[name]
	if !found {
		return Source{}, false, nil
	}
	path, err := SafeJoin(filepath.Join(dir, sourcesDir), e.File)
	if err != nil {
		return Source{}, false, err
	}
	f, err := os.Open(path)
	if err != nil {
		return Source{}, false, nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return Source{}, false, fmt.Errorf("sources/%s: %v", e.File, err)
	}
	return Source{Image: img, Crop: e.Crop, Kept: true, file: e.File}, true, nil
}

// SaveSources stores the sources of a finished build by layer name and
// removes those of layers that are gone.
func SaveSources(dir string, sources map[string]Source) error {
	root := filepath.Join(dir, sourcesDir)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	index := map[string]sourceEntry{}
	for name, s := range sources {
		file := s.file
		if !s.Kept || file == "" {
			var buf bytes.Buffer
			if s.Lossless || !opaque(s.Image) {
				file = name + ".png"
				err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, s.Image)
				if err != nil {
					return err
				}
			} else {
				file = name + ".jpg"
				if err := jpeg.Encode(&buf, s.Image, &jpeg.Options{Quality: 95}); err != nil {
					return err
				}
			}
			if err := os.WriteFile(filepath.Join(root, file), buf.Bytes(), 0o644); err != nil {
				return err
			}
		}
		index[name] = sourceEntry{File: file, Crop: s.Crop}
	}
	data, err := json.MarshalIndent(index, "", "\t")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, "sources.json"), data, 0o644); err != nil {
		return err
	}
	used := map[string]bool{"sources.json": true}
	for _, e := range index {
		used[e.File] = true
	}
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if !used[e.Name()] && !e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			os.Remove(filepath.Join(root, e.Name()))
		}
	}
	return nil
}

// opaque reports whether img has no transparent pixel.
func opaque(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok {
		return o.Opaque()
	}
	return false
}
