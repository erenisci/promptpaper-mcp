package fx

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/erenisci/promptpaper-mcp/internal/we"
)

func catalog(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Every effect in the catalog must exist in the engine and every default
// must pass its own validation, or the model gets effects that do nothing.
func TestCatalogMatchesEngine(t *testing.T) {
	c := catalog(t)
	js := string(engine)
	defined := map[string]bool{}
	for _, m := range regexp.MustCompile(`EFFECTS\.([a-z_]+) =`).FindAllStringSubmatch(js, -1) {
		defined[m[1]] = true
	}
	for name, e := range c.Effects {
		if !defined[name] {
			t.Errorf("effect %q is in catalog.json but not in fx.js", name)
		}
		if e.Title == "" || e.Summary == "" {
			t.Errorf("effect %q needs a title and a summary", name)
		}
		for opt, o := range e.Options {
			if _, err := check(opt, o, roundTrip(t, o.Default)); err != nil {
				t.Errorf("%s.%s default: %v", name, opt, err)
			}
		}
	}
	for name := range defined {
		if _, ok := c.Effects[name]; !ok {
			t.Errorf("effect %q is in fx.js but not in catalog.json", name)
		}
	}
	for opt, o := range c.Layer.Options {
		if _, err := check(opt, o, roundTrip(t, o.Default)); err != nil {
			t.Errorf("layer.%s default: %v", opt, err)
		}
	}
}

// roundTrip turns a value into what it looks like after JSON decoding.
func roundTrip(t *testing.T, v any) any {
	data, _ := json.Marshal(v)
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestNormalizeFillsDefaultsAndIDs(t *testing.T) {
	c := catalog(t)
	cfg := Config{
		Image: "assets/a.jpg",
		Effects: []Spec{
			{"type": "snow", "amount": 2.0},
			{"type": "snow", "area": []any{0.0, 0.0, 0.5, 1.0}},
			{"type": "vignette"},
		},
		Layers: []Spec{{"image": "assets/cloud.png", "motion": "drift"}},
	}
	if err := c.Normalize(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Effects[0]["id"] != "snow" || cfg.Effects[1]["id"] != "snow_2" || cfg.Effects[2]["id"] != "vignette" {
		t.Fatalf("ids = %v %v %v", cfg.Effects[0]["id"], cfg.Effects[1]["id"], cfg.Effects[2]["id"])
	}
	if cfg.Effects[0]["amount"] != 2.0 || cfg.Effects[1]["amount"] != 1.0 || cfg.Effects[0]["wind"] != 0.2 {
		t.Fatalf("defaults not filled: %v", cfg.Effects[0])
	}
	if cfg.Layers[0]["id"] != "layer_1" || cfg.Layers[0]["width"] != 0.3 || cfg.Layers[0]["motion"] != "drift" {
		t.Fatalf("layer = %v", cfg.Layers[0])
	}
	if cfg.Focus[0] != 0.5 || cfg.Background == "" || cfg.Seed != 1 {
		t.Fatalf("config defaults = %+v", cfg)
	}
}

func TestNormalizeRejects(t *testing.T) {
	c := catalog(t)
	cases := map[string]struct {
		cfg  Config
		want string
	}{
		"unknown effect":  {Config{Effects: []Spec{{"type": "lava"}}}, "available: "},
		"unknown option":  {Config{Effects: []Spec{{"type": "snow", "density": 2.0}}}, "options: amount"},
		"out of range":    {Config{Effects: []Spec{{"type": "snow", "amount": 9.0}}}, "from 0 to 4"},
		"not a number":    {Config{Effects: []Spec{{"type": "rain", "angle": "steep"}}}, "must be a number"},
		"bad color":       {Config{Effects: []Spec{{"type": "fog", "color": "grey"}}}, "hex color"},
		"bad area":        {Config{Effects: []Spec{{"type": "stars", "area": []any{0.0, 0.5, 1.0, 0.2}}}}, "top < bottom"},
		"short area":      {Config{Effects: []Spec{{"type": "stars", "area": []any{0.0, 0.5}}}}, "[left, top, right, bottom]"},
		"bad z":           {Config{Effects: []Spec{{"type": "snow", "z": 500.0}}}, "z must be"},
		"layer no image":  {Config{Layers: []Spec{{"x": 0.2}}}, "image is required"},
		"layer motion":    {Config{Layers: []Spec{{"image": "a.png", "motion": "spin"}}}, "one of none"},
		"bad focus":       {Config{Focus: []float64{2, 0.5}}, "focus"},
		"bad background":  {Config{Background: "black"}, "background"},
		"bad crop":        {Config{Crop: []float64{0.5, 0, 0.2, 1}}, "crop"},
		"layer bool flip": {Config{Layers: []Spec{{"image": "a.png", "flip": "yes"}}}, "true or false"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := c.Normalize(&tc.cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to mention %q", err, tc.want)
			}
		})
	}
}

// An option may have only one bound; the message must not dereference the other.
func TestBounds(t *testing.T) {
	lo, hi := 0.0, 4.0
	for _, tc := range []struct {
		min, max *float64
		value    float64
		want     string
	}{
		{&lo, &hi, 9, "from 0 to 4"},
		{&lo, nil, -1, "at least 0"},
		{nil, &hi, 9, "at most 4"},
	} {
		_, err := check("x", Option{Type: "number", Min: tc.min, Max: tc.max}, tc.value)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("err = %v, want %q", err, tc.want)
		}
	}
}

func TestHTMLAndFiles(t *testing.T) {
	c := catalog(t)
	cfg := Config{Image: "assets/a.jpg", Effects: []Spec{{"type": "rain"}}}
	if err := c.Normalize(&cfg); err != nil {
		t.Fatal(err)
	}
	page, err := HTML("Rain </title><script>", cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`<script src="lib/promptpaper-fx/fx.js">`, `"type": "rain"`, `"image": "assets/a.jpg"`, "Rain &lt;/title&gt;"} {
		if !strings.Contains(page, s) {
			t.Errorf("page is missing %s", s)
		}
	}
	files, err := ProjectFiles()
	if err != nil {
		t.Fatal(err)
	}
	js := string(files[ScriptPath])
	if !strings.HasPrefix(js, "// Promptpaper FX") || !strings.Contains(js, "window.PromptpaperFXCatalog = {") || !strings.Contains(js, "window.PromptpaperFX =") {
		t.Fatal("engine file is not catalog + engine")
	}
}

// The generated settings must pass the same validation as update_project and
// use the names the engine listens for.
func TestPropertiesAreValid(t *testing.T) {
	c := catalog(t)
	cfg := Config{Effects: []Spec{{"type": "snow"}, {"type": "snow"}, {"type": "drift"}}}
	if err := c.Normalize(&cfg); err != nil {
		t.Fatal(err)
	}
	props := c.Properties(cfg)
	for _, name := range []string{"speed", "snow", "snow_amount", "snow_2", "snow_2_amount", "drift"} {
		if _, ok := props[name]; !ok {
			t.Errorf("missing property %s", name)
		}
	}
	if _, ok := props["drift_amount"]; ok {
		t.Error("drift has no amount and must not get a slider")
	}
	dir, err := we.CreateWeb(t.TempDir(), "Props", "", "<html></html>")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := we.UpdateProject(dir, we.ProjectUpdate{Properties: props}); err != nil {
		t.Fatalf("update_project rejects the generated properties: %v", err)
	}
	if !strings.Contains(string(engine), "f.id + '_amount'") {
		t.Fatal("engine no longer listens for <id>_amount")
	}
}

func TestDescribe(t *testing.T) {
	g := catalog(t).Describe()
	if len(g.Effects) < 10 || g.Effects["snow"].Options["amount"] == "" || g.Layer.Options["motion"] == "" {
		t.Fatalf("guide = %+v", g)
	}
}
