package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
	"github.com/erenisci/promptpaper-mcp/internal/media"
	"github.com/erenisci/promptpaper-mcp/internal/vision"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

type animateIn struct {
	Project     string           `json:"project,omitempty" jsonschema:"name of a project made by animate_image to rebuild in place with this call's settings (for adjusting areas, effects and layers); omit to make a new project"`
	Title       string           `json:"title,omitempty" jsonschema:"short human readable title; required for a new project, optional when rebuilding"`
	Description string           `json:"description,omitempty"`
	Image       string           `json:"image,omitempty" jsonschema:"the picture to animate: absolute path on this computer or http(s) URL; when rebuilding, omit it to keep the current picture or give another; leave empty on a new project for effects on a plain background"`
	Focus       []float64        `json:"focus,omitempty" jsonschema:"[x, y] point of the picture that must stay in view when it is cropped to the screen, 0 to 1, default [0.5, 0.5]; when rebuilding with the same picture, omit it to keep the current one"`
	Crop        []float64        `json:"crop,omitempty" jsonschema:"[left, top, right, bottom] part of the picture to use, as fractions; cuts away scanned borders or frames. When rebuilding with the same picture, omit it to keep the current crop; [0, 0, 1, 1] removes it"`
	Background  string           `json:"background,omitempty" jsonschema:"hex color behind the picture, default #0b0f12"`
	Analysis    string           `json:"analysis,omitempty" jsonschema:"the name analyze_picture returned for this picture: adds the blinking, breathing, hair and other living motion it found, with the cut-outs; when rebuilding with the same picture, omit it to keep the current one"`
	LeaveOut    []string         `json:"leave_out,omitempty" jsonschema:"ids of effects of the analysis to leave out, e.g. [\"strands_2\"]"`
	Pace        float64          `json:"pace,omitempty" jsonschema:"tempo of everything alive, 0.6 (a still lake at night) to 1.5 (a dance floor); omit to follow the water, weather and music in the picture"`
	Effects     []map[string]any `json:"effects,omitempty" jsonschema:"effects, each an object with type and options (see wallpaper_guide); areas and points are fractions of the picture, and an area can be the name of a thing analyze_picture outlined. To adjust one effect of the analysis give its id and only the options to change: {\"id\": \"strands_2\", \"size\": 0.01}"`
	Layers      []map[string]any `json:"layers,omitempty" jsonschema:"pictures placed over the background, usually PNGs with transparency; image is a path or URL, the other options are in wallpaper_guide"`
	Seed        int              `json:"seed,omitempty" jsonschema:"random seed for particle placement, default 1"`
	Pixelated   *bool            `json:"pixelated,omitempty" jsonschema:"true for pixel art: scale without smoothing so pixels stay crisp"`
	Tags        []string         `json:"tags,omitempty" jsonschema:"Workshop categories that fit, e.g. [\"Landscape\", \"Relaxing\"]; Wallpaper Engine shows and filters by them (see wallpaper_guide for the list)"`
}

type animateOut struct {
	Project    string               `json:"project" jsonschema:"project name to pass to other tools"`
	Path       string               `json:"path"`
	Image      string               `json:"image,omitempty"`
	Effects    []string             `json:"effects" jsonschema:"effect ids; each is also a toggle in Wallpaper Engine's settings"`
	Layers     []string             `json:"layers,omitempty"`
	Properties []we.PropertySummary `json:"properties"`
	Rebuilt    bool                 `json:"rebuilt,omitempty"`
	Next       string               `json:"next"`
}

