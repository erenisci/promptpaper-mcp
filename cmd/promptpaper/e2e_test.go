//go:build e2e && windows

// End-to-end test: builds the server, drives it over stdio with the SDK's
// MCP client and talks to the real Wallpaper Engine on this machine.
//
//	go test -tags e2e -count=1 -v ./cmd/promptpaper
//
// Screenshots and a report go to out/e2e. Projects it creates are removed at
// the end. Set PROMPTPAPER_E2E_DESKTOP=1 to also set a wallpaper on the
// desktop of monitor PROMPTPAPER_E2E_MONITOR (default 0); what that monitor
// showed before is restored afterwards.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/capture"
	"github.com/erenisci/promptpaper-mcp/internal/media"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

const outDir = "../../out/e2e"

// expectedTools must match manifest.json.
var expectedTools = []string{
	"add_library", "animate_image", "apply_wallpaper", "capture_wallpaper", "create_video_wallpaper",
	"create_web_wallpaper", "find_media", "import_asset", "inspect_media",
	"list_wallpapers", "update_project", "wallpaper_guide", "we_status", "write_wallpaper_file",
}

type e2e struct {
	t        *testing.T
	ctx      context.Context
	session  *mcp.ClientSession
	report   *os.File
	projects []string // folders this run created, removed at the end
}

func (e *e2e) logf(format string, args ...any) {
	e.t.Helper()
	line := fmt.Sprintf(format, args...)
	e.t.Log(line)
	fmt.Fprintln(e.report, line)
}

// call runs a tool and fails the test on a protocol error. Tool errors are
// returned in the result so a test can expect them.
func (e *e2e) call(name string, args any) *mcp.CallToolResult {
	e.t.Helper()
	start := time.Now()
	res, err := e.session.CallTool(e.ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		e.t.Fatalf("%s: %v", name, err)
	}
	status := "ok"
	if res.IsError {
		status = "expected error? " + text(res)
	}
	e.logf("%-22s %6dms  %s", name, time.Since(start).Milliseconds(), status)
	return res
}

// mustCall is call plus a failure on tool errors; it decodes structured output into out.
func (e *e2e) mustCall(name string, args, out any) *mcp.CallToolResult {
	e.t.Helper()
	res := e.call(name, args)
	if res.IsError {
		e.t.Fatalf("%s failed: %s", name, text(res))
	}
	if out != nil {
		data, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(data, out); err != nil {
			e.t.Fatalf("%s: decode output: %v", name, err)
		}
	}
	return res
}

// mustFail asserts a tool error whose message contains want.
func (e *e2e) mustFail(name string, args any, want string) {
	e.t.Helper()
	res := e.call(name, args)
	if !res.IsError {
		e.t.Fatalf("%s should have failed", name)
	}
	if !strings.Contains(text(res), want) {
		e.t.Errorf("%s error %q does not mention %q", name, text(res), want)
	}
}

// create runs a create_* tool and registers the project for cleanup.
func (e *e2e) create(tool string, args any) projectOut {
	e.t.Helper()
	var p projectOut
	e.mustCall(tool, args, &p)
	e.projects = append(e.projects, p.Path)
	e.logf("  project: %s", p.Project)
	return p
}

// capture runs capture_wallpaper, saves the PNG under out/e2e and checks it.
func (e *e2e) capture(in captureIn, file string) captureOut {
	e.t.Helper()
	var co captureOut
	res := e.mustCall("capture_wallpaper", in, &co)
	data := imageOf(e.t, res, "image/png")
	if err := os.WriteFile(filepath.Join(outDir, file), data, 0o644); err != nil {
		e.t.Fatal(err)
	}
	e.logf("  %s: %dx%d blank=%v %d KB", file, co.Width, co.Height, co.Blank, len(data)/1024)
	if co.Blank {
		e.t.Errorf("%s is blank", file)
	}
	if capture.IsOpen(we.PreviewTitle) {
		e.t.Errorf("preview window still open after %s", file)
		capture.Close(we.PreviewTitle)
	}
	return co
}

