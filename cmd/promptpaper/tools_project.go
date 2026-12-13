package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/capture"
	"github.com/erenisci/promptpaper-mcp/internal/fx"
	"github.com/erenisci/promptpaper-mcp/internal/guide"
	"github.com/erenisci/promptpaper-mcp/internal/libs"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

type statusOut struct {
	Found      bool   `json:"found"`
	Running    bool   `json:"running"`
	Root       string `json:"root,omitempty"`
	MyProjects string `json:"my_projects,omitempty"`
	Workshop   string `json:"workshop,omitempty"`
	Error      string `json:"error,omitempty"`
}

type libraryInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	License string `json:"license"`
	Summary string `json:"summary"`
	Usage   string `json:"usage"`
}

type guideOut struct {
	Guide     string        `json:"guide"`
	Libraries []libraryInfo `json:"libraries" jsonschema:"libraries add_library can copy into a project"`
	Effects   fx.Guide      `json:"effects" jsonschema:"effects and layer options for animate_image"`
}

type createIn struct {
	Title       string   `json:"title" jsonschema:"short human readable title"`
	Description string   `json:"description,omitempty" jsonschema:"one sentence description"`
	HTML        string   `json:"html" jsonschema:"complete index.html; reference assets as assets/<file name> and libraries as lib/<name>/..."`
	Assets      []string `json:"assets,omitempty" jsonschema:"files to copy into assets/ first: absolute paths on this computer or http(s) URLs"`
	Libraries   []string `json:"libraries,omitempty" jsonschema:"bundled libraries to copy into lib/, e.g. p5 or three (see wallpaper_guide)"`
	Tags        []string `json:"tags,omitempty" jsonschema:"Workshop categories that fit, e.g. [\"Landscape\", \"Relaxing\"]; Wallpaper Engine shows and filters by them (see wallpaper_guide for the list)"`
}

type projectOut struct {
	Project   string        `json:"project" jsonschema:"project name to pass to other tools"`
	Path      string        `json:"path"`
	Assets    []string      `json:"assets,omitempty" jsonschema:"relative paths of the imported assets"`
	Libraries []libraryInfo `json:"libraries,omitempty"`
}

type videoIn struct {
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Source      string   `json:"source" jsonschema:"video file: absolute path on this computer or http(s) URL (mp4, webm, m4v, mov, avi, wmv)"`
	Tags        []string `json:"tags,omitempty" jsonschema:"Workshop categories that fit, e.g. [\"Landscape\", \"Relaxing\"]; Wallpaper Engine shows and filters by them (see wallpaper_guide for the list)"`
}

type writeIn struct {
	Project string `json:"project" jsonschema:"project name from create_web_wallpaper or list_wallpapers"`
	Path    string `json:"path" jsonschema:"file path relative to the project, e.g. js/app.js"`
	Content string `json:"content" jsonschema:"full file content"`
}

type updateIn struct {
	Project          string                    `json:"project"`
	Title            *string                   `json:"title,omitempty" jsonschema:"new title shown in Wallpaper Engine"`
	Description      *string                   `json:"description,omitempty"`
	Tags             []string                  `json:"tags,omitempty" jsonschema:"replaces the tags; Workshop tags such as Abstract, Nature, Relaxing, Sci-Fi"`
	Properties       map[string]map[string]any `json:"properties,omitempty" jsonschema:"user properties to add or replace, keyed by the name the page reads (props.<name>); each needs type, text and value; sliders need min and max"`
	RemoveProperties []string                  `json:"remove_properties,omitempty"`
	AudioReactive    *bool                     `json:"audio_reactive,omitempty" jsonschema:"true lets the page receive sound through wallpaperRegisterAudioListener; without it the callback is never called"`
}

type updateOut struct {
	Properties []we.PropertySummary `json:"properties" jsonschema:"every user property after the update, in panel order"`
}

type pathOut struct {
	Path string `json:"path"`
}

