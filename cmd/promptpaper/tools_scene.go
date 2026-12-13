package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
	"github.com/erenisci/promptpaper-mcp/internal/media"
	"github.com/erenisci/promptpaper-mcp/internal/we"
)

type sceneEffectIn struct {
	Effect  string         `json:"effect" jsonschema:"built-in effect id from scene_catalog, e.g. waterwaves, foliagesway, shake, cloudmotion, waterripple, shine, iris, pulse"`
	Area    any            `json:"area,omitempty" jsonschema:"where the effect works, in fractions of the layer's picture: a rectangle [left, top, right, bottom], a polygon [[x, y], ...] or a list of polygons; omit for the whole picture"`
	Feather float64        `json:"feather,omitempty" jsonschema:"soft edge of the area, fraction of the picture's shorter side, default 0.01"`
	Values  map[string]any `json:"values,omitempty" jsonschema:"effect settings by name, as scene_catalog lists them: numbers, [x, y] lists for vectors, #rrggbb for colors, degrees for angles; omitted settings keep Wallpaper Engine's defaults"`
	Options map[string]int `json:"options,omitempty" jsonschema:"effect switches by name (scene_catalog lists them), e.g. {\"DUALWAVES\": 1}"`
	Angle   *float64       `json:"angle,omitempty" jsonschema:"for waterflow and shake: the direction the picture inside area moves, degrees: 0 right, 90 down (waterfalls), 180 left, -90 up (smoke, mist)"`
	Flows   []sceneFlowIn  `json:"flows,omitempty" jsonschema:"for waterflow and shake: several areas with their own direction in one effect"`
}

type sceneFlowIn struct {
	Area    any     `json:"area" jsonschema:"rectangle, polygon or list of polygons, fractions of the layer's picture"`
	Angle   float64 `json:"angle" jsonschema:"direction in degrees: 0 right, 90 down, 180 left, -90 up"`
	Amount  float64 `json:"amount,omitempty" jsonschema:"0 to 1, default 1; lower is slower and also fades the flow in, so give slow motion its own effect"`
	Feather float64 `json:"feather,omitempty" jsonschema:"soft edge, fraction of the shorter side; default 0.02"`
}

type sceneStarsIn struct {
	Area  any     `json:"area" jsonschema:"the dark sky where stars may shine, fractions of the background picture (rectangle, polygon or list of polygons)"`
	Count int     `json:"count,omitempty" jsonschema:"stars shining at a time, default 40; 15 to 60 looks natural"`
	Size  float64 `json:"size,omitempty" jsonschema:"star size in px on a 1080p screen, default 3"`
	Color string  `json:"color,omitempty" jsonschema:"#rrggbb, default white"`
	Speed float64 `json:"speed,omitempty" jsonschema:"twinkle speed, default 1"`
}

type sceneLayerIn struct {
	Image   string          `json:"image,omitempty" jsonschema:"picture for this layer, usually a PNG with transparency (a cut-out figure, a tree, a cloud): absolute path or http(s) URL; when rebuilding, omit it to keep the layer's current picture"`
	Name    string          `json:"name,omitempty" jsonschema:"short name, also used to keep the picture on rebuilds"`
	X       *float64        `json:"x,omitempty" jsonschema:"center of the layer, fraction of the canvas width, default 0.5"`
	Y       *float64        `json:"y,omitempty" jsonschema:"center of the layer, fraction of the canvas height (0 top), default 0.5"`
	Width   float64         `json:"width,omitempty" jsonschema:"width as a fraction of the canvas width; the height follows the picture; default: cover the canvas"`
	Depth   float64         `json:"depth,omitempty" jsonschema:"parallax depth when parallax is on: 0 stays still, 1 moves most (foreground)"`
	Alpha   float64         `json:"alpha,omitempty" jsonschema:"opacity 0 to 1, default 1"`
	Motion  string          `json:"motion,omitempty" jsonschema:"bob (up and down), float (bob plus a little sideways), sway (rocks around its bottom), drift (crosses the screen and wraps around: clouds, birds), patrol (back and forth over range, turning around: ships, airships)"`
	Speed   float64         `json:"speed,omitempty" jsonschema:"motion speed, default 1; drift 0.3 to 1 for clouds; negative drifts left"`
	Range   float64         `json:"range,omitempty" jsonschema:"size of the motion, fraction of the canvas, default 0.02 (patrol: how far each way)"`
	Flip    bool            `json:"flip,omitempty" jsonschema:"mirror horizontally"`
	Effects []sceneEffectIn `json:"effects,omitempty"`
}