func text(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, " ")
}

func imageOf(t *testing.T, res *mcp.CallToolResult, mime string) []byte {
	t.Helper()
	for _, c := range res.Content {
		if ic, ok := c.(*mcp.ImageContent); ok {
			if ic.MIMEType != mime {
				t.Fatalf("image MIME type = %q, want %q", ic.MIMEType, mime)
			}
			return ic.Data
		}
	}
	t.Fatal("no image content in result")
	return nil
}

func abs(t *testing.T, rel string) string {
	t.Helper()
	p, err := filepath.Abs(rel)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEndToEnd(t *testing.T) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	report, err := os.Create(filepath.Join(outDir, "report.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer report.Close()
	fmt.Fprintf(report, "Promptpaper e2e run %s\n\n", time.Now().Format(time.RFC3339))

	exe := filepath.Join(t.TempDir(), "promptpaper.exe")
	if out, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "promptpaper-e2e", Version: "0"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(exe)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	e := &e2e{t: t, ctx: ctx, session: session, report: report}
	defer func() {
		for _, p := range e.projects {
			// only ever remove what this run created
			if strings.HasPrefix(filepath.Base(p), "promptpaper-e2e-") {
				os.RemoveAll(p)
			}
		}
	}()

	t.Run("setup", e.testSetup)
	t.Run("web", e.testWeb)
	t.Run("photo", e.testPhoto)
	t.Run("animate", e.testAnimate)
	t.Run("video", e.testVideo)
	t.Run("media", e.testMedia)
	t.Run("errors", e.testErrors)
	t.Run("examples", e.testExamples)
	if os.Getenv("PROMPTPAPER_E2E_DESKTOP") == "1" {
		t.Run("desktop", e.testDesktop)
	} else {
		e.logf("desktop apply skipped (set PROMPTPAPER_E2E_DESKTOP=1)")
	}
}

func (e *e2e) testSetup(t *testing.T) {
	e.t = t
	tools, err := e.session.ListTools(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || tool.Annotations.Title == "" {
			t.Errorf("%s has no annotations", tool.Name)
		}
		// only tools that never write may claim to be read-only
		if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
			switch tool.Name {
			case "we_status", "wallpaper_guide", "list_wallpapers", "find_media", "inspect_media":
			default:
				t.Errorf("%s is marked read-only but writes", tool.Name)
			}
		}
	}
	e.logf("tools: %s", strings.Join(names, ", "))
	if strings.Join(names, ",") != strings.Join(expectedTools, ",") {
		t.Fatalf("tools = %v, want %v", names, expectedTools)
	}

	var status statusOut
	e.mustCall("we_status", nil, &status)
	if !status.Found {
		t.Fatalf("Wallpaper Engine not found: %s", status.Error)
	}
	e.logf("  install: %s", status.Root)

	var g guideOut
	e.mustCall("wallpaper_guide", nil, &g)
	if !strings.Contains(g.Guide, "capture_wallpaper") || len(g.Libraries) < 2 {
		t.Fatalf("guide incomplete: %d libraries", len(g.Libraries))
	}
}

// testWeb: the classic flow, a page written from scratch with user properties.
func (e *e2e) testWeb(t *testing.T) {
	e.t = t
	html, err := os.ReadFile("testdata/aurora.html")
	if err != nil {
		t.Fatal(err)
	}
	proj := e.create("create_web_wallpaper", createIn{Title: "E2E Aurora", Description: "e2e fixture", HTML: string(html)})

	title := "E2E Aurora Night"
	audio := true
	var uo updateOut
	e.mustCall("update_project", updateIn{
		Project: proj.Project, Title: &title, Tags: []string{"nature", "Relaxing"}, AudioReactive: &audio,
		Properties: map[string]map[string]any{
			"speed":  {"text": "Speed", "type": "slider", "value": 1, "min": 0.1, "max": 3, "step": 0.1, "fraction": true},
			"accent": {"text": "Accent", "type": "color", "value": "0.25 0.9 0.7"},
		},
	}, &uo)
	if len(uo.Properties) != 3 || uo.Properties[0].Name != "schemecolor" {
		t.Fatalf("properties after update = %+v", uo.Properties)
	}
	if p, _ := we.ReadProject(proj.Path); p.Title != title || strings.Join(p.Tags, ",") != "Nature,Relaxing" {
		t.Fatalf("project.json = %+v", p)
	}
	if pj, _ := os.ReadFile(filepath.Join(proj.Path, "project.json")); !strings.Contains(string(pj), `"supportsaudioprocessing": true`) {
		t.Fatalf("audio_reactive did not set supportsaudioprocessing:\n%s", pj)
	}
	e.mustFail("update_project", updateIn{Project: proj.Project, Properties: map[string]map[string]any{
		"speed": {"text": "Speed", "type": "slider", "value": 9, "min": 0, "max": 1},
	}}, "min <= value <= max")
	e.mustFail("update_project", updateIn{Project: proj.Project, Tags: []string{"Vaporwave"}}, "accepts")

	var list listOut
	e.mustCall("list_wallpapers", nil, &list)
	found := false
	for _, w := range list.Wallpapers {
		found = found || w.Name == proj.Project
	}
	if !found {
		t.Fatal("new project is missing from list_wallpapers")
	}

	co := e.capture(captureIn{Project: proj.Project}, "web-aurora.png")
	if co.Width != 1280 || co.Height != 720 {
		t.Errorf("default capture is %dx%d", co.Width, co.Height)
	}
	co = e.capture(captureIn{Project: proj.Project, Width: 800, Height: 450, WaitMS: 1500}, "web-aurora-800x450.png")
	if co.Width != 800 || co.Height != 450 {
		t.Errorf("custom capture is %dx%d", co.Width, co.Height)
	}

	// apply_wallpaper in preview mode opens a window for the user; close it again.
	e.mustCall("apply_wallpaper", applyIn{Project: proj.Project, Preview: true, Width: 640, Height: 360}, nil)
	deadline := time.Now().Add(10 * time.Second)
	for !capture.IsOpen(we.PreviewTitle) && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	if !capture.Close(we.PreviewTitle) {
		t.Error("apply_wallpaper preview did not open a window")
	}
	e.logf("  preview window opened and closed")
}

// testPhoto: "turn this photo into a wallpaper". The model inspects the
// user's image, then builds a page around it with a bundled library.
func (e *e2e) testPhoto(t *testing.T) {
	e.t = t
	photo := abs(t, "testdata/photo.jpg")

	var info media.Info
	res := e.mustCall("inspect_media", inspectIn{Path: photo}, &info)
	if info.Kind != media.KindImage || info.Width != 1600 || info.Height != 900 {
		t.Fatalf("inspect_media = %+v", info)
	}
	thumb := imageOf(t, res, "image/jpeg")
	os.WriteFile(filepath.Join(outDir, "photo-inspect-preview.jpg"), thumb, 0o644)
	res = e.mustCall("inspect_media", inspectIn{Path: photo, Grid: true}, nil)
	os.WriteFile(filepath.Join(outDir, "photo-inspect-grid.jpg"), imageOf(t, res, "image/jpeg"), 0o644)
	res = e.mustCall("inspect_media", inspectIn{Path: photo, Grid: true, Zoom: []float64{0.4, 0.4, 0.6, 0.5}}, nil)
	os.WriteFile(filepath.Join(outDir, "photo-inspect-zoom.jpg"), imageOf(t, res, "image/jpeg"), 0o644)
	e.mustFail("inspect_media", inspectIn{Path: photo, Grid: true, Zoom: []float64{0.6, 0.4, 0.4, 0.5}}, "left < right")
	var lo inspectOut
	res = e.mustCall("inspect_media", inspectIn{Path: photo, Lights: true}, &lo)
	os.WriteFile(filepath.Join(outDir, "photo-inspect-lights.jpg"), imageOf(t, res, "image/jpeg"), 0o644)
	e.logf("  lights: %d found", len(lo.Lights))
	e.logf("  inspect: %dx%d, preview %d KB", info.Width, info.Height, len(thumb)/1024)

	html, err := os.ReadFile("testdata/photo.html")
	if err != nil {
		t.Fatal(err)
	}
	proj := e.create("create_web_wallpaper", createIn{
		Title: "E2E Photo", HTML: string(html),
		Assets: []string{photo}, Libraries: []string{"p5"},
	})
	if len(proj.Assets) != 1 || proj.Assets[0] != "assets/photo.jpg" {
		t.Fatalf("assets = %v", proj.Assets)
	}
	if len(proj.Libraries) != 1 || !strings.Contains(proj.Libraries[0].Usage, "lib/p5/p5.min.js") {
		t.Fatalf("libraries = %+v", proj.Libraries)
	}
	for _, f := range []string{"assets/photo.jpg", "lib/p5/p5.min.js", "lib/p5/LICENSE.txt"} {
		if _, err := os.Stat(filepath.Join(proj.Path, f)); err != nil {
			t.Errorf("%s missing: %v", f, err)
		}
	}
	e.capture(captureIn{Project: proj.Project}, "photo-wallpaper.png")

	// add_library on an existing project, twice: idempotent
	for i := 0; i < 2; i++ {
		var lo libraryOut
		e.mustCall("add_library", libraryIn{Project: proj.Project, Name: "three"}, &lo)
		if len(lo.Files) != 3 {
			t.Fatalf("three installed %d files", len(lo.Files))
		}
	}
}

// testVideo: "make this video my wallpaper".
func (e *e2e) testVideo(t *testing.T) {
	e.t = t
	proj := e.create("create_video_wallpaper", videoIn{Title: "E2E Video", Source: abs(t, "testdata/loop.mp4")})
	p, err := we.ReadProject(proj.Path)
	if err != nil || p.Type != "video" || p.File != "loop.mp4" {
		t.Fatalf("project.json = %+v, %v", p, err)
	}
	e.capture(captureIn{Project: proj.Project, WaitMS: 2000}, "video-wallpaper.png")
}

// testMedia: URLs and finding the user's files.
func (e *e2e) testMedia(t *testing.T) {
	e.t = t
	photo, _ := os.ReadFile("testdata/photo.jpg")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(photo)
	}))
	defer srv.Close()

	// two sources with the same file name (and a URL with stray spaces)
	proj := e.create("create_web_wallpaper", createIn{
		Title: "E2E Url", HTML: `<img src="assets/remote.jpg">`,
		Assets: []string{srv.URL + "/remote.jpg", " " + srv.URL + "/other/remote.jpg "},
	})
	if len(proj.Assets) != 2 || proj.Assets[0] != "assets/remote.jpg" || proj.Assets[1] != "assets/remote-2.jpg" {
		t.Fatalf("URL assets = %v", proj.Assets)
	}
	var po pathOut
	e.mustCall("import_asset", importIn{Project: proj.Project, Source: srv.URL + "/img", DestPath: "assets/bg.jpg"}, &po)
	if st, err := os.Stat(po.Path); err != nil || st.Size() != int64(len(photo)) {
		t.Fatalf("imported %s: %v", po.Path, err)
	}

	// find_media reads the user's real folders: only check the shape and
	// log counts, never file names.
	var fo findOut
	e.mustCall("find_media", findIn{Kind: "image", Limit: 5}, &fo)
	if len(fo.Files) > 5 {
		t.Errorf("limit ignored: %d files", len(fo.Files))
	}
	for _, f := range fo.Files {
		if f.Kind != "image" {
			t.Errorf("kind filter ignored: %s", f.Kind)
		}
	}
	e.logf("  find_media: searched %d folders, %d images", len(fo.Searched), len(fo.Files))
}

