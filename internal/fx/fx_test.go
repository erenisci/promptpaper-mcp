package fx

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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
	// picture effects are drawn by WebGL; their slots must match "max"
	slots := regexp.MustCompile(`var PICTURE_SLOTS = \{([^}]*)\}`).FindStringSubmatch(js)
	if slots == nil {
		t.Fatal("fx.js has no PICTURE_SLOTS")
	}
	slot := map[string]int{"drift": 1, "parallax": 1}
	for _, m := range regexp.MustCompile(`([a-z_]+): (\d+)`).FindAllStringSubmatch(slots[1], -1) {
		n, _ := strconv.Atoi(m[2])
		slot[m[1]] = n
		defined[m[1]] = true
	}
	defined["drift"], defined["parallax"] = true, true
	// living motion is drawn by live.js, with slots of its own
	live := regexp.MustCompile(`var LIVE = \{([^}]*)\}`).FindStringSubmatch(string(living))
	if live == nil {
		t.Fatal("live.js has no LIVE")
	}
	for _, m := range regexp.MustCompile(`([a-z_]+): (\d+)`).FindAllStringSubmatch(live[1], -1) {
		slot[m[1]], _ = strconv.Atoi(m[2])
		defined[m[1]] = true
	}
	for name, e := range c.Effects {
		if !defined[name] {
			t.Errorf("effect %q is in catalog.json but not in the engine", name)
		}
		if n, ok := slot[name]; ok && e.Max != n {
			t.Errorf("effect %q: catalog max %d, engine has %d slots", name, e.Max, n)
		}
		if e.Title == "" || e.Summary == "" {
			t.Errorf("effect %q needs a title and a summary", name)
		}
		for opt, o := range e.Options {
			if _, err := check(opt, o, roundTrip(t, o.Default)); err != nil {
				t.Errorf("%s.%s default: %v", name, opt, err)
			}
		}
		for _, u := range e.User {
			if o, ok := e.Options[u]; !ok || o.Type != "bool" || o.Label == "" {
				t.Errorf("effect %q: user setting %q must be a bool option with a label", name, u)
			}
		}
	}
	for name := range defined {
		if _, ok := c.Effects[name]; !ok {
			t.Errorf("effect %q is in the engine but not in catalog.json", name)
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
		"sound no file":   {Config{Effects: []Spec{{"type": "sound", "kind": "file"}}}, "needs file"},
		"bad sound kind":  {Config{Effects: []Spec{{"type": "sound", "kind": "jungle"}}}, "one of"},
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
	cfg := Config{Effects: []Spec{{"type": "snow"}, {"type": "snow"}, {"type": "drift"}, {"type": "clock", "seconds": true}}}
	if err := c.Normalize(&cfg); err != nil {
		t.Fatal(err)
	}
	props := c.Properties(cfg)
	for _, name := range []string{"speed", "snow", "snow_amount", "snow_2", "snow_2_amount", "drift", "clock", "clock_date", "clock_seconds", "clock_twelve_hour"} {
		if _, ok := props[name]; !ok {
			t.Errorf("missing property %s", name)
		}
	}
	if _, ok := props["drift_amount"]; !ok {
		t.Error("drift has an amount and needs a slider")
	}
	dir, err := we.CreateWeb(t.TempDir(), "Props", "", "<html></html>")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := we.UpdateProject(dir, we.ProjectUpdate{Properties: props}); err != nil {
		t.Fatalf("update_project rejects the generated properties: %v", err)
	}
	if !strings.Contains(string(engine), "f.id + '_amount'") || !strings.Contains(string(engine), "f.id + '_' + name") {
		t.Fatal("engine no longer listens for <id>_amount and <id>_<user setting>")
	}
	var sec, twelve map[string]any
	json.Unmarshal(props["clock_seconds"], &sec)
	json.Unmarshal(props["clock_twelve_hour"], &twelve)
	if sec["value"] != true || twelve["value"] != false || sec["text"] != "Clock: seconds" {
		t.Errorf("clock switches: %v %v", sec, twelve)
	}
}

func TestDescribe(t *testing.T) {
	g := catalog(t).Describe()
	if len(g.Effects) < 10 || g.Effects["snow"].Options["amount"] == "" || g.Layer.Options["motion"] == "" {
		t.Fatalf("guide = %+v", g)
	}
}

func TestAreasAndPoints(t *testing.T) {
	c := catalog(t)
	ok := []Spec{
		{"type": "flow", "area": []any{0.1, 0.2, 0.5, 0.6}},
		{"type": "flow", "area": []any{[]any{0.1, 0.1}, []any{0.4, 0.1}, []any{0.3, 0.5}}},
		{"type": "flow", "area": []any{[]any{[]any{0.0, 0.0}, []any{0.2, 0.0}, []any{0.1, 0.3}}, []any{[]any{0.5, 0.5}, []any{0.9, 0.5}, []any{0.7, 1.2}}}},
		{"type": "lights", "points": []any{[]any{0.2, 0.3}, []any{0.5, 0.6, 2.0}}},
	}
	for _, spec := range ok {
		cfg := Config{Effects: []Spec{spec}}
		if err := c.Normalize(&cfg); err != nil {
			t.Errorf("%v: %v", spec, err)
		}
	}
	bad := map[string]Spec{
		"two points":     {"type": "flow", "area": []any{[]any{0.1, 0.1}, []any{0.4, 0.1}}},
		"far outside":    {"type": "sway", "area": []any{[]any{0.1, 0.1}, []any{4.0, 0.1}, []any{0.3, 0.5}}},
		"rect inverted":  {"type": "water", "area": []any{0.5, 0.2, 0.1, 0.6}},
		"not a point":    {"type": "lights", "points": []any{0.2, 0.3}},
		"point size":     {"type": "lights", "points": []any{[]any{0.2, 0.3, 99.0}}},
		"mixed polygons": {"type": "flow", "area": []any{[]any{[]any{0.0, 0.0}, []any{0.2, 0.0}, []any{0.1, 0.3}}, 0.5}},
	}
	for name, spec := range bad {
		cfg := Config{Effects: []Spec{spec}}
		if err := c.Normalize(&cfg); err == nil {
			t.Errorf("%s: accepted %v", name, spec)
		}
	}
	two := Config{Effects: []Spec{{"type": "water"}, {"type": "water"}}}
	if err := c.Normalize(&two); err == nil || !strings.Contains(err.Error(), "at most 1 water") {
		t.Errorf("two water effects: %v", err)
	}
}

func TestReadConfig(t *testing.T) {
	c := catalog(t)
	cfg := Config{Image: "assets/a.jpg", Effects: []Spec{{"type": "water"}, {"type": "lights"}}}
	if err := c.Normalize(&cfg); err != nil {
		t.Fatal(err)
	}
	// defaults come out in the same Go types as given values
	if _, ok := cfg.Effects[0]["area"].([]float64); !ok {
		t.Errorf("default area is %T", cfg.Effects[0]["area"])
	}
	page, err := HTML("A", cfg)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	os.WriteFile(path, []byte(page), 0o644)
	back, err := ReadConfig(path)
	if err != nil || back.Image != "assets/a.jpg" || len(back.Effects) != 2 {
		t.Fatalf("ReadConfig = %+v, %v", back, err)
	}
	// a hand-written page that also uses the engine is not ours
	os.WriteFile(path, []byte(`<script>PromptpaperFX.start({"image": "x.jpg"});</script>`), 0o644)
	if _, err := ReadConfig(path); err == nil {
		t.Error("hand-written page accepted")
	}
}

func TestFiles(t *testing.T) {
	c := catalog(t)
	cfg := Config{Effects: []Spec{
		{"type": "sound", "kind": "rain", "file": "C:/x.mp3"}, // made sound: file dropped
		{"type": "snow"},
		{"type": "sound", "kind": "file", "file": " C:/music/brook.ogg "},
	}}
	if err := c.Normalize(&cfg); err != nil {
		t.Fatal(err)
	}
	got := c.Files(cfg)
	if len(got) != 1 || got[0] != (FileOption{2, "file"}) {
		t.Fatalf("Files = %v, want only the second sound's file", got)
	}
	if f := cfg.Effects[2]["file"]; f != "C:/music/brook.ogg" {
		t.Fatalf("file = %q, want it trimmed", f)
	}
}

func TestUsesAudio(t *testing.T) {
	c := catalog(t)
	for _, tc := range []struct {
		effects []Spec
		want    bool
	}{
		{[]Spec{{"type": "snow"}}, false},
		{[]Spec{{"type": "bloom", "audio": 0.0}}, false},
		{[]Spec{{"type": "bloom", "audio": 1.0}}, true},
		{[]Spec{{"type": "visualizer"}}, true},
	} {
		if got := c.UsesAudio(Config{Effects: tc.effects}); got != tc.want {
			t.Errorf("UsesAudio(%v) = %v, want %v", tc.effects, got, tc.want)
		}
	}
}

// Living things follow the tempo of their surroundings: birds that race
// over a slow lake look pasted on.
func TestPaceOf(t *testing.T) {
	still := PaceOf([]Spec{{"type": "water", "speed": 0.5}, {"type": "fog", "speed": 0.6}})
	plain := PaceOf(nil)
	dance := PaceOf([]Spec{{"type": "visualizer"}, {"type": "turn", "style": "nod"}, {"type": "rain", "speed": 1.5, "amount": 2.0}})
	if !(still < 0.85 && plain == 1 && dance > 1.15) {
		t.Errorf("still water %v, nothing %v, music and rain %v", still, plain, dance)
	}
	for _, e := range [][]Spec{{{"type": "water", "speed": 0.0}}, {{"type": "flow", "speed": 9.0}, {"type": "visualizer"}}} {
		if p := PaceOf(e); p < MinPace || p > MaxPace {
			t.Errorf("%v gives %v", e, p)
		}
	}
	cfg := Config{Pace: 3}
	if err := catalog(t).Normalize(&cfg); err == nil {
		t.Error("a pace of 3 must fail")
	}
}

// Effects that need a place say so instead of moving something at random.
func TestLivingEffectsNeedPlaces(t *testing.T) {
	c := catalog(t)
	eye := []any{[]any{0.4, 0.2}, []any{0.45, 0.19}, []any{0.5, 0.2}, []any{0.45, 0.22}}
	for _, tc := range []struct {
		spec Spec
		ok   bool
	}{
		{Spec{"type": "blink"}, false},
		{Spec{"type": "blink", "eyes": []any{eye}}, true},
		{Spec{"type": "muzzle"}, false},
		{Spec{"type": "muzzle", "jaw": []any{0.4, 0.4, 0.5, 0.5}}, true},
		{Spec{"type": "strands", "line": []any{[]any{0.5, 0.5}}}, false},
		{Spec{"type": "breathe", "rise": []any{}}, true},
	} {
		cfg := Config{Effects: []Spec{tc.spec}}
		if err := c.Normalize(&cfg); (err == nil) != tc.ok {
			t.Errorf("%v: %v", tc.spec, err)
		}
	}
}

// A person breathes by a weight map alone. An empty area must stay empty then,
// not turn into the usual one, which would bend the picture a second time.
func TestBreatheByMapKeepsItsAreaEmpty(t *testing.T) {
	for _, area := range []any{[]any{}, nil} {
		spec := Spec{"type": "breathe", "map": 1.0, "lift": 0.01}
		if area != nil {
			spec["area"] = area
		}
		cfg := Config{Maps: []string{"map.png"}, Effects: []Spec{spec}}
		if err := catalog(t).Normalize(&cfg); err != nil {
			t.Fatal(err)
		}
		if got := cfg.Effects[0]; !emptyArea(got["area"]) || got["map"] != 1.0 && got["map"] != 1 {
			t.Errorf("area %v became %v", area, got)
		}
	}
}
