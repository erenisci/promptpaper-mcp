package main

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
	"github.com/erenisci/promptpaper-mcp/internal/we"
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
	assets := filepath.Join(dir, "assets")
	os.MkdirAll(assets, 0o755)
	os.WriteFile(filepath.Join(assets, "photo.jpg"), []byte("x"), 0o644)
	restore := backup(dir, "index.html", "missing.json")
	if err := os.WriteFile(page, []byte("half written"), 0o644); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(assets, "song.mp3"), []byte("x"), 0o644)
	restore()
	if _, err := os.Stat(filepath.Join(assets, "song.mp3")); err == nil {
		t.Error("a file imported by the failed rebuild stayed in assets")
	}
	if _, err := os.Stat(filepath.Join(assets, "photo.jpg")); err != nil {
		t.Error("restore removed a file that was there before")
	}
	if got, _ := os.ReadFile(page); string(got) != "old page" {
		t.Fatalf("index.html = %q, want the old page", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("restore created a file that did not exist")
	}
}

func TestDropUnused(t *testing.T) {
	dir := t.TempDir()
	assets := filepath.Join(dir, "assets")
	os.MkdirAll(assets, 0o755)
	for _, n := range []string{"source.jpg", "source-2.jpg", "rain.mp3", "mine.png"} {
		os.WriteFile(filepath.Join(assets, n), []byte("x"), 0o644)
	}
	os.WriteFile(filepath.Join(dir, "preview.jpg"), []byte("x"), 0o644)
	// the picture was imported again; the sound stays; files the old page
	// did not use and files outside assets/ are left alone
	dropUnused(dir, []string{"assets/source.jpg", "assets/rain.mp3", "preview.jpg", "assets/../preview.jpg"},
		[]string{"assets/source-2.jpg", "assets/rain.mp3"})
	for n, want := range map[string]bool{"assets/source.jpg": false, "assets/source-2.jpg": true, "assets/rain.mp3": true, "assets/mine.png": true, "preview.jpg": true} {
		if _, err := os.Stat(filepath.Join(dir, n)); (err == nil) != want {
			t.Errorf("%s: exists %v, want %v", n, err == nil, want)
		}
	}
	// the same file named with other capitals is still in use
	dropUnused(dir, []string{"assets/source-2.jpg"}, []string{"Assets/Source-2.jpg"})
	if _, err := os.Stat(filepath.Join(assets, "source-2.jpg")); err != nil {
		t.Errorf("a picture still in use was removed: %v", err)
	}
}

func TestPicturePreview(t *testing.T) {
	dir, err := we.CreateWeb(t.TempDir(), "Thumb", "", "<html></html>")
	if err != nil {
		t.Fatal(err)
	}
	// a tall picture, red on top and blue below: the focus picks the part
	pic := image.NewRGBA(image.Rect(0, 0, 400, 800))
	for y := 0; y < 800; y++ {
		for x := 0; x < 400; x++ {
			c := color.RGBA{220, 30, 30, 255}
			if y >= 400 {
				c = color.RGBA{30, 30, 220, 255}
			}
			pic.Set(x, y, c)
		}
	}
	os.MkdirAll(filepath.Join(dir, "assets"), 0o755)
	f, _ := os.Create(filepath.Join(dir, "assets", "pic.png"))
	png.Encode(f, pic)
	f.Close()

	if err := picturePreview(dir, fx.Config{Image: "assets/pic.png", Focus: []float64{0.5, 0.9}}); err != nil {
		t.Fatal(err)
	}
	r, err := os.Open(filepath.Join(dir, "preview.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	thumb, err := jpeg.Decode(r)
	if err != nil {
		t.Fatal(err)
	}
	if b := thumb.Bounds(); b.Dx() != 1024 || b.Dy() != 576 {
		t.Fatalf("thumbnail %v, want 1024x576", b)
	}
	if cr, _, cb, _ := thumb.At(512, 288).RGBA(); cb < cr {
		t.Fatal("focus 0.9 should show the blue bottom of the picture")
	}
	data, _ := os.ReadFile(filepath.Join(dir, "project.json"))
	if !strings.Contains(string(data), `"preview": "preview.jpg"`) && !strings.Contains(string(data), `"preview":"preview.jpg"`) {
		t.Fatalf("project.json does not point at the thumbnail: %s", data)
	}
}
