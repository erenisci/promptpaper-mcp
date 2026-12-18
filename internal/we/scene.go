package we

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// A scene wallpaper is Wallpaper Engine's own format: pictures as layers,
// the built-in effects on them (limited to areas by masks) and particle
// systems, drawn by Wallpaper Engine itself instead of a browser. The user
// can open the result in the editor and keep working on it.

// SceneSpec describes a scene to build.
type SceneSpec struct {
	Title       string
	Description string
	Tags        []string
	Width       int // canvas size in px; layer 0 decides it when 0
	Height      int
	Clear       string // hex color behind everything
	Pixelated   bool   // pixel art: crisp texels, no smoothing
	Layers      []SceneLayer
	Particles   []SceneParticles
	Stars       []SceneStars
	Bloom       *SceneBloom
	Parallax    *SceneParallax
}

// SceneLayer is a picture on the canvas. Positions are fractions of the
// canvas, y down; the picture keeps its aspect.
type SceneLayer struct {
	Name    string
	Image   image.Image
	X, Y    float64 // center
	Width   float64 // fraction of the canvas width; 0 = cover the canvas
	Depth   float64 // parallax depth, 0 = still .. 1 = moves most
	Alpha   float64 // 0 = opaque (1)
	Motion  string  // "", bob, float, sway, drift, patrol (as animate_image layers)
	Speed   float64 // motion speed; negative drifts left; 0 = 1
	Range   float64 // size of the motion, fraction of the canvas; 0 = 0.02
	Flip    bool    // mirror horizontally
	Effects []SceneEffectUse
}

// SceneEffectUse is one built-in effect on a layer.
type SceneEffectUse struct {
	Effect  string
	Area    [][][2]float64 // polygons in fractions of the layer; nil = everywhere
	Feather float64        // soft mask edge, fraction of the layer's shorter side
	Values  map[string]any // shader values by name (see the catalog)
	Options map[string]int // shader switches by name
	Flows   []SceneFlow    // flow-map effects (waterflow): where things move and which way
}

// SceneFlow is one direction painted into a flow map.
type SceneFlow struct {
	Area    [][][2]float64 // polygons in fractions of the layer
	Angle   float64        // degrees the picture moves toward: 0 right, 90 down
	Amount  float64        // 0 to 1, 0 = 1
	Feather float64        // soft edge, fraction of the shorter side
}

// SceneStars is a field of twinkling stars made by a particle system of
// our own, kept inside an area of the background picture.
type SceneStars struct {
	Area  [][][2]float64 // polygons in fractions of the background picture
	Count int            // stars shining at a time, 0 = 40
	Size  float64        // star size in px on a 1080p screen, 0 = 3
	Color string         // hex, empty = white
	Speed float64        // twinkle speed multiplier, 0 = 1
}

// SceneParticles places a particle preset.
type SceneParticles struct {
	Preset, Variant string
	X, Y            float64 // emitter position, fractions of the canvas, y down
	Scale           float64 // 0 = fit the canvas width (presets are made for 1920 px)
	Count, Rate     float64 // multipliers, 0 = preset value
	Size, Speed     float64
	Alpha, Lifetime float64
	Color           string // hex tint, empty = preset colors
	Depth           float64
}

// SceneBloom makes bright parts glow.
type SceneBloom struct{ Strength, Threshold float64 }

// SceneParallax moves layers with the mouse by their depth.
type SceneParallax struct{ Amount, Delay, Mouse float64 }

// SceneResult reports what was built.
type SceneResult struct {
	Width, Height int
	Toggles       []PropertySummary
	Layers        []string
}

// scenePropPrefix marks project properties a scene build owns.
const scenePropPrefix = "scene_"

// sceneDirs are the folders a scene build owns and rewrites.
var sceneDirs = []string{"models", "materials", "particles", "effects", "shaders"}

var (
	layerNameRe = regexp.MustCompile(`[^a-z0-9]+`)
	hexRe       = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
)

func isHex(s string) bool { return hexRe.MatchString(s) }

// CreateScene makes a new scene project and builds it.
func CreateScene(myProjects string, cat *SceneCatalog, spec SceneSpec) (string, *SceneResult, error) {
	if strings.TrimSpace(spec.Title) == "" {
		return "", nil, errors.New("title is required")
	}
	if err := spec.check(cat); err != nil {
		return "", nil, err
	}
	dir, err := newProjectDir(myProjects, spec.Title)
	if err != nil {
		return "", nil, err
	}
	res, err := BuildScene(dir, cat, spec)
	if err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	return dir, res, nil
}

