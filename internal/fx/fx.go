// Package fx is Promptpaper's effect engine for animating still pictures.
// Picture effects move the picture's own pixels with WebGL (flowing clouds
// and waterfalls, swaying trees, water with reflections, stars, lights,
// light rays, aurora, cloud shadows, heat haze, lightning, bloom); overlay
// effects draw on top (snow, rain, petals, leaves, fireflies, embers, dust,
// fog, tint, vignette), and picture layers move over it all.
//
// The living motion (breathing, blinking, hair, wings, smoke, depth) is in
// live.js and bends the picture on a grid before those effects.
//
// The engine is two JavaScript files that run inside the wallpaper as one.
// catalog.json describes every effect and its options; this package validates
// requests against it, fills in defaults, writes the page and derives the
// settings Wallpaper Engine shows in its panel. The same catalog is prepended
// to fx.js in the project, so Go and JavaScript always agree on defaults.
package fx

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"maps"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed fx.js
var engine []byte

//go:embed live.js
var living []byte

//go:embed catalog.json
var catalogJSON []byte

// Name is the library name used by add_library and create_web_wallpaper.
const Name = "fx"

// ScriptPath is where the engine lives inside a project.
const ScriptPath = "lib/promptpaper-fx/fx.js"

// Option describes one setting of an effect or layer.
type Option struct {
	Type    string   `json:"type"` // number, color, area, points, bool, choice
	Default any      `json:"default"`
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	Choices []string `json:"choices,omitempty"`
	Help    string   `json:"help,omitempty"`
	Label   string   `json:"label,omitempty"` // the switch's name in Wallpaper Engine, for options in Effect.User; for amount, the slider's ("volume")
}

// Effect describes one effect.
type Effect struct {
	Title   string  `json:"title"`
	Summary string  `json:"summary"`
	Z       float64 `json:"z"`
	Max     int     `json:"max,omitempty"`   // how many one wallpaper may have; 0 = any
	Audio   bool    `json:"audio,omitempty"` // needs Wallpaper Engine's audio data
	// Off makes the effect's switch start off: the user turns it on.
	Off bool `json:"off,omitempty"`
	// User lists bool options the user can switch in Wallpaper Engine's
	// settings, as <id>_<option> (clock_date).
	User    []string          `json:"user,omitempty"`
	Options map[string]Option `json:"options"`
}

// Catalog is the parsed catalog.json.
type Catalog struct {
	Effects map[string]Effect `json:"effects"`
	Layer   struct {
		Summary string            `json:"summary"`
		Options map[string]Option `json:"options"`
	} `json:"layer"`
}

var (
	loadOnce sync.Once
	loaded   *Catalog
	loadErr  error
)

// Load parses the embedded catalog once.
func Load() (*Catalog, error) {
	loadOnce.Do(func() {
		var c Catalog
		if err := json.Unmarshal(catalogJSON, &c); err != nil {
			loadErr = fmt.Errorf("fx catalog: %w", err)
			return
		}
		loaded = &c
	})
	return loaded, loadErr
}

