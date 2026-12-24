package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
	"github.com/erenisci/promptpaper-mcp/internal/media"
	"github.com/erenisci/promptpaper-mcp/internal/vision"
)

type analyzeIn struct {
	Image   string        `json:"image,omitempty" jsonschema:"the picture: absolute path on this computer or http(s) URL"`
	Crop    []float64     `json:"crop,omitempty" jsonschema:"[left, top, right, bottom] part of the picture to use, as fractions; the same crop animate_image gets"`
	Parts   []vision.Part `json:"parts,omitempty" jsonschema:"what is alive or should move, each with its place in fractions of the (cropped) picture; read the places from inspect_media with grid: true, and zoom in for small things such as eyes"`
	Install bool          `json:"install,omitempty" jsonschema:"download the picture tools (once, free, about 900 MB, they run on this computer). Ask the user first"`
	Painter string        `json:"painter,omitempty" jsonschema:"install: download the painter (once, free, 3 GB, wants a graphics card with 4 GB); it closes the eyes of drawn or painted characters as an artist would, for faces whose lids is set. Offer it when a drawn picture shows a face, and ask the user first. remove: delete it again to free the space; finished wallpapers keep their eyes"`
}

type areaInfo struct {
	Name    string  `json:"name"`
	Quality float64 `json:"quality" jsonschema:"how sure the outline is, 0 to 1"`
	Cover   float64 `json:"cover" jsonschema:"share of the picture"`
}

type analyzeOut struct {
	Analysis string     `json:"analysis,omitempty" jsonschema:"pass this to animate_image as analysis"`
	Effects  []string   `json:"effects,omitempty" jsonschema:"the living motion animate_image will add, by effect id"`
	CutOuts  int        `json:"cut_outs,omitempty" jsonschema:"things cut out of the picture, with the background behind them filled in"`
	Areas    []areaInfo `json:"areas,omitempty" jsonschema:"outlined things: any effect's area can be one of these names"`
	Notes    []string   `json:"notes,omitempty"`
	Next     string     `json:"next"`
}

// analyzing lets one analysis run at a time: each uses half the processor
// and up to 2 GB of memory.
var analyzing sync.Mutex

func registerVisionTools(s *mcp.Server) {
	cat, err := fx.Load()
	if err != nil {
		panic(err) // the catalog is embedded; a broken one is a build error
	}
	mcp.AddTool(s, &mcp.Tool{
		Name: "analyze_picture",
		Description: `Find exactly what can come alive in a picture, before animate_image: measures the outline of each eye so it blinks in the right place, finds the chest that breathes, ` +
			`cuts out people and animals so they move over a filled-in background, and outlines any other thing so effects can use it by name. ` +
			`Use it for every picture with a person, animal, creature or anything that hangs, flies or flutters; and for precise outlines of water, sky or trees. ` +
			`Look at the picture with inspect_media and grid: true first (zoom in on faces), then point at the parts. Example for a portrait: ` +
			`{"image": "C:\\...\\girl.png", "parts": [{"kind": "face", "at": [0.48, 0.22], "size": 0.16, "lids": "lashes"}, {"kind": "hair", "at": [0.42, 0.15], "tip": [0.33, 0.55], "size": 0.09}, {"kind": "cloth", "at": [0.6, 0.6], "tip": [0.85, 0.7], "size": 0.1}, {"kind": "thing", "name": "sea", "at": [0.8, 0.5]}]}. ` +
			`For an animal: animal (the flank or chest), head, eye for each open eye, ear for each ear, tail, nose. ` +
			`One face entry gives blinking, breathing and a gently moving head; add one hair entry per lock that can swing, on both sides. ` +
			`It returns a map and close-ups of the eyes: check them, and call again with better points if an outline is off. ` +
			`Takes about 20 seconds and runs on this computer; nothing is uploaded.`,
		Annotations: writes("Analyze picture", false, true, true),
	}, func(ctx context.Context, req *mcp.CallToolRequest, in analyzeIn) (*mcp.CallToolResult, analyzeOut, error) {
		return analyzePicture(ctx, cat, in)
	})
}