type listOut struct {
	Wallpapers []we.Summary `json:"wallpapers"`
}

type applyIn struct {
	Project string `json:"project"`
	Preview bool   `json:"preview,omitempty" jsonschema:"open in a pop-out window instead of the desktop"`
	Monitor int    `json:"monitor,omitempty" jsonschema:"monitor index for desktop mode, 0 is the first; must be connected"`
	Width   int    `json:"width,omitempty" jsonschema:"preview window width in pixels"`
	Height  int    `json:"height,omitempty" jsonschema:"preview window height in pixels"`
}

type applyOut struct {
	Applied string `json:"applied"`
	Mode    string `json:"mode"`
}

type captureIn struct {
	Project string `json:"project"`
	Width   int    `json:"width,omitempty" jsonschema:"render width in pixels, default 1280"`
	Height  int    `json:"height,omitempty" jsonschema:"render height in pixels, default 720"`
	WaitMS  int    `json:"wait_ms,omitempty" jsonschema:"milliseconds to let the page render before capturing, default 2500"`
	// SaveAsPreview stores the frame as the thumbnail Wallpaper Engine shows in its library.
	SaveAsPreview bool `json:"save_as_preview,omitempty" jsonschema:"also save this frame as preview.jpg, the thumbnail shown in Wallpaper Engine's library; use it on the final version"`
	Motion        bool `json:"motion,omitempty" jsonschema:"also return a map of what moves: a second frame is taken 0.6 s later and every pixel that changed is painted red over a grey copy; use it to check that only what should move moves"`
}

type captureOut struct {
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Blank    bool    `json:"blank" jsonschema:"true if the frame is a nearly flat color: not rendered yet or a script error"`
	Contrast float64 `json:"contrast" jsonschema:"luminance standard deviation 0-255; under 2 is blank, quiet wallpapers are around 8-25"`
	Preview  string  `json:"preview,omitempty" jsonschema:"path of the saved preview image"`
	// pointers: with motion a measured 0 is reported, without motion nothing
	Moving  *float64 `json:"moving,omitempty" jsonschema:"with motion: the share of the frame that moved, 0-1"`
	Visible *float64 `json:"visible,omitempty" jsonschema:"with motion: the share of the frame whose motion is visible at a glance (measured on a 160x90 grid, as in the Workshop research), 0-1"`
	Note    string   `json:"note,omitempty"`
}

func registerProjectTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "we_status",
		Description: "Check whether Wallpaper Engine is installed and where projects are stored. Call this first if any other tool fails.",
		Annotations: readOnly("Wallpaper Engine status"),
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, statusOut, error) {
		inst, err := install()
		if err != nil {
			return nil, statusOut{Found: false, Error: err.Error()}, nil
		}
		return nil, statusOut{Found: true, Running: we.Running(), Root: inst.Root, MyProjects: inst.MyProjects, Workshop: inst.Workshop}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "wallpaper_guide",
		Description: "Return the authoring guide (workflow, design process, user material, hard rules, Wallpaper Engine JavaScript hooks), " +
			"the bundled libraries and every animate_image effect with its options. Read it before creating a wallpaper.",
		Annotations: readOnly("Authoring guide"),
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, guideOut, error) {
		list, err := libraryInfos()
		if err != nil {
			return nil, guideOut{}, err
		}
		cat, err := fx.Load()
		if err != nil {
			return nil, guideOut{}, err
		}
		return nil, guideOut{Guide: guide.Text, Libraries: list, Effects: cat.Describe()}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "create_web_wallpaper",
		Description: "Create a new web wallpaper project from a complete index.html. Optionally copies the user's files (paths or URLs) " +
			"into assets/ and bundled libraries into lib/ in the same call. Never overwrites an existing project. Returns the project name.",
		Annotations: writes("Create web wallpaper", false, false, true),
	}, createWebWallpaper)

	mcp.AddTool(s, &mcp.Tool{
		Name: "create_video_wallpaper",
		Description: "Create a video wallpaper from the user's video file or a direct video URL. Use this when the user wants a video " +
			"to play as is; to add overlays or effects around a video, build a web wallpaper with a <video> tag instead.",
		Annotations: writes("Create video wallpaper", false, false, true),
	}, createVideoWallpaper)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "write_wallpaper_file",
		Description: "Create or replace one text file inside a wallpaper project (HTML, JS, CSS, shaders, project.json). Paths are relative to the project folder.",
		Annotations: writes("Write project file", true, true, false),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in writeIn) (*mcp.CallToolResult, pathOut, error) {
		dir, _, err := projectDir(in.Project)
		if err != nil {
			return nil, pathOut{}, err
		}
		full, err := we.WriteFile(dir, in.Path, in.Content)
		return nil, pathOut{Path: full}, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "update_project",
		Description: "Change a project's title, description, tags, user properties (the sliders, colors, toggles and menus in " +
			"Wallpaper Engine's settings panel) or audio_reactive without rewriting project.json by hand. Properties are validated; nothing is " +
			"written if any change is invalid. Example property: {\"speed\": {\"type\": \"slider\", \"text\": \"Speed\", " +
			"\"value\": 1, \"min\": 0.1, \"max\": 3, \"step\": 0.1, \"fraction\": true}}.",
		Annotations: writes("Update project", false, true, false),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in updateIn) (*mcp.CallToolResult, updateOut, error) {
		dir, _, err := projectDir(in.Project)
		if err != nil {
			return nil, updateOut{}, err
		}
		u := we.ProjectUpdate{Title: in.Title, Description: in.Description, Tags: in.Tags,
			RemoveProperties: in.RemoveProperties, AudioReactive: in.AudioReactive}
		if len(in.Properties) > 0 {
			u.Properties = make(map[string]json.RawMessage, len(in.Properties))
			for name, p := range in.Properties {
				raw, err := json.Marshal(p)
				if err != nil {
					return nil, updateOut{}, fmt.Errorf("property %q: %w", name, err)
				}
				u.Properties[name] = raw
			}
		}
		list, err := we.UpdateProject(dir, u)
		return nil, updateOut{Properties: list}, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_wallpapers",
		Description: "List the wallpaper projects in Wallpaper Engine's myprojects folder.",
		Annotations: readOnly("List wallpapers"),
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, listOut, error) {
		inst, err := install()
		if err != nil {
			return nil, listOut{}, err
		}
		list, err := we.List(inst.MyProjects)
		if list == nil {
			list = []we.Summary{}
		}
		return nil, listOut{Wallpapers: list}, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "apply_wallpaper",
		Description: "Open a project in Wallpaper Engine. With preview=true it plays in a pop-out window for the user to watch and the desktop " +
			"is untouched; otherwise it becomes the desktop wallpaper on the given monitor. To check your own work use capture_wallpaper instead.",
		Annotations: writes("Apply wallpaper", false, true, false),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in applyIn) (*mcp.CallToolResult, applyOut, error) {
		dir, inst, err := projectDir(in.Project)
		if err != nil {
			return nil, applyOut{}, err
		}
		var win *we.WindowOpts
		mode := fmt.Sprintf("desktop, monitor %d", in.Monitor)
		if in.Preview {
			win = &we.WindowOpts{Width: in.Width, Height: in.Height}
			mode = "preview window"
		}
		entry, started, err := we.Apply(ctx, inst, dir, in.Monitor, win)
		if err != nil {
			return nil, applyOut{}, err
		}
		if started {
			mode += "; Wallpaper Engine was not running and is starting, give it a few seconds"
		}
		return nil, applyOut{Applied: entry, Mode: mode}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "capture_wallpaper",
		Description: "Render a project off screen and return a screenshot of it, so you can check your own work. " +
			"Use it after every visible change; with motion: true it also returns a map of what moves, to prove that only what should move does. " +
			"Nothing stays open on the user's screen and the desktop wallpaper is not touched.",
		// not read-only: save_as_preview writes preview.jpg and project.json
		Annotations: writes("Capture wallpaper", false, true, false),
	}, captureWallpaper)
}