// Names returns the effect names in alphabetical order.
func (c *Catalog) Names() []string {
	names := make([]string, 0, len(c.Effects))
	for n := range c.Effects {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Spec is one effect or layer as JSON: {"type": "snow", "amount": 2}.
type Spec = map[string]any

// Config is everything the page needs. It is written into index.html as
// readable JSON, so it can also be edited by hand later.
type Config struct {
	Image      string    `json:"image,omitempty"`
	Focus      []float64 `json:"focus"`
	Crop       []float64 `json:"crop,omitempty"`
	Background string    `json:"background"`
	Seed       int       `json:"seed"`
	Pixelated  bool      `json:"pixelated,omitempty"`
	// Pace is the tempo everything alive in the picture shares: 0.7 a still
	// lake, 1 normal, 1.4 a dance floor. 0 lets Normalize work it out from
	// the other effects.
	Pace float64 `json:"pace,omitempty"`
	// Cutouts are the things cut out of the picture (masks in picture
	// space), Plate the picture with the places behind them filled in, and
	// Depth its depth map. The server makes them; see internal/vision.
	Cutouts []Cutout `json:"cutouts,omitempty"`
	// Lids are painted closed lids, one per measured eye.
	Lids  []Lid  `json:"lids,omitempty"`
	Plate string `json:"plate,omitempty"`
	// Maps are weight maps: how much every place takes part in a motion. An
	// effect names its own by number, from 1, in its option map.
	Maps  []string `json:"maps,omitempty"`
	Depth string   `json:"depth,omitempty"`
	// Study is the analysis the cut-outs come from, kept for rebuilds.
	Study   string `json:"study,omitempty"`
	Effects []Spec `json:"effects"`
	Layers  []Spec `json:"layers"`
}

// Cutout is one thing cut out of the picture.
type Cutout struct {
	Mask string `json:"mask"`
}

// Lid is the closed lid of one eye: a picture with the skin on its left half
// and a mask of the eye on its right half, the place it covers and its lashes.
type Lid struct {
	Image string    `json:"image"`
	Box   []float64 `json:"box"`
	Lash  string    `json:"lash"`  // color of the lashes
	Thick float64   `json:"thick"` // of the lash line, against the eye's width
	// Parts tells that the blue of the mask shows the eye without its lashes;
	// before v1.2 the mask was grey.
	Parts bool `json:"parts,omitempty"`
	// Steps, if not 0, is how many pictures of the closing eye the image
	// holds, side by side from open to shut, with the mask at the end.
	Steps int `json:"steps,omitempty"`
}

// Limits of the pace.
const (
	MinPace = 0.6
	MaxPace = 1.5
)

// MinCrop is the smallest part of a picture, as a fraction of each side,
// that a crop may keep.
const MinCrop = 0.05

// CheckRect checks an optional rectangle of a picture ([left, top, right,
// bottom] fractions; empty for none) that keeps at least minSpan of each side.
func CheckRect(name string, r []float64, minSpan float64) error {
	if len(r) == 0 {
		return nil
	}
	if len(r) != 4 || !in01(r[0]) || !in01(r[1]) || !in01(r[2]) || !in01(r[3]) || r[2]-r[0] < minSpan || r[3]-r[1] < minSpan {
		return fmt.Errorf("%s must be [left, top, right, bottom] as fractions of the picture from 0 to 1, with left < right and top < bottom, keeping at least %g of each side; got %v", name, minSpan, r)
	}
	return nil
}

// Normalize validates every effect and layer, fills in defaults and gives
// each effect a unique id (snow, snow_2, ...) used for its settings.
func (c *Catalog) Normalize(cfg *Config) error {
	if len(cfg.Focus) == 0 {
		cfg.Focus = []float64{0.5, 0.5}
	}
	if len(cfg.Focus) != 2 || !in01(cfg.Focus[0]) || !in01(cfg.Focus[1]) {
		return fmt.Errorf("focus must be [x, y] with values from 0 to 1, got %v", cfg.Focus)
	}
	if err := CheckRect("crop", cfg.Crop, MinCrop); err != nil {
		return err
	}
	if cfg.Background == "" {
		cfg.Background = "#0b0f12"
	} else if !colorRe.MatchString(cfg.Background) {
		return fmt.Errorf("background must be a hex color like #101820, got %q", cfg.Background)
	}
	if cfg.Seed == 0 {
		cfg.Seed = 1
	}
	used := map[string]int{}
	points := 0
	for i, spec := range cfg.Effects {
		out, err := c.effect(spec, used)
		if err != nil {
			return fmt.Errorf("effects[%d]: %w", i, err)
		}
		typ := out["type"].(string)
		if max := c.Effects[typ].Max; max > 0 && used[typ] > max {
			hint := "give one effect several areas instead (a list of polygons, or of names from the analysis)"
			if _, ok := c.Effects[typ].Options["points"]; ok {
				hint = "give one effect more points instead"
			} else if _, ok := c.Effects[typ].Options["area"]; !ok {
				hint = "remove the extra one"
				if max > 1 {
					hint = "remove the extra ones"
				}
			}
			return fmt.Errorf("effects[%d]: at most %d %s effect%s per wallpaper; %s", i, max, typ, plural(max), hint)
		}
		if pts, ok := out["points"].([]any); ok && typ == "lights" {
			points += len(pts)
		}
		cfg.Effects[i] = out
	}
	if points > maxPoints {
		return fmt.Errorf("lights: %d points in all, at most %d", points, maxPoints)
	}
	for i, spec := range cfg.Layers {
		out, err := normalize(spec, c.Layer.Options, map[string]bool{"image": true, "id": true})
		if err != nil {
			return fmt.Errorf("layers[%d]: %w", i, err)
		}
		if s, _ := out["image"].(string); s == "" {
			return fmt.Errorf("layers[%d]: image is required", i)
		}
		out["id"] = "layer_" + strconv.Itoa(i+1)
		cfg.Layers[i] = out
	}
	if cfg.Pace == 0 {
		cfg.Pace = PaceOf(cfg.Effects)
	} else if cfg.Pace < MinPace || cfg.Pace > MaxPace {
		return fmt.Errorf("pace must be from %g (a still lake) to %g (a dance floor), got %v", MinPace, MaxPace, cfg.Pace)
	}
	if cfg.Effects == nil {
		cfg.Effects = []Spec{}
	}
	if cfg.Layers == nil {
		cfg.Layers = []Spec{}
	}
	return nil
}

// PaceOf works out the tempo of a picture from its effects, so that eyes,
// hair and birds move as quickly as the water and the weather around them:
// birds that race over a slow lake look pasted on.
func PaceOf(effects []Spec) float64 {
	sum, n, extra := 0.0, 0.0, 0.0
	add := func(v, weight float64) { sum += v * weight; n += weight }
	for _, e := range effects {
		speed, ok := number(e["speed"])
		if !ok {
			speed = 1
		}
		amount, ok := number(e["amount"])
		if !ok {
			amount = 1
		}
		switch e["type"] {
		case "water":
			add(0.8*speed, 2) // even at speed 1 water in a wallpaper is slow
		case "fog", "cloud_shadows", "aurora", "stars":
			add(0.85*speed, 1)
		case "flow":
			add(0.8+0.15*math.Min(speed, 3), 1) // 0.15 clouds, 3 a waterfall
		case "snow", "rain", "petals", "leaves", "embers":
			add(0.7+0.3*speed*math.Min(amount, 2), 1)
		case "visualizer":
			extra += 0.1
		case "turn":
			if e["style"] == "nod" {
				extra += 0.15
			}
		case "lightning":
			extra += 0.05
		}
	}
	pace := 1.0
	if n > 0 {
		pace = (sum + 1) / (n + 1) // one vote for the normal pace
	}
	return math.Round(math.Min(1.35, math.Max(0.7, pace+math.Min(extra, 0.35)))*100) / 100
}

func (c *Catalog) effect(spec Spec, used map[string]int) (Spec, error) {
	if n, _ := number(spec["map"]); spec["type"] == "breathe" && n > 0 && (spec["area"] == nil || emptyArea(spec["area"])) {
		// people breathe by their map alone; the area is for lying animals
		spec = maps.Clone(spec)
		spec["area"] = []any{0.0, 0.0, 1.0, 1.0} // any, only to pass the check
		out, err := c.effect(spec, used)
		if err == nil {
			out["area"] = []any{}
		}
		return out, err
	}
	typ, _ := spec["type"].(string)
	def, ok := c.Effects[typ]
	if !ok {
		return nil, fmt.Errorf("unknown effect %q; available: %s", typ, strings.Join(c.Names(), ", "))
	}
	out, err := normalize(spec, def.Options, map[string]bool{"type": true, "id": true, "z": true})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", typ, err)
	}
	if z, ok := out["z"]; ok {
		if f, ok := number(z); !ok || f < 0 || f > 100 {
			return nil, fmt.Errorf("%s: z must be a number from 0 to 100", typ)
		}
	}
	if typ == "sound" {
		if out["kind"] == "file" && out["file"] == "" {
			return nil, fmt.Errorf("sound: kind file needs file, a sound file (mp3, ogg, wav, flac, m4a) as absolute path or URL")
		}
		if out["kind"] != "file" {
			out["file"] = "" // a made sound needs no file: do not copy one
		}
	}
	switch typ {
	case "blink":
		if emptyArea(out["eyes"]) {
			return nil, fmt.Errorf("blink: eyes is required: the outline of each open eye (analyze_picture finds them)")
		}
	case "muzzle":
		if emptyArea(out["nose"]) && emptyArea(out["jaw"]) {
			return nil, fmt.Errorf("muzzle: give nose, jaw or both")
		}
	case "strands", "wings":
		if pts, _ := out["line"].([]any); len(pts) != 2 {
			return nil, fmt.Errorf("%s: line needs two points: where it is fixed, then its free end", typ)
		}
	}
	used[typ]++
	out["id"] = typ
	if n := used[typ]; n > 1 {
		out["id"] = typ + "_" + strconv.Itoa(n)
	}
	return out, nil
}

func emptyArea(v any) bool {
	list, ok := v.([]any)
	return ok && len(list) == 0
}

// normalize checks spec against options and returns a copy with defaults.
// Keys in extra are passed through unchecked.
func normalize(spec Spec, options map[string]Option, extra map[string]bool) (Spec, error) {
	out := Spec{}
	for k, v := range spec {
		if extra[k] {
			out[k] = v
			continue
		}
		opt, ok := options[k]
		if !ok {
			return nil, fmt.Errorf("unknown option %q; options: %s", k, describe(options))
		}
		val, err := check(k, opt, v)
		if err != nil {
			return nil, err
		}
		out[k] = val
	}
	for k, opt := range options {
		if _, ok := out[k]; !ok {
			// through check too, so a default has the same Go types as a
			// value the caller gave (areas as []float64, points as lists)
			val, err := check(k, opt, opt.Default)
			if err != nil {
				return nil, fmt.Errorf("catalog default of %s: %w", k, err)
			}
			out[k] = val
		}
	}
	return out, nil
}

// maxPoints is how many light points the engine draws (uniform slots).
const maxPoints = 32

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

var colorRe = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

func check(name string, opt Option, v any) (any, error) {
	switch opt.Type {
	case "number":
		f, ok := number(v)
		if !ok {
			return nil, fmt.Errorf("%s must be a number", name)
		}
		if (opt.Min != nil && f < *opt.Min) || (opt.Max != nil && f > *opt.Max) {
			return nil, fmt.Errorf("%s must be %s, got %v", name, bounds(opt), f)
		}
		return f, nil
	case "color":
		s, _ := v.(string)
		if colorRe.MatchString(s) || isUnitColor(s) || (s == "" && opt.Default == "") {
			return s, nil
		}
		return nil, fmt.Errorf("%s must be a hex color like #ffcc88, got %v", name, v)
	case "bool":
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("%s must be true or false", name)
		}
		return b, nil
	case "choice":
		s, _ := v.(string)
		for _, c := range opt.Choices {
			if s == c {
				return s, nil
			}
		}
		return nil, fmt.Errorf("%s must be one of %s, got %v", name, strings.Join(opt.Choices, ", "), v)
	case "file":
		// a path or URL the tool copies into the project and replaces with
		// the project path
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%s must be a file path or URL", name)
		}
		return strings.TrimSpace(s), nil
	case "area":
		// an area whose default is empty may be left out
		if dflt, ok := opt.Default.([]any); ok && len(dflt) == 0 && emptyArea(v) {
			return []any{}, nil
		}
		return area(name, v)
	case "points":
		return pointList(name, v)
	}
	return nil, fmt.Errorf("%s: unknown option type %q", name, opt.Type)
}

