package vision

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Studies are kept in the user's cache under a short name, so a tool can
// hand Claude the name instead of thousands of coordinates. Only the latest
// are kept.
const keepStudies = 20

var studyName = regexp.MustCompile(`^[0-9a-f]{10}$`)

func studiesDir() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(dir), "studies"), nil
}

// StudyFiles names the files of a stored study.
type StudyFiles struct {
	Name    string
	Study   *Study
	JSON    string // full paths
	Cutouts []string
	Lids    []string
	Maps    []string
	Plate   string
}

// Save stores a study and returns its name.
func (st *Study) Save() (string, error) {
	base, err := studiesDir()
	if err != nil {
		return "", err
	}
	id := make([]byte, 5)
	if _, err := rand.Read(id); err != nil {
		return "", err
	}
	name := hex.EncodeToString(id)
	dir := filepath.Join(base, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	data, err := json.Marshal(st)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "study.json"), data, 0o644); err != nil {
		return "", err
	}
	for i, m := range st.Cutouts {
		if err := WritePNG(filepath.Join(dir, fmt.Sprintf("cutout-%d.png", i+1)), m.Image()); err != nil {
			return "", err
		}
	}
	for i, l := range st.Lids {
		if err := WritePNG(filepath.Join(dir, fmt.Sprintf("lid-%d.png", i+1)), l.Image()); err != nil {
			return "", err
		}
	}
	for i, m := range st.Maps {
		if err := WritePNG(filepath.Join(dir, fmt.Sprintf("map-%02d.png", i+1)), m); err != nil {
			return "", err
		}
	}
	if st.Plate != nil {
		f, err := os.Create(filepath.Join(dir, "plate.jpg"))
		if err != nil {
			return "", err
		}
		err = jpeg.Encode(f, st.Plate, &jpeg.Options{Quality: 94})
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return "", err
		}
	}
	prune(base)
	return name, nil
}

// WritePNG writes a picture as PNG.
func WritePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(f, img)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// prune removes the oldest studies. It touches only folders Save named.
func prune(base string) {
	entries, _ := os.ReadDir(base)
	type old struct {
		name string
		at   time.Time
	}
	var all []old
	for _, e := range entries {
		if info, err := e.Info(); err == nil && e.IsDir() && studyName.MatchString(e.Name()) {
			all = append(all, old{e.Name(), info.ModTime()})
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].at.After(all[j].at) })
	for _, o := range all[min(len(all), keepStudies):] {
		_ = os.RemoveAll(filepath.Join(base, o.name))
	}
}

// Open finds a stored study by its name.
func Open(name string) (*StudyFiles, error) {
	if !studyName.MatchString(name) {
		return nil, fmt.Errorf("analysis must be the name analyze_picture returned, got %q", name)
	}
	base, err := studiesDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, name)
	out := &StudyFiles{Name: name, JSON: filepath.Join(dir, "study.json")}
	if out.Study, err = Read(out.JSON); err != nil {
		return nil, fmt.Errorf("analysis %s is not there any more; call analyze_picture again", name)
	}
	out.Cutouts, _ = filepath.Glob(filepath.Join(dir, "cutout-*.png"))
	sort.Strings(out.Cutouts)
	out.Lids, _ = filepath.Glob(filepath.Join(dir, "lid-*.png"))
	sort.Strings(out.Lids)
	out.Maps, _ = filepath.Glob(filepath.Join(dir, "map-*.png"))
	sort.Strings(out.Maps)
	if p := filepath.Join(dir, "plate.jpg"); len(out.Cutouts) > 0 {
		if _, err := os.Stat(p); err == nil {
			out.Plate = p
		}
	}
	return out, nil
}

// Read reads a study without its pictures.
func Read(path string) (*Study, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var st Study
	return &st, json.Unmarshal(data, &st)
}

// Download is the state of the one download that may run.
type Download struct {
	Running bool
	Bytes   int64 // still to come
	Err     error
}

var (
	installMu   sync.Mutex
	installing  chan struct{}
	installErr  error
	bytesLoaded atomic.Int64
)

// StartInstall downloads the tools in the background, so a client that
// limits how long a tool call may take does not cut it off. It waits up to
// patience and then reports how far it is; call it again to go on waiting.
func StartInstall(ctx context.Context, patience time.Duration) (Download, error) {
	return startInstall(ctx, patience, Tools)
}

// StartInstallPainter does the same for the painter.
func StartInstallPainter(ctx context.Context, patience time.Duration) (Download, error) {
	return startInstall(ctx, patience, PainterTools)
}

func startInstall(ctx context.Context, patience time.Duration, tools []Tool) (Download, error) {
	dir, err := Dir()
	if err != nil {
		return Download{}, err
	}
	installMu.Lock()
	done := installing
	if done == nil {
		if m, _ := missingOf(tools, dir); len(m) == 0 {
			installMu.Unlock()
			return Download{}, nil
		}
		done = make(chan struct{})
		installing, installErr = done, nil
		go func() {
			err := install(context.Background(), tools)
			installMu.Lock()
			installErr, installing = err, nil
			installMu.Unlock()
			close(done)
		}()
	}
	installMu.Unlock()
	select {
	case <-done:
	case <-time.After(patience):
	case <-ctx.Done():
	}
	installMu.Lock()
	defer installMu.Unlock()
	_, left := missingOf(tools, dir)
	d := Download{Running: installing != nil, Bytes: left, Err: installErr}
	if d.Running {
		d.Bytes = max(0, left-bytesLoaded.Load())
	}
	return d, d.Err
}