func libraryInfos() ([]libraryInfo, error) {
	all, err := libs.All()
	if err != nil {
		return nil, err
	}
	out := make([]libraryInfo, 0, len(all)+1)
	out = append(out, fxInfo())
	for _, l := range all {
		out = append(out, libraryInfo{Name: l.Name, Version: l.Version, License: l.License, Summary: l.Summary, Usage: l.Usage})
	}
	return out, nil
}

func createWebWallpaper(ctx context.Context, req *mcp.CallToolRequest, in createIn) (*mcp.CallToolResult, projectOut, error) {
	if _, err := we.CanonicalTags(in.Tags); err != nil {
		return nil, projectOut{}, err
	}
	inst, err := install()
	if err != nil {
		return nil, projectOut{}, err
	}
	dir, err := we.CreateWeb(inst.MyProjects, in.Title, in.Description, in.HTML)
	if err != nil {
		return nil, projectOut{}, err
	}
	out := projectOut{Project: baseName(dir), Path: dir}

	// A half-built project is worse than none: undo everything on failure.
	fail := func(err error) (*mcp.CallToolResult, projectOut, error) {
		os.RemoveAll(dir)
		return nil, projectOut{}, err
	}
	for _, src := range in.Assets {
		rel, err := importInto(ctx, dir, src, "")
		if err != nil {
			return fail(fmt.Errorf("asset %s: %w", src, err))
		}
		out.Assets = append(out.Assets, rel)
	}
	for _, name := range in.Libraries {
		info, err := addLibrary(dir, name)
		if err != nil {
			return fail(err)
		}
		out.Libraries = append(out.Libraries, info)
	}
	if err := tagProject(dir, in.Tags); err != nil {
		return fail(err)
	}
	return nil, out, nil
}

// tagProject gives a new project its Workshop categories.
func tagProject(dir string, tags []string) error {
	if len(tags) == 0 {
		return nil
	}
	_, err := we.UpdateProject(dir, we.ProjectUpdate{Tags: tags})
	return err
}

func createVideoWallpaper(ctx context.Context, req *mcp.CallToolRequest, in videoIn) (*mcp.CallToolResult, projectOut, error) {
	if _, err := we.CanonicalTags(in.Tags); err != nil {
		return nil, projectOut{}, err
	}
	inst, err := install()
	if err != nil {
		return nil, projectOut{}, err
	}
	src, name, cleanup, err := resolveSource(ctx, in.Source)
	if err != nil {
		return nil, projectOut{}, err
	}
	defer cleanup()
	dir, err := we.CreateVideo(inst.MyProjects, in.Title, in.Description, src, name)
	if err != nil {
		return nil, projectOut{}, err
	}
	if err := tagProject(dir, in.Tags); err != nil {
		os.RemoveAll(dir)
		return nil, projectOut{}, err
	}
	return nil, projectOut{Project: baseName(dir), Path: dir}, nil
}