// area accepts a rectangle [left, top, right, bottom], one polygon
// [[x, y], ...] or a list of polygons, in fractions of the picture. Points
// may lie a little outside it so a shape can run off the edge.
func area(name string, v any) (any, error) {
	list, ok := v.([]any)
	if !ok || len(list) == 0 {
		return nil, fmt.Errorf("%s must be a rectangle [left, top, right, bottom], a polygon [[x, y], ...] or a list of polygons, in fractions of the picture", name)
	}
	if _, isNum := number(list[0]); isNum {
		if len(list) != 4 {
			return nil, fmt.Errorf("%s as a rectangle needs 4 numbers [left, top, right, bottom], got %d", name, len(list))
		}
		a := make([]float64, 4)
		for i, x := range list {
			f, ok := number(x)
			if !ok || !in01(f) {
				return nil, fmt.Errorf("%s rectangle values must be from 0 to 1", name)
			}
			a[i] = f
		}
		if a[0] >= a[2] || a[1] >= a[3] {
			return nil, fmt.Errorf("%s needs left < right and top < bottom, got %v", name, a)
		}
		return a, nil
	}
	if first, ok := list[0].([]any); ok && len(first) > 0 {
		if _, isNum := number(first[0]); isNum {
			poly, err := polygon(name, list)
			if err != nil {
				return nil, err
			}
			return poly, nil
		}
	}
	polys := make([]any, 0, len(list))
	for i, p := range list {
		pl, ok := p.([]any)
		if !ok {
			return nil, fmt.Errorf("%s[%d] must be a polygon [[x, y], ...]", name, i)
		}
		poly, err := polygon(fmt.Sprintf("%s[%d]", name, i), pl)
		if err != nil {
			return nil, err
		}
		polys = append(polys, poly)
	}
	return polys, nil
}

