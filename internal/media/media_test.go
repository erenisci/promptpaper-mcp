package media

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, 0, color.RGBA{uint8(x), 100, 200, 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestKind(t *testing.T) {
	cases := map[string]string{
		"a.JPG": KindImage, "b.webm": KindVideo, "c.mp3": KindAudio,
		"d.woff2": KindFont, "e.txt": KindOther, "noext": KindOther,
	}
	for in, want := range cases {
		if got := Kind(in); got != want {
			t.Errorf("Kind(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInspectAndThumbnail(t *testing.T) {
	p := filepath.Join(t.TempDir(), "wide.png")
	writePNG(t, p, 1600, 400)

	info, err := Inspect(p)
	if err != nil {
		t.Fatal(err)
	}
	if info.Kind != KindImage || info.Width != 1600 || info.Height != 400 {
		t.Fatalf("Inspect = %+v", info)
	}

	data, err := Thumbnail(p, 800)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 800 || cfg.Height != 200 {
		t.Fatalf("thumbnail is %dx%d, want 800x200", cfg.Width, cfg.Height)
	}

	if _, err := Inspect(t.TempDir()); err == nil {
		t.Fatal("Inspect accepted a folder")
	}
}

func TestFit(t *testing.T) {
	cases := []struct{ w, h, max, ww, wh int }{
		{100, 50, 200, 100, 50}, // already small
		{4000, 2000, 1000, 1000, 500},
		{1000, 3000, 300, 100, 300},
		{5000, 1, 100, 100, 1}, // never zero
	}
	for _, c := range cases {
		if w, h := fit(c.w, c.h, c.max); w != c.ww || h != c.wh {
			t.Errorf("fit(%d,%d,%d) = %d,%d want %d,%d", c.w, c.h, c.max, w, h, c.ww, c.wh)
		}
	}
}

func TestFind(t *testing.T) {
	root := t.TempDir()
	mk := func(rel string, age time.Duration) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
		ts := time.Now().Add(-age)
		os.Chtimes(p, ts, ts)
	}
	mk("old.jpg", 3*time.Hour)
	mk("new.png", time.Minute)
	mk("clip.mp4", time.Hour)
	mk("notes.txt", 0)
	mk("sub/deep/two-levels.png", 30*time.Minute)
	mk("sub/deep/deeper/too-deep.png", 0)
	mk(".hidden/secret.png", 0)
	mk("node_modules/x.png", 0)

	got := Find([]string{root}, FindOptions{})
	var names []string
	for _, f := range got {
		names = append(names, f.Name)
	}
	want := []string{"new.png", "two-levels.png", "clip.mp4", "old.jpg"}
	if len(names) != len(want) {
		t.Fatalf("Find = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("Find = %v, want %v (newest first)", names, want)
		}
	}

	if got := Find([]string{root}, FindOptions{Kind: KindVideo}); len(got) != 1 || got[0].Name != "clip.mp4" {
		t.Fatalf("kind filter: %+v", got)
	}
	if got := Find([]string{root}, FindOptions{Query: "OLD"}); len(got) != 1 {
		t.Fatalf("query filter: %+v", got)
	}
	if got := Find([]string{root}, FindOptions{Limit: 1}); len(got) != 1 {
		t.Fatalf("limit: %d results", len(got))
	}
}

func TestFileNameFromURL(t *testing.T) {
	cases := []struct{ url, ct, want string }{
		{"https://x.test/img/photo%20one.jpg?s=1", "", "photo one.jpg"},
		{"https://x.test/download", "image/jpeg", "download.jpg"},
		{"https://x.test/", "video/mp4", "download.mp4"},
		{"https://x.test/a%3Ab.png", "", "a_b.png"},
	}
	for _, c := range cases {
		if got := FileNameFromURL(c.url, c.ct); got != c.want {
			t.Errorf("FileNameFromURL(%q, %q) = %q, want %q", c.url, c.ct, got, c.want)
		}
	}
}

func TestDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pic.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("png-bytes"))
		case "/page":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte("<html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	ctx := context.Background()

	tmp, name, err := Download(ctx, srv.URL+"/pic.png", dir)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(tmp); string(data) != "png-bytes" || name != "pic.png" {
		t.Fatalf("got %q named %q", data, name)
	}
	if _, _, err := Download(ctx, srv.URL+"/page", dir); err == nil {
		t.Fatal("an HTML page was accepted as media")
	}
	if _, _, err := Download(ctx, srv.URL+"/missing", dir); err == nil {
		t.Fatal("404 was accepted")
	}
	if _, _, err := Download(ctx, "file:///c:/windows/win.ini", dir); err == nil {
		t.Fatal("file URL was accepted")
	}
}

func TestGridAndRegionMap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.png")
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	for name, make := range map[string]func() ([]byte, error){
		"grid": func() ([]byte, error) { return GridThumbnail(path, nil, nil, 300) },
		"map": func() ([]byte, error) {
			return RegionMap(path, []float64{0, 0, 0.5, 1}, 300, []Shape{
				{Label: "water", Polygons: [][][2]float64{{{0.1, 0.5}, {0.9, 0.5}, {0.5, 0.9}}}},
				{Label: "lights", Points: [][2]float64{{0.5, 0.2}}},
			})
		},
	} {
		data, err := make()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want := 300
		if name == "map" {
			want = 200 // the crop is square: 200x200
		}
		if got.Bounds().Dx() != want {
			t.Errorf("%s: width %d, want %d", name, got.Bounds().Dx(), want)
		}
	}
}

func TestLightSpots(t *testing.T) {
	// a dark night with two small lamps and one broad bright area
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for i := range img.Pix {
		img.Pix[i] = 20
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	paint := func(x0, y0, x1, y1 int, c color.RGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.Set(x, y, c)
			}
		}
	}
	paint(0, 150, 400, 200, color.RGBA{230, 230, 235, 255}) // snow: bright but broad
	paint(99, 49, 102, 52, color.RGBA{255, 200, 120, 255})  // a warm lamp
	paint(300, 80, 302, 82, color.RGBA{200, 220, 255, 255}) // a cold one
	spots := lightSpots(img, 10)
	if len(spots) != 2 {
		t.Fatalf("want the 2 lamps, got %v", spots)
	}
	for _, s := range spots {
		if s.Y > 0.7 {
			t.Errorf("snow taken for a light: %v", s)
		}
	}
	warm := spots[0]
	if warm.X > 0.5 {
		warm = spots[1]
	}
	if math.Abs(warm.X-0.25) > 0.02 || math.Abs(warm.Y-0.25) > 0.02 {
		t.Errorf("warm lamp at %v, want about 0.25, 0.25", warm)
	}
	if warm.Color != "#ffc878" {
		t.Errorf("warm lamp color %s, want its own #ffc878", warm.Color)
	}
	if got := lightSpots(img, 1); len(got) != 1 {
		t.Errorf("limit 1 gave %d", len(got))
	}
}