func toolsMissing() (string, bool) {
	dir, err := vision.Dir()
	if err != nil {
		return err.Error(), true
	}
	m, bytes := vision.Missing(dir)
	if len(m) == 0 {
		return "", false
	}
	state := "are not installed yet"
	if len(m) < len(vision.Tools) {
		state = "are not complete (a new version of Promptpaper adds some, or a download stopped)"
	}
	return fmt.Sprintf("The picture tools %s. They are free, open models that run on this computer (%d MB to download once, into %s). "+
		"Tell the user what they are for and ask; after a yes call analyze_picture with install: true. Without them animate_image still works, but you trace every area by hand and living things stay simple.", state, bytes>>20, dir), true
}

func analyzePicture(ctx context.Context, cat *fx.Catalog, in analyzeIn) (*mcp.CallToolResult, analyzeOut, error) {
	switch in.Painter {
	case "":
	case "remove":
		freed, err := vision.RemovePainter()
		if err != nil {
			return nil, analyzeOut{}, err
		}
		if in.Image == "" {
			return nil, analyzeOut{Next: fmt.Sprintf("The painter is removed, %d MB are free again. Finished wallpapers keep their eyes; new ones get simpler lids.", freed>>20)}, nil
		}
	case "install":
		d, err := vision.StartInstallPainter(ctx, 45*time.Second)
		if err != nil {
			return nil, analyzeOut{}, fmt.Errorf("the download stopped: %w. What is finished is kept; call again with painter: install to go on", err)
		}
		if d.Running {
			return nil, analyzeOut{Next: fmt.Sprintf("Downloading in the background, %d MB to go. Call analyze_picture with painter: install again to go on waiting.", d.Bytes>>20)}, nil
		}
		if in.Image == "" {
			return nil, analyzeOut{Next: "The painter is ready: analyze_picture uses it for every drawn face that has lids set (lashes or plain), about half a minute each. painter: remove deletes it again."}, nil
		}
	default:
		return nil, analyzeOut{}, fmt.Errorf("painter must be install or remove, not %q", in.Painter)
	}
	if in.Install {
		d, err := vision.StartInstall(ctx, 45*time.Second)
		if err != nil {
			return nil, analyzeOut{}, fmt.Errorf("the download stopped: %w. What is finished is kept; call again with install: true to go on", err)
		}
		if d.Running {
			return nil, analyzeOut{Next: fmt.Sprintf("Downloading in the background, %d MB to go. Call analyze_picture with install: true again to go on waiting.", d.Bytes>>20)}, nil
		}
		if in.Image == "" {
			return nil, analyzeOut{Next: "The picture tools are ready. Call analyze_picture with image and parts."}, nil
		}
	}
	if err := vision.Check(in.Parts); err != nil {
		return nil, analyzeOut{}, err
	}
	if err := fx.CheckRect("crop", in.Crop, fx.MinCrop); err != nil {
		return nil, analyzeOut{}, err
	}
	if text, missing := toolsMissing(); missing {
		return nil, analyzeOut{Next: text}, nil
	}
	path, _, cleanup, err := resolveSource(ctx, in.Image)
	if err != nil {
		return nil, analyzeOut{}, err
	}
	defer cleanup()
	img, err := media.Load(path, in.Crop, media.ShrinkSide)
	if err != nil {
		return nil, analyzeOut{}, err
	}
	analyzing.Lock()
	defer analyzing.Unlock()
	e, err := vision.New()
	if err != nil {
		return nil, analyzeOut{}, err
	}
	defer e.Close()
	st, err := e.Study(img, in.Parts)
	if err != nil {
		return nil, analyzeOut{}, err
	}
	st.Crop = in.Crop
	// the effects must be ones animate_image takes
	cfg := fx.Config{}
	for _, spec := range roundTrip(st.Effects) {
		cfg.Effects = append(cfg.Effects, spec)
	}
	if err := cat.Normalize(&cfg); err != nil {
		return nil, analyzeOut{}, err
	}
	out := analyzeOut{CutOuts: len(st.Cutouts), Notes: st.Notes}
	if out.Analysis, err = st.Save(); err != nil {
		return nil, out, err
	}
	var shapes, parts []media.Shape
	for i, line := range st.CutLines {
		shapes = append(shapes, media.Shape{Label: fmt.Sprintf("cut-out %d", i+1), Polygons: line, Hollow: true})
	}
	shapes = append(shapes, shapesOf(cfg)...)
	for _, e := range cfg.Effects {
		id := fmt.Sprint(e["id"])
		if style, ok := e["style"].(string); ok {
			id += " (" + style + ")"
		}
		out.Effects = append(out.Effects, id)
	}
	names := make([]string, 0, len(st.Areas))
	for n := range st.Areas {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		a := st.Areas[n]
		out.Areas = append(out.Areas, areaInfo{Name: n, Quality: a.Quality, Cover: a.Cover})
		if s := (media.Shape{Label: n, Polygons: a.Area, Hollow: a.Part}); a.Part {
			parts = append(parts, s)
		} else {
			shapes = append(shapes, s)
		}
	}
	out.Next = "Check the map: every outline must sit on its thing"
	if len(st.Closeups) > 0 {
		out.Next += ", and in the close-ups the green line must follow the lids of each eye from corner to corner; an eye that is hidden or closed must not blink: name it with a point in not of its face"
	}
	out.Next += `. If one is off, call again with better points. Then call animate_image with the same image and analysis: "` + out.Analysis + `"; it adds this living motion by itself, so give only the other effects (water, sky, light, weather...), using the names above as areas.`

	data, _ := json.Marshal(out)
	res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}
	if m, err := media.RegionMapOf(img, nil, mapSide, shapes); err == nil {
		res.Content = append(res.Content, &mcp.ImageContent{Data: m, MIMEType: "image/jpeg"})
	}
	for _, box := range st.Faces[:min(len(st.Faces), 2)] {
		if m, err := media.RegionMapOf(img, box[:], faceSide, zoomed(parts, box)); err == nil {
			res.Content = append(res.Content, &mcp.ImageContent{Data: m, MIMEType: "image/jpeg"})
		}
	}
	if len(st.Closeups) > 0 {
		var boxes [][4]float64
		for _, b := range st.Closeups {
			boxes = append(boxes, b)
		}
		if m, err := media.Closeups(img, boxes, st.Eyes); err == nil {
			res.Content = append(res.Content, &mcp.ImageContent{Data: m, MIMEType: "image/jpeg"})
		}
	}
	return res, out, nil
}