func (s *SceneSpec) check(cat *SceneCatalog) error {
	if len(s.Layers) == 0 && s.Width == 0 {
		return errors.New("give a picture (image) or a canvas size")
	}
	if len(s.Layers) > 32 {
		return fmt.Errorf("at most 32 layers, got %d", len(s.Layers))
	}
	seen := map[string]bool{}
	for i := range s.Layers {
		l := &s.Layers[i]
		if l.Image == nil {
			return fmt.Errorf("layer %d (%s) has no picture", i+1, l.Name)
		}
		l.Name = LayerName(l.Name, i)
		if seen[l.Name] {
			return fmt.Errorf("two layers are named %q; give each its own name", l.Name)
		}
		seen[l.Name] = true
		if l.Width < 0 || l.Width > 4 || l.Depth < 0 || l.Depth > 2 || l.Alpha < 0 || l.Alpha > 1 {
			return fmt.Errorf("layer %q: width is 0 to 4 (fraction of the canvas), depth 0 to 2, alpha 0 to 1", l.Name)
		}
		switch l.Motion {
		case "", "none", "bob", "float", "sway", "drift", "patrol":
		default:
			return fmt.Errorf("layer %q: motion is bob, float, sway, drift or patrol, got %q", l.Name, l.Motion)
		}
		if l.Speed < -5 || l.Speed > 5 || l.Range < 0 || l.Range > 0.5 {
			return fmt.Errorf("layer %q: speed is -5 to 5, range 0 to 0.5", l.Name)
		}
		if l.Motion != "" && l.Motion != "none" && l.Width == 0 {
			return fmt.Errorf("layer %q: a moving layer needs a width (it cannot cover the canvas)", l.Name)
		}
		if len(l.Effects) > 16 {
			return fmt.Errorf("layer %q: at most 16 effects", l.Name)
		}
		for j := range l.Effects {
			if err := l.Effects[j].check(cat, l.Name); err != nil {
				return err
			}
		}
	}
	if len(s.Particles) > 16 {
		return fmt.Errorf("at most 16 particle systems, got %d", len(s.Particles))
	}
	for i, p := range s.Particles {
		g := cat.Particles[p.Preset]
		if g == nil {
			return fmt.Errorf("particles[%d]: unknown preset %q; this install has %s", i, p.Preset, strings.Join(cat.ParticleIDs(), ", "))
		}
		if _, err := g.Variant(p.Variant); err != nil {
			return fmt.Errorf("particles[%d]: %v", i, err)
		}
		for _, v := range []float64{p.Count, p.Rate, p.Size, p.Speed, p.Alpha, p.Lifetime} {
			if v < 0 || v > 10 {
				return fmt.Errorf("particles[%d] (%s): count, rate, size, speed, alpha and lifetime are multipliers from 0 to 10", i, p.Preset)
			}
		}
		if p.Color != "" && !isHex(p.Color) {
			return fmt.Errorf("particles[%d]: color must be #rrggbb, got %q", i, p.Color)
		}
	}
	if len(s.Stars) > 4 {
		return fmt.Errorf("at most 4 star fields, got %d", len(s.Stars))
	}
	for i, st := range s.Stars {
		if len(st.Area) == 0 {
			return fmt.Errorf("stars[%d]: give the area of the sky (fractions of the background picture)", i)
		}
		if st.Count < 0 || st.Count > 400 || st.Size < 0 || st.Size > 20 || st.Speed < 0 || st.Speed > 5 {
			return fmt.Errorf("stars[%d]: count is 0 to 400, size 0 to 20 px, speed 0 to 5", i)
		}
		if st.Color != "" && !isHex(st.Color) {
			return fmt.Errorf("stars[%d]: color must be #rrggbb, got %q", i, st.Color)
		}
	}
	if s.Clear != "" && !isHex(s.Clear) {
		return fmt.Errorf("background color must be #rrggbb, got %q", s.Clear)
	}
	return nil
}

