package we

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseLibraryFolders(t *testing.T) {
	vdf := `"libraryfolders"
{
	"0"
	{
		"path"		"C:\\Program Files (x86)\\Steam"
		"label"		""
	}
	"1"
	{
		"path"		"D:\\SteamLibrary"
	}
}`
	got := ParseLibraryFolders(vdf)
	want := []string{`C:\Program Files (x86)\Steam`, `D:\SteamLibrary`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParseRegValue(t *testing.T) {
	out := "\r\nHKEY_CURRENT_USER\\Software\\Valve\\Steam\r\n    SteamPath    REG_SZ    c:/program files (x86)/steam\r\n\r\n"
	got := parseRegValue(out, "SteamPath")
	if !strings.Contains(strings.ToLower(filepath.ToSlash(got)), "program files (x86)/steam") {
		t.Fatalf("unexpected value %q", got)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Neon City Rain!": "neon-city-rain",
		"  ":              "wallpaper",
		"Şehir Işıkları":  "sehir-isiklari",
		"a---b":           "a-b",
		"Dragon's Pass":   "dragons-pass",
		"Don’t Panic":     "dont-panic",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSafeJoin(t *testing.T) {
	dir := t.TempDir()
	for _, bad := range []string{"../x", "a/../../x", "", "/etc/passwd"} {
		if _, err := SafeJoin(dir, bad); err == nil {
			t.Errorf("SafeJoin accepted %q", bad)
		}
	}
	if _, err := SafeJoin(dir, "assets/img.png"); err != nil {
		t.Errorf("SafeJoin rejected a valid path: %v", err)
	}
}

func TestCreateWriteListResolve(t *testing.T) {
	root := t.TempDir()
	dir, err := CreateWeb(root, "Neon Rain", "test", "<html></html>")
	if err != nil {
		t.Fatal(err)
	}
	dir2, err := CreateWeb(root, "Neon Rain", "", "<html></html>")
	if err != nil || dir2 == dir {
		t.Fatalf("second create should get a new folder, got %q err %v", dir2, err)
	}

	if got := filepath.Base(dir); got != "promptpaper-neon-rain" {
		t.Fatalf("folder name = %q", got)
	}
	dir3, err := CreateWeb(root, "Promptpaper Test", "", "<html></html>")
	if err != nil || filepath.Base(dir3) != "promptpaper-test" {
		t.Fatalf("prefix should not repeat, got %q err %v", dir3, err)
	}

	if _, err := WriteFile(dir, "js/app.js", "console.log(1)"); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteFile(dir, "project.json", "{broken"); err == nil {
		t.Fatal("invalid project.json was accepted")
	}

	list, err := List(root)
	if err != nil || len(list) != 3 {
		t.Fatalf("List = %v, %v", list, err)
	}
	if list[0].Type != "web" || list[0].Title != "Neon Rain" {
		t.Fatalf("unexpected summary %+v", list[0])
	}

	if _, err := Resolve(root, filepath.Base(dir)); err != nil {
		t.Fatal(err)
	}
	if _, err := Resolve(root, "../"+filepath.Base(dir)); err == nil {
		t.Fatal("Resolve accepted a traversal")
	}

	entry, err := EntryFile(dir)
	if err != nil || filepath.Base(entry) != "index.html" {
		t.Fatalf("EntryFile = %q, %v", entry, err)
	}
}

func TestReadProjectWithBOM(t *testing.T) {
	dir := t.TempDir()
	data := "\uFEFF{\"title\":\"x\",\"type\":\"scene\",\"file\":\"scene.json\"}"
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := ReadProject(dir)
	if err != nil || p.Type != "scene" {
		t.Fatalf("ReadProject = %+v, %v", p, err)
	}
}

func TestImportAsset(t *testing.T) {
	src := filepath.Join(t.TempDir(), "photo.png")
	if err := os.WriteFile(src, []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	proj := t.TempDir()
	got, err := ImportAsset(proj, src, "")
	if err != nil || filepath.Base(filepath.Dir(got)) != "assets" {
		t.Fatalf("ImportAsset = %q, %v", got, err)
	}
}

func TestApplyArgs(t *testing.T) {
	got := ApplyArgs(`C:\p\index.html`, 1, nil)
	want := []string{"-control", "openWallpaper", "-file", `C:\p\index.html`, "-monitor", "1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	got = ApplyArgs("x", 0, &WindowOpts{Width: 1280, Height: 720})
	if got[4] != "-playInWindow" || got[len(got)-1] != "720" {
		t.Fatalf("window args wrong: %q", got)
	}
	got = ApplyArgs("x", 0, &WindowOpts{Width: 640, Height: 360, Placed: true})
	if want := []string{"-x", "0", "-y", "0"}; !reflect.DeepEqual(got[len(got)-4:], want) {
		t.Fatalf("placed window args wrong: %q", got)
	}
}

func TestCreateVideo(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(src, []byte("fake video"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir, err := CreateVideo(root, "Ocean Loop", "", src, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := ReadProject(dir)
	if err != nil || p.Type != "video" || p.File != "clip.mp4" {
		t.Fatalf("project = %+v, %v", p, err)
	}
	if entry, err := EntryFile(dir); err != nil || filepath.Base(entry) != "clip.mp4" {
		t.Fatalf("EntryFile = %q, %v", entry, err)
	}

	// a download keeps the name its URL suggested, not the temp file name
	dir2, err := CreateVideo(root, "From URL", "", src, "waves.webm")
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := ReadProject(dir2); p.File != "waves.webm" {
		t.Fatalf("file = %q", p.File)
	}

	if _, err := CreateVideo(root, "Bad", "", src, "movie.mkv"); err == nil {
		t.Fatal("mkv was accepted")
	}
	if _, err := CreateVideo(root, "Missing", "", filepath.Join(root, "nope.mp4"), ""); err == nil {
		t.Fatal("missing source was accepted")
	}
	// failures must not leave folders behind
	if list, _ := List(root); len(list) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(list))
	}
}

func TestWriteBytes(t *testing.T) {
	dir := t.TempDir()
	if _, err := WriteBytes(dir, "lib/p5/p5.min.js", []byte{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteBytes(dir, "../x.js", []byte{1}); err == nil {
		t.Fatal("traversal accepted")
	}
}

func TestSetPreviewKeepsUnknownFields(t *testing.T) {
	dir := t.TempDir()
	orig := "\uFEFF{\"title\":\"x\",\"type\":\"web\",\"file\":\"index.html\",\"workshopid\":\"123\"}"
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetPreview(dir, "preview.jpg"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "project.json"))
	if !strings.Contains(string(data), `"workshopid": "123"`) || !strings.Contains(string(data), `"preview": "preview.jpg"`) {
		t.Fatalf("project.json = %s", data)
	}
	if err := SetPreview(dir, "../x.jpg"); err == nil {
		t.Fatal("preview outside the project was accepted")
	}
}

// project.json values other than preview must survive byte for byte,
// including integers too large for a float64.
func TestSetPreviewKeepsLargeNumbers(t *testing.T) {
	dir := t.TempDir()
	orig := `{"title":"x","type":"web","file":"index.html","workshopid":3123456789012345678}`
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetPreview(dir, "preview.jpg"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "project.json"))
	if !strings.Contains(string(data), "3123456789012345678") {
		t.Fatalf("workshop id changed: %s", data)
	}
}

func TestCheckMonitor(t *testing.T) {
	cases := []struct {
		monitor, connected int
		win                bool
		ok                 bool
	}{
		{0, 1, false, true},
		{1, 1, false, false}, // Wallpaper Engine would use monitor 0
		{1, 2, false, true},
		{-1, 2, false, false},
		{3, 0, false, true}, // count unknown
		{5, 1, true, true},  // a preview window ignores the monitor
	}
	for _, c := range cases {
		var win *WindowOpts
		if c.win {
			win = &WindowOpts{}
		}
		if err := checkMonitor(c.monitor, win, c.connected); (err == nil) != c.ok {
			t.Errorf("checkMonitor(%d, win=%v, %d) = %v, want ok=%v", c.monitor, c.win, c.connected, err, c.ok)
		}
	}
}