type sceneParticlesIn struct {
	Preset   string   `json:"preset" jsonschema:"particle preset id from scene_catalog: rain, snow, fog, leaves, ember, smoke, stars, lightning, magic, bubbles, fire, fireworks, interactive, water, spark, lightshafts, abstract"`
	Variant  string   `json:"variant,omitempty" jsonschema:"variant name from scene_catalog (e.g. \"Snow flat\", \"Sakura\", \"Fireflies\") or its number from 1; default the first"`
	X        *float64 `json:"x,omitempty" jsonschema:"emitter position, fraction of the canvas width, default 0.5"`
	Y        *float64 `json:"y,omitempty" jsonschema:"emitter position, fraction of the canvas height (0 top), default 0.5"`
	Scale    float64  `json:"scale,omitempty" jsonschema:"size of the whole system; default fits the canvas (presets are made for 1920 px)"`
	Count    float64  `json:"count,omitempty" jsonschema:"multiplier for the number of particles, e.g. 0.5 or 2"`
	Rate     float64  `json:"rate,omitempty" jsonschema:"multiplier for how fast new particles appear"`
	Size     float64  `json:"size,omitempty" jsonschema:"multiplier for particle size"`
	Speed    float64  `json:"speed,omitempty" jsonschema:"multiplier for particle speed"`
	Alpha    float64  `json:"alpha,omitempty" jsonschema:"multiplier for opacity"`
	Lifetime float64  `json:"lifetime,omitempty" jsonschema:"multiplier for how long particles live"`
	Color    string   `json:"color,omitempty" jsonschema:"#rrggbb tint"`
	Depth    float64  `json:"depth,omitempty" jsonschema:"parallax depth, as for layers"`
}

type sceneSettingsBloom struct {
	Strength  float64 `json:"strength,omitempty" jsonschema:"glow strength, default 2"`
	Threshold float64 `json:"threshold,omitempty" jsonschema:"brightness from which things glow, 0 to 1, default 0.65"`
}

type sceneSettingsParallax struct {
	Amount float64 `json:"amount,omitempty" jsonschema:"how far layers move, default 0.5"`
	Delay  float64 `json:"delay,omitempty" jsonschema:"how slowly they follow, default 0.1"`
	Mouse  float64 `json:"mouse,omitempty" jsonschema:"how much the mouse moves them, default 0.5"`
}

type sceneIn struct {
	Project     string                 `json:"project,omitempty" jsonschema:"name of a scene made by create_scene_wallpaper to rebuild in place with this call's settings; pictures you omit stay as they are"`
	Title       string                 `json:"title,omitempty" jsonschema:"short human readable title; required for a new scene"`
	Description string                 `json:"description,omitempty"`
	Image       string                 `json:"image,omitempty" jsonschema:"the background picture: absolute path or http(s) URL; the scene keeps it, so a rebuild starts from it again. When rebuilding, omit it to keep the current one"`
	Crop        []float64              `json:"crop,omitempty" jsonschema:"[left, top, right, bottom] part of the background picture to use, as fractions. When rebuilding, omit it to keep the current crop; [0, 0, 1, 1] removes it"`
	Depth       float64                `json:"depth,omitempty" jsonschema:"parallax depth of the background, usually 0.1 to 0.3"`
	Effects     []sceneEffectIn        `json:"effects,omitempty" jsonschema:"built-in effects on the background picture; areas are fractions of it"`
	Layers      []sceneLayerIn         `json:"layers,omitempty" jsonschema:"pictures over the background, back to front"`
	Particles   []sceneParticlesIn     `json:"particles,omitempty" jsonschema:"Wallpaper Engine particle presets drawn over the layers"`
	Bloom       *sceneSettingsBloom    `json:"bloom,omitempty" jsonschema:"make bright parts glow; {} for the defaults"`
	Parallax    *sceneSettingsParallax `json:"parallax,omitempty" jsonschema:"layers follow the mouse by their depth; {} for the defaults. It adds a Mouse parallax switch to the settings, off at first: off, the whole picture shows; the user turns it on"`
	Background  string                 `json:"background,omitempty" jsonschema:"#rrggbb behind everything, default black"`
	Pixelated   *bool                  `json:"pixelated,omitempty" jsonschema:"pixel art: textures are drawn without smoothing and moving layers step whole pixels; when rebuilding, omit it to keep the current mode"`
	Stars       []sceneStarsIn         `json:"stars,omitempty" jsonschema:"twinkling stars inside an area of a night sky"`
	Tags        []string               `json:"tags,omitempty" jsonschema:"Workshop categories, e.g. [\"Landscape\", \"Relaxing\"]"`
}