func captureWallpaper(ctx context.Context, req *mcp.CallToolRequest, in captureIn) (*mcp.CallToolResult, captureOut, error) {
	dir, inst, err := projectDir(in.Project)
	if err != nil {
		return nil, captureOut{}, err
	}
	// Open the window on the primary monitor (its top-left is 0, 0), never on
	// a screen Wallpaper Engine picks, and remember what was in front.
	win := &we.WindowOpts{Width: orDefault(in.Width, 1280), Height: orDefault(in.Height, 720), Placed: true}
	front, opened := capture.Foreground(), time.Now()
	_, started, err := we.Apply(ctx, inst, dir, 0, win)
	if err != nil {
		return nil, captureOut{}, err
	}
	timeout := 15 * time.Second
	if started {
		// a cold start of Wallpaper Engine takes longer than opening a window
		timeout = 60 * time.Second
	}
	var again time.Duration
	if in.Motion {
		again = 600 * time.Millisecond
	}
	img, second, err := capture.Window(ctx, capture.Options{
		Title:   we.PreviewTitle,
		Timeout: timeout,
		Delay:   time.Duration(orDefault(in.WaitMS, 2500)) * time.Millisecond,
		// a blank frame is often a late start, not a broken wallpaper
		UntilDrawn: 10 * time.Second,
		// The user did not ask to see this window: keep it out of the way and close it.
		Offscreen: true,
		Close:     true,
		Again:     again,
		GiveBack:  front,
		// checking a wallpaper should be silent; the user's own keeps its sound
		MuteSince: opened,
	})
	if err != nil {
		return nil, captureOut{}, err
	}
	data, err := capture.EncodePNG(img)
	if err != nil {
		return nil, captureOut{}, err
	}
	contrast := capture.Contrast(img)
	out := captureOut{
		Width: img.Rect.Dx(), Height: img.Rect.Dy(),
		Blank: contrast < capture.BlankThreshold, Contrast: math.Round(contrast*10) / 10,
	}
	if out.Blank {
		out.Note = "the frame is a nearly flat color: the page may still be loading (raise wait_ms), a script may have failed, " +
			"or a global function name may clash with a library (p5 global mode reserves names such as smooth, filter, color)"
	}
	summary := fmt.Sprintf("Captured %s at %dx%d.", in.Project, out.Width, out.Height)
	if in.SaveAsPreview {
		// A blank frame is still returned so the model can see what went wrong.
		if out.Blank {
			summary += " Not saved as the preview because the frame is blank."
		} else if err := savePreview(dir, img); err != nil {
			summary += " Saving the preview failed: " + err.Error()
		} else {
			out.Preview = filepath.Join(dir, "preview.jpg")
			summary += " Saved as the project's preview image."
		}
	}
	if out.Note != "" {
		summary += " Warning: " + out.Note + "."
	}
	content := []mcp.Content{&mcp.ImageContent{Data: data, MIMEType: "image/png"}}
	if second != nil {
		// a failed motion map still leaves the screenshot worth returning
		if motion, share, err := capture.Motion(img, second); err != nil {
			summary += " No motion map: " + err.Error() + ". Capture again for one."
		} else {
			jpg, err := capture.EncodeJPEG(motion, 85)
			if err != nil {
				return nil, captureOut{}, err
			}
			visible, left := capture.VisibleMotion(img, second)
			moving, seen := math.Round(share*1000)/1000, math.Round(visible*1000)/1000
			out.Moving, out.Visible = &moving, &seen
			content = append(content, &mcp.ImageContent{Data: jpg, MIMEType: "image/jpeg"})
			summary += fmt.Sprintf(" The second picture is the motion map: red pixels moved in 0.6 s (%.0f%% of the frame). "+
				"Check that "+stillThings+" are grey; a thin red outline on every edge is the slow drift zoom, "+
				"a filled red area is real motion. If something moves that should stay still, tighten that effect's area or keep edges on. "+
				"Visible at a glance: %.1f%% of the frame. %s", share*100, visible*100, capture.JudgeMotion(visible, left))
		}
	}
	content = append(content, &mcp.TextContent{Text: summary})
	return &mcp.CallToolResult{Content: content}, out, nil
}

// savePreview stores img as the project's library thumbnail. project.json is
// updated first, so a failure never leaves an orphaned preview.jpg pointing nowhere.
func savePreview(dir string, img image.Image) error {
	jpg, err := capture.EncodeJPEG(img, 88)
	if err != nil {
		return err
	}
	if err := we.SetPreview(dir, "preview.jpg"); err != nil {
		return err
	}
	_, err = we.WriteBytes(dir, "preview.jpg", jpg)
	return err
}
