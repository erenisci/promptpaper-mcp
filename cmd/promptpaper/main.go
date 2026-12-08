// Command promptpaper is an MCP server that lets Claude build Wallpaper Engine
// wallpapers and apply them on the local Windows machine. It speaks MCP over stdio.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/capture"
	"github.com/erenisci/promptpaper-mcp/internal/guide"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

var version = "0.1.0-dev"

func main() {
	// stdout carries the MCP protocol, so logs must go to stderr
	log.SetOutput(os.Stderr)

	server := mcp.NewServer(&mcp.Implementation{Name: "promptpaper", Version: version}, nil)
	registerTools(server)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

// install is located lazily so the server still starts (and can explain the
// problem through we_status) when Wallpaper Engine is not found.
func install() (*we.Install, error) {
	return we.Locate()
}

func projectDir(name string) (string, *we.Install, error) {
	inst, err := install()
	if err != nil {
		return "", nil, err
	}
	dir, err := we.Resolve(inst.MyProjects, name)
	if errors.Is(err, we.ErrNotFound) {
		return "", nil, fmt.Errorf("%w; call list_wallpapers to see project names", err)
	}
	return dir, inst, err
}

// ---- tool inputs and outputs ----

type empty struct{}

type statusOut struct {
	Found      bool   `json:"found"`
	Root       string `json:"root,omitempty"`
	MyProjects string `json:"my_projects,omitempty"`
	Workshop   string `json:"workshop,omitempty"`
	Error      string `json:"error,omitempty"`
}

type guideOut struct {
	Guide string `json:"guide"`
}

type createIn struct {
	Title       string `json:"title" jsonschema:"short human readable title"`
	Description string `json:"description,omitempty" jsonschema:"one sentence description"`
	HTML        string `json:"html" jsonschema:"complete self-contained index.html"`
}

type projectOut struct {
	Project string `json:"project" jsonschema:"project name to pass to other tools"`
	Path    string `json:"path"`
}

type writeIn struct {
	Project string `json:"project" jsonschema:"project name from create_web_wallpaper or list_wallpapers"`
	Path    string `json:"path" jsonschema:"file path relative to the project, e.g. js/app.js"`
	Content string `json:"content" jsonschema:"full file content"`
}

type importIn struct {
	Project    string `json:"project"`
	SourcePath string `json:"source_path" jsonschema:"absolute path of a file on this computer"`
	DestPath   string `json:"dest_path,omitempty" jsonschema:"relative destination, defaults to assets/<file name>"`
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
	Monitor int    `json:"monitor,omitempty" jsonschema:"monitor index for desktop mode, 0 is the first"`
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
}

type captureOut struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Blank  bool   `json:"blank" jsonschema:"true if every pixel has the same color"`
	Note   string `json:"note,omitempty"`
}

// ---- tools ----

func registerTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "we_status",
		Description: "Check whether Wallpaper Engine is installed and where projects are stored. Call this first if any other tool fails.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, statusOut, error) {
		inst, err := install()
		if err != nil {
			return nil, statusOut{Found: false, Error: err.Error()}, nil
		}
		return nil, statusOut{Found: true, Root: inst.Root, MyProjects: inst.MyProjects, Workshop: inst.Workshop}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "wallpaper_guide",
		Description: "Return the authoring guide: workflow, hard rules, Wallpaper Engine JavaScript hooks and style advice. Read it before creating a wallpaper.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ empty) (*mcp.CallToolResult, guideOut, error) {
		return nil, guideOut{Guide: guide.Text}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "create_web_wallpaper",
		Description: "Create a new Wallpaper Engine web wallpaper project from a complete index.html. Never overwrites an existing project. Returns the project name.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in createIn) (*mcp.CallToolResult, projectOut, error) {
		inst, err := install()
		if err != nil {
			return nil, projectOut{}, err
		}
		dir, err := we.CreateWeb(inst.MyProjects, in.Title, in.Description, in.HTML)
		if err != nil {
			return nil, projectOut{}, err
		}
		return nil, projectOut{Project: baseName(dir), Path: dir}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "write_wallpaper_file",
		Description: "Create or replace one file inside a wallpaper project (HTML, JS, CSS, shaders, project.json). Paths are relative to the project folder.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in writeIn) (*mcp.CallToolResult, pathOut, error) {
		dir, _, err := projectDir(in.Project)
		if err != nil {
			return nil, pathOut{}, err
		}
		full, err := we.WriteFile(dir, in.Path, in.Content)
		return nil, pathOut{Path: full}, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "import_asset",
		Description: "Copy a file the user provided (image, video, audio, font) into a wallpaper project so the page can load it with a relative path.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in importIn) (*mcp.CallToolResult, pathOut, error) {
		dir, _, err := projectDir(in.Project)
		if err != nil {
			return nil, pathOut{}, err
		}
		full, err := we.ImportAsset(dir, in.SourcePath, in.DestPath)
		return nil, pathOut{Path: full}, err
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_wallpapers",
		Description: "List the wallpaper projects in Wallpaper Engine's myprojects folder.",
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
		Name:        "apply_wallpaper",
		Description: "Open a project in Wallpaper Engine. With preview=true it plays in a pop-out window and the desktop is untouched; otherwise it becomes the desktop wallpaper on the given monitor.",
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
		entry, err := we.Apply(ctx, inst, dir, in.Monitor, win)
		if err != nil {
			return nil, applyOut{}, err
		}
		return nil, applyOut{Applied: entry, Mode: mode}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "capture_wallpaper",
		Description: "Render a project off screen and return a screenshot of it, so you can check your own work. " +
			"Use it after every visible change. Nothing stays open on the user's screen and the desktop wallpaper is not touched.",
	}, captureWallpaper)
}

func captureWallpaper(ctx context.Context, req *mcp.CallToolRequest, in captureIn) (*mcp.CallToolResult, captureOut, error) {
	dir, inst, err := projectDir(in.Project)
	if err != nil {
		return nil, captureOut{}, err
	}
	win := &we.WindowOpts{Width: orDefault(in.Width, 1280), Height: orDefault(in.Height, 720)}
	if _, err := we.Apply(ctx, inst, dir, 0, win); err != nil {
		return nil, captureOut{}, err
	}
	img, err := capture.Window(ctx, capture.Options{
		Title:   we.PreviewTitle,
		Timeout: 15 * time.Second,
		Delay:   time.Duration(orDefault(in.WaitMS, 2500)) * time.Millisecond,
		// The user did not ask to see this window: keep it out of the way and close it.
		Offscreen: true,
		Close:     true,
	})
	if err != nil {
		return nil, captureOut{}, err
	}
	data, err := capture.EncodePNG(img)
	if err != nil {
		return nil, captureOut{}, err
	}
	out := captureOut{Width: img.Rect.Dx(), Height: img.Rect.Dy(), Blank: capture.IsBlank(img)}
	if out.Blank {
		out.Note = "the frame is a single color: the page may still be loading (raise wait_ms) or it failed to render"
	}
	summary := fmt.Sprintf("Captured %s at %dx%d.", in.Project, out.Width, out.Height)
	if out.Note != "" {
		summary += " Warning: " + out.Note + "."
	}
	return &mcp.CallToolResult{Content: []mcp.Content{
		&mcp.ImageContent{Data: data, MIMEType: "image/png"},
		&mcp.TextContent{Text: summary},
	}}, out, nil
}

func orDefault(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func baseName(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}