// Polygons parses an area the way effects take it (a rectangle, a polygon
// or a list of polygons, in fractions of the picture) and returns it as
// polygons of [x, y] points.
func Polygons(name string, v any) ([][][2]float64, error) {
	a, err := area(name, v)
	if err != nil {
		return nil, err
	}
	pt := func(p any) [2]float64 { xy := p.([]float64); return [2]float64{xy[0], xy[1]} }
	switch x := a.(type) {
	case []float64:
		return [][][2]float64{{{x[0], x[1]}, {x[2], x[1]}, {x[2], x[3]}, {x[0], x[3]}}}, nil
	case []any:
		if _, single := x[0].([]float64); single {
			poly := make([][2]float64, len(x))
			for i, p := range x {
				poly[i] = pt(p)
			}
			return [][][2]float64{poly}, nil
		}
		out := make([][][2]float64, len(x))
		for i, p := range x {
			pl := p.([]any)
			out[i] = make([][2]float64, len(pl))
			for j, q := range pl {
				out[i][j] = pt(q)
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("%s: unexpected area", name)
}

func polygon(name string, list []any) ([]any, error) {
	if len(list) < 3 || len(list) > 64 {
		return nil, fmt.Errorf("%s: a polygon needs 3 to 64 points [x, y], got %d", name, len(list))
	}
	out := make([]any, len(list))
	for i, pt := range list {
		xy, ok := pt.([]any)
		if !ok || len(xy) != 2 {
			return nil, fmt.Errorf("%s: point %d must be [x, y]", name, i)
		}
		x, okx := number(xy[0])
		y, oky := number(xy[1])
		if !okx || !oky || x < -0.5 || x > 1.5 || y < -0.5 || y > 1.5 {
			return nil, fmt.Errorf("%s: point %d must be [x, y] with values from about 0 to 1 (fractions of the picture), got %v", name, i, pt)
		}
		out[i] = []float64{x, y}
	}
	return out, nil
}

// pointList accepts [[x, y], ...] or [[x, y, size], ...].
func pointList(name string, v any) (any, error) {
	list, ok := v.([]any)
	if !ok || len(list) == 0 || len(list) > maxPoints {
		return nil, fmt.Errorf("%s must be a list of 1 to %d points [x, y] or [x, y, size] in fractions of the picture", name, maxPoints)
	}
	out := make([]any, len(list))
	for i, pt := range list {
		p, ok := pt.([]any)
		if !ok || (len(p) != 2 && len(p) != 3) {
			return nil, fmt.Errorf("%s[%d] must be [x, y] or [x, y, size]", name, i)
		}
		vals := make([]float64, len(p))
		for j, x := range p {
			f, ok := number(x)
			if !ok {
				return nil, fmt.Errorf("%s[%d] must hold numbers", name, i)
			}
			vals[j] = f
		}
		if vals[0] < -0.5 || vals[0] > 1.5 || vals[1] < -0.5 || vals[1] > 1.5 {
			return nil, fmt.Errorf("%s[%d]: x and y are fractions of the picture, from about 0 to 1, got %v", name, i, vals)
		}
		if len(vals) == 3 && (vals[2] < 0.05 || vals[2] > 20) {
			return nil, fmt.Errorf("%s[%d]: size must be from 0.05 to 20, got %v", name, i, vals[2])
		}
		out[i] = vals
	}
	return out, nil
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, !math.IsNaN(n) && !math.IsInf(n, 0)
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}

// bounds describes an option's allowed range, whichever ends it has.
func bounds(opt Option) string {
	switch {
	case opt.Min != nil && opt.Max != nil:
		return fmt.Sprintf("from %v to %v", *opt.Min, *opt.Max)
	case opt.Min != nil:
		return fmt.Sprintf("at least %v", *opt.Min)
	default:
		return fmt.Sprintf("at most %v", *opt.Max)
	}
}

func in01(f float64) bool { return f >= 0 && f <= 1 }

func isUnitColor(s string) bool {
	parts := strings.Fields(s)
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		f, err := strconv.ParseFloat(p, 64)
		if err != nil || !in01(f) {
			return false
		}
	}
	return true
}

func describe(options map[string]Option) string {
	names := make([]string, 0, len(options))
	for n := range options {
		names = append(names, n)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// HTML returns a complete index.html that runs the engine with cfg.
func HTML(title string, cfg Config) (string, error) {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	// json.Marshal escapes < and >, so the config cannot close the script tag
	return `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>` + html.EscapeString(title) + `</title>
<style>html, body { margin: 0; width: 100%; height: 100%; overflow: hidden; background: ` + cfg.Background + `; }</style>
</head>
<body>
<script src="` + ScriptPath + `"></script>
<script>
// Promptpaper FX. Edit this configuration to change the wallpaper; the
// effects and their options are listed by the wallpaper_guide tool.
PromptpaperFX.start(` + string(data) + `);
</script>
</body>
</html>
`, nil
}

// pageMarker starts the configuration in a page HTML wrote; ReadConfig only
// trusts pages that have it, so hand-written pages are never taken for ours.
const pageMarker = "// Promptpaper FX. Edit this configuration to change the wallpaper;"

// ReadConfig reads the configuration back from a page that HTML wrote.
func ReadConfig(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	page := string(data)
	i := strings.Index(page, pageMarker)
	if i < 0 {
		return cfg, errors.New("its page was not written by animate_image")
	}
	j := strings.Index(page[i:], "PromptpaperFX.start(")
	if j < 0 {
		return cfg, errors.New("its page has no PromptpaperFX.start call")
	}
	dec := json.NewDecoder(strings.NewReader(page[i+j+len("PromptpaperFX.start("):]))
	if err := dec.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("its configuration does not parse: %w", err)
	}
	return cfg, nil
}

// ProjectFiles returns the engine as it is copied into a project, with the
// catalog prepended so the page knows every default.
func ProjectFiles() (map[string][]byte, error) {
	var compact bytes.Buffer
	if err := json.Compact(&compact, catalogJSON); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	out.WriteString("// Promptpaper FX (MIT). Generated: catalog, living motion, engine.\nwindow.PromptpaperFXCatalog = ")
	out.Write(compact.Bytes())
	out.WriteString(";\n")
	out.Write(living)
	out.Write(engine)
	return map[string][]byte{ScriptPath: out.Bytes()}, nil
}

// Properties returns the settings Wallpaper Engine shows for cfg: a global
// speed, and per effect a toggle (its id) and, if it has an amount, a
// strength slider (<id>_amount). The engine reads exactly these names.
func (c *Catalog) Properties(cfg Config) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	order := 0 // speed comes first, as in every Promptpaper wallpaper
	add := func(name string, p map[string]any) {
		p["order"] = order
		order++
		data, _ := json.Marshal(p)
		out[name] = data
	}
	add("speed", map[string]any{"type": "slider", "text": "Speed", "value": 1, "min": 0.1, "max": 3, "step": 0.1, "fraction": true})
	for _, spec := range cfg.Effects {
		id, _ := spec["id"].(string)
		typ, _ := spec["type"].(string)
		def := c.Effects[typ]
		text := def.Title
		if id != typ {
			text += " " + strings.TrimPrefix(id, typ+"_")
		}
		add(id, map[string]any{"type": "bool", "text": text, "value": !def.Off})
		if opt, ok := def.Options["amount"]; ok && opt.Max != nil {
			v, _ := number(spec["amount"])
			word := "strength"
			if opt.Label != "" {
				word = opt.Label
			}
			add(id+"_amount", map[string]any{"type": "slider", "text": text + " " + word, "value": v, "min": 0, "max": *opt.Max, "step": 0.05, "fraction": true})
		}
		for _, name := range def.User {
			v, _ := spec[name].(bool)
			add(id+"_"+name, map[string]any{"type": "bool", "text": text + ": " + def.Options[name].Label, "value": v})
		}
	}
	return out
}

// FileOption names an effect option of type file that is set: the tool
// copies the file into the project and puts its project path in its place.
type FileOption struct {
	Effect int
	Option string
}

// Files lists the file options set in cfg's effects.
func (c *Catalog) Files(cfg Config) []FileOption {
	var out []FileOption
	for i, e := range cfg.Effects {
		def := c.Effects[fmt.Sprint(e["type"])]
		for name, opt := range def.Options {
			if s, _ := e[name].(string); opt.Type == "file" && s != "" {
				out = append(out, FileOption{i, name})
			}
		}
	}
	return out
}

// UsesAudio reports whether any effect reacts to music (a visualizer, or an
// effect with an audio option above 0), so the project must ask Wallpaper
// Engine for audio data.
func (c *Catalog) UsesAudio(cfg Config) bool {
	for _, e := range cfg.Effects {
		typ, _ := e["type"].(string)
		if c.Effects[typ].Audio {
			return true
		}
		if f, ok := number(e["audio"]); ok && f > 0 {
			return true
		}
	}
	return false
}

// Guide is a compact description of every effect and the layer options for
// the model, as returned by wallpaper_guide.
type Guide struct {
	Usage   string               `json:"usage"`
	Effects map[string]GuideItem `json:"effects"`
	Layer   GuideItem            `json:"layer"`
}

// GuideItem describes one effect or the layer.
type GuideItem struct {
	Summary string            `json:"summary"`
	Options map[string]string `json:"options"`
}

// Describe returns the catalog in the compact form of Guide.
func (c *Catalog) Describe() Guide {
	g := Guide{
		Usage:   "animate_image builds a wallpaper from a picture plus effects and layers. Effects are objects like {\"type\": \"snow\", \"amount\": 1.5}; unset options take the defaults below.",
		Effects: map[string]GuideItem{},
		Layer:   GuideItem{Summary: c.Layer.Summary, Options: describeOptions(c.Layer.Options)},
	}
	for name, e := range c.Effects {
		g.Effects[name] = GuideItem{Summary: e.Summary, Options: describeOptions(e.Options)}
	}
	return g
}

func describeOptions(options map[string]Option) map[string]string {
	out := map[string]string{}
	for name, o := range options {
		d, _ := json.Marshal(o.Default)
		s := o.Type + ", default " + string(d)
		if o.Min != nil && o.Max != nil {
			s += fmt.Sprintf(", %v to %v", *o.Min, *o.Max)
		}
		if len(o.Choices) > 0 {
			s += ", one of " + strings.Join(o.Choices, "|")
		}
		if o.Help != "" {
			s += ": " + o.Help
		}
		out[name] = s
	}
	return out
}