func TestShrink(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, w, h int) string {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for i := range img.Pix {
			img.Pix[i] = uint8(i)
		}
		p := filepath.Join(dir, name)
		var buf bytes.Buffer
		if strings.HasSuffix(name, ".png") {
			png.Encode(&buf, img)
		} else {
			jpeg.Encode(&buf, img, nil)
		}
		if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	size := func(p string) (int, int) {
		f, _ := os.Open(p)
		defer f.Close()
		c, _, err := image.DecodeConfig(f)
		if err != nil {
			t.Fatal(err)
		}
		return c.Width, c.Height
	}
	big := write("big.jpg", 400, 300)
	if changed, err := Shrink(big, nil, 200); err != nil || !changed {
		t.Fatalf("Shrink = %v, %v", changed, err)
	}
	if w, h := size(big); w != 200 || h != 150 {
		t.Errorf("shrunk to %dx%d, want 200x150", w, h)
	}
	// only the cropped half counts: 200 wide is already small enough
	half := write("half.png", 400, 100)
	if changed, _ := Shrink(half, []float64{0, 0, 0.5, 1}, 200); changed {
		t.Error("a crop within the limit must not shrink the picture")
	}
	if changed, _ := Shrink(half, []float64{0, 0, 0.5, 1}, 100); !changed {
		t.Error("a crop over the limit must shrink")
	} else if w, h := size(half); w != 200 || h != 50 {
		t.Errorf("png shrunk to %dx%d, want 200x50", w, h)
	}
	small := write("small.jpg", 100, 50)
	if changed, _ := Shrink(small, nil, 200); changed {
		t.Error("a small picture must be left alone")
	}
}

func TestLoadWhole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wide.png")
	writePNG(t, path, 1000, 500)
	for _, c := range []struct {
		crop         []float64
		maxSide, lim int
		want         int
	}{
		{nil, 400, 800, 400},                           // no crop: as Load
		{[]float64{0.25, 0, 0.75, 1}, 400, 2000, 800},  // the crop's 500 px shrink to 400 of 800
		{[]float64{0.45, 0, 0.55, 0.1}, 400, 600, 600}, // a tiny crop stops at the limit
		{[]float64{0, 0, 0.5, 1}, 800, 2000, 1000},     // never enlarged
	} {
		img, err := LoadWhole(path, c.crop, c.maxSide, c.lim)
		if err != nil {
			t.Fatal(err)
		}
		if w := img.Bounds().Dx(); w != c.want {
			t.Errorf("crop %v: width %d, want %d", c.crop, w, c.want)
		}
	}
}
