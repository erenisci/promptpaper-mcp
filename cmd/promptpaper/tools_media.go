package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
	"github.com/erenisci/promptpaper-mcp/internal/libs"
	"github.com/erenisci/promptpaper-mcp/internal/media"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

// previewSide is the longest side of the image inspect_media sends back.
const previewSide = 768

// mapSide is the longest side of grid previews and region maps: larger, so
// fractions can be read off them precisely.
const mapSide = 1024

type findIn struct {
	Kind  string `json:"kind,omitempty" jsonschema:"image, video, audio or font; empty for any"`
	Query string `json:"query,omitempty" jsonschema:"part of the file name, case insensitive"`
	Limit int    `json:"limit,omitempty" jsonschema:"maximum results, default 20"`
}

type findOut struct {
	Searched []string     `json:"searched"`
	Files    []media.Info `json:"files" jsonschema:"newest first"`
}

type inspectIn struct {
	Path   string    `json:"path" jsonschema:"absolute path of a file on this computer"`
	Grid   bool      `json:"grid,omitempty" jsonschema:"draw a coordinate grid over the preview, to place animate_image areas and points"`
	Crop   []float64 `json:"crop,omitempty" jsonschema:"with grid: the same crop you give animate_image, so the grid shows the coordinates it uses"`
	Zoom   []float64 `json:"zoom,omitempty" jsonschema:"with grid: [left, top, right, bottom] part of the picture to enlarge, with a finer grid down to thousandths; use it to trace edges (a ridge, a shoreline, a silhouette) exactly"`
	Lights bool      `json:"lights,omitempty" jsonschema:"find the small lights in the picture (lit windows, lamps, lanterns) and mark them on the preview; their positions and colors are ready for the lights effect"`
}

type inspectOut struct {
	media.Info
	Lights []media.Spot `json:"lights,omitempty" jsonschema:"small lights, strongest first, in fractions of the (cropped) picture"`
}

type importIn struct {
	Project  string `json:"project"`
	Source   string `json:"source" jsonschema:"absolute path of a file on this computer, or an http(s) URL"`
	DestPath string `json:"dest_path,omitempty" jsonschema:"relative destination, defaults to assets/<file name>"`
}

type libraryIn struct {
	Project string `json:"project"`
	Name    string `json:"name" jsonschema:"library name from wallpaper_guide, e.g. p5 or three"`
}

type libraryOut struct {
	Files   []string    `json:"files"`
	Library libraryInfo `json:"library"`
}

func registerMediaTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "find_media",
		Description: "Find the user's own images, videos, audio and fonts in Desktop, Downloads, Pictures, Videos and Music (newest first). " +
			"Use it when the user refers to a file without giving its path, e.g. \"the photo I just downloaded\".",
		Annotations: readOnly("Find media"),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in findIn) (*mcp.CallToolResult, findOut, error) {
		roots := media.DefaultRoots()
		files := media.Find(roots, media.FindOptions{Kind: in.Kind, Query: in.Query, Limit: in.Limit})
		if files == nil {
			files = []media.Info{}
		}
		return nil, findOut{Searched: roots, Files: files}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "inspect_media",
		Description: "Describe a media file (kind, size, pixel dimensions) and, for images, return a small preview so you can see it " +
			"before designing around it. Use it on every image the user wants turned into a wallpaper; with grid: true the preview " +
			"has labeled lines every tenth of the picture, for naming places as fractions in animate_image; add zoom to enlarge a part " +
			"with a finer grid and trace edges exactly, and crop when animate_image gets one. lights: true finds the lit windows and lamps " +
			"(positions and colors) for the lights effect.",
		Annotations: readOnly("Inspect media"),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in inspectIn) (*mcp.CallToolResult, inspectOut, error) {
		// the same crop rule as animate_image; zoom may look much closer
		if err := fx.CheckRect("crop", in.Crop, fx.MinCrop); err != nil {
			return nil, inspectOut{}, err
		}
		if err := fx.CheckRect("zoom", in.Zoom, 0.005); err != nil {
			return nil, inspectOut{}, err
		}
		if in.Lights && len(in.Zoom) > 0 {
			return nil, inspectOut{}, errors.New("lights maps the whole picture (or its crop); call it without zoom, then zoom separately")
		}
		info, err := media.Inspect(in.Path)
		if err != nil {
			return nil, inspectOut{}, err
		}
		out := inspectOut{Info: info}
		if info.Kind != media.KindImage || info.Width == 0 {
			return nil, out, nil
		}
		text := fmt.Sprintf("%s: %dx%d image, %d KB. Preview below.", info.Name, info.Width, info.Height, info.Bytes/1024)
		if warn := media.SoftWarning(info.Width, info.Height, in.Crop); warn != "" {
			text += " " + warn
		}
		var thumb []byte
		switch {
		case in.Lights:
			if out.Lights, err = media.LightSpots(in.Path, in.Crop, 48); err == nil {
				pts := make([][2]float64, len(out.Lights))
				for i, l := range out.Lights {
					pts[i] = [2]float64{l.X, l.Y}
				}
				thumb, err = media.RegionMap(in.Path, in.Crop, mapSide, []media.Shape{{Label: "lights", Points: pts}})
				text += fmt.Sprintf(" Found %d small lights, circled; their positions and colors are in lights. Keep the ones on real lamps and windows.", len(out.Lights))
			}
		case in.Grid:
			thumb, err = media.GridThumbnail(in.Path, in.Crop, in.Zoom, mapSide)
		default:
			thumb, err = media.Thumbnail(in.Path, previewSide)
		}
		if err != nil {
			// the facts are still useful without a preview; say why it is missing
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text + " No preview: " + err.Error()}}}, out, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{
			&mcp.TextContent{Text: text},
			&mcp.ImageContent{Data: thumb, MIMEType: "image/jpeg"},
		}}, out, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "import_asset",
		Description: "Copy a file the user provided (image, video, audio, font) into a wallpaper project, from a path on this computer " +
			"or a direct http(s) URL, so the page can load it with a relative path.",
		Annotations: writes("Import asset", true, true, true),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in importIn) (*mcp.CallToolResult, pathOut, error) {
		dir, _, err := projectDir(in.Project)
		if err != nil {
			return nil, pathOut{}, err
		}
		rel, err := importInto(ctx, dir, in.Source, in.DestPath)
		if err != nil {
			return nil, pathOut{}, err
		}
		return nil, pathOut{Path: filepath.Join(dir, rel)}, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "add_library",
		Description: "Copy a bundled JavaScript library (p5, three, or fx, Promptpaper's effect engine) into a project's lib/ folder so the page works offline. " +
			"Returns the script tag to use. Never load libraries from a CDN.",
		Annotations: writes("Add library", false, true, false),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in libraryIn) (*mcp.CallToolResult, libraryOut, error) {
		dir, _, err := projectDir(in.Project)
		if err != nil {
			return nil, libraryOut{}, err
		}
		info, files, err := libraryFiles(in.Name)
		if err != nil {
			return nil, libraryOut{}, err
		}
		written, err := installFiles(dir, files)
		if err != nil {
			return nil, libraryOut{}, err
		}
		return nil, libraryOut{Files: written, Library: info}, nil
	})
}