// LayerName is the file-safe name a layer is stored under (materials/<name>.tex).
func LayerName(name string, i int) string {
	n := strings.Trim(layerNameRe.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if n == "" {
		if i == 0 {
			return "background"
		}
		return fmt.Sprintf("layer-%d", i+1)
	}
	if len(n) > 40 {
		n = n[:40]
	}
	return n
}

func (u *SceneEffectUse) check(cat *SceneCatalog, layer string) error {
	e := cat.Effects[u.Effect]
	if e == nil {
		return fmt.Errorf("layer %q: unknown effect %q; this install has %s (scene_catalog lists their settings)", layer, u.Effect, strings.Join(cat.EffectIDs(), ", "))
	}
	if u.Area != nil && e.MaskSlot < 0 {
		if e.FlowSlot >= 0 {
			return fmt.Errorf("layer %q: %s moves the picture along a direction map: give angle with the area (or flows)", layer, u.Effect)
		}
		return fmt.Errorf("layer %q: effect %q cannot be limited to an area (it has no opacity mask); drop area", layer, u.Effect)
	}
	if e.FlowSlot >= 0 && len(u.Flows) == 0 {
		return fmt.Errorf("layer %q: %s moves the picture along a direction map: give area with angle (0 right, 90 down), or flows", layer, u.Effect)
	}
	if e.FlowSlot < 0 && len(u.Flows) > 0 {
		return fmt.Errorf("layer %q: %s has no direction map; angle and flows are for waterflow and shake", layer, u.Effect)
	}
	for _, f := range u.Flows {
		if len(f.Area) == 0 || f.Amount < 0 || f.Amount > 1 || f.Feather < 0 || f.Feather > 0.3 {
			return fmt.Errorf("layer %q, %s: each flow needs an area; amount is 0 to 1, feather 0 to 0.3", layer, u.Effect)
		}
	}
	if u.Feather < 0 || u.Feather > 0.3 {
		return fmt.Errorf("layer %q, %s: feather is 0 to 0.3 (fraction of the layer's shorter side)", layer, u.Effect)
	}
	var names []string
	for _, p := range e.Params {
		names = append(names, p.Name)
	}
	for k, v := range u.Values {
		p := e.param(k)
		if p == nil {
			return fmt.Errorf("layer %q, %s: unknown value %q; it has %s", layer, u.Effect, k, strings.Join(names, ", "))
		}
		if _, err := effectValue(p, v); err != nil {
			return fmt.Errorf("layer %q, %s.%s: %v", layer, u.Effect, k, err)
		}
	}
	combos := map[string]bool{}
	var cnames []string
	for _, c := range e.Combos {
		combos[c.Name] = true
		cnames = append(cnames, c.Name)
	}
	for k, v := range u.Options {
		if !combos[k] {
			return fmt.Errorf("layer %q, %s: unknown option %q; it has %s", layer, u.Effect, k, strings.Join(cnames, ", "))
		}
		if v < 0 || v > 16 {
			return fmt.Errorf("layer %q, %s: option %s takes a small whole number, got %d", layer, u.Effect, k, v)
		}
	}
	return nil
}

// effectValue checks a value against its parameter and returns it the way
// scene.json stores it: numbers as numbers, vectors and colors as "x y z".
// Angles are given in degrees and stored in radians.
func effectValue(p *EffectParam, v any) (any, error) {
	switch p.Kind {
	case "number", "angle":
		f, ok := v.(float64)
		if !ok {
			return nil, errors.New("must be a number")
		}
		if p.Kind == "angle" {
			// any direction in degrees, stored as radians from 0 to 2 pi
			return round5(math.Mod(math.Mod(f, 360)+360, 360) * math.Pi / 180), nil
		}
		if len(p.Range) == 2 && (f < p.Range[0] || f > p.Range[1]) {
			return nil, fmt.Errorf("must be from %g to %g, got %g", p.Range[0], p.Range[1], f)
		}
		return f, nil
	case "color":
		if s, ok := v.(string); ok && isHex(s) {
			r, g, b := hexRGB(s)
			return fmt.Sprintf("%.5f %.5f %.5f", r, g, b), nil
		}
		return nil, errors.New("must be a color #rrggbb")
	}
	n := map[string]int{"vec2": 2, "vec3": 3, "vec4": 4}[p.Kind]
	list, ok := v.([]any)
	if !ok || len(list) != n {
		return nil, fmt.Errorf("must be a list of %d numbers", n)
	}
	parts := make([]string, n)
	for i, x := range list {
		f, ok := x.(float64)
		if !ok {
			return nil, fmt.Errorf("must be a list of %d numbers", n)
		}
		parts[i] = strconv.FormatFloat(f, 'g', 6, 64)
	}
	return strings.Join(parts, " "), nil
}

// BuildScene writes the scene into dir (new or one this server made
// before): textures, masks, models, materials, particles, scene.json and
// project.json. Files of an earlier build are replaced; if the build
// fails, they are put back as they were.
func BuildScene(dir string, cat *SceneCatalog, spec SceneSpec) (*SceneResult, error) {
	if err := spec.check(cat); err != nil {
		return nil, err
	}
	restore, done, err := setAside(dir)
	if err != nil {
		return nil, err
	}
	res, err := buildScene(dir, cat, spec)
	if err != nil {
		restore()
		return nil, err
	}
	done()
	return res, nil
}

// sceneStamp holds the fingerprint of the scene.json a build wrote.
const sceneStamp = ".promptpaper-scene"

func sceneHash(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "scene.json"))
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func stampScene(dir string) error {
	h, err := sceneHash(dir)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, sceneStamp), []byte(h), 0o644)
}

// CheckRebuild refuses to rebuild a scene this server did not build, or
// one changed in Wallpaper Engine's editor since: a rebuild replaces the
// whole scene, and with it the user's own work.
func CheckRebuild(dir string) error {
	stamp, err := os.ReadFile(filepath.Join(dir, sceneStamp))
	if err != nil {
		return errors.New("this scene was not made by create_scene_wallpaper")
	}
	if h, err := sceneHash(dir); err != nil || h != strings.TrimSpace(string(stamp)) {
		return errors.New("this scene was changed in Wallpaper Engine's editor since it was built")
	}
	return nil
}

// setAsideDir holds an earlier build while a new one is written.
const setAsideDir = ".promptpaper-previous"

// setAside moves the files of an earlier build out of the way. restore
// removes whatever the new build wrote and moves them back; done deletes
// them.
func setAside(dir string) (restore, done func(), err error) {
	old := filepath.Join(dir, setAsideDir)
	// left over from a build that never finished: it is the last whole
	// build, so it goes back in place of what that build wrote
	if _, err := os.Stat(old); err == nil {
		entries, _ := os.ReadDir(old)
		for _, e := range entries {
			os.RemoveAll(filepath.Join(dir, e.Name()))
			if err := os.Rename(filepath.Join(old, e.Name()), filepath.Join(dir, e.Name())); err != nil {
				return nil, nil, err
			}
		}
		if err := os.RemoveAll(old); err != nil {
			return nil, nil, err
		}
	}
	project, _ := os.ReadFile(filepath.Join(dir, "project.json"))
	owned := append([]string{"scene.json", sceneStamp}, sceneDirs...)
	var moved []string
	for _, name := range owned {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			continue
		}
		if err := os.MkdirAll(old, 0o755); err != nil {
			return nil, nil, err
		}
		if err := os.Rename(filepath.Join(dir, name), filepath.Join(old, name)); err != nil {
			for _, m := range moved {
				os.Rename(filepath.Join(old, m), filepath.Join(dir, m))
			}
			os.RemoveAll(old)
			return nil, nil, err
		}
		moved = append(moved, name)
	}
	restore = func() {
		for _, name := range owned {
			os.RemoveAll(filepath.Join(dir, name))
		}
		for _, m := range moved {
			os.Rename(filepath.Join(old, m), filepath.Join(dir, m))
		}
		os.RemoveAll(old)
		if project != nil {
			os.WriteFile(filepath.Join(dir, "project.json"), project, 0o644)
		}
	}
	return restore, func() { os.RemoveAll(old) }, nil
}

