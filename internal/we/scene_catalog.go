package we

import (
	"bufio"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The scene effects and particle presets come from the user's own
// Wallpaper Engine install, so the list always matches what their copy
// can render. Effect parameters are declared in the shaders' annotations:
//
//	uniform float g_Strength; // {"material":"strength","label":"...","default":0.1,"range":[0.01,1]}
//	uniform sampler2D g_Texture1; // {"mode":"opacitymask","combo":"MASK",...}
//	// [COMBO] {"material":"ui_...","combo":"DUALWAVES","type":"options","default":0}

// SceneCatalog lists what scene wallpapers can use on this install.
type SceneCatalog struct {
	Effects   map[string]*SceneEffect   `json:"effects"`
	Particles map[string]*ParticleGroup `json:"particles"`
}

// SceneEffect is one of Wallpaper Engine's built-in layer effects.
type SceneEffect struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	Description string           `json:"description,omitempty"`
	Group       string           `json:"group,omitempty"`
	Params      []*EffectParam   `json:"params"`
	Combos      []*EffectCombo   `json:"options,omitempty"`
	Passes      int              `json:"-"`
	MaskSlot    int              `json:"-"` // texture index of the opacity mask, -1 if none
	FlowSlot    int              `json:"-"` // texture index of a flow map (waterflow), -1 if none
	paramPass   map[string][]int // pass indexes that declare a parameter
	file        string
	dir         string   // the effect's folder in the install
	deps        []string // files the project needs, relative to dir
}

// EffectParam is a shader value the editor shows as a slider or field.
type EffectParam struct {
	Name    string    `json:"name"`
	Label   string    `json:"label,omitempty"`
	Kind    string    `json:"kind"` // number, vec2, vec3, vec4, angle, color
	Default string    `json:"default,omitempty"`
	Range   []float64 `json:"range,omitempty"`
	key     string    // the shader's material key, written to constantshadervalues
}

// EffectCombo is a shader switch (an option list in the editor).
type EffectCombo struct {
	Name    string `json:"name"`
	Label   string `json:"label,omitempty"`
	Default int    `json:"default"`
}

// ParticleGroup is a particle preset with its variants (rain: perspective,
// downpour, ...).
type ParticleGroup struct {
	ID       string             `json:"id"`
	Title    string             `json:"title"`
	Variants []*ParticleVariant `json:"variants"`
	dir      string
}

// ParticleVariant is one choice in a preset: the particle systems it places
// and the files they need.
type ParticleVariant struct {
	Name    string            `json:"name"`
	objects []json.RawMessage // scene objects as the preset writes them
	deps    []string          // files relative to the preset folder
}

var (
	uniformRe = regexp.MustCompile(`^\s*uniform\s+(\w+)\s+(\w+)(\[\d+\])?\s*;\s*//\s*(\{.*\})\s*$`)
	comboRe   = regexp.MustCompile(`^\s*//\s*\[COMBO\]\s*(\{.*\})\s*$`)
	trailing  = regexp.MustCompile(`,(\s*[}\]])`)
)

// LoadSceneCatalog reads the effects and particle presets of an install.
func LoadSceneCatalog(root string) (*SceneCatalog, error) {
	assets := filepath.Join(root, "assets")
	if !dirExists(filepath.Join(assets, "effects")) {
		return nil, fmt.Errorf("no assets/effects folder in %s: is this a complete Wallpaper Engine install?", root)
	}
	loc := loadLocale(filepath.Join(root, "locale", "ui_en-us.json"))
	cat := &SceneCatalog{Effects: map[string]*SceneEffect{}, Particles: map[string]*ParticleGroup{}}

	dirs, err := os.ReadDir(filepath.Join(assets, "effects"))
	if err != nil {
		return nil, err
	}
	for _, d := range dirs {
		if !d.IsDir() || strings.HasPrefix(d.Name(), "_") {
			continue
		}
		e, err := loadEffect(assets, d.Name(), loc)
		if err != nil || e == nil {
			continue // an effect we cannot read is left out, not fatal
		}
		cat.Effects[e.ID] = e
	}

	presets, _ := os.ReadDir(filepath.Join(assets, "presets"))
	for _, d := range presets {
		if !d.IsDir() {
			continue
		}
		if g := loadParticleGroup(filepath.Join(assets, "presets", d.Name()), d.Name(), loc); g != nil {
			cat.Particles[g.ID] = g
		}
	}
	if len(cat.Effects) == 0 {
		return nil, fmt.Errorf("no readable effects in %s", filepath.Join(assets, "effects"))
	}
	return cat, nil
}