// resolveSource turns a path or URL into a local file. For URLs the file is
// downloaded to a temporary location that cleanup removes.
func resolveSource(ctx context.Context, source string) (path, name string, cleanup func(), err error) {
	cleanup = func() {}
	source = strings.TrimSpace(source)
	if !media.IsURL(source) {
		if !filepath.IsAbs(source) {
			return "", "", cleanup, fmt.Errorf("source must be an absolute path or an http(s) URL, got %q; find_media can locate the user's files", source)
		}
		return source, filepath.Base(source), cleanup, nil
	}
	tmp, name, err := media.Download(ctx, source, "")
	if err != nil {
		return "", "", cleanup, err
	}
	return tmp, name, func() { os.Remove(tmp) }, nil
}

// importInto copies a path or URL into the project and returns the
// project-relative path, using forward slashes as the page will.
func importInto(ctx context.Context, dir, source, dest string) (string, error) {
	src, name, cleanup, err := resolveSource(ctx, source)
	if err != nil {
		return "", err
	}
	defer cleanup()
	if dest == "" {
		// two sources with the same file name must not overwrite each other
		if dest, err = freeAssetPath(dir, name); err != nil {
			return "", err
		}
	}
	full, err := we.ImportAsset(dir, src, dest)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(dir, full)
	return filepath.ToSlash(rel), err
}

// freeAssetPath returns assets/<name>, or assets/<stem>-2<ext> and so on if
// that file already exists in the project.
func freeAssetPath(dir, name string) (string, error) {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; i < 1000; i++ {
		rel := "assets/" + name
		if i > 1 {
			rel = fmt.Sprintf("assets/%s-%d%s", stem, i, ext)
		}
		full, err := we.SafeJoin(dir, rel)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(full); os.IsNotExist(err) {
			return rel, nil
		}
	}
	return "", fmt.Errorf("too many assets named %s", name)
}

func addLibrary(dir, name string) (libraryInfo, error) {
	info, files, err := libraryFiles(name)
	if err != nil {
		return libraryInfo{}, err
	}
	if _, err := installFiles(dir, files); err != nil {
		return libraryInfo{}, err
	}
	return info, nil
}

// libraryFiles returns a library's description and its files keyed by their
// path in a project. Besides the npm libraries it knows Promptpaper's own
// effect engine, fx.
func libraryFiles(name string) (libraryInfo, map[string][]byte, error) {
	if strings.EqualFold(strings.TrimSpace(name), fx.Name) {
		files, err := fx.ProjectFiles()
		return fxInfo(), files, err
	}
	lib, err := libs.Get(name)
	if err != nil {
		list, lerr := libs.All()
		if lerr != nil {
			return libraryInfo{}, nil, err
		}
		names := []string{fx.Name}
		for _, l := range list {
			names = append(names, l.Name)
		}
		return libraryInfo{}, nil, fmt.Errorf("unknown library %q; available: %s", name, strings.Join(names, ", "))
	}
	files, err := lib.ProjectFiles()
	return toInfo(lib), files, err
}

func installFiles(dir string, files map[string][]byte) ([]string, error) {
	written := make([]string, 0, len(files))
	for rel := range files {
		written = append(written, rel)
	}
	sort.Strings(written) // stable output for the model and for tests
	for _, rel := range written {
		if _, err := we.WriteBytes(dir, rel, files[rel]); err != nil {
			return nil, err
		}
	}
	return written, nil
}

func toInfo(l *libs.Library) libraryInfo {
	return libraryInfo{Name: l.Name, Version: l.Version, License: l.License, Summary: l.Summary, Usage: l.Usage}
}