func buildScene(dir string, cat *SceneCatalog, spec SceneSpec) (*SceneResult, error) {
	W, H := spec.Width, spec.Height
	if W == 0 || H == 0 {
		b := spec.Layers[0].Image.Bounds()
		W, H = b.Dx(), b.Dy()
	}
	if W < 64 || H < 64 || W > 7680 || H > 7680 {
		return nil, fmt.Errorf("canvas %dx%d is out of range (64 to 7680 px a side)", W, H)
	}
	b := &sceneBuilder{
		dir: dir, cat: cat, spec: spec, W: W, H: H,
		res:   &SceneResult{Width: W, Height: H},
		props: map[string]any{}, order: 1,
		pl:          newPlacer(W, H, spec.Parallax, scenePropPrefix+"parallax"),
		effectCount: map[string]int{}, seen: map[string]int{},
	}
	for _, l := range spec.Layers {
		for _, u := range l.Effects {
			b.effectCount[u.Effect]++
		}
	}
	if b.pl.on {
		b.toggle(b.pl.key, "Mouse parallax", false) // the placer's scripts read it
	}
	for li, l := range spec.Layers {
		if err := b.layer(li, l); err != nil {
			return nil, err
		}
	}
	if err := b.particles(); err != nil {
		return nil, err
	}
	if err := b.stars(); err != nil {
		return nil, err
	}
	scene := map[string]any{
		"camera":  map[string]any{"center": "0.00000 0.00000 -1.00000", "eye": "0.00000 0.00000 0.00000", "up": "0.00000 1.00000 0.00000"},
		"general": b.general(),
		"objects": b.objects,
		"version": 1,
	}
	if err := writeJSON(filepath.Join(dir, "scene.json"), scene); err != nil {
		return nil, err
	}
	if err := stampScene(dir); err != nil {
		return nil, err
	}
	if _, err := WriteThumbnail(dir, b.bgPic, 0.5, 0.5, spec.Pixelated); err != nil {
		return nil, err
	}
	if err := writeSceneProject(dir, spec, b.props); err != nil {
		return nil, err
	}
	return b.res, nil
}

// sceneBuilder collects the objects and settings of one scene build.
type sceneBuilder struct {
	dir   string
	cat   *SceneCatalog
	spec  SceneSpec
	W, H  int
	res   *SceneResult
	pl    placer
	ids   int
	order int

	objects []map[string]any
	props   map[string]any // the settings panel's switches

	effectCount, seen map[string]int // to number effects used more than once

	bgPlace *placed      // where the background landed
	bgPic   *image.NRGBA // and the picture stored for it
}

func (b *sceneBuilder) next() int { b.ids++; return b.ids }

// toggle adds a switch to the settings and returns the binding that shows
// an object or effect while it is on. Switches go through a script:
// Wallpaper Engine applies a plain user binding of visible only when the
// wallpaper loads, so ticking it in the settings panel did nothing until a
// restart. Scripts run every frame.
func (b *sceneBuilder) toggle(key, label string, on bool) map[string]any {
	b.props[key] = map[string]any{"order": b.order, "text": label, "type": "bool", "value": on}
	b.res.Toggles = append(b.res.Toggles, PropertySummary{Name: key, Type: "bool", Text: label, Order: b.order})
	b.order++
	return switchBinding(key)
}

// effect writes an effect's mask and flow map at the size of the object it
// goes on and returns the effect for a given switch.
func (b *sceneBuilder) effect(u SceneEffectUse, id string, w, h int) (func(vis map[string]any) map[string]any, error) {
	dir, cat := b.dir, b.cat
	e := cat.Effects[u.Effect]
	var maskName, flowName string
	if u.Area != nil {
		m := polygonMask(u.Area, w, h, u.Feather)
		maskName = "masks/" + id
		mt, err := EncodeTexWith(m, TexOptions{Lossless: true})
		if err != nil {
			return nil, err
		}
		if err := writeOwned(dir, "materials/"+maskName+".tex", mt); err != nil {
			return nil, err
		}
	}
	if len(u.Flows) > 0 {
		fm := flowMap(u.Flows, w, h)
		flowName = "masks/" + id + "_flow"
		ft, err := EncodeTexWith(fm, TexOptions{Lossless: true})
		if err != nil {
			return nil, err
		}
		if err := writeOwned(dir, "materials/"+flowName+".tex", ft); err != nil {
			return nil, err
		}
	}
	// Wallpaper Engine reads an effect's material and shaders from the
	// project, as the editor copies them there
	if err := copyEffect(dir, e); err != nil {
		return nil, err
	}
	effectID := b.next()
	passes := make([]any, e.Passes)
	for pi := range passes {
		vals := map[string]any{}
		for k, v := range u.Values {
			p := e.param(k)
			for _, at := range e.paramPass[p.key] {
				if at == pi {
					vals[p.key], _ = effectValue(p, v) // checked above
				}
			}
		}
		pass := map[string]any{"id": b.next(), "constantshadervalues": vals}
		if len(u.Options) > 0 {
			pass["combos"] = u.Options
		}
		if pi == 0 && (maskName != "" || flowName != "") {
			tx := make([]any, max(e.MaskSlot, e.FlowSlot)+1)
			if maskName != "" {
				tx[e.MaskSlot] = maskName
			}
			if flowName != "" {
				tx[e.FlowSlot] = flowName
			}
			pass["textures"] = tx
		}
		passes[pi] = pass
	}
	return func(vis map[string]any) map[string]any {
		return map[string]any{"file": e.file, "id": effectID, "name": "", "passes": passes, "visible": vis}
	}, nil
}