type sceneOut struct {
	Project    string               `json:"project"`
	Path       string               `json:"path"`
	Canvas     string               `json:"canvas"`
	Layers     []string             `json:"layers"`
	Properties []we.PropertySummary `json:"properties" jsonschema:"switches the user gets in Wallpaper Engine: one per effect and particle system"`
	Rebuilt    bool                 `json:"rebuilt,omitempty"`
	Warning    string               `json:"warning,omitempty"`
	Next       string               `json:"next"`
}

type catalogIn struct {
	Effect string `json:"effect,omitempty" jsonschema:"an effect id: returns all its settings and switches"`
	Preset string `json:"preset,omitempty" jsonschema:"a particle preset id: returns its variants"`
}

type catalogEffect struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Area        bool   `json:"area" jsonschema:"whether the effect can be limited to an area"`
}

type catalogOut struct {
	Effects   []catalogEffect     `json:"effects,omitempty"`
	Particles map[string][]string `json:"particles,omitempty" jsonschema:"preset id -> variant names"`
	Effect    *we.SceneEffect     `json:"effect,omitempty"`
	Note      string              `json:"note,omitempty"`
}

var (
	sceneCatMu    sync.Mutex
	sceneCatCache = map[string]*we.SceneCatalog{}
)

// sceneCatalog reads the install's effects and presets once per install.
func sceneCatalog(inst *we.Install) (*we.SceneCatalog, error) {
	sceneCatMu.Lock()
	defer sceneCatMu.Unlock()
	if c := sceneCatCache[inst.Root]; c != nil {
		return c, nil
	}
	c, err := we.LoadSceneCatalog(inst.Root)
	if err != nil {
		return nil, err
	}
	sceneCatCache[inst.Root] = c
	return c, nil
}

func registerSceneTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "create_scene_wallpaper",
		Description: `Build a scene wallpaper: Wallpaper Engine's own format, drawn by its own engine (lighter than a web page) and editable by the user in Wallpaper Engine's editor afterwards. ` +
			`A scene is a background picture plus optional picture layers (cut-out PNGs that can drift, bob or patrol), Wallpaper Engine's built-in effects on them, its particle presets, twinkling stars, bloom and mouse parallax. ` +
			`Use it when the user asks for a scene, wants to edit the result in the editor, or wants parallax depth from separate layers; animate_image does more with one flat picture (snapped masks, reflections, sound, clocks). ` +
			`First call scene_catalog for the effects and presets this install has, and inspect_media with grid: true on each picture: areas are fractions of the layer's picture. Read wallpaper_guide's "Scene wallpapers" for gentle values: Wallpaper Engine's defaults smear a landscape. ` +
			`Natural motion: waterwaves (lakes; strength 0.03 to 0.05), waterripple (rain on puddles; ripplestrength 0.03 to 0.05), waterflow (waterfalls, rivers, mist: area plus angle), foliagesway (trees, grass; strength 0.15 to 0.25, phase 0.2), cloudmotion (skies; amount 0.004 to 0.01), shake (flags: area plus angle), shine and pulse (lights), iris (eyes). ` +
			`Each effect limited to an area costs only that area; godrays and bloom cost a full screen each, so prefer the lightshafts particles for rays. ` +
			`Example: {"title": "Harbor Dusk", "image": "C:\\Users\\me\\Pictures\\harbor.jpg", "effects": [{"effect": "waterwaves", "area": [0, 0.62, 1, 1], "values": {"strength": 0.04, "speed": 2, "scale": 120}}, ` +
			`{"effect": "cloudmotion", "area": [0, 0, 1, 0.4], "values": {"amount": 0.006}}, {"effect": "waterflow", "area": [0.7, 0.3, 0.74, 0.6], "angle": 90, "values": {"strength": 0.4}}], ` +
			`"particles": [{"preset": "lightshafts", "variant": "Dust motes"}], "stars": [{"area": [0, 0, 1, 0.3], "count": 30}], "parallax": {}}. ` +
			`Every effect, particle system and star field gets a switch in Wallpaper Engine's settings. Check the result with capture_wallpaper and motion: true, then rebuild with project: "<name>" to adjust.`,
		Annotations: writes("Create scene wallpaper", false, false, true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in sceneIn) (*mcp.CallToolResult, sceneOut, error) {
		return createScene(ctx, in)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "scene_catalog",
		Description: `List what scene wallpapers can use on this computer, read from the installed Wallpaper Engine: its built-in effects and particle presets. ` +
			`With effect, returns that effect's settings (name, kind, default, range) and switches; with preset, its variants. Use it before create_scene_wallpaper.`,
		Annotations: readOnly("Scene catalog"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in catalogIn) (*mcp.CallToolResult, catalogOut, error) {
		inst, err := install()
		if err != nil {
			return nil, catalogOut{}, err
		}
		cat, err := sceneCatalog(inst)
		if err != nil {
			return nil, catalogOut{}, err
		}
		out, err := describeCatalog(cat, in)
		return nil, out, err
	})
}

