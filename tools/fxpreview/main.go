// Command fxpreview builds an animated example into out/preview/<name> so
// it can be tried in a browser without Wallpaper Engine:
//
//	go run ./tools/fxpreview examples/rainy-road
//
// The example's example.json must have an "animate" section, written like
// the arguments of the animate_image tool with paths relative to the example.
// Serve the output folder over HTTP (for example `npx http-server out/preview/rainy-road`)
// and open index.html.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
)

type example struct {
	Title   string `json:"title"`
	Animate *struct {
		Image      string           `json:"image"`
		Focus      []float64        `json:"focus"`
		Crop       []float64        `json:"crop"`
		Background string           `json:"background"`
		Seed       int              `json:"seed"`
		Pixelated  bool             `json:"pixelated"`
		Effects    []map[string]any `json:"effects"`
		Layers     []map[string]any `json:"layers"`
	} `json:"animate"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/fxpreview examples/<name>")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "fxpreview:", err)
		os.Exit(1)
	}
}

func run(dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "example.json"))
	if err != nil {
		return err
	}
	var ex example
	if err := json.Unmarshal(data, &ex); err != nil {
		return fmt.Errorf("example.json: %w", err)
	}
	if ex.Animate == nil {
		return fmt.Errorf("%s has no animate section", dir)
	}
	a := ex.Animate
	out := filepath.Join("out", "preview", filepath.Base(filepath.Clean(dir)))
	if err := os.MkdirAll(filepath.Join(out, "assets"), 0o755); err != nil {
		return err
	}
	copyAsset := func(name string) (string, error) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", err
		}
		rel := "assets/" + filepath.Base(name)
		return rel, os.WriteFile(filepath.Join(out, filepath.FromSlash(rel)), b, 0o644)
	}

	cfg := fx.Config{Focus: a.Focus, Crop: a.Crop, Background: a.Background, Seed: a.Seed, Pixelated: a.Pixelated, Effects: a.Effects, Layers: a.Layers}
	if a.Image != "" {
		if cfg.Image, err = copyAsset(a.Image); err != nil {
			return err
		}
	}
	for i, l := range cfg.Layers {
		name, _ := l["image"].(string)
		if l["image"], err = copyAsset(name); err != nil {
			return fmt.Errorf("layers[%d]: %w", i, err)
		}
	}
	cat, err := fx.Load()
	if err != nil {
		return err
	}
	if err := cat.Normalize(&cfg); err != nil {
		return err
	}
	page, err := fx.HTML(ex.Title, cfg)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "index.html"), []byte(page), 0o644); err != nil {
		return err
	}
	files, err := fx.ProjectFiles()
	if err != nil {
		return err
	}
	for rel, b := range files {
		p := filepath.Join(out, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
	fmt.Println(out)
	return nil
}