func registerFXTools(s *mcp.Server) {
	cat, err := fx.Load()
	if err != nil {
		panic(err) // the catalog is embedded; a broken one is a build error
	}
	mcp.AddTool(s, &mcp.Tool{
		Name: "animate_image",
		Description: `Bring a still picture to life: the user's photo, artwork or game screenshot (or a plain background) plus tested effects and moving layers, in one call. ` +
			`Prefer this to hand-written code whenever the user wants a picture animated ("make the waterfall run", "add rain", "animate my artwork"). ` +
			`First look at the picture with inspect_media and grid: true: every area and point is in fractions of the picture (0,0 top left, 1,1 bottom right), so you can place them on the things that should move. ` +
			`Picture effects move the picture's own pixels: flow (clouds, waterfalls, rivers, smoke, hair in wind), sway (trees, grass, cloth), breathe (a sleeping animal or resting person), water (ripples, glints, reflections), ` +
			`stars (with shooting stars), lights (windows, lanterns, torches, eyes, magic), light_rays (beams from a sun, moon or window), bloom, aurora, cloud_shadows, haze, lightning, drift, parallax. ` +
			`Overlay effects draw on top: snow, rain, petals, leaves, fireflies, embers, dust, fog, tint, vignette. Options are in wallpaper_guide. ` +
			`An area is a rectangle [left, top, right, bottom], a polygon [[x, y], ...] or a list of polygons: trace the thing tightly (only the water, not the animals standing in it), zooming in with inspect_media where it meets something that must stay still; ` +
			`area edges then snap to the picture's own edges pixel by pixel. ` +
			`Example: {"title": "Mountain Lake", "image": "C:\\Users\\me\\Pictures\\lake.jpg", "effects": [{"type": "flow", "area": [0, 0, 1, 0.35], "speed": 0.2}, ` +
			`{"type": "flow", "area": [[0.40, 0.30], [0.43, 0.30], [0.44, 0.62], [0.41, 0.62]], "angle": 90, "speed": 2.5}, ` +
			`{"type": "water", "area": [[0, 0.7], [1, 0.68], [1, 1], [0, 1]]}, {"type": "sway", "area": [0.7, 0.3, 1, 0.75]}, {"type": "light_rays", "x": 0.6, "y": 0.1}]}. ` +
			`Layers are pictures on top, usually transparent PNGs, that can bob, float, sway, drift or patrol and play a strip of frames: ` +
			`{"image": "C:\\...\\airship.png", "x": 0.3, "y": 0.2, "width": 0.2, "motion": "patrol", "range": 0.25, "frames": 4}. ` +
			`The result includes a map of where every area and point lies on the picture: check it, then capture_wallpaper with motion: true to prove only what should move moves. ` +
			`To adjust, call again with project set to rebuild it in place. Every effect becomes a toggle and a strength slider in Wallpaper Engine's settings, after a global Speed.`,
		// destructive: with project it rewrites that project's page and settings
		Annotations: writes("Animate image", true, false, true),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in animateIn) (*mcp.CallToolResult, animateOut, error) {
		return animateImage(ctx, cat, in)
	})
}

