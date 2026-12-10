package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
)

func TestKeepSettings(t *testing.T) {
	prev := fx.Config{Image: "assets/castle.png", Focus: []float64{0.3, 0.6}, Crop: []float64{0, 0.1, 1, 0.9},
		Background: "#101020", Seed: 7, Pixelated: true}

	// adjusting effects keeps everything about the picture
	in := animateIn{Project: "p"}
	keepSettings(&in, prev)
	if in.Image != prev.Image || !reflect.DeepEqual(in.Crop, prev.Crop) || !reflect.DeepEqual(in.Focus, prev.Focus) ||
		in.Pixelated == nil || !*in.Pixelated || in.Background != prev.Background || in.Seed != prev.Seed {
		t.Fatalf("omitted settings not kept: %+v", in)
	}

	// the same picture by its project path, with explicit values that win
	off := false
	in = animateIn{Image: "assets/castle.png", Crop: []float64{0, 0, 1, 1}, Pixelated: &off, Seed: 3}
	keepSettings(&in, prev)
	if in.Crop[1] != 0 || *in.Pixelated || in.Seed != 3 || !reflect.DeepEqual(in.Focus, prev.Focus) {
		t.Fatalf("given settings overridden: %+v", in)
	}

	// a new picture does not inherit the old one's crop, focus or pixel mode
	in = animateIn{Image: `C:\pictures\new.jpg`}
	keepSettings(&in, prev)
	if in.Crop != nil || in.Focus != nil || in.Pixelated != nil || in.Background != prev.Background {
		t.Fatalf("new picture inherited picture settings: %+v", in)
	}
}

func TestBackupRestores(t *testing.T) {
	dir := t.TempDir()
	page := filepath.Join(dir, "index.html")
	if err := os.WriteFile(page, []byte("old page"), 0o644); err != nil {
		t.Fatal(err)
	}
	restore := backup(dir, "index.html", "missing.json")
	if err := os.WriteFile(page, []byte("half written"), 0o644); err != nil {
		t.Fatal(err)
	}
	restore()
	if got, _ := os.ReadFile(page); string(got) != "old page" {
		t.Fatalf("index.html = %q, want the old page", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("restore created a file that did not exist")
	}
}
