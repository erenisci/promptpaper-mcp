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
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/capture"
	"github.com/erenisci/promptpaper-mcp/internal/media"
	"github.com/erenisci/promptpaper-mcp/internal/vision"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

const outDir = "../../out/e2e"

// expectedTools must match manifest.json.
var expectedTools = []string{
	"add_library", "analyze_picture", "animate_image", "apply_wallpaper", "capture_wallpaper", "create_scene_wallpaper",
	"create_video_wallpaper", "create_web_wallpaper", "find_media", "import_asset", "inspect_media",
	"list_wallpapers", "scene_catalog", "sharpen_drawing", "update_project", "wallpaper_guide", "we_status", "write_wallpaper_file",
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
	t.Run("living", e.testLiving)
	t.Run("scene", e.testScene)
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
		if a := tool.Annotations; a == nil || a.Title == "" || a.DestructiveHint == nil || a.OpenWorldHint == nil {
			t.Errorf("%s does not state all its hints", tool.Name)
		}
		// only tools that never write may claim to be read-only
		if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
			switch tool.Name {
			case "we_status", "wallpaper_guide", "list_wallpapers", "find_media", "inspect_media", "scene_catalog":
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
	e.mustFail("animate_image", animateIn{Title: "E2E Bad", Image: photo, Tags: []string{"Cats"}}, "Wallpaper Engine accepts")
	e.mustFail("animate_image", animateIn{Title: "E2E Bad", Image: photo, Effects: []map[string]any{{"type": "sound", "kind": "file", "file": photo}}}, "not an audio")
	e.mustFail("create_web_wallpaper", createIn{Title: "E2E Bad", HTML: "<html>", Tags: []string{"Cats"}}, "Wallpaper Engine accepts")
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
// testLiving measures a picture and moves what was found. It needs the
// picture tools and never downloads them by itself.
func (e *e2e) testLiving(t *testing.T) {
	e.t = t
	if missing, yes := toolsMissing(); yes {
		e.logf("living skipped: %s", missing)
		t.Skip("the picture tools are not installed")
	}
	picture := abs(t, "../../examples/sierra-light/source.jpg")
	var found analyzeOut
	res := e.mustCall("analyze_picture", analyzeIn{Image: picture, Parts: []vision.Part{
		{Kind: "thing", Name: "lake", At: []float64{0.15, 0.85}},
		{Kind: "cloth", At: []float64{0.865, 0.6}, Tip: []float64{0.87, 0.3}, Size: 0.08},
	}}, &found)
	os.WriteFile(filepath.Join(outDir, "living-map.jpg"), imageOf(t, res, "image/jpeg"), 0o644)
	if found.Analysis == "" || len(found.Areas) != 1 || found.Areas[0].Name != "lake" || found.Areas[0].Quality < 0.8 || !slices.Contains(found.Effects, "strands") {
		t.Fatalf("analysis = %+v", found)
	}
	var out animateOut
	e.mustCall("animate_image", animateIn{Title: "E2E Living", Image: picture, Analysis: found.Analysis,
		Effects: []map[string]any{{"type": "water", "area": "lake"}}}, &out)
	e.projects = append(e.projects, out.Path)
	co := e.capture(captureIn{Project: out.Project, WaitMS: 5000, Motion: true}, "living.png")
	e.logf("  contrast %.1f, moving %.3f", co.Contrast, deref(co.Moving))
	if m := deref(co.Moving); co.Contrast < 20 || m <= 0.001 || m > 0.5 {
		t.Errorf("contrast %.1f, %.3f of the frame moved", co.Contrast, m)
	}
}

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
	sound := filepath.Join(t.TempDir(), "brook.wav")
	if err := os.WriteFile(sound, silentWAV(), 0o644); err != nil {
		t.Fatal(err)
	}
	var out animateOut
	res := e.mustCall("animate_image", animateIn{
		Title: "E2E Animate", Image: photo, Tags: []string{"landscape", "Relaxing"},
		Effects: []map[string]any{
			{"type": "snow"}, {"type": "snow", "size": 0.5}, {"type": "vignette"},
			{"type": "flow", "area": []any{[]any{0.0, 0.0}, []any{1.0, 0.0}, []any{1.0, 0.3}, []any{0.0, 0.4}}, "speed": 0.3},
			{"type": "water", "area": []any{0.0, 0.75, 1.0, 1.0}, "reflect": true},
			{"type": "lights", "points": []any{[]any{0.3, 0.6}, []any{0.7, 0.6, 2.0}}, "mode": "blink"},
			{"type": "light_rays", "x": 0.5, "y": 0.1},
			{"type": "glass_rain", "amount": 0.6}, {"type": "clock", "seconds": true}, {"type": "visualizer", "style": "circle", "width": 0.2},
			{"type": "daylight", "cycle": 1}, {"type": "crt", "amount": 0.4}, {"type": "now_playing"},
			{"type": "sound", "kind": "rain"}, {"type": "sound", "kind": "file", "file": sound, "amount": 0.2},
		},
	}, &out)
	e.projects = append(e.projects, out.Path)
	// categories and the sound file land in the project
	pj, _ := os.ReadFile(filepath.Join(out.Path, "project.json"))
	if !strings.Contains(string(pj), `"Landscape"`) || !strings.Contains(string(pj), `"Relaxing"`) {
		t.Errorf("tags missing from project.json: %s", pj)
	}
	if _, err := os.Stat(filepath.Join(out.Path, "assets", "brook.wav")); err != nil {
		t.Errorf("sound file not copied: %v", err)
	}
	if page, _ := os.ReadFile(filepath.Join(out.Path, "index.html")); !strings.Contains(string(page), `"assets/brook.wav"`) {
		t.Error("the page does not point at the copied sound file")
	}
	// the test photo is 1600x900: the model must be told it will look soft
	if !strings.Contains(out.Next, "only 1600x900 pixels") {
		t.Errorf("no warning about the small picture in %q", out.Next)
	}
	// the map of where each effect acts comes back as a picture
	os.WriteFile(filepath.Join(outDir, "animate-map.jpg"), imageOf(t, res, "image/jpeg"), 0o644)
	want := map[string]bool{"speed": false, "snow": false, "snow_amount": false, "snow_2": false, "vignette": false,
		"glass_rain": false, "clock_date": false, "clock_seconds": false, "visualizer": false,
		"daylight": false, "crt": false, "now_playing": false, "now_playing_cover": false, "sound": false, "sound_2_amount": false}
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
	if !names["rain"] || !names["sway"] || names["snow"] || names["snow_2"] || names["water"] || names["sound"] {
		t.Errorf("properties after rebuild: %+v", again.Properties)
	}
	co = e.capture(captureIn{Project: again.Project, WaitMS: 5000, Motion: true}, "animate-rebuilt.png")
	e.logf("  rebuilt: contrast %.1f, moving %.3f, visible %.3f", co.Contrast, deref(co.Moving), deref(co.Visible))
	if co.Contrast < 20 {
		t.Errorf("rebuilt: contrast %.1f", co.Contrast)
	}
	// rain falls everywhere, the sway is a corner: something moves, not everything
	if m := deref(co.Moving); m <= 0.001 || m >= 0.9 {
		t.Errorf("motion map: %.3f of the frame moved", m)
	}
	if deref(co.Visible) > deref(co.Moving) {
		t.Errorf("visible motion %.3f cannot exceed the pixels that moved %.3f", deref(co.Visible), deref(co.Moving))
	}
}

// testScene builds a scene wallpaper from Wallpaper Engine's own effects and
// particles, checks that it renders and that only the effect areas move, then
// rebuilds it keeping the picture.
func (e *e2e) testScene(t *testing.T) {
	e.t = t
	var cat catalogOut
	e.mustCall("scene_catalog", catalogIn{}, &cat)
	ids := map[string]bool{}
	for _, c := range cat.Effects {
		ids[c.ID] = c.Area
	}
	if !ids["waterwaves"] || len(cat.Particles["rain"]) == 0 {
		t.Fatalf("catalog lacks waterwaves or rain: %d effects, %d presets", len(cat.Effects), len(cat.Particles))
	}
	var one catalogOut
	e.mustCall("scene_catalog", catalogIn{Effect: "waterwaves"}, &one)
	if one.Effect == nil || len(one.Effect.Params) == 0 {
		t.Fatalf("waterwaves settings: %+v", one.Effect)
	}

	photo := abs(t, "testdata/photo.jpg")
	// a cloud cut-out that drifts across the sky
	cloud := image.NewNRGBA(image.Rect(0, 0, 160, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 160; x++ {
			if dx, dy := float64(x-80)/80, float64(y-32)/32; dx*dx+dy*dy < 1 {
				cloud.SetNRGBA(x, y, color.NRGBA{235, 235, 245, 230})
			}
		}
	}
	cloudPath := filepath.Join(t.TempDir(), "cloud.png")
	var buf bytes.Buffer
	png.Encode(&buf, cloud)
	os.WriteFile(cloudPath, buf.Bytes(), 0o644)
	// the patch unit table still matches the installed shaders
	if inst, err := we.Locate(); err == nil {
		if cat, err := we.LoadSceneCatalog(inst.Root); err == nil {
			if missing := cat.PatchUnitsMissing(); len(missing) > 0 {
				t.Errorf("patch units name settings the installed effects lack: %v", missing)
			}
		}
	}
	down, cx, cy := 90.0, 0.3, 0.15
	var out sceneOut
	res := e.mustCall("create_scene_wallpaper", sceneIn{
		Title: "E2E Scene", Image: photo, Tags: []string{"Landscape"},
		Effects: []sceneEffectIn{
			{Effect: "waterwaves", Area: []any{0.0, 0.7, 1.0, 1.0}, Values: map[string]any{"strength": 0.04, "direction": 90}},
			{Effect: "cloudmotion", Area: []any{0.0, 0.0, 1.0, 0.3}, Values: map[string]any{"amount": 0.006}},
			{Effect: "waterflow", Area: []any{0.45, 0.3, 0.5, 0.65}, Angle: &down, Values: map[string]any{"strength": 0.4}},
		},
		Layers:    []sceneLayerIn{{Image: cloudPath, Name: "cloud", X: &cx, Y: &cy, Width: 0.15, Depth: 0.4, Motion: "drift", Speed: 1}},
		Particles: []sceneParticlesIn{{Preset: "rain", Count: 0.5}},
		Stars:     []sceneStarsIn{{Area: []any{0.0, 0.0, 1.0, 0.25}, Count: 20}},
		Parallax:  &sceneSettingsParallax{},
	}, &out)
	e.projects = append(e.projects, out.Path)
	os.WriteFile(filepath.Join(outDir, "scene-map.jpg"), imageOf(t, res, "image/jpeg"), 0o644)
	// the canvas is the largest screen; every effect, preset and star field
	// has a switch, and so has the mouse parallax
	if sw, sh := we.LargestScreen(); out.Canvas != fmt.Sprintf("%dx%d", sw, sh) || len(out.Properties) != 6 {
		t.Errorf("scene = %+v", out)
	}
	// the waterfall's effect runs on its own patch, not the whole picture
	for _, f := range []string{"scene.json", "materials/background.tex", "materials/background-patch1.tex", "materials/cloud.tex",
		"particles/promptpaper/stars1.json", "materials/promptpaper/star.tex", "effects/waterflow/effect.json",
		"effects/waterwaves/effect.json", "shaders/effects/waterwaves.frag", "preview.jpg"} {
		if _, err := os.Stat(filepath.Join(out.Path, filepath.FromSlash(f))); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	// the pictures it was built from are kept for rebuilds
	for _, name := range []string{"background", "cloud"} {
		if _, ok, err := we.LoadSource(out.Path, name); !ok || err != nil {
			t.Errorf("no kept picture for %s: %v", name, err)
		}
	}
	if out.Warning != "" {
		t.Errorf("scene warning: %s", out.Warning)
	}
	co := e.capture(captureIn{Project: out.Project, WaitMS: 4000, Motion: true}, "scene.png")
	e.logf("  scene: contrast %.1f, moving %.3f, visible %.3f", co.Contrast, deref(co.Moving), deref(co.Visible))
	if co.Contrast < 20 {
		t.Errorf("scene: contrast %.1f, the picture did not load", co.Contrast)
	}
	if m := deref(co.Moving); m <= 0.001 || m >= 0.9 {
		t.Errorf("scene motion map: %.3f of the frame moved", m)
	}

	var again sceneOut
	e.mustCall("create_scene_wallpaper", sceneIn{
		Project: out.Project, Effects: []sceneEffectIn{{Effect: "waterripple", Area: []any{0.0, 0.7, 1.0, 1.0}}},
	}, &again)
	if !again.Rebuilt || again.Canvas != out.Canvas || len(again.Properties) != 1 {
		t.Errorf("rebuild = %+v", again)
	}
	if _, err := os.Stat(filepath.Join(out.Path, "effects", "waterwaves")); err == nil {
		t.Error("the old effect's files should be gone")
	}
}

// silentWAV is one second of silence: a valid sound file for the tests.
func silentWAV() []byte {
	const rate, n = 8000, 8000
	b := make([]byte, 44+n)
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+n))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1) // PCM
	binary.LittleEndian.PutUint16(b[22:], 1) // mono
	binary.LittleEndian.PutUint32(b[24:], rate)
	binary.LittleEndian.PutUint32(b[28:], rate)
	binary.LittleEndian.PutUint16(b[32:], 1)
	binary.LittleEndian.PutUint16(b[34:], 8)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], n)
	for i := 44; i < len(b); i++ {
		b[i] = 128 // 8-bit silence
	}
	return b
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
			Analyze     *analyzeIn                `json:"analyze"`
			Animate     *animateIn                `json:"animate"`
			Scene       *sceneIn                  `json:"scene"`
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
			if look := ex.Analyze; look != nil {
				if _, yes := toolsMissing(); yes {
					e.logf("  %s skipped: the picture tools are not installed", name)
					continue
				}
				look.Image = a.Image
				var found analyzeOut
				e.mustCall("analyze_picture", *look, &found)
				a.Analysis = found.Analysis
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
			e.logf("  %s: visible motion %.3f", name, deref(co.Visible))
			if v := deref(co.Visible); v > 0.25 {
				t.Errorf("%s: %.0f%% of the frame moves visibly; popular scenic wallpapers stay under 8%%", name, v*100)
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
		if ex.Scene != nil {
			e.exampleScene(t, dir, name, ex.Title, ex.Description, ex.Tags, *ex.Scene)
		}
	}
}