// layer adds one picture layer, its effects and the patches that carry
// effects limited to an area.
func (b *sceneBuilder) layer(li int, l SceneLayer) error {
	W, H, pl, spec, dir, cat := b.W, b.H, b.pl, b.spec, b.dir, b.cat
	pic := toNRGBA(l.Image)
	pw, ph := pic.Rect.Dx(), pic.Rect.Dy()
	var scale float64
	if l.Width > 0 {
		scale = l.Width * float64(W) / float64(pw)
	} else {
		scale = pl.cover(pw, ph)
	}
	// store the picture at the size it is shown: effects run at the
	// texture's resolution, so a 4K picture on a 1080p canvas costs four
	// times the work for nothing. Pixel art keeps its texels.
	if spec.Pixelated {
		if k := PixelSize(pic); k > 1 {
			pic = unscale(pic, k)
			scale *= float64(k)
			pw, ph = pic.Rect.Dx(), pic.Rect.Dy()
		}
	} else if scale < 0.98 {
		tw, th := max(1, int(math.Round(float64(pw)*scale))), max(1, int(math.Round(float64(ph)*scale)))
		if l.Width == 0 {
			// a covering picture is centered: with the canvas's parity its
			// edges fall on whole pixels; otherwise every texel is sampled
			// between two screen pixels and the whole picture looks soft
			tw += (W - tw) & 1
			th += (H - th) & 1
		}
		pic = resize(pic, tw, th, false)
		if pic.Opaque() {
			// area averaging softens; a light unsharp mask restores the
			// detail a 4K photo had at screen size
			pic = sharpen(pic, 0.35)
		}
		if l.Width == 0 {
			// both sides still reach past the canvas: one texel to one
			// screen pixel (a side bumped for parity changes the aspect
			// by at most a pixel, so no single scale fits both exactly)
			scale = math.Max(1, pl.cover(tw, th))
		} else {
			scale *= float64(pw) / float64(tw)
		}
		pw, ph = tw, th
	}
	// pixel art stays lossless: JPEG put colors between the palette's
	if err := writePicture(dir, l.Name, pic, TexOptions{Mips: !spec.Pixelated, Point: spec.Pixelated, Lossless: spec.Pixelated}); err != nil {
		return fmt.Errorf("layer %q: %v", l.Name, err)
	}

	cx, cy := 0.5, 0.5
	if l.Width > 0 {
		cx, cy = l.X, l.Y
	}
	where := pl.place(cx*float64(W), cy*float64(H))
	if li == 0 {
		where.w, where.h, where.texel = float64(pw)*scale, float64(ph)*scale, scale
		b.bgPlace, b.bgPic = &where, pic
	}
	sx := scale
	if l.Flip {
		sx = -scale
	}
	obj := map[string]any{
		"id": b.next(), "name": l.Name, "image": "models/" + l.Name + ".json",
		"origin": where.origin(), "size": vec2(float64(pw), float64(ph)),
		"scale": vec(sx, scale, 1), "angles": "0.00000 0.00000 0.00000", "visible": true,
		"parallaxDepth": vec2(l.Depth, l.Depth),
	}
	if l.Alpha > 0 && l.Alpha < 1 {
		obj["alpha"] = l.Alpha
	}
	if l.Motion != "" && l.Motion != "none" {
		snap := 0.0
		if spec.Pixelated {
			snap = scale // move whole texels so pixel art stays on its grid
		}
		addMotion(obj, l, where, float64(pw)*scale, float64(ph)*scale, W, H, snap, pl)
	} else {
		pl.follow(obj, where, l.Depth, l.Width == 0, true, pixelSnap(spec.Pixelated, scale))
	}

	// An effect runs over the whole texture of the object it is on,
	// whatever its mask covers: on a slow GPU each one over a 1080p
	// layer cost about 10 ms a frame. Effects that stay inside their
	// area therefore get a patch of their own: the area's part of the
	// picture, placed exactly over it, so they cost only that part.
	var effects []any
	var patches []patch
	for ei, u := range l.Effects {
		e := cat.Effects[u.Effect]
		label := e.Title
		if len(spec.Layers) > 1 {
			label += " (" + l.Name + ")"
		}
		if b.effectCount[u.Effect] > 1 {
			b.seen[u.Effect]++
			label += fmt.Sprintf(" %d", b.seen[u.Effect])
		}
		key := fmt.Sprintf("%s%s_%s", scenePropPrefix, strings.ReplaceAll(l.Name, "-", ""), u.Effect)
		if _, dup := b.props[key]; dup {
			key = fmt.Sprintf("%s%d", key, ei+1)
		}
		id := fmt.Sprintf("%s_%s_%d", l.Name, u.Effect, ei+1)
		vis := b.toggle(key, label, true)
		if tiles, ok := patchTiles(u, l, spec.Pixelated, pw, ph); ok {
			for ti, t := range tiles {
				pi := -1
				for k := range patches {
					if patches[k].box == t.box {
						pi = k
					}
				}
				if pi < 0 {
					patches = append(patches, patch{tile: t})
					pi = len(patches) - 1
				}
				// tiles of one area share its switch
				tid := id
				if len(tiles) > 1 {
					tid = fmt.Sprintf("%s_%d", id, ti+1)
				}
				patches[pi].uses = append(patches[pi].uses, patchUse{u: u, id: tid, vis: vis})
			}
			continue
		}
		fx, err := b.effect(u, id, pw, ph)
		if err != nil {
			return err
		}
		effects = append(effects, fx(vis))
	}
	if len(effects) > 0 {
		obj["effects"] = effects
	}
	b.objects = append(b.objects, obj)
	b.res.Layers = append(b.res.Layers, l.Name)
	return b.patchObjects(l, pic, patches, where, scale, obj["alpha"])
}