// testErrors: guard rails hold through the protocol and messages say what to do.
func (e *e2e) testErrors(t *testing.T) {
	e.t = t
	inst, err := we.Locate()
	if err != nil {
		t.Fatal(err)
	}
	before, _ := we.List(inst.MyProjects)

	e.mustFail("write_wallpaper_file", writeIn{Project: "promptpaper-nope", Path: "a.txt"}, "list_wallpapers")
	e.mustFail("write_wallpaper_file", writeIn{Project: "../x", Path: "a.txt"}, "invalid name")
	e.mustFail("capture_wallpaper", captureIn{Project: "promptpaper-does-not-exist"}, "list_wallpapers")
	e.mustFail("inspect_media", inspectIn{Path: abs(t, "testdata/missing.png")}, "")
	e.mustFail("animate_image", animateIn{Title: "x", Effects: []map[string]any{{"type": "water"}, {"type": "water"}}}, "at most 1 water")
	e.mustFail("animate_image", animateIn{Title: "x", Effects: []map[string]any{{"type": "flow", "area": []any{[]any{0.1, 0.1}, []any{0.2, 0.2}}}}}, "3 to 64 points")
	e.mustFail("animate_image", animateIn{Project: "promptpaper-no-such-project", Effects: []map[string]any{{"type": "snow"}}}, "list_wallpapers")
	e.mustFail("create_video_wallpaper", videoIn{Title: "E2E Bad", Source: abs(t, "testdata/photo.jpg")}, "not a video")
	e.mustFail("create_video_wallpaper", videoIn{Title: "E2E Rel", Source: "loop.mp4"}, "find_media")
	e.mustFail("add_library", libraryIn{Project: "x", Name: "p5"}, "project not found")
	photo := abs(t, "testdata/photo.jpg")
	e.mustFail("animate_image", animateIn{Title: "E2E Bad"}, "give an image")
	e.mustFail("animate_image", animateIn{Title: "E2E Bad", Image: photo, Effects: []map[string]any{{"type": "lava"}}}, "unknown effect")
	e.mustFail("animate_image", animateIn{Title: "E2E Bad", Image: photo, Effects: []map[string]any{{"type": "snow", "amount": 99}}}, "amount")
	e.mustFail("animate_image", animateIn{Title: "E2E Bad", Image: photo, Crop: []float64{0.9, 0, 0.1, 1}}, "crop")
	e.mustFail("animate_image", animateIn{Title: "E2E Bad", Layers: []map[string]any{{"x": 0.5}}}, "image is required")
	e.mustFail("animate_image", animateIn{Title: "E2E Bad", Image: abs(t, "testdata/loop.mp4")}, "not an image")
	e.mustFail("create_web_wallpaper", createIn{Title: "E2E Rollback", HTML: "<html>", Libraries: []string{"jquery"}}, "available")
	e.mustFail("create_web_wallpaper", createIn{Title: "E2E Rollback", HTML: "<html>", Assets: []string{abs(t, "testdata/missing.png")}}, "asset")

	// failed creates must not leave half-built projects behind
	after, _ := we.List(inst.MyProjects)
	if len(after) != len(before) {
		t.Errorf("failed creates left %d projects behind", len(after)-len(before))
	}

	// path traversal inside a real project
	html, _ := os.ReadFile("testdata/aurora.html")
	proj := e.create("create_web_wallpaper", createIn{Title: "E2E Guard", HTML: string(html)})
	e.mustFail("write_wallpaper_file", writeIn{Project: proj.Project, Path: "../escape.txt", Content: "x"}, "escapes")
	e.mustFail("write_wallpaper_file", writeIn{Project: proj.Project, Path: "project.json", Content: "{broken"}, "not valid JSON")
	e.mustFail("import_asset", importIn{Project: proj.Project, Source: abs(t, "testdata/photo.jpg"), DestPath: "../../x.jpg"}, "escapes")
}