// exampleScene builds an example's scene section with create_scene_wallpaper
// and checks it like an animated picture: not blank, moving only in places.
func (e *e2e) exampleScene(t *testing.T, dir, name, title, description string, tags []string, s sceneIn) {
	s.Title, s.Description, s.Tags = "E2E "+title+" (scene)", description, tags
	s.Image = abs(t, filepath.Join(dir, s.Image))
	for i := range s.Layers {
		s.Layers[i].Image = abs(t, filepath.Join(dir, s.Layers[i].Image))
	}
	proj := e.create("create_scene_wallpaper", s)
	co := e.capture(captureIn{Project: proj.Project, WaitMS: 5000, Motion: true}, filepath.Join("examples", name+"-scene.png"))
	e.logf("  %s scene: contrast %.1f, visible motion %.3f", name, co.Contrast, deref(co.Visible))
	if co.Contrast < 20 {
		t.Errorf("%s scene: contrast %.1f, the picture did not load", name, co.Contrast)
	}
	if v := deref(co.Visible); v > 0.25 {
		t.Errorf("%s scene: %.0f%% of the frame moves visibly", name, v*100)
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
	if n := we.Monitors(); monitor >= n {
		t.Skipf("monitor %d is not connected (%d found); Wallpaper Engine would use monitor 0 instead", monitor, n)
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

// deref reads an optional measurement; a missing one counts as 0.
func deref(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}