// patchObjects adds the patches of one layer: each a piece of its picture
// placed exactly over the layer, carrying the effects that stay inside it.
func (b *sceneBuilder) patchObjects(l SceneLayer, pic *image.NRGBA, patches []patch, where placed, scale float64, alpha any) error {
	pl, spec, dir, cat := b.pl, b.spec, b.dir, b.cat
	pw, ph := pic.Rect.Dx(), pic.Rect.Dy()
	sx := scale
	if l.Flip {
		sx = -scale
	}
	for k, pt := range patches {
		box := pt.box
		name := fmt.Sprintf("%s-patch%d", l.Name, k+1)
		sub := cropPatch(pic, pt.tile, pt.areas())
		if err := writePicture(dir, name, sub, TexOptions{Lossless: true, Point: spec.Pixelated}); err != nil {
			return err
		}
		// the patch's center on the canvas, with the layer's placement
		dx := (float64(box.Min.X+box.Max.X)/2 - float64(pw)/2) * scale
		dy := (float64(box.Min.Y+box.Max.Y)/2 - float64(ph)/2) * scale
		if l.Flip {
			dx = -dx
		}
		at := pl.place(where.x+dx, where.y+dy)
		po := map[string]any{
			"id": b.next(), "name": name, "image": "models/" + name + ".json",
			"origin": at.origin(), "size": vec2(float64(box.Dx()), float64(box.Dy())),
			"scale": vec(sx, scale, 1), "angles": "0.00000 0.00000 0.00000", "visible": true,
			"parallaxDepth": vec2(l.Depth, l.Depth),
		}
		if alpha != nil {
			po["alpha"] = alpha
		}
		pl.follow(po, at, l.Depth, l.Width == 0, true, pixelSnap(spec.Pixelated, scale))
		var pe []any
		for _, pu := range pt.uses {
			k := float64(pw) / float64(box.Dx())
			fx, err := b.effect(pu.u.within(box, pw, ph).scaled(cat.Effects[pu.u.Effect], k), pu.id, box.Dx(), box.Dy())
			if err != nil {
				return err
			}
			pe = append(pe, fx(pu.vis))
		}
		po["effects"] = pe
		b.objects = append(b.objects, po)
	}
	return nil
}

// particles adds Wallpaper Engine's particle presets with their overrides.
func (b *sceneBuilder) particles() error {
	W, H, pl, spec, dir, cat := b.W, b.H, b.pl, b.spec, b.dir, b.cat
	partCount := map[string]int{}
	for _, p := range spec.Particles {
		g := cat.Particles[p.Preset]
		v, _ := g.Variant(p.Variant)
		for _, dep := range v.deps {
			src, err := SafeJoin(g.dir, dep)
			if err != nil || !fileExists(src) {
				return fmt.Errorf("particles %s: preset file %s is missing from the install", p.Preset, dep)
			}
			dst, err := SafeJoin(dir, dep)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			if err := copyFile(src, dst); err != nil {
				return err
			}
		}
		partCount[p.Preset]++
		key := fmt.Sprintf("%s%s%d", scenePropPrefix, p.Preset, partCount[p.Preset])
		x, y := p.X, p.Y
		if x == 0 && y == 0 {
			x, y = 0.5, 0.5
		}
		sc := p.Scale
		if sc == 0 {
			sc = float64(W) / 1920
		}
		where := pl.place(x*float64(W), y*float64(H))
		var vis map[string]any
		for k, raw := range v.objects {
			var obj map[string]any
			if err := json.Unmarshal(raw, &obj); err != nil {
				return fmt.Errorf("particles %s: preset object: %v", p.Preset, err)
			}
			obj["id"] = b.next()
			obj["origin"] = where.origin()
			obj["scale"] = vec(sc, sc, 1)
			obj["parallaxDepth"] = vec2(p.Depth, p.Depth)
			pl.follow(obj, where, p.Depth, false, false, 0)
			if k == 0 {
				vis = b.toggle(key, v.Name, true)
			}
			obj["visible"] = vis
			over := map[string]any{}
			for name, f := range map[string]float64{"count": p.Count, "rate": p.Rate, "size": p.Size, "speed": p.Speed, "alpha": p.Alpha, "lifetime": p.Lifetime} {
				if f > 0 {
					over[name] = f
				}
			}
			if p.Color != "" {
				r, g, b := hexRGB(p.Color)
				over["colorn"] = fmt.Sprintf("%.5f %.5f %.5f", r, g, b)
			}
			if len(over) > 0 {
				over["id"] = b.next()
				obj["instanceoverride"] = over
			}
			b.objects = append(b.objects, obj)
		}
	}
	return nil
}

// stars adds the star fields, placed over the background.
func (b *sceneBuilder) stars() error {
	W, H, pl, spec, dir := b.W, b.H, b.pl, b.spec, b.dir
	for i, st := range spec.Stars {
		if b.bgPlace == nil {
			return errors.New("stars need a background picture")
		}
		texel := 0.0
		if spec.Pixelated {
			texel = b.bgPlace.texel
		}
		obj, err := starField(dir, i, st, *b.bgPlace, spec.Layers[0].Depth, H, texel)
		if err != nil {
			return err
		}
		pl.follow(obj, pl.place(float64(W)/2, float64(H)/2), spec.Layers[0].Depth, true, false, 0)
		obj["id"] = b.next()
		key := fmt.Sprintf("%sstars%d", scenePropPrefix, i+1)
		label := "Twinkling stars"
		if len(spec.Stars) > 1 {
			label = fmt.Sprintf("Twinkling stars %d", i+1)
		}
		obj["visible"] = b.toggle(key, label, true)
		b.objects = append(b.objects, obj)
	}
	return nil
}