func loadLocale(path string) map[string]string {
	out := map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	json.Unmarshal(stripBOM(data), &out)
	return out
}

func text(loc map[string]string, key string) string {
	if v, ok := loc[key]; ok {
		return v
	}
	key = strings.TrimPrefix(key, "ui_editor_properties_")
	return strings.ReplaceAll(key, "_", " ")
}

// readLenient parses the JSON Wallpaper Engine ships, which sometimes has
// trailing commas.
func readLenient(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data = trailing.ReplaceAll(stripBOM(data), []byte("$1"))
	return json.Unmarshal(data, v)
}

func loadEffect(assets, id string, loc map[string]string) (*SceneEffect, error) {
	dir := filepath.Join(assets, "effects", id)
	var def struct {
		Name, Description, Group string
		Passes                   []struct{ Material string }
		Dependencies             []string
	}
	if err := readLenient(filepath.Join(dir, "effect.json"), &def); err != nil {
		return nil, err
	}
	if len(def.Passes) == 0 {
		return nil, nil
	}
	e := &SceneEffect{
		ID: id, Title: text(loc, def.Name), Description: loc[def.Description], Group: def.Group,
		Passes: len(def.Passes), MaskSlot: -1, FlowSlot: -1, paramPass: map[string][]int{},
		file: "effects/" + id + "/effect.json", dir: dir, deps: def.Dependencies,
	}
	seenParam, seenCombo := map[string]*EffectParam{}, map[string]bool{}
	for pi, p := range def.Passes {
		var mat struct {
			Passes []struct{ Shader string }
		}
		if err := readLenient(filepath.Join(dir, filepath.FromSlash(p.Material)), &mat); err != nil || len(mat.Passes) == 0 {
			return nil, fmt.Errorf("material %s: %v", p.Material, err)
		}
		for _, ext := range []string{".vert", ".frag"} {
			src := findShader(assets, dir, mat.Passes[0].Shader+ext)
			if src == "" {
				continue
			}
			parseShader(src, func(name, kind string, ann map[string]any) {
				if n, ok := strings.CutPrefix(name, "g_Texture"); ok {
					slot, err := strconv.Atoi(n)
					if err != nil || pi != 0 {
						return
					}
					mode := str(ann["mode"])
					if mode == "opacitymask" && str(ann["combo"]) == "MASK" && e.MaskSlot < 0 {
						e.MaskSlot = slot
					}
					if mode == "flowmask" && e.FlowSlot < 0 {
						e.FlowSlot = slot
					}
					return
				}
				key := str(ann["material"])
				if key == "" {
					return
				}
				if !slices.Contains(e.paramPass[key], pi) {
					e.paramPass[key] = append(e.paramPass[key], pi)
				}
				if seenParam[key] != nil {
					return
				}
				label := str(ann["label"])
				if label == "" {
					label = key // some effects name their values by a localization key
				}
				prm := &EffectParam{Name: key, key: key, Label: text(loc, label), Kind: paramKind(kind, ann), Default: fmtDefault(ann["default"])}
				if r, ok := ann["range"].([]any); ok && len(r) == 2 {
					lo, ok1 := r[0].(float64)
					hi, ok2 := r[1].(float64)
					if ok1 && ok2 {
						prm.Range = []float64{lo, hi}
					}
				}
				if prm.Kind == "angle" {
					// shaders take radians; people and models think in degrees
					prm.Range = []float64{0, 360}
					if d, ok := ann["default"].(float64); ok {
						prm.Default = fmtDefault(math.Round(d * 180 / math.Pi))
					}
				}
				seenParam[key] = prm
				e.Params = append(e.Params, prm)
			}, func(ann map[string]any) {
				name := str(ann["combo"])
				if name == "" || seenCombo[name] || str(ann["type"]) == "audioprocessingoptions" {
					return
				}
				seenCombo[name] = true
				def, _ := ann["default"].(float64)
				e.Combos = append(e.Combos, &EffectCombo{Name: name, Label: text(loc, str(ann["material"])), Default: int(def)})
			})
		}
	}
	// "ui_editor_properties_speed" reads as "speed" where that is unique
	names := map[string]int{}
	for _, p := range e.Params {
		if n, ok := strings.CutPrefix(p.key, uiPropPrefix); ok {
			names[n]++
		} else {
			names[p.key]++
		}
	}
	for _, p := range e.Params {
		if n, ok := strings.CutPrefix(p.key, uiPropPrefix); ok && names[n] == 1 {
			p.Name = n
		}
	}
	return e, nil
}