func animateImage(ctx context.Context, cat *fx.Catalog, in animateIn) (*mcp.CallToolResult, animateOut, error) {
	if in.Project != "" {
		return rebuildAnimation(ctx, cat, in)
	}
	if strings.TrimSpace(in.Title) == "" {
		return nil, animateOut{}, fmt.Errorf("title is required for a new project (to rebuild one, set project)")
	}
	if in.Image == "" && len(in.Effects) == 0 && len(in.Layers) == 0 {
		return nil, animateOut{}, fmt.Errorf("give an image, effects or layers; to write your own page use create_web_wallpaper")
	}

	// Validate everything before touching the disk. Layer images are
	// checked by name now and replaced by their project paths after import.
	alive, err := prepare(cat, &in, "", nil, false)
	if err != nil {
		return nil, animateOut{}, err
	}
	cfg, sources, err := validated(cat, in)
	if err != nil {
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
	res, out, err := buildAnimation(ctx, cat, dir, in, cfg, sources, alive, nil, false)
	if err != nil {
		os.RemoveAll(dir) // a half-built project is worse than none
		return nil, animateOut{}, err
	}
	return res, out, nil
}

// prepare adds the living motion of the analysis, if there is one, to the
// call and turns the names of outlined things into areas.
func prepare(cat *fx.Catalog, in *animateIn, dir string, prev *fx.Config, same bool) (*living, error) {
	alive, err := readAnalysis(in, dir, prev, same)
	if err != nil {
		return nil, err
	}
	var st *vision.Study
	if alive != nil {
		if err := alive.merge(cat, in); err != nil {
			return nil, err
		}
		st = alive.study
	}
	return alive, nameAreas(cat, in.Effects, st)
}

// validated turns the request into an engine configuration and the layer
// sources, checking everything before anything is written.
func validated(cat *fx.Catalog, in animateIn) (fx.Config, []string, error) {
	if _, err := we.CanonicalTags(in.Tags); err != nil {
		return fx.Config{}, nil, err
	}
	cfg := fx.Config{Focus: in.Focus, Crop: in.Crop, Background: in.Background, Seed: in.Seed, Pixelated: in.Pixelated != nil && *in.Pixelated, Pace: in.Pace, Effects: in.Effects}
	sources := make([]string, len(in.Layers))
	for i, l := range in.Layers {
		src, _ := l["image"].(string)
		if strings.TrimSpace(src) == "" {
			return cfg, nil, fmt.Errorf("layers[%d]: image is required (absolute path or URL)", i)
		}
		sources[i] = src
		copied := map[string]any{}
		for k, v := range l {
			copied[k] = v
		}
		cfg.Layers = append(cfg.Layers, copied)
	}
	return cfg, sources, cat.Normalize(&cfg)
}

// rebuildAnimation rewrites an animate_image project in place: new page and
// settings, pictures imported again only when they are not already in it.
// Settings of effects that are gone are removed.
func rebuildAnimation(ctx context.Context, cat *fx.Catalog, in animateIn) (*mcp.CallToolResult, animateOut, error) {
	dir, _, err := projectDir(in.Project)
	if err != nil {
		return nil, animateOut{}, err
	}
	prev, err := fx.ReadConfig(filepath.Join(dir, "index.html"))
	if err != nil {
		// a page written by hand (fx added with add_library) is never replaced
		return nil, animateOut{}, fmt.Errorf("%s was not made by animate_image (%v); make a new one by leaving project empty", in.Project, err)
	}
	same := keepSettings(&in, prev)
	alive, err := prepare(cat, &in, dir, &prev, same)
	if err != nil {
		return nil, animateOut{}, err
	}
	cfg, sources, err := validated(cat, in)
	if err != nil {
		return nil, animateOut{}, err
	}
	if in.Title == "" {
		if p, err := we.ReadProject(dir); err == nil {
			in.Title = p.Title // the page keeps the project's title
		}
	}
	// a rebuild that fails half way puts the page and settings back
	restore := backup(dir, "index.html", "project.json")
	res, out, err := buildAnimation(ctx, cat, dir, in, cfg, sources, alive, &prev, same)
	if err != nil {
		restore()
	}
	return res, out, err
}

// stillThings must never move in an animated picture; both the animate and
// the capture tool tell Claude to check them in the motion map.
const stillThings = "people, animals, buildings, rocks and mountains"

// keepSettings fills in what a rebuild leaves out from the current page, so
// adjusting one effect does not reset the picture's crop, focus or pixel mode.
// Crop and focus belong to a picture and are kept only with the same picture,
// which it reports.
func keepSettings(in *animateIn, prev fx.Config) (same bool) {
	same = in.Image == "" || filepath.ToSlash(filepath.Clean(in.Image)) == prev.Image
	if in.Image == "" {
		in.Image = prev.Image
	}
	if same {
		if in.Crop == nil {
			in.Crop = prev.Crop
		}
		if in.Focus == nil {
			in.Focus = prev.Focus
		}
		if in.Pixelated == nil {
			in.Pixelated = &prev.Pixelated
		}
	}
	if in.Background == "" {
		in.Background = prev.Background
	}
	if in.Seed == 0 {
		in.Seed = prev.Seed
	}
	return same
}

// backup keeps the named files of dir in memory and returns a function that
// writes them back and removes files that appeared in assets/ since, so a
// failed rebuild leaves no half-imported pictures or sounds behind.
func backup(dir string, names ...string) func() {
	saved := map[string][]byte{}
	for _, n := range names {
		if data, err := os.ReadFile(filepath.Join(dir, n)); err == nil {
			saved[n] = data
		}
	}
	assets := filepath.Join(dir, "assets")
	had := map[string]bool{}
	entries, _ := os.ReadDir(assets)
	for _, e := range entries {
		had[e.Name()] = true
	}
	return func() {
		for n, data := range saved {
			_ = os.WriteFile(filepath.Join(dir, n), data, 0o644)
		}
		entries, _ := os.ReadDir(assets)
		for _, e := range entries {
			if !had[e.Name()] && !e.IsDir() {
				_ = os.Remove(filepath.Join(assets, e.Name()))
			}
		}
	}
}

// assetFiles lists the project files a page uses: its picture, its layers'
// pictures and its sound files.
func assetFiles(cat *fx.Catalog, cfg fx.Config) []string {
	var files []string
	if cfg.Image != "" {
		files = append(files, cfg.Image)
	}
	for _, f := range []string{cfg.Plate, cfg.Depth, cfg.Study} {
		if f != "" {
			files = append(files, f)
		}
	}
	for _, c := range cfg.Cutouts {
		files = append(files, c.Mask)
	}
	files = append(files, cfg.Maps...)
	for _, l := range cfg.Lids {
		files = append(files, l.Image)
	}
	for _, l := range cfg.Layers {
		if s, ok := l["image"].(string); ok {
			files = append(files, s)
		}
	}
	for _, f := range cat.Files(cfg) {
		if s, ok := cfg.Effects[f.Effect][f.Option].(string); ok {
			files = append(files, s)
		}
	}
	return files
}

// dropUnused removes the assets the replaced page used that the new one does
// not, so a rebuild with a new or re-imported picture leaves no copies behind.
// Only files under assets/ are touched. Names are compared without case,
// as Windows opens them: "Assets/Source.jpg" is the same file.
func dropUnused(dir string, old, used []string) {
	key := func(f string) string { return strings.ToLower(path.Clean(filepath.ToSlash(f))) }
	keep := map[string]bool{}
	for _, f := range used {
		keep[key(f)] = true
	}
	for _, f := range old {
		if keep[key(f)] || !strings.HasPrefix(key(f), "assets/") {
			continue
		}
		if full, err := we.SafeJoin(dir, f); err == nil {
			_ = os.Remove(full)
		}
	}
}

// inProject returns source as a project path when it already names a file
// inside dir (rebuilding), or "".
func inProject(dir, source string) string {
	if filepath.IsAbs(source) || strings.Contains(source, "://") {
		return ""
	}
	full, err := we.SafeJoin(dir, source)
	if err != nil {
		return ""
	}
	if st, err := os.Stat(full); err == nil && !st.IsDir() {
		return filepath.ToSlash(filepath.Clean(source))
	}
	return ""
}

// buildAnimation writes the page and settings of dir. prev is the page being
// replaced when rebuilding (nil for a new project): settings of its effects
// that are gone are removed, and title and description change with the rest.
func buildAnimation(ctx context.Context, cat *fx.Catalog, dir string, in animateIn, cfg fx.Config, sources []string, alive *living, prev *fx.Config, same bool) (*mcp.CallToolResult, animateOut, error) {
	out := animateOut{Project: baseName(dir), Path: dir, Rebuilt: prev != nil}
	asset := func(src, kind string) (rel string, imported bool, err error) {
		if rel := inProject(dir, src); rel != "" {
			return rel, false, checkKind(filepath.Join(dir, filepath.FromSlash(rel)), src, kind)
		}
		if rel, err = importInto(ctx, dir, src, ""); err != nil {
			return "", false, err
		}
		return rel, true, checkKind(filepath.Join(dir, filepath.FromSlash(rel)), src, kind)
	}
	if in.Image != "" {
		rel, imported, err := asset(in.Image, media.KindImage)
		if err != nil {
			return nil, out, fmt.Errorf("image: %w", err)
		}
		cfg.Image, out.Image = rel, rel
		// the engine never needs more than 4K; a larger picture only delays
		// the start. Only a fresh copy is scaled, so rebuilds never lose
		// pixels, and pixel art keeps its exact pixels.
		if imported && !cfg.Pixelated {
			if _, err := media.Shrink(filepath.Join(dir, filepath.FromSlash(rel)), cfg.Crop, media.ShrinkSide); err != nil {
				return nil, out, fmt.Errorf("image: %w", err)
			}
		}
	}
	if alive != nil {
		if err := alive.install(ctx, dir, &cfg, prev); err != nil {
			return nil, out, fmt.Errorf("analysis: %w", err)
		}
	}
	if err := measureDepth(dir, &cfg, prev, same); err != nil {
		return nil, out, err
	}
	for i, src := range sources {
		rel, _, err := asset(src, media.KindImage)
		if err != nil {
			return nil, out, fmt.Errorf("layers[%d]: %w", i, err)
		}
		cfg.Layers[i]["image"] = rel
		out.Layers = append(out.Layers, rel)
	}
	for _, f := range cat.Files(cfg) {
		e := cfg.Effects[f.Effect]
		rel, _, err := asset(e[f.Option].(string), media.KindAudio)
		if err != nil {
			return nil, out, fmt.Errorf("effects[%d] (%v): %s: %w", f.Effect, e["type"], f.Option, err)
		}
		e[f.Option] = rel
	}

	files, err := fx.ProjectFiles()
	if err != nil {
		return nil, out, err
	}
	if _, err := installFiles(dir, files); err != nil {
		return nil, out, err
	}
	title := in.Title
	if title == "" {
		title = out.Project
	}
	page, err := fx.HTML(title, cfg)
	if err != nil {
		return nil, out, err
	}
	if _, err := we.WriteFile(dir, "index.html", page); err != nil {
		return nil, out, err
	}
	props := cat.Properties(cfg)
	update := we.ProjectUpdate{Properties: props, Tags: in.Tags}
	audio := cat.UsesAudio(cfg)
	if audio {
		update.AudioReactive = &audio
	}
	if prev != nil {
		for name := range cat.Properties(*prev) {
			if _, keep := props[name]; !keep {
				update.RemoveProperties = append(update.RemoveProperties, name)
			}
		}
		update.AudioReactive = &audio
		if in.Title != "" {
			update.Title = &in.Title
		}
		if in.Description != "" {
			update.Description = &in.Description
		}
	}
	summary, err := we.UpdateProject(dir, update)
	if err != nil {
		return nil, out, err
	}
	if prev != nil {
		dropUnused(dir, assetFiles(cat, *prev), assetFiles(cat, cfg))
	}
	// a library thumbnail from the picture until a capture replaces it; a
	// wallpaper without one still works, so a failure is not an error
	if cfg.Image != "" {
		_ = picturePreview(dir, cfg)
	}
	for _, e := range cfg.Effects {
		out.Effects = append(out.Effects, fmt.Sprint(e["id"]))
	}
	out.Properties = summary
	out.Next = "Check the map below: every area and point must sit on the thing it animates. Then capture_wallpaper with wait_ms: 5000 and motion: true (the effects fade in over the first seconds): " +
		stillThings + " must stay grey in the motion map. " +
		"To adjust, call animate_image again with project: \"" + out.Project + "\" (pictures already in the project can be given as their assets/ path)."
	if warn := softPicture(dir, cfg); warn != "" {
		out.Next = warn + " " + out.Next
	}
	if warn := tooStill(cfg); warn != "" {
		out.Next = warn + " " + out.Next
	}

	res := &mcp.CallToolResult{}
	if cfg.Image != "" {
		if shapes := shapesOf(cfg); len(shapes) > 0 {
			if img, err := media.RegionMap(filepath.Join(dir, filepath.FromSlash(cfg.Image)), cfg.Crop, mapSide, shapes); err == nil {
				data, _ := json.Marshal(out)
				res.Content = []mcp.Content{
					&mcp.TextContent{Text: string(data)},
					&mcp.ImageContent{Data: img, MIMEType: "image/jpeg"},
				}
				return res, out, nil
			}
		}
	}
	return nil, out, nil
}

// checkKind makes sure the file at path is the kind of media expected.
func checkKind(path, source, kind string) error {
	info, err := media.Inspect(path)
	if err != nil {
		return err
	}
	if info.Kind != kind {
		return fmt.Errorf("%s is not %s file (%s)", filepath.Base(source), article(kind), strings.Join(media.Extensions(kind), ", "))
	}
	return nil
}

func article(kind string) string {
	if strings.IndexAny(kind[:1], "aeiou") == 0 {
		return "an " + kind
	}
	return "a " + kind
}

func fxInfo() libraryInfo {
	return libraryInfo{
		Name:    fx.Name,
		Version: "2",
		License: "MIT (part of Promptpaper)",
		Summary: "Promptpaper's effect engine. WebGL picture effects (flow, sway, water with reflections, stars and shooting stars, lights, light rays, bloom, aurora, cloud shadows, heat haze, lightning, slow zoom, mouse parallax), overlay effects (snow, rain, petals, leaves, fireflies, embers, dust, fog, color grade, vignette) and moving picture layers with frame animation. animate_image uses it.",
		Usage:   `<script src="lib/promptpaper-fx/fx.js"></script> then <script>PromptpaperFX.start({image: "assets/x.jpg", effects: [{type: "snow"}], layers: []});</script>. Options: wallpaper_guide effects.`,
	}
}

// shapesOf lists where each effect acts on the picture, for the map
// animate_image returns: areas as polygons, light points and the source of
// light rays. Overlay effects that cover the whole picture are left out.
func shapesOf(cfg fx.Config) []media.Shape {
	var out []media.Shape
	for _, e := range cfg.Effects {
		s := media.Shape{Label: fmt.Sprint(e["id"])}
		for _, name := range []string{"eyes", "nose", "jaw"} {
			s.Polygons = append(s.Polygons, polygonsOf(e[name])...)
		}
		if a, ok := e["area"]; ok {
			s.Polygons = polygonsOf(a)
			if len(s.Polygons) == 1 && isWhole(s.Polygons[0]) {
				s.Polygons = nil
			}
		}
		for _, name := range []string{"points", "line", "pivot", "at"} {
			pts, _ := e[name].([]any)
			for _, p := range pts {
				if xy, ok := p.([]float64); ok && len(xy) >= 2 {
					s.Points = append(s.Points, [2]float64{xy[0], xy[1]})
				}
			}
		}
		if e["type"] == "light_rays" {
			x, _ := e["x"].(float64)
			y, _ := e["y"].(float64)
			s.Points = append(s.Points, [2]float64{x, y})
		}
		if len(s.Polygons) > 0 || len(s.Points) > 0 {
			out = append(out, s)
		}
	}
	for i, l := range cfg.Layers {
		x, _ := l["x"].(float64)
		y, _ := l["y"].(float64)
		out = append(out, media.Shape{Label: fmt.Sprintf("layer_%d", i+1), Points: [][2]float64{{x, y}}})
	}
	return out
}

// polygonsOf reads a normalized area: [l, t, r, b], one polygon or several.
func polygonsOf(a any) [][][2]float64 {
	switch v := a.(type) {
	case []float64:
		if len(v) == 4 {
			return [][][2]float64{{{v[0], v[1]}, {v[2], v[1]}, {v[2], v[3]}, {v[0], v[3]}}}
		}
	case []any:
		if len(v) == 0 {
			return nil
		}
		if _, ok := v[0].([]float64); ok {
			return [][][2]float64{points(v)}
		}
		var out [][][2]float64
		for _, p := range v {
			if poly, ok := p.([]any); ok {
				out = append(out, points(poly))
			}
		}
		return out
	}
	return nil
}

func points(list []any) [][2]float64 {
	out := make([][2]float64, 0, len(list))
	for _, p := range list {
		if xy, ok := p.([]float64); ok && len(xy) == 2 {
			out = append(out, [2]float64{xy[0], xy[1]})
		}
	}
	return out
}

func isWhole(poly [][2]float64) bool {
	if len(poly) != 4 {
		return false
	}
	return poly[0] == [2]float64{0, 0} && poly[2] == [2]float64{1, 1}
}

// movers are the effects that visibly move the part of the picture in their
// area. Lights, glows and small particles do not count: a picture with only
// those still looks like a still picture.
var movers = map[string]bool{
	"flow": true, "sway": true, "water": true, "haze": true, "aurora": true, "cloud_shadows": true,
	"liquid": true, "billow": true, "flame": true, "screens": true, "strands": true, "wings": true,
	"snow": true, "rain": true, "petals": true, "leaves": true,
}

const enoughMotion = 0.15 // share of the picture

// tooStill says so when only a small part of the picture moves, the most
// common reason an animated picture disappoints.
func tooStill(cfg fx.Config) string {
	if cfg.Image == "" || len(cfg.Layers) > 0 {
		return ""
	}
	const w, h = 64, 36
	var moves [w * h]bool
	for _, e := range cfg.Effects {
		typ := fmt.Sprint(e["type"])
		if typ == "depth_camera" || typ == "glass_rain" || typ == "glide" {
			return ""
		}
		if !movers[typ] {
			continue
		}
		for _, poly := range polygonsOf(e["area"]) {
			for i := range moves {
				moves[i] = moves[i] || within(poly, (float64(i%w)+0.5)/w, (float64(i/w)+0.5)/h)
			}
		}
	}
	n := 0
	for _, m := range moves {
		if m {
			n++
		}
	}
	if share := float64(n) / (w * h); share < enoughMotion {
		return fmt.Sprintf("Only about %.0f%% of the picture visibly moves, so it will look like a still picture. Look for what else would move in it and add it: "+
			"clouds or smoke (billow), every tree and plant (sway), water, hair and cloth that hang free, weather that fits; depth_camera brings the whole scene to life when there is distance in it.", share*100)
	}
	return ""
}

// within tells whether a point lies inside a polygon.
func within(poly [][2]float64, x, y float64) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a[1] > y) != (b[1] > y) && x < (b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

// softPicture warns when the part of the picture on screen is smaller than a
// 1080p screen: it will look soft, and blurry on 4K. Pixel art scales up
// crisply, so it is exempt.
func softPicture(dir string, cfg fx.Config) string {
	if cfg.Image == "" || cfg.Pixelated {
		return ""
	}
	info, err := media.Inspect(filepath.Join(dir, filepath.FromSlash(cfg.Image)))
	if err != nil || info.Width == 0 {
		return ""
	}
	return media.SoftWarning(info.Width, info.Height, cfg.Crop)
}

// picturePreview stores the picture, cut to 16:9 around the focus as the
// wallpaper shows it, as the project's library thumbnail.
func picturePreview(dir string, cfg fx.Config) error {
	img, err := media.Load(filepath.Join(dir, filepath.FromSlash(cfg.Image)), cfg.Crop, 2048)
	if err != nil {
		return err
	}
	fx0, fy0 := 0.5, 0.5
	if len(cfg.Focus) == 2 {
		fx0, fy0 = cfg.Focus[0], cfg.Focus[1]
	}
	if written, err := we.WriteThumbnail(dir, img, fx0, fy0, cfg.Pixelated); !written {
		return err
	}
	return we.SetPreview(dir, "preview.jpg")
}