// general is scene.json's general section: the canvas, clear color, bloom.
// Wallpaper Engine's camera parallax stays off: scripts move the layers.
func (b *sceneBuilder) general() map[string]any {
	W, H, spec := b.W, b.H, b.spec
	clear := [3]float64{0, 0, 0}
	if spec.Clear != "" {
		clear[0], clear[1], clear[2] = hexRGB(spec.Clear)
	}
	general := map[string]any{
		"ambientcolor": "0.30000 0.30000 0.30000", "skylightcolor": "0.30000 0.30000 0.30000",
		"clearcolor": vec(clear[0], clear[1], clear[2]), "clearenabled": true,
		"bloom": false, "bloomstrength": 2.0, "bloomthreshold": 0.65,
		"camerafade": true, "camerapreview": true, "cameraparallax": false,
		"cameraparallaxamount": 0.5, "cameraparallaxdelay": 0.1, "cameraparallaxmouseinfluence": 0.5,
		"camerashake": false, "fov": 50.0, "nearz": 0.01, "farz": 10000.0, "zoom": 1.0, "hdr": false,
		"orthogonalprojection": map[string]any{"width": W, "height": H},
	}
	if spec.Bloom != nil {
		general["bloom"] = true
		if spec.Bloom.Strength > 0 {
			general["bloomstrength"] = spec.Bloom.Strength
		}
		if spec.Bloom.Threshold > 0 {
			general["bloomthreshold"] = spec.Bloom.Threshold
		}
	}
	return general
}