// zoomed gives shapes in fractions of a box of the picture.
func zoomed(shapes []media.Shape, box vision.Box) []media.Shape {
	out := slices.Clone(shapes)
	for i, s := range out {
		out[i].Polygons = make([][]vision.Point, len(s.Polygons))
		for j, poly := range s.Polygons {
			for _, p := range poly {
				out[i].Polygons[j] = append(out[i].Polygons[j], vision.Point{(p[0] - box[0]) / (box[2] - box[0]), (p[1] - box[1]) / (box[3] - box[1])})
			}
		}
	}
	return out
}

// faceSide is the longest side of the map of a face, in pixels.
const faceSide = 640

// roundTrip gives effects the types decoded JSON has.
func roundTrip(effects []map[string]any) []map[string]any {
	data, _ := json.Marshal(effects)
	var out []map[string]any
	_ = json.Unmarshal(data, &out)
	return out
}

// living is an analysis on its way into a project.
type living struct {
	study *vision.Study
	// files to copy: the analysis' own (full paths), nil when the project
	// already has them
	files *vision.StudyFiles
}

// readAnalysis finds the analysis for this call: the one named, or on a
// rebuild with the same picture the one the project was built with.
func readAnalysis(in *animateIn, dir string, prev *fx.Config, same bool) (*living, error) {
	var l *living
	switch {
	case in.Analysis != "":
		f, err := vision.Open(in.Analysis)
		if err != nil {
			return nil, err
		}
		l = &living{study: f.Study, files: f}
	case prev != nil && same && prev.Study != "":
		full := filepath.Join(dir, filepath.FromSlash(prev.Study))
		st, err := vision.Read(full)
		if err != nil {
			return nil, fmt.Errorf("the project's analysis does not read (%v); call analyze_picture again", err)
		}
		l = &living{study: st}
	default:
		if len(in.LeaveOut) > 0 {
			return nil, errors.New("leave_out names effects of an analysis, but there is none")
		}
		return nil, nil
	}
	if len(in.Crop) == 0 {
		in.Crop = l.study.Crop
	}
	if !sameRect(in.Crop, l.study.Crop) {
		return nil, fmt.Errorf("the analysis was made with crop %v; give the same crop, or call analyze_picture again with the new one", l.study.Crop)
	}
	return l, nil
}

func sameRect(a, b []float64) bool {
	whole := func(r []float64) []float64 {
		if len(r) == 0 {
			return []float64{0, 0, 1, 1}
		}
		return r
	}
	a, b = whole(a), whole(b)
	for i := range a {
		if d := a[i] - b[i]; d > 1e-6 || d < -1e-6 {
			return false
		}
	}
	return true
}

