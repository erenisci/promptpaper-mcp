package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
	"github.com/erenisci/promptpaper-mcp/internal/media"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

type animateIn struct {
	Title       string           `json:"title" jsonschema:"short human readable title"`
	Description string           `json:"description,omitempty"`
	Image       string           `json:"image,omitempty" jsonschema:"the picture to animate: absolute path on this computer or http(s) URL; leave empty for effects on a plain background"`
	Focus       []float64        `json:"focus,omitempty" jsonschema:"[x, y] point of the picture that must stay in view when it is cropped to the screen, 0 to 1, default [0.5, 0.5]"`
	Crop        []float64        `json:"crop,omitempty" jsonschema:"[left, top, right, bottom] part of the picture to use, as fractions; cuts away scanned borders or frames"`
	Background  string           `json:"background,omitempty" jsonschema:"hex color behind the picture, default #0b0f12"`
	Effects     []map[string]any `json:"effects,omitempty" jsonschema:"effects, each an object with type and options; drawing order comes from each effect's z"`
	Layers      []map[string]any `json:"layers,omitempty" jsonschema:"pictures placed over the background, usually PNGs with transparency; image is a path or URL, the other options are in wallpaper_guide"`
	Seed        int              `json:"seed,omitempty" jsonschema:"random seed for particle placement, default 1"`
	Pixelated   bool             `json:"pixelated,omitempty" jsonschema:"true for pixel art: scale without smoothing so pixels stay crisp"`
}

type animateOut struct {
	Project    string               `json:"project" jsonschema:"project name to pass to other tools"`
	Path       string               `json:"path"`
	Image      string               `json:"image,omitempty"`
	Effects    []string             `json:"effects" jsonschema:"effect ids; each is also a toggle in Wallpaper Engine's settings"`
	Layers     []string             `json:"layers,omitempty"`
	Properties []we.PropertySummary `json:"properties"`
	Next       string               `json:"next"`
}

func registerFXTools(s *mcp.Server) {
	cat, err := fx.Load()
	if err != nil {
		panic(err) // the catalog is embedded; a broken one is a build error
	}
	mcp.AddTool(s, &mcp.Tool{
		Name: "animate_image",
		Description: `Bring a still picture to life: the user's photo or artwork (or a plain background) plus tested effects and moving layers, in one call. ` +
			`Prefer this to hand-written code whenever the user wants a picture animated ("make it snow on this", "add rain", "animate my artwork"). ` +
			`Effects: ` + strings.Join(cat.Names(), ", ") + `. Their options are in wallpaper_guide. ` +
			`Example: {"title": "Snowy Village", "image": "C:\\Users\\me\\Pictures\\village.jpg", "focus": [0.5, 0.4], ` +
			`"effects": [{"type": "snow", "amount": 1.5}, {"type": "fog", "area": [0, 0.6, 1, 1]}, {"type": "vignette"}]}. ` +
			`Layers are pictures on top, usually transparent PNGs, that can bob, float, sway or drift across the screen: ` +
			`{"image": "C:\\...\\cloud.png", "x": 0.3, "y": 0.2, "width": 0.4, "motion": "drift", "speed": 0.5}. ` +
			`Every effect also becomes a toggle and a strength slider in Wallpaper Engine's settings. Check the result with capture_wallpaper.`,
		Annotations: writes("Animate image", false, false, true),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in animateIn) (*mcp.CallToolResult, animateOut, error) {
		return animateImage(ctx, cat, in)
	})
}

