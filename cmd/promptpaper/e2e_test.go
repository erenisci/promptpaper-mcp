//go:build e2e && windows

// End-to-end test: builds the server, drives it over stdio with the SDK's
// MCP client and talks to the real Wallpaper Engine on this machine.
//
//	go test -tags e2e -v ./cmd/promptpaper
//
// Screenshots and a report go to out/e2e. Projects it creates are removed at
// the end. Set PROMPTPAPER_E2E_DESKTOP=1 to also set a wallpaper on the
// desktop; the previous wallpaper is restored afterwards.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/capture"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

const outDir = "../../out/e2e"

type e2e struct {
	t       *testing.T
	ctx     context.Context
	session *mcp.ClientSession
	report  *os.File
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
		status = "tool error: " + text(res)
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

func text(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, " ")
}

func imageOf(t *testing.T, res *mcp.CallToolResult) []byte {
	t.Helper()
	for _, c := range res.Content {
		if ic, ok := c.(*mcp.ImageContent); ok {
			if ic.MIMEType != "image/png" {
				t.Fatalf("image MIME type = %q", ic.MIMEType)
			}
			return ic.Data
		}
	}
	t.Fatal("no image content in result")
	return nil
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

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "promptpaper-e2e", Version: "0"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.Command(exe)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	e := &e2e{t: t, ctx: ctx, session: session, report: report}

	// Tool list matches what the manifest advertises.
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	e.logf("tools: %s", strings.Join(names, ", "))
	if len(names) != 8 {
		t.Fatalf("expected 8 tools, got %d", len(names))
	}

	var status statusOut
	e.mustCall("we_status", nil, &status)
	if !status.Found {
		t.Fatalf("Wallpaper Engine not found: %s", status.Error)
	}
	e.logf("  install: %s", status.Root)

	var g guideOut
	e.mustCall("wallpaper_guide", nil, &g)
	if !strings.Contains(g.Guide, "capture_wallpaper") {
		t.Fatal("guide does not mention capture_wallpaper")
	}

	// Create from the fixture.
	html, err := os.ReadFile("testdata/aurora.html")
	if err != nil {
		t.Fatal(err)
	}
	var proj projectOut
	e.mustCall("create_web_wallpaper", createIn{Title: "E2E Aurora", Description: "e2e fixture", HTML: string(html)}, &proj)
	e.logf("  project: %s", proj.Project)
	t.Cleanup(func() {
		// only ever remove what this test created
		if strings.HasPrefix(filepath.Base(proj.Path), "promptpaper-e2e-aurora") {
			os.RemoveAll(proj.Path)
		}
	})

	// User properties in project.json.
	pj, err := os.ReadFile(filepath.Join(proj.Path, "project.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pjm map[string]any
	if err := json.Unmarshal(pj, &pjm); err != nil {
		t.Fatal(err)
	}
	props := pjm["general"].(map[string]any)["properties"].(map[string]any)
	props["speed"] = map[string]any{"order": 1, "text": "Speed", "type": "slider", "value": 1, "min": 0.1, "max": 3, "step": 0.1, "fraction": true}
	props["accent"] = map[string]any{"order": 2, "text": "Accent", "type": "color", "value": "0.25 0.9 0.7"}
	pj, _ = json.MarshalIndent(pjm, "", "\t")
	e.mustCall("write_wallpaper_file", writeIn{Project: proj.Project, Path: "project.json", Content: string(pj)}, nil)
	e.mustCall("write_wallpaper_file", writeIn{Project: proj.Project, Path: "js/extra.js", Content: "// extra"}, nil)

	// Guard rails must hold through the protocol too.
	if res := e.call("write_wallpaper_file", writeIn{Project: proj.Project, Path: "../escape.txt", Content: "x"}); !res.IsError {
		t.Fatal("path traversal was accepted")
	}
	if res := e.call("write_wallpaper_file", writeIn{Project: proj.Project, Path: "project.json", Content: "{broken"}); !res.IsError {
		t.Fatal("invalid project.json was accepted")
	}
	if res := e.call("write_wallpaper_file", writeIn{Project: "../" + proj.Project, Path: "a.txt", Content: "x"}); !res.IsError {
		t.Fatal("project name traversal was accepted")
	}

	// Import an asset generated on the fly.
	src := filepath.Join(t.TempDir(), "swatch.png")
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range img.Pix {
		img.Pix[i] = 200
	}
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	png.Encode(&buf, img)
	os.WriteFile(src, buf.Bytes(), 0o644)
	var imported pathOut
	e.mustCall("import_asset", importIn{Project: proj.Project, SourcePath: src}, &imported)
	if filepath.Base(filepath.Dir(imported.Path)) != "assets" {
		t.Fatalf("asset landed in %s", imported.Path)
	}

	var list listOut
	e.mustCall("list_wallpapers", nil, &list)
	found := false
	for _, w := range list.Wallpapers {
		found = found || w.Name == proj.Project
	}
	if !found {
		t.Fatal("new project is missing from list_wallpapers")
	}

	// Capture at the default size and at a custom one.
	for _, c := range []struct {
		name string
		in   captureIn
		w, h int
	}{
		{"capture-default.png", captureIn{Project: proj.Project}, 1280, 720},
		{"capture-800x450.png", captureIn{Project: proj.Project, Width: 800, Height: 450, WaitMS: 1500}, 800, 450},
	} {
		var co captureOut
		res := e.mustCall("capture_wallpaper", c.in, &co)
		data := imageOf(t, res)
		if err := os.WriteFile(filepath.Join(outDir, c.name), data, 0o644); err != nil {
			t.Fatal(err)
		}
		e.logf("  %s: %dx%d blank=%v %d KB", c.name, co.Width, co.Height, co.Blank, len(data)/1024)
		if co.Blank {
			t.Errorf("%s is blank", c.name)
		}
		if co.Width != c.w || co.Height != c.h {
			t.Errorf("%s size = %dx%d, want %dx%d", c.name, co.Width, co.Height, c.w, c.h)
		}
		if capture.IsOpen(we.PreviewTitle) {
			t.Errorf("preview window still open after %s", c.name)
			capture.Close(we.PreviewTitle)
		}
	}

	// Unknown project gives a helpful tool error, not a crash.
	if res := e.call("capture_wallpaper", captureIn{Project: "promptpaper-does-not-exist"}); !res.IsError {
		t.Fatal("capture of a missing project succeeded")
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

	if os.Getenv("PROMPTPAPER_E2E_DESKTOP") == "1" {
		desktopRoundTrip(e, proj)
	} else {
		e.logf("desktop apply skipped (set PROMPTPAPER_E2E_DESKTOP=1)")
	}
}

// desktopRoundTrip sets the project as the wallpaper of monitor 0, checks
// that Wallpaper Engine recorded it, then restores the previous wallpaper.
func desktopRoundTrip(e *e2e, proj projectOut) {
	t := e.t
	inst, err := we.Locate()
	if err != nil {
		t.Fatal(err)
	}
	before := selectedWallpaper(t, inst.Root)
	e.logf("  current wallpaper: %s", before)

	e.mustCall("apply_wallpaper", applyIn{Project: proj.Project, Monitor: 0}, nil)
	defer func() {
		if before == "" {
			return
		}
		file := filepath.FromSlash(before)
		// scenes are recorded as scene.pkg; openWallpaper takes their project.json
		if pj := filepath.Join(filepath.Dir(file), "project.json"); strings.HasSuffix(file, ".pkg") {
			file = pj
		}
		args := we.ApplyArgs(file, 0, nil)
		if out, err := exec.Command(inst.ControlExe, args...).CombinedOutput(); err != nil {
			t.Errorf("restore failed: %v %s", err, out)
		}
		time.Sleep(2 * time.Second)
		e.logf("  restored: %s", selectedWallpaper(t, inst.Root))
	}()

	// config.json is written shortly after the switch
	deadline := time.Now().Add(10 * time.Second)
	for {
		now := selectedWallpaper(t, inst.Root)
		if strings.Contains(strings.ToLower(now), strings.ToLower(proj.Project)) {
			e.logf("  desktop now shows: %s", now)
			return
		}
		if time.Now().After(deadline) {
			t.Errorf("config.json still shows %q after apply", now)
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// selectedWallpaper reads Monitor0's wallpaper from Wallpaper Engine's config.json.
func selectedWallpaper(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]json.RawMessage
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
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
			if m, ok := user.General.WallpaperConfig.Selected["Monitor0"]; ok {
				return m.File
			}
		}
	}
	return ""
}