// merge puts the living motion of the analysis before the effects of the
// call. An effect that names one of them by id only changes its options, a
// blink, breathe or muzzle of the call replaces the one found, and names of
// outlined things become their areas.
func (l *living) merge(cat *fx.Catalog, in *animateIn) error {
	var list []map[string]any
	at, count := map[string]int{}, map[string]int{}
	out := map[string]bool{}
	for _, id := range in.LeaveOut {
		out[id] = true
	}
	for _, e := range l.study.Effects {
		typ := fmt.Sprint(e["type"])
		count[typ]++
		id := typ
		if n := count[typ]; n > 1 {
			id = fmt.Sprintf("%s_%d", typ, n)
		}
		if out[id] {
			delete(out, id)
			continue
		}
		at[id] = len(list)
		list = append(list, e)
	}
	for id := range out {
		return fmt.Errorf("leave_out: the analysis has no effect %q", id)
	}
	replaced := map[int]bool{}
	var own []map[string]any
	for _, e := range in.Effects {
		typ, _ := e["type"].(string)
		id, _ := e["id"].(string)
		if i, ok := at[id]; ok && (typ == "" || typ == list[i]["type"]) {
			for k, v := range e {
				if k != "id" {
					list[i][k] = v
				}
			}
			continue
		}
		if i, ok := at[typ]; ok && cat.Effects[typ].Max == 1 {
			replaced[i] = true
		}
		own = append(own, e)
	}
	var all []map[string]any
	for i, e := range list {
		if !replaced[i] {
			all = append(all, e)
		}
	}
	in.Effects = append(all, own...)
	return nil
}

// nameAreas replaces names of outlined things by their outlines.
func nameAreas(cat *fx.Catalog, effects []map[string]any, st *vision.Study) error {
	for i, e := range effects {
		typ, _ := e["type"].(string)
		var standing []any
		for name, opt := range cat.Effects[typ].Options {
			if opt.Type != "area" {
				continue
			}
			var names []string
			switch v := e[name].(type) {
			case string:
				names = []string{v}
			case []any:
				for _, x := range v {
					if s, ok := x.(string); ok {
						names = append(names, s)
					}
				}
				if len(names) != len(v) {
					names = nil // coordinates
				}
			}
			if len(names) == 0 {
				continue
			}
			var polys []any
			for _, n := range names {
				a, ok := vision.Area{}, false
				if st != nil {
					a, ok = st.Areas[n]
				}
				if !ok {
					known := "there is no analysis"
					if st != nil {
						var list []string
						for k := range st.Areas {
							list = append(list, k)
						}
						sort.Strings(list)
						known = "the analysis has: " + strings.Join(list, ", ")
					}
					return fmt.Errorf("effects[%d] (%s): %s %q is not the name of an outlined thing (%s)", i, typ, name, n, known)
				}
				polys = append(polys, plain(a.Area)...)
				// what stands in water stays dry; in a sky it may be a cloud
				if name == "area" && (typ == "water" || typ == "flow" || typ == "liquid") {
					standing = append(standing, plain(a.Holes)...)
				}
			}
			copied := maps.Clone(e)
			copied[name] = polys
			effects[i], e = copied, copied
		}
		standing = append(standing, inFront(typ, e, cat.Effects[typ].Options["area"].Default, st)...)
		if _, given := e["except"]; !given && len(standing) > 0 {
			copied := maps.Clone(e)
			copied["except"] = standing
			effects[i] = copied
		}
	}
	return nil
}