// writeSceneProject writes project.json, keeping fields and properties
// that the scene build does not own (a Workshop id, a scheme color).
func writeSceneProject(dir string, spec SceneSpec, toggles map[string]any) error {
	path := filepath.Join(dir, "project.json")
	// a project.json that cannot be read is an error, not a fresh start: it
	// may hold a Workshop id, and the failed build puts the scene back
	doc := map[string]json.RawMessage{}
	if data, err := os.ReadFile(path); err == nil {
		if err := decodeStrict(stripBOM(data), &doc); err != nil {
			return fmt.Errorf("project.json: %w", err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	set := func(k string, v any) { doc[k] = mustJSON(v) }
	set("type", "scene")
	set("preview", "preview.jpg")
	set("file", "scene.json")
	if spec.Title != "" {
		set("title", spec.Title)
	}
	if spec.Description != "" {
		set("description", spec.Description)
	}
	if len(spec.Tags) > 0 {
		set("tags", spec.Tags)
	} else if _, ok := doc["tags"]; !ok {
		set("tags", []string{"Landscape"})
	}
	if spec.Title == "" {
		if _, ok := doc["title"]; !ok {
			return errors.New("title is required")
		}
	}

	general := map[string]json.RawMessage{}
	if raw, ok := doc["general"]; ok {
		if err := decodeStrict(raw, &general); err != nil {
			return fmt.Errorf("project.json general: %w", err)
		}
	}
	props := map[string]json.RawMessage{}
	if raw, ok := general["properties"]; ok {
		if err := decodeStrict(raw, &props); err != nil {
			return fmt.Errorf("project.json general.properties: %w", err)
		}
	}
	for k := range props {
		if strings.HasPrefix(k, scenePropPrefix) {
			delete(props, k)
		}
	}
	if _, ok := props["schemecolor"]; !ok {
		props["schemecolor"] = json.RawMessage(`{"order":0,"text":"ui_browse_properties_scheme_color","type":"color","value":"0 0 0"}`)
	}
	for k, v := range toggles {
		props[k] = mustJSON(v)
	}
	general["properties"] = mustJSON(props)
	doc["general"] = mustJSON(general)
	return writeJSON(path, doc)
}

// copyEffect copies an effect's definition and the files it depends on
// into the project, at the same paths they have in the install.
func copyEffect(dir string, e *SceneEffect) error {
	files := append([]string{"effect.json"}, e.deps...)
	for i, rel := range files {
		src, err := SafeJoin(e.dir, rel)
		if err != nil {
			return err
		}
		dstRel := rel
		if i == 0 {
			dstRel = e.file
		}
		dst, err := SafeJoin(dir, dstRel)
		if err != nil {
			return err
		}
		if fileExists(dst) {
			continue
		}
		if !fileExists(src) && i > 0 {
			// shared files live in the assets folder itself
			src, _ = SafeJoin(filepath.Dir(filepath.Dir(e.dir)), rel)
		}
		if !fileExists(src) {
			return fmt.Errorf("effect %s: file %s is missing from the install", e.ID, rel)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := copyFile(src, dst); err != nil {
			return err
		}
	}
	return nil
}

// amount is how far layers follow the mouse, Wallpaper Engine's default 0.5
// when not given.
func (p *SceneParallax) amount() float64 {
	if p.Amount > 0 {
		return p.Amount
	}
	return 0.5
}

// pixelSnap is the step pixel art moves in: one texel on the canvas.
func pixelSnap(pixelated bool, scale float64) float64 {
	if pixelated {
		return scale
	}
	return 0
}

// WriteThumbnail stores img as the project's library thumbnail,
// preview.jpg: 1024x576, cut to 16:9 around the point fx, fy (fractions of
// img). A thumbnail the project already has (perhaps a capture) is kept;
// written reports whether this one was stored. The caller points
// project.json at it. pixelated enlarges without smoothing.
func WriteThumbnail(dir string, img image.Image, fx, fy float64, pixelated bool) (written bool, err error) {
	if img == nil || fileExists(filepath.Join(dir, "preview.jpg")) {
		return false, nil
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	cw, ch := w, w*9/16
	if ch > h {
		cw, ch = h*16/9, h
	}
	x := min(max(0, int(fx*float64(w))-cw/2), w-cw)
	y := min(max(0, int(fy*float64(h))-ch/2), h-ch)
	cut := toNRGBA(subImage(img, image.Rect(b.Min.X+x, b.Min.Y+y, b.Min.X+x+cw, b.Min.Y+y+ch)))
	for cut.Rect.Dx() >= 2048 {
		cut = halve(cut)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, resize(cut, 1024, 576, pixelated), &jpeg.Options{Quality: 88}); err != nil {
		return false, err
	}
	return true, writeOwned(dir, "preview.jpg", buf.Bytes())
}

// subImage is img's part r, sharing its pixels where the type allows.
func subImage(img image.Image, r image.Rectangle) image.Image {
	if s, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return s.SubImage(r)
	}
	return img
}

// polygonMask paints polygons (fractions of a w x h layer) white on black
// at up to 2048 px, with soft edges. Several polygons add up.
func polygonMask(polys [][][2]float64, w, h int, feather float64) *image.Gray {
	k := math.Min(1, 2048/float64(max(w, h)))
	mw, mh := max(16, int(math.Round(float64(w)*k))), max(16, int(math.Round(float64(h)*k)))
	cov := make([]float64, mw*mh)
	const sub = 4 // rows sampled per pixel row
	xs := make([]float64, 0, 64)
	for _, poly := range polys {
		n := len(poly)
		for y := 0; y < mh; y++ {
			for s := 0; s < sub; s++ {
				fy := (float64(y) + (float64(s)+0.5)/sub) / float64(mh)
				xs = xs[:0]
				for i := 0; i < n; i++ {
					a, b := poly[i], poly[(i+1)%n]
					if (a[1] <= fy) != (b[1] <= fy) {
						t := (fy - a[1]) / (b[1] - a[1])
						xs = append(xs, (a[0]+t*(b[0]-a[0]))*float64(mw))
					}
				}
				sort.Float64s(xs)
				for i := 0; i+1 < len(xs); i += 2 {
					spanCover(cov[y*mw:(y+1)*mw], xs[i], xs[i+1], 1.0/sub)
				}
			}
		}
	}
	if feather > 0 {
		r := int(math.Round(feather * float64(min(mw, mh)) / 2))
		for pass := 0; pass < 3 && r > 0; pass++ {
			boxBlur(cov, mw, mh, r)
		}
	}
	m := image.NewGray(image.Rect(0, 0, mw, mh))
	for i, c := range cov {
		m.Pix[i] = uint8(math.Round(math.Min(1, c) * 255))
	}
	return m
}

// spanCover adds weight to the pixels between x0 and x1, partly at the ends.
func spanCover(row []float64, x0, x1, weight float64) {
	x0, x1 = math.Max(0, x0), math.Min(float64(len(row)), x1)
	if x1 <= x0 {
		return
	}
	i0, i1 := int(x0), int(math.Ceil(x1))-1
	for i := i0; i <= i1 && i < len(row); i++ {
		lo, hi := math.Max(x0, float64(i)), math.Min(x1, float64(i+1))
		if hi > lo {
			row[i] = math.Min(1, row[i]+weight*(hi-lo))
		}
	}
}

func boxBlur(v []float64, w, h, r int) {
	n := float64(2*r + 1)
	tmp := make([]float64, len(v))
	for y := 0; y < h; y++ {
		row, out := v[y*w:(y+1)*w], tmp[y*w:(y+1)*w]
		sum := 0.0
		for i := -r; i <= r; i++ {
			sum += row[clampInt(i, 0, w-1)]
		}
		for x := range out {
			out[x] = sum / n
			sum += row[clampInt(x+r+1, 0, w-1)] - row[clampInt(x-r, 0, w-1)]
		}
	}
	// down the columns with one row of running sums, reading rows in order
	sums := make([]float64, w)
	for i := -r; i <= r; i++ {
		src := tmp[clampInt(i, 0, h-1)*w:]
		for x := range sums {
			sums[x] += src[x]
		}
	}
	for y := 0; y < h; y++ {
		dst := v[y*w : (y+1)*w]
		add, sub := tmp[clampInt(y+r+1, 0, h-1)*w:], tmp[clampInt(y-r, 0, h-1)*w:]
		for x := range dst {
			dst[x] = sums[x] / n
			sums[x] += add[x] - sub[x]
		}
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func writeOwned(dir, rel string, data []byte) error {
	full, err := SafeJoin(dir, rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

func writeOwnedJSON(dir, rel string, v any) error {
	data, err := json.MarshalIndent(v, "", "\t")
	if err != nil {
		return err
	}
	return writeOwned(dir, rel, data)
}

func vec(x, y, z float64) string { return fmt.Sprintf("%.5f %.5f %.5f", x, y, z) }
func vec2(x, y float64) string   { return fmt.Sprintf("%.5f %.5f", x, y) }
func round5(f float64) float64   { return math.Round(f*1e5) / 1e5 }

func hexRGB(s string) (float64, float64, float64) {
	s = strings.TrimPrefix(s, "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	v, _ := strconv.ParseUint(s, 16, 32)
	return float64(v>>16&255) / 255, float64(v>>8&255) / 255, float64(v&255) / 255
}