const uiPropPrefix = "ui_editor_properties_"

// param finds a value by its name or its shader key.
func (e *SceneEffect) param(name string) *EffectParam {
	for _, p := range e.Params {
		if p.Name == name || p.key == name {
			return p
		}
	}
	return nil
}

// findShader looks for a shader next to the effect first, then in the
// shared shader folder.
func findShader(assets, effectDir, rel string) string {
	for _, p := range []string{
		filepath.Join(effectDir, "shaders", filepath.FromSlash(rel)),
		filepath.Join(assets, "shaders", filepath.FromSlash(rel)),
	} {
		if fileExists(p) {
			return p
		}
	}
	return ""
}

func parseShader(path string, uniform func(name, kind string, ann map[string]any), combo func(ann map[string]any)) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if m := uniformRe.FindStringSubmatch(line); m != nil {
			var ann map[string]any
			if json.Unmarshal([]byte(m[4]), &ann) == nil {
				uniform(m[2], m[1], ann)
			}
			continue
		}
		if m := comboRe.FindStringSubmatch(line); m != nil {
			var ann map[string]any
			if json.Unmarshal([]byte(m[1]), &ann) == nil {
				combo(ann)
			}
		}
	}
}

func paramKind(glsl string, ann map[string]any) string {
	if b, _ := ann["direction"].(bool); b {
		return "angle"
	}
	if t := str(ann["type"]); t == "color" {
		return "color"
	}
	switch glsl {
	case "vec2", "vec3", "vec4":
		if glsl == "vec3" && strings.Contains(strings.ToLower(str(ann["label"])), "color") {
			return "color"
		}
		return glsl
	}
	return "number"
}

func fmtDefault(v any) string {
	switch x := v.(type) {
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case string:
		return x
	case bool:
		if x {
			return "1"
		}
		return "0"
	}
	return ""
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func loadParticleGroup(dir, id string, loc map[string]string) *ParticleGroup {
	var def struct {
		Name    string
		Options struct {
			DroplistOptions []struct{ Label string }
		}
		Variants []struct {
			Objects      []json.RawMessage
			Dependencies []json.RawMessage
		}
	}
	if readLenient(filepath.Join(dir, "preset.json"), &def) != nil || def.Name == "" {
		return nil
	}
	g := &ParticleGroup{ID: id, Title: text(loc, def.Name), dir: dir}
	for i, v := range def.Variants {
		pv := &ParticleVariant{}
		particles := 0
		for _, o := range v.Objects {
			var probe struct {
				Particle string
				Name     string
			}
			json.Unmarshal(o, &probe)
			if probe.Particle == "" {
				pv = nil // a text, light or effect layer: not a particle preset
				break
			}
			if particles == 0 {
				pv.Name = probe.Name
			}
			particles++
			pv.objects = append(pv.objects, o)
		}
		if pv == nil || particles == 0 {
			continue
		}
		if i < len(def.Options.DroplistOptions) {
			pv.Name = text(loc, def.Options.DroplistOptions[i].Label)
		}
		for _, d := range v.Dependencies {
			var s string
			if json.Unmarshal(d, &s) == nil && s != "" {
				pv.deps = append(pv.deps, s)
			}
		}
		g.Variants = append(g.Variants, pv)
	}
	if len(g.Variants) == 0 {
		return nil
	}
	return g
}

// EffectIDs lists the effects in name order.
func (c *SceneCatalog) EffectIDs() []string {
	return slices.Sorted(maps.Keys(c.Effects))
}

// ParticleIDs lists the particle presets in name order.
func (c *SceneCatalog) ParticleIDs() []string {
	return slices.Sorted(maps.Keys(c.Particles))
}

// Variant finds a preset variant by its name (case and spaces ignored) or
// its number, counted from 1.
func (g *ParticleGroup) Variant(name string) (*ParticleVariant, error) {
	if name == "" {
		return g.Variants[0], nil
	}
	if n, err := strconv.Atoi(name); err == nil && n >= 1 && n <= len(g.Variants) {
		return g.Variants[n-1], nil
	}
	norm := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
	var names []string
	for _, v := range g.Variants {
		if norm(v.Name) == norm(name) {
			return v, nil
		}
		names = append(names, fmt.Sprintf("%q", v.Name))
	}
	return nil, fmt.Errorf("particles %q has no variant %q; choose one of %s", g.ID, name, strings.Join(names, ", "))
}