// inFront finds the outlined things that stand in an area of moving sky or
// smoke drawn by hand, so a tower does not roll along with the clouds. A
// thing that fills most of the area is what should move, not in front of it.
func inFront(typ string, e map[string]any, usual any, st *vision.Study) []any {
	if _, given := e["except"]; given || st == nil || typ != "billow" && typ != "aurora" && typ != "liquid" {
		return nil
	}
	drawn := givenArea(e["area"])
	if e["area"] == nil {
		drawn = givenArea(usual)
	}
	var names []string
	for n, a := range st.Areas {
		if a.Part {
			continue // moves with its person, which is cut out
		}
		if s := vision.Share(drawn, a.Area); s > 0 && s < 0.6 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var out []any
	for _, n := range names {
		out = append(out, plain(st.Areas[n].Area)...)
	}
	return out
}

// plain gives polygons the types decoded JSON has.
func plain(polys [][]vision.Point) []any {
	var out []any
	for _, p := range polys {
		var poly []any
		for _, q := range p {
			poly = append(poly, []any{q[0], q[1]})
		}
		out = append(out, poly)
	}
	return out
}

// givenArea reads an area as it comes with a call: a rectangle, a polygon or a
// list of polygons.
func givenArea(v any) [][]vision.Point {
	list, _ := v.([]any)
	var nums []float64
	for _, x := range list {
		if f, ok := x.(float64); ok {
			nums = append(nums, f)
		}
	}
	if len(nums) == 4 {
		return [][]vision.Point{{{nums[0], nums[1]}, {nums[2], nums[1]}, {nums[2], nums[3]}, {nums[0], nums[3]}}}
	}
	var line []vision.Point
	var out [][]vision.Point
	for _, x := range list {
		p, _ := x.([]any)
		if len(p) == 2 {
			a, ok1 := p[0].(float64)
			b, ok2 := p[1].(float64)
			if ok1 && ok2 {
				line = append(line, vision.Point{a, b})
				continue
			}
		}
		out = append(out, givenArea(x)...)
	}
	if len(line) > 2 {
		out = append(out, line)
	}
	return out
}

// install copies the pictures of the analysis into the project and names
// them in cfg, or keeps those already there.
func (l *living) install(ctx context.Context, dir string, cfg *fx.Config, prev *fx.Config) error {
	if l.files == nil {
		cfg.Cutouts, cfg.Lids, cfg.Maps, cfg.Plate, cfg.Study = prev.Cutouts, prev.Lids, prev.Maps, prev.Plate, prev.Study
		return nil
	}
	copyIn := func(full, name string) (string, error) {
		return importInto(ctx, dir, full, "assets/"+l.files.Name+"-"+name)
	}
	var err error
	if cfg.Study, err = copyIn(l.files.JSON, "study.json"); err != nil {
		return err
	}
	for i, f := range l.files.Lids {
		if i >= len(l.study.LidFacts) {
			break
		}
		fact := l.study.LidFacts[i]
		rel, err := copyIn(f, fmt.Sprintf("lid-%d.png", i+1))
		if err != nil {
			return err
		}
		cfg.Lids = append(cfg.Lids, fx.Lid{Image: rel, Box: fact.Box[:], Lash: fact.Lash, Thick: fact.Thick, Parts: fact.Parts, Steps: fact.Steps})
	}
	for i, f := range l.files.Maps {
		rel, err := copyIn(f, fmt.Sprintf("map-%02d.png", i+1))
		if err != nil {
			return err
		}
		cfg.Maps = append(cfg.Maps, rel)
	}
	if l.files.Plate == "" {
		return nil
	}
	if cfg.Plate, err = copyIn(l.files.Plate, "plate.jpg"); err != nil {
		return err
	}
	for i, c := range l.files.Cutouts {
		rel, err := copyIn(c, fmt.Sprintf("cutout-%d.png", i+1))
		if err != nil {
			return err
		}
		cfg.Cutouts = append(cfg.Cutouts, fx.Cutout{Mask: rel})
	}
	return nil
}

// measureDepth gives a wallpaper with a depth_camera its depth map.
func measureDepth(dir string, cfg *fx.Config, prev *fx.Config, same bool) error {
	needed := false
	for _, e := range cfg.Effects {
		needed = needed || e["type"] == "depth_camera"
	}
	if !needed || cfg.Image == "" {
		return nil
	}
	if prev != nil && same && prev.Depth != "" && sameRect(prev.Crop, cfg.Crop) {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(prev.Depth))); err == nil {
			cfg.Depth = prev.Depth
			return nil
		}
	}
	if text, missing := toolsMissing(); missing {
		return errors.New("depth_camera needs to measure the picture. " + text)
	}
	img, err := media.Load(filepath.Join(dir, filepath.FromSlash(cfg.Image)), cfg.Crop, 1920)
	if err != nil {
		return err
	}
	analyzing.Lock()
	defer analyzing.Unlock()
	e, err := vision.New()
	if err != nil {
		return err
	}
	defer e.Close()
	m, err := e.Depth(vision.Flatten(img))
	if err != nil {
		return err
	}
	rel, err := freeAssetPath(dir, "depth.png")
	if err != nil {
		return err
	}
	cfg.Depth = rel
	return vision.WritePNG(filepath.Join(dir, filepath.FromSlash(rel)), m.Smooth().Image())
}