func animateImage(ctx context.Context, cat *fx.Catalog, in animateIn) (*mcp.CallToolResult, animateOut, error) {
	if in.Image == "" && len(in.Effects) == 0 && len(in.Layers) == 0 {
		return nil, animateOut{}, fmt.Errorf("give an image, effects or layers; to write your own page use create_web_wallpaper")
	}

	// Validate everything before touching the disk. Layer images are
	// checked by name now and replaced by their project paths after import.
	cfg := fx.Config{Focus: in.Focus, Crop: in.Crop, Background: in.Background, Seed: in.Seed, Pixelated: in.Pixelated, Effects: in.Effects}
	sources := make([]string, len(in.Layers))
	for i, l := range in.Layers {
		src, _ := l["image"].(string)
		if strings.TrimSpace(src) == "" {
			return nil, animateOut{}, fmt.Errorf("layers[%d]: image is required (absolute path or URL)", i)
		}
		sources[i] = src
		copied := map[string]any{}
		for k, v := range l {
			copied[k] = v
		}
		cfg.Layers = append(cfg.Layers, copied)
	}
	if err := cat.Normalize(&cfg); err != nil {
		return nil, animateOut{}, err
	}
	inst, err := install()
	if err != nil {
		return nil, animateOut{}, err
	}

	dir, err := we.CreateWeb(inst.MyProjects, in.Title, in.Description, "<!DOCTYPE html><html><body></body></html>")
	if err != nil {
		return nil, animateOut{}, err
	}
	fail := func(err error) (*mcp.CallToolResult, animateOut, error) {
		os.RemoveAll(dir) // a half-built project is worse than none
		return nil, animateOut{}, err
	}
	out := animateOut{Project: baseName(dir), Path: dir}

	if in.Image != "" {
		rel, err := importImage(ctx, dir, in.Image)
		if err != nil {
			return fail(fmt.Errorf("image: %w", err))
		}
		cfg.Image, out.Image = rel, rel
	}
	for i, src := range sources {
		rel, err := importImage(ctx, dir, src)
		if err != nil {
			return fail(fmt.Errorf("layers[%d]: %w", i, err))
		}
		cfg.Layers[i]["image"] = rel
		out.Layers = append(out.Layers, rel)
	}

	files, err := fx.ProjectFiles()
	if err != nil {
		return fail(err)
	}
	if _, err := installFiles(dir, files); err != nil {
		return fail(err)
	}
	page, err := fx.HTML(in.Title, cfg)
	if err != nil {
		return fail(err)
	}
	if _, err := we.WriteFile(dir, "index.html", page); err != nil {
		return fail(err)
	}
	props, err := we.UpdateProject(dir, we.ProjectUpdate{Properties: cat.Properties(cfg)})
	if err != nil {
		return fail(err)
	}
	for _, e := range cfg.Effects {
		out.Effects = append(out.Effects, fmt.Sprint(e["id"]))
	}
	out.Properties = props
	out.Next = "Call capture_wallpaper to check the result. To adjust effects later, edit the configuration in index.html with " +
		"write_wallpaper_file (it is plain JSON passed to PromptpaperFX.start)."
	return nil, out, nil
}

// importImage copies a picture into assets/ and makes sure it is an image.
func importImage(ctx context.Context, dir, source string) (string, error) {
	rel, err := importInto(ctx, dir, source, "")
	if err != nil {
		return "", err
	}
	info, err := media.Inspect(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		return "", err
	}
	if info.Kind != media.KindImage {
		return "", fmt.Errorf("%s is a %s, not an image", filepath.Base(source), info.Kind)
	}
	return rel, nil
}

func fxInfo() libraryInfo {
	return libraryInfo{
		Name:    fx.Name,
		Version: "1",
		License: "MIT (part of Promptpaper)",
		Summary: "Promptpaper's effect engine: snow, rain, petals, leaves, fireflies, embers, dust, stars, fog, light rays, water ripples, slow zoom, mouse parallax, color grade, vignette and moving picture layers. animate_image uses it.",
		Usage:   `<script src="lib/promptpaper-fx/fx.js"></script> then <script>PromptpaperFX.start({image: "assets/x.jpg", effects: [{type: "snow"}], layers: []});</script>. Options: wallpaper_guide effects.`,
	}
}