func describeCatalog(cat *we.SceneCatalog, in catalogIn) (catalogOut, error) {
	var out catalogOut
	if in.Effect != "" {
		e := cat.Effects[in.Effect]
		if e == nil {
			return out, fmt.Errorf("unknown effect %q; this install has %s", in.Effect, strings.Join(cat.EffectIDs(), ", "))
		}
		out.Effect = e
		out.Note = "values: numbers for number, [x, y] lists for vec2/vec3/vec4, #rrggbb for color, degrees for angle. options are 0/1 switches (some take 0 to 3)."
		return out, nil
	}
	out.Particles = map[string][]string{}
	for _, id := range cat.ParticleIDs() {
		if in.Preset != "" && id != in.Preset {
			continue
		}
		for _, v := range cat.Particles[id].Variants {
			out.Particles[id] = append(out.Particles[id], v.Name)
		}
	}
	if in.Preset != "" {
		if len(out.Particles) == 0 {
			return out, fmt.Errorf("unknown preset %q; this install has %s", in.Preset, strings.Join(cat.ParticleIDs(), ", "))
		}
		return out, nil
	}
	for _, id := range cat.EffectIDs() {
		e := cat.Effects[id]
		out.Effects = append(out.Effects, catalogEffect{ID: id, Title: e.Title, Description: e.Description, Area: e.MaskSlot >= 0 || e.FlowSlot >= 0})
	}
	out.Note = "Call scene_catalog with effect: \"<id>\" for its settings before using values or options."
	return out, nil
}