// testAnimate: "make it snow on my photo", where the file name has
// characters that end or change a URL. The engine must still load it.
func (e *e2e) testAnimate(t *testing.T) {
	e.t = t
	data, err := os.ReadFile("testdata/photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	photo := filepath.Join(t.TempDir(), "my photo #2 100%.jpg")
	if err := os.WriteFile(photo, data, 0o644); err != nil {
		t.Fatal(err)
	}
	var out animateOut
	res := e.mustCall("animate_image", animateIn{
		Title: "E2E Animate", Image: photo,
		Effects: []map[string]any{
			{"type": "snow"}, {"type": "snow", "size": 0.5}, {"type": "vignette"},
			{"type": "flow", "area": []any{[]any{0.0, 0.0}, []any{1.0, 0.0}, []any{1.0, 0.3}, []any{0.0, 0.4}}, "speed": 0.3},
			{"type": "water", "area": []any{0.0, 0.75, 1.0, 1.0}, "reflect": true},
			{"type": "lights", "points": []any{[]any{0.3, 0.6}, []any{0.7, 0.6, 2.0}}, "mode": "blink"},
			{"type": "light_rays", "x": 0.5, "y": 0.1},
			{"type": "glass_rain", "amount": 0.6}, {"type": "clock", "seconds": true}, {"type": "visualizer", "style": "circle", "width": 0.2},
		},
	}, &out)
	e.projects = append(e.projects, out.Path)
	// the test photo is 1600x900: the model must be told it will look soft
	if !strings.Contains(out.Next, "only 1600x900 pixels") {
		t.Errorf("no warning about the small picture in %q", out.Next)
	}
	// the map of where each effect acts comes back as a picture
	os.WriteFile(filepath.Join(outDir, "animate-map.jpg"), imageOf(t, res, "image/jpeg"), 0o644)
	want := map[string]bool{"speed": false, "snow": false, "snow_amount": false, "snow_2": false, "vignette": false,
		"glass_rain": false, "clock_date": false, "clock_seconds": false, "visualizer": false}
	for _, p := range out.Properties {
		if _, ok := want[p.Name]; ok {
			want[p.Name] = true
		}
	}
	for name, ok := range want {
		if !ok {
			t.Errorf("property %s missing from %+v", name, out.Properties)
		}
	}
	co := e.capture(captureIn{Project: out.Project, WaitMS: 3000}, "animate-hash-name.png")
	e.logf("  contrast %.1f", co.Contrast)
	// Measured: 45 with the photo, 8.5 when only snow on the dark
	// background drew because the photo's URL broke at '#'.
	if co.Contrast < 20 {
		t.Errorf("contrast %.1f: the photo did not load", co.Contrast)
	}

	// adjusting: rebuild the same project in place with other effects; the
	// picture already in it is given by its project path
	var again animateOut
	e.mustCall("animate_image", animateIn{
		Project: out.Project, Image: out.Image,
		Effects: []map[string]any{{"type": "rain"}, {"type": "sway", "area": []any{0.0, 0.5, 0.4, 1.0}}},
	}, &again)
	if !again.Rebuilt || again.Path != out.Path || again.Image != out.Image {
		t.Fatalf("rebuild = %+v, first %+v", again, out)
	}
	names := map[string]bool{}
	for _, p := range again.Properties {
		names[p.Name] = true
	}
	if !names["rain"] || !names["sway"] || names["snow"] || names["snow_2"] || names["water"] {
		t.Errorf("properties after rebuild: %+v", again.Properties)
	}
	co = e.capture(captureIn{Project: again.Project, WaitMS: 5000, Motion: true}, "animate-rebuilt.png")
	e.logf("  rebuilt: contrast %.1f, moving %.3f, visible %.3f", co.Contrast, co.Moving, co.Visible)
	if co.Contrast < 20 {
		t.Errorf("rebuilt: contrast %.1f", co.Contrast)
	}
	// rain falls everywhere, the sway is a corner: something moves, not everything
	if co.Moving <= 0.001 || co.Moving >= 0.9 {
		t.Errorf("motion map: %.3f of the frame moved", co.Moving)
	}
	if co.Visible > co.Moving {
		t.Errorf("visible motion %.3f cannot exceed the pixels that moved %.3f", co.Visible, co.Moving)
	}
}

// testExamples builds every wallpaper in examples/ the way a user's Claude
// would (create with libraries, or animate_image for examples with an
// animate section; then add properties and capture as preview) and fails on a
// blank frame. Captures go to out/e2e/examples.
func (e *e2e) testExamples(t *testing.T) {
	e.t = t
	dirs, err := filepath.Glob("../../examples/*/example.json")
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no examples found: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(outDir, "examples"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, meta := range dirs {
		dir := filepath.Dir(meta)
		name := filepath.Base(dir)
		var ex struct {
			Title       string                    `json:"title"`
			Description string                    `json:"description"`
			Libraries   []string                  `json:"libraries"`
			Tags        []string                  `json:"tags"`
			Audio       bool                      `json:"audio_reactive"`
			Properties  map[string]map[string]any `json:"properties"`
			Animate     *animateIn                `json:"animate"`
		}
		data, err := os.ReadFile(meta)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &ex); err != nil {
			t.Fatalf("%s: %v", meta, err)
		}
		var proj projectOut
		if a := ex.Animate; a != nil {
			// paths in example.json are relative to the example
			a.Title, a.Description = "E2E "+ex.Title, ex.Description
			if a.Image != "" {
				a.Image = abs(t, filepath.Join(dir, a.Image))
			}
			for _, l := range a.Layers {
				img, _ := l["image"].(string)
				l["image"] = abs(t, filepath.Join(dir, img))
			}
			proj = e.create("animate_image", a)
		} else {
			html, err := os.ReadFile(filepath.Join(dir, "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(html), "://cdn") || strings.Contains(string(html), "cdnjs.") {
				t.Errorf("%s loads from a CDN", name)
			}
			proj = e.create("create_web_wallpaper", createIn{
				Title: "E2E " + ex.Title, Description: ex.Description, HTML: string(html), Libraries: ex.Libraries,
			})
		}
		if len(ex.Properties) > 0 || len(ex.Tags) > 0 || ex.Audio {
			u := updateIn{Project: proj.Project, Tags: ex.Tags, Properties: ex.Properties}
			if ex.Audio {
				u.AudioReactive = &ex.Audio
			}
			e.mustCall("update_project", u, nil)
		}
		// animated pictures fade their effects in over the first seconds
		wait := 3000
		if ex.Animate != nil {
			wait = 5000
		}
		co := e.capture(captureIn{Project: proj.Project, WaitMS: wait, SaveAsPreview: true, Motion: ex.Animate != nil}, filepath.Join("examples", name+".png"))
		if ex.Animate != nil {
			// animated pictures should move like popular scenic wallpapers:
			// visibly, but far from everywhere (see capture.JudgeMotion)
			e.logf("  %s: visible motion %.3f", name, co.Visible)
			if co.Visible > 0.25 {
				t.Errorf("%s: %.0f%% of the frame moves visibly; popular scenic wallpapers stay under 8%%", name, co.Visible*100)
			}
		}
		if co.Preview == "" {
			t.Errorf("%s: no preview saved", name)
			continue
		}
		if p, err := we.ReadProject(proj.Path); err != nil || p.Preview != "preview.jpg" {
			t.Errorf("%s: project.json preview = %q, %v", name, p.Preview, err)
		}
		if jpg, err := os.ReadFile(co.Preview); err == nil {
			os.WriteFile(filepath.Join(outDir, "examples", name+"-preview.jpg"), jpg, 0o644)
		}
	}
}

// testDesktop sets a project as the wallpaper of one monitor
// (PROMPTPAPER_E2E_MONITOR, default 0), checks that Wallpaper Engine recorded
// it, then restores what that monitor showed before. Other monitors must not
// change.
func (e *e2e) testDesktop(t *testing.T) {
	e.t = t
	inst, err := we.Locate()
	if err != nil {
		t.Fatal(err)
	}
	monitor := 0
	if v := os.Getenv("PROMPTPAPER_E2E_MONITOR"); v != "" {
		if monitor, err = strconv.Atoi(v); err != nil || monitor < 0 {
			t.Fatalf("PROMPTPAPER_E2E_MONITOR=%q is not a monitor index", v)
		}
	}
	key := fmt.Sprintf("Monitor%d", monitor)
	html, _ := os.ReadFile("testdata/aurora.html")
	proj := e.create("create_web_wallpaper", createIn{Title: "E2E Desktop", HTML: string(html)})

	all := selectedWallpapers(t, inst.Root)
	before := all[key]
	e.logf("  %s before: %q", key, before)
	e.mustCall("apply_wallpaper", applyIn{Project: proj.Project, Monitor: monitor}, nil)
	defer func() {
		args := []string{"-control", "closeWallpaper", "-monitor", strconv.Itoa(monitor)}
		if before != "" {
			file := filepath.FromSlash(before)
			// scenes are recorded as scene.pkg; openWallpaper takes their project.json
			if strings.HasSuffix(file, ".pkg") {
				file = filepath.Join(filepath.Dir(file), "project.json")
			}
			args = we.ApplyArgs(file, monitor, nil)
		}
		if out, err := exec.Command(inst.ControlExe, args...).CombinedOutput(); err != nil {
			t.Errorf("restore failed: %v %s", err, out)
		}
		deadline := time.Now().Add(10 * time.Second)
		for {
			after := selectedWallpapers(t, inst.Root)
			restored := strings.EqualFold(after[key], before)
			for k, v := range all {
				if k != key && after[k] != v {
					t.Errorf("%s changed from %q to %q", k, v, after[k])
					restored = true // reported; stop waiting
				}
			}
			if restored {
				e.logf("  %s restored: %q", key, after[key])
				return
			}
			if time.Now().After(deadline) {
				t.Errorf("%s shows %q after restore, want %q", key, after[key], before)
				return
			}
			time.Sleep(250 * time.Millisecond)
		}
	}()

	// config.json is written shortly after the switch
	deadline := time.Now().Add(10 * time.Second)
	for {
		now := selectedWallpapers(t, inst.Root)[key]
		if strings.Contains(strings.ToLower(now), strings.ToLower(proj.Project)) {
			e.logf("  %s now shows: %s", key, now)
			return
		}
		if time.Now().After(deadline) {
			t.Errorf("config.json still shows %q for %s after apply", now, key)
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// selectedWallpapers reads each monitor's wallpaper ("Monitor0": file) from
// Wallpaper Engine's config.json.
func selectedWallpapers(t *testing.T, root string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]json.RawMessage
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, raw := range cfg {
		var user struct {
			General struct {
				WallpaperConfig struct {
					Selected map[string]struct {
						File string `json:"file"`
					} `json:"selectedwallpapers"`
				} `json:"wallpaperconfig"`
			} `json:"general"`
		}
		if json.Unmarshal(raw, &user) == nil {
			for k, m := range user.General.WallpaperConfig.Selected {
				out[k] = m.File
			}
		}
	}
	return out
}