func createScene(ctx context.Context, in sceneIn) (*mcp.CallToolResult, sceneOut, error) {
	var out sceneOut
	inst, err := install()
	if err != nil {
		return nil, out, err
	}
	cat, err := sceneCatalog(inst)
	if err != nil {
		return nil, out, err
	}
	tags, err := we.CanonicalTags(in.Tags)
	if err != nil {
		return nil, out, err
	}

	var dir string
	if in.Project != "" {
		d, _, err := projectDir(in.Project)
		if err != nil {
			return nil, out, err
		}
		p, err := we.ReadProject(d)
		if err != nil || p.Type != "scene" {
			return nil, out, fmt.Errorf("%s is not a scene wallpaper; leave out project to make a new scene", in.Project)
		}
		if err := we.CheckRebuild(d); err != nil {
			return nil, out, fmt.Errorf("%s: %w, and rebuilding it would replace the user's own work; leave out project to make a new scene from its pictures", in.Project, err)
		}
		dir = d
	} else if strings.TrimSpace(in.Title) == "" {
		return nil, out, errors.New("title is required for a new scene")
	}

	// pixel mode stays as it was on a rebuild unless the call sets it: the
	// kept pictures are stored on their pixel grid
	pixel := in.Pixelated != nil && *in.Pixelated
	if in.Pixelated == nil && dir != "" {
		pixel = we.ScenePixelated(dir)
	}
	spec := we.SceneSpec{Title: in.Title, Description: in.Description, Tags: tags, Clear: in.Background, Pixelated: pixel}
	// the canvas is the screen: effects run at the textures' resolution, so
	// anything bigger costs GPU time without showing more
	spec.Width, spec.Height = we.LargestScreen()
	if spec.Width < 640 || spec.Height < 360 {
		spec.Width, spec.Height = 1920, 1080
	}
	for i, st := range in.Stars {
		polys, err := fx.Polygons(fmt.Sprintf("stars[%d].area", i), st.Area)
		if err != nil {
			return nil, out, err
		}
		spec.Stars = append(spec.Stars, we.SceneStars{Area: polys, Count: st.Count, Size: st.Size, Color: st.Color, Speed: st.Speed})
	}
	if in.Bloom != nil {
		spec.Bloom = &we.SceneBloom{Strength: in.Bloom.Strength, Threshold: in.Bloom.Threshold}
	}
	if in.Parallax != nil {
		spec.Parallax = &we.SceneParallax{Amount: in.Parallax.Amount, Delay: in.Parallax.Delay, Mouse: in.Parallax.Mouse}
	}

	// pictures: from the call, or kept from the previous build
	// the pictures as given, kept in the project for the next rebuild
	sources := map[string]we.Source{}
	picture := func(src, name string, crop []float64) (image.Image, error) {
		// a crop not given keeps a kept picture's; [0, 0, 1, 1] removes it
		given := len(crop) == 4
		if given && crop[0] == 0 && crop[1] == 0 && crop[2] == 1 && crop[3] == 1 {
			crop = nil
		}
		var s we.Source
		if src == "" {
			if dir == "" {
				return nil, errors.New("give a picture (image)")
			}
			kept, ok, err := we.LoadSource(dir, name)
			if err != nil {
				return nil, err
			}
			if !ok {
				// built before sources were kept: the texture is all there is
				data, err := os.ReadFile(filepath.Join(dir, "materials", name+".tex"))
				if err != nil {
					return nil, fmt.Errorf("no picture given and the scene has no layer %q to keep", name)
				}
				img, err := we.DecodeTex(data)
				if err != nil {
					return nil, err
				}
				kept = we.Source{Image: img, Lossless: true}
			}
			s = kept
			if !given {
				crop = s.Crop
			}
		} else {
			path, _, cleanup, err := resolveSource(ctx, src)
			if err != nil {
				return nil, err
			}
			defer cleanup()
			// pixel art is never resampled: that would blur it off its grid.
			// A photo is kept whole, large enough for its crop to stay sharp.
			side, limit := media.ShrinkSide, 2*media.ShrinkSide
			if pixel {
				side, limit = math.MaxInt32, math.MaxInt32
			}
			img, err := media.LoadWhole(path, crop, side, limit)
			if err != nil {
				return nil, err
			}
			s = we.Source{Image: img, Lossless: pixel}
		}
		s.Crop = crop
		sources[name] = s
		return cropTo(s.Image, crop, pixel), nil
	}

	bg, err := picture(in.Image, "background", in.Crop)
	if err != nil {
		return nil, out, fmt.Errorf("image: %w", err)
	}
	bgLayer := we.SceneLayer{Name: "background", Image: bg, Depth: in.Depth}
	if bgLayer.Effects, err = effectsOf("effects", in.Effects); err != nil {
		return nil, out, err
	}
	spec.Layers = append(spec.Layers, bgLayer)
	for i, l := range in.Layers {
		name := l.Name
		if name == "" {
			name = fmt.Sprintf("layer-%d", i+2)
		}
		img, err := picture(l.Image, we.LayerName(name, i+1), nil)
		if err != nil {
			return nil, out, fmt.Errorf("layers[%d]: %w", i, err)
		}
		sl := we.SceneLayer{Name: name, Image: img, X: 0.5, Y: 0.5, Width: l.Width, Depth: l.Depth, Alpha: l.Alpha,
			Motion: l.Motion, Speed: l.Speed, Range: l.Range, Flip: l.Flip}
		if l.X != nil {
			sl.X = *l.X
		}
		if l.Y != nil {
			sl.Y = *l.Y
		}
		if sl.Effects, err = effectsOf(fmt.Sprintf("layers[%d].effects", i), l.Effects); err != nil {
			return nil, out, err
		}
		spec.Layers = append(spec.Layers, sl)
	}
	for _, p := range in.Particles {
		sp := we.SceneParticles{Preset: p.Preset, Variant: p.Variant, X: 0.5, Y: 0.5, Scale: p.Scale, Count: p.Count, Rate: p.Rate,
			Size: p.Size, Speed: p.Speed, Alpha: p.Alpha, Lifetime: p.Lifetime, Color: p.Color, Depth: p.Depth}
		if p.X != nil {
			sp.X = *p.X
		}
		if p.Y != nil {
			sp.Y = *p.Y
		}
		spec.Particles = append(spec.Particles, sp)
	}

	var res *we.SceneResult
	if dir == "" {
		dir, res, err = we.CreateScene(inst.MyProjects, cat, spec)
	} else {
		// a failed build puts the earlier one back itself
		res, err = we.BuildScene(dir, cat, spec)
		out.Rebuilt = true
	}
	if err != nil {
		return nil, out, err
	}
	// the scene is built: failing here would only make the caller build it
	// again as a second project
	if err := we.SaveSources(dir, sources); err != nil {
		out.Warning = "The scene is built, but keeping its pictures for later rebuilds failed (" + err.Error() +
			"): a rebuild that leaves a picture out uses its texture, which is scaled to the screen, so give the pictures again."
	}
	out.Project, out.Path = baseName(dir), dir
	out.Canvas = fmt.Sprintf("%dx%d", res.Width, res.Height)
	out.Layers = res.Layers
	out.Properties = res.Toggles
	out.Next = "Check the map: every area must sit on the thing it moves. Then capture_wallpaper with motion: true; only what should move may light up in the motion map. " +
		"To adjust, call create_scene_wallpaper again with project: \"" + out.Project + "\" (pictures you leave out stay)."

	// a map of the background's effect areas, like animate_image returns
	var shapes []media.Shape
	for _, u := range bgLayer.Effects {
		if u.Area != nil {
			shapes = append(shapes, media.Shape{Label: u.Effect, Polygons: u.Area})
		}
		for _, f := range u.Flows {
			shapes = append(shapes, media.Shape{Label: u.Effect + " " + heading(f.Angle), Polygons: f.Area})
		}
	}
	for i, st := range spec.Stars {
		shapes = append(shapes, media.Shape{Label: fmt.Sprintf("stars %d", i+1), Polygons: st.Area})
	}
	if len(shapes) > 0 {
		if img, err := media.RegionMapOf(bg, nil, mapSide, shapes); err == nil {
			data, _ := json.Marshal(out)
			return &mcp.CallToolResult{Content: []mcp.Content{
				&mcp.TextContent{Text: string(data)},
				&mcp.ImageContent{Data: img, MIMEType: "image/jpeg"},
			}}, out, nil
		}
	}
	return nil, out, nil
}

func effectsOf(field string, in []sceneEffectIn) ([]we.SceneEffectUse, error) {
	var out []we.SceneEffectUse
	for i, e := range in {
		u := we.SceneEffectUse{Effect: e.Effect, Feather: e.Feather, Values: e.Values, Options: e.Options}
		if u.Feather == 0 {
			u.Feather = 0.01
		}
		if e.Area != nil {
			polys, err := fx.Polygons(fmt.Sprintf("%s[%d].area", field, i), e.Area)
			if err != nil {
				return nil, err
			}
			if e.Angle != nil {
				// a flow: the area is where the picture moves, angle which way
				u.Flows = append(u.Flows, we.SceneFlow{Area: polys, Angle: *e.Angle, Feather: e.Feather})
			} else {
				u.Area = polys
			}
		}
		for j, f := range e.Flows {
			polys, err := fx.Polygons(fmt.Sprintf("%s[%d].flows[%d].area", field, i, j), f.Area)
			if err != nil {
				return nil, err
			}
			u.Flows = append(u.Flows, we.SceneFlow{Area: polys, Angle: f.Angle, Amount: f.Amount, Feather: f.Feather})
		}
		out = append(out, u)
	}
	return out, nil
}

// heading names a direction in degrees (0 right, 90 down) for map labels,
// whose font has no degree sign.
func heading(deg float64) string {
	names := []string{"right", "down-right", "down", "down-left", "left", "up-left", "up", "up-right"}
	i := int(math.Round(math.Mod(math.Mod(deg, 360)+360, 360)/45)) % 8
	return names[i]
}

// cropTo cuts crop ([left, top, right, bottom] fractions, nil for all)
// from a picture on whole pixels; pixel art on whole art pixels, so its
// grid stays where it was.
func cropTo(img image.Image, crop []float64, pixel bool) image.Image {
	if len(crop) != 4 {
		return img
	}
	b := img.Bounds()
	k := 1
	if pixel {
		k = we.PixelSize(img)
	}
	at := func(f float64, n int) int { return int(math.Round(f*float64(n)/float64(k))) * k }
	r := image.Rect(b.Min.X+at(crop[0], b.Dx()), b.Min.Y+at(crop[1], b.Dy()), b.Min.X+at(crop[2], b.Dx()), b.Min.Y+at(crop[3], b.Dy())).Intersect(b)
	if r.Empty() {
		return img
	}
	out := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), img, r.Min, draw.Src)
	return out
}
