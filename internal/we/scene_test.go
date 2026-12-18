package we

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func solid(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

func TestTexRoundTrip(t *testing.T) {
	data, err := EncodeTex(solid(1920, 1080, color.NRGBA{200, 100, 50, 255}), true)
	if err != nil {
		t.Fatal(err)
	}
	info, first, err := ReadTex(data)
	if err != nil {
		t.Fatal(err)
	}
	// what the editor writes for an imported 1920x1080 JPEG
	if info.Format != 0 || info.Flags != 2 || info.TexW != 2048 || info.TexH != 2048 || info.ImgW != 1920 || info.ImgH != 1080 {
		t.Fatalf("header %+v", info)
	}
	if info.ImageFormat != texJPEG || info.Mips != 4 || first[0] != 0xFF || first[1] != 0xD8 {
		t.Fatalf("want a JPEG with mips down to 240x135, got format %d, %d mips", info.ImageFormat, info.Mips)
	}
	if c := info.Color; c.R < 195 || c.R > 205 || c.A != 255 {
		t.Fatalf("average color %v", c)
	}
	img, err := DecodeTex(data)
	if err != nil || img.Bounds().Dx() != 1920 {
		t.Fatalf("decode: %v %v", err, img.Bounds())
	}

	clear := solid(300, 200, color.NRGBA{10, 20, 30, 0})
	data, err = EncodeTex(clear, true)
	if err != nil {
		t.Fatal(err)
	}
	info, _, err = ReadTex(data)
	if err != nil || info.ImageFormat != texPNG || info.Mips != 1 || info.TexW != 512 || info.TexH != 256 {
		t.Fatalf("transparent picture: %+v %v", info, err)
	}
	if _, _, err := ReadTex([]byte("nope")); err == nil {
		t.Fatal("garbage must not parse")
	}
}

func TestPolygonMask(t *testing.T) {
	m := polygonMask([][][2]float64{{{0, 0.5}, {1, 0.5}, {1, 1}, {0, 1}}}, 400, 200, 0)
	if m.Rect.Dx() != 400 || m.Rect.Dy() != 200 {
		t.Fatalf("mask size %v", m.Rect)
	}
	if m.GrayAt(200, 50).Y != 0 || m.GrayAt(200, 150).Y != 255 {
		t.Fatalf("top %d bottom %d", m.GrayAt(200, 50).Y, m.GrayAt(200, 150).Y)
	}
	soft := polygonMask([][][2]float64{{{0, 0.5}, {1, 0.5}, {1, 1}, {0, 1}}}, 400, 200, 0.1)
	if v := soft.GrayAt(200, 100).Y; v < 90 || v > 165 {
		t.Fatalf("feathered edge should be about half, got %d", v)
	}
	big := polygonMask([][][2]float64{{{0, 0}, {1, 0}, {1, 1}}}, 8000, 4000, 0)
	if big.Rect.Dx() != 2048 {
		t.Fatalf("masks are capped at 2048, got %d", big.Rect.Dx())
	}
}

// fakeInstall writes a tiny Wallpaper Engine assets tree: one effect with an
// opacity mask, one particle preset (with a trailing comma, as shipped).
func fakeInstall(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("assets/effects/waterwaves/effect.json", `{"name":"ui_waves","description":"ui_waves_d","group":"animate","passes":[{"material":"materials/effects/waterwaves.json"}],
		"dependencies":["materials/effects/waterwaves.json","shaders/effects/waterwaves.frag","shaders/effects/waterwaves.vert","materials/util/noise.png"]}`)
	write("assets/materials/util/noise.png", "png")
	write("assets/effects/waterwaves/materials/effects/waterwaves.json", `{"passes":[{"shader":"effects/waterwaves"}]}`)
	write("assets/effects/waterwaves/shaders/effects/waterwaves.frag", strings.Join([]string{
		`// [COMBO] {"material":"ui_editor_properties_dual_waves","combo":"DUALWAVES","type":"options","default":0}`,
		`uniform sampler2D g_Texture0; // {"hidden":true}`,
		`uniform sampler2D g_Texture1; // {"label":"ui_editor_properties_opacity_mask","mode":"opacitymask","combo":"MASK","paintdefaultcolor":"0 0 0 1"}`,
		`uniform float g_Speed; // {"material":"speed","label":"ui_editor_properties_speed","default":5,"range":[0.01,50]}`,
		`uniform float g_Strength; // {"material":"strength","label":"ui_editor_properties_strength","default":0.1,"range":[0.01,1]}`,
		`uniform float g_Scale; // {"material":"scale","label":"ui_editor_properties_scale","default":200,"range":[0.01,1000]}`,
	}, "\n"))
	write("assets/effects/waterwaves/shaders/effects/waterwaves.vert", `uniform float g_Direction; // {"material":"direction","label":"ui_editor_properties_direction","default":0,"direction":true}`)
	write("assets/effects/scroll/effect.json", `{"name":"ui_scroll","passes":[{"material":"materials/effects/scroll.json"}]}`)
	write("assets/effects/scroll/materials/effects/scroll.json", `{"passes":[{"shader":"effects/scroll"}]}`)
	write("assets/effects/scroll/shaders/effects/scroll.frag", strings.Join([]string{
		`uniform float g_SpeedX; // {"material":"speedx","label":"ui_editor_properties_speed_x","default":0.2,"range":[-2,2]}`,
		`uniform float g_Amount; // {"material":"ui_editor_properties_amount","default":0.1,"range":[0,0.2]}`,
	}, "\n"))
	write("assets/presets/snow/preset.json", `{"name":"ui_snow","options":{"droplistOptions":[{"label":"ui_snow_1"},{"label":"ui_snow_2"}]},
		"variants":[
			{"objects":[{"name":"Snow perspective","origin":"0 0 0","particle":"particles/presets/snowperspective.json"}],"dependencies":["particles/presets/snowperspective.json"]},
			{"objects":[{"name":"Snow flat","origin":"0 0 0","particle":"particles/presets/snowflat.json"}],"dependencies":["particles/presets/snowflat.json","materials/presets/snowflat.json",]}
		]}`)
	write("assets/presets/snow/particles/presets/snowperspective.json", `{}`)
	write("assets/presets/snow/particles/presets/snowflat.json", `{"flat":true}`)
	write("assets/presets/snow/materials/presets/snowflat.json", `{}`)
	write("assets/presets/clock/preset.json", `{"name":"ui_clock","variants":[{"objects":[{"name":"Clock","text":{"value":"12:00"}}]}]}`)
	write("locale/ui_en-us.json", `{"ui_waves":"Water Waves","ui_waves_d":"Waves.","ui_snow":"Snow","ui_snow_1":"Snow perspective","ui_snow_2":"Snow flat","ui_editor_properties_speed":"Speed"}`)
	return root
}

func TestLoadSceneCatalog(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	e := cat.Effects["waterwaves"]
	if e == nil || e.Title != "Water Waves" || e.MaskSlot != 1 || len(e.Combos) != 1 || e.Combos[0].Name != "DUALWAVES" {
		t.Fatalf("waterwaves: %+v", e)
	}
	kinds := map[string]string{}
	for _, p := range e.Params {
		kinds[p.Name] = p.Kind
	}
	if kinds["direction"] != "angle" || kinds["speed"] != "number" || kinds["strength"] != "number" {
		t.Fatalf("params %v", kinds)
	}
	for _, p := range e.Params {
		if p.Name == "direction" && (p.Range[1] != 360 || p.Default != "0") {
			t.Fatalf("angles are shown in degrees: %+v", p)
		}
	}
	if v, _ := effectValue(&EffectParam{Kind: "angle"}, -90.0); v != round5(1.5*math.Pi) {
		t.Fatalf("-90 degrees should be stored as 3 pi / 2, got %v", v)
	}
	scroll := cat.Effects["scroll"]
	if scroll.MaskSlot != -1 {
		t.Fatal("scroll has no mask slot")
	}
	if p := scroll.param("amount"); p == nil || p.key != "ui_editor_properties_amount" || scroll.param("ui_editor_properties_amount") != p {
		t.Fatalf("a value named by a localization key reads by its short name: %+v", scroll.Params[1])
	}
	snow := cat.Particles["snow"]
	if snow == nil || len(snow.Variants) != 2 || snow.Variants[1].Name != "Snow flat" {
		t.Fatalf("snow: %+v", snow)
	}
	if _, ok := cat.Particles["clock"]; ok {
		t.Fatal("a text preset is not a particle preset")
	}
	if v, err := snow.Variant("snow FLAT"); err != nil || v != snow.Variants[1] {
		t.Fatal("variant by name")
	}
	if v, err := snow.Variant("2"); err != nil || v != snow.Variants[1] {
		t.Fatal("variant by number")
	}
	if _, err := snow.Variant("blizzard"); err == nil || !strings.Contains(err.Error(), `"Snow flat"`) {
		t.Fatalf("unknown variant should list the choices: %v", err)
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

func TestBuildScene(t *testing.T) {
	root := fakeInstall(t)
	cat, err := LoadSceneCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	myProjects := t.TempDir()
	spec := SceneSpec{
		Title: "Lake", Tags: []string{"Landscape"},
		Layers: []SceneLayer{{
			Image: solid(800, 400, color.NRGBA{40, 80, 120, 255}),
			Effects: []SceneEffectUse{{
				Effect: "waterwaves", Area: [][][2]float64{{{0.1, 0.6}, {0.4, 0.6}, {0.4, 0.9}, {0.1, 0.9}}}, Feather: 0.01,
				Values: map[string]any{"strength": 0.05, "direction": 90.0}, Options: map[string]int{"DUALWAVES": 1},
			}},
		}},
		Particles: []SceneParticles{{Preset: "snow", Variant: "Snow flat", X: 0.5, Y: 0.2, Count: 0.5, Color: "#ffeedd"}},
		Bloom:     &SceneBloom{},
	}
	dir, res, err := CreateScene(myProjects, cat, spec)
	if err != nil {
		t.Fatal(err)
	}
	if res.Width != 800 || res.Height != 400 || len(res.Toggles) != 2 {
		t.Fatalf("result %+v", res)
	}
	for _, f := range []string{"materials/background.tex", "materials/background.json", "models/background.json",
		"materials/masks/background_waterwaves_1.tex", "particles/presets/snowflat.json",
		"effects/waterwaves/effect.json", "materials/effects/waterwaves.json", "shaders/effects/waterwaves.frag", "materials/util/noise.png", "materials/presets/snowflat.json", "preview.jpg"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f))); err != nil {
			t.Fatalf("missing %s", f)
		}
	}

	var scene struct {
		General map[string]any
		Objects []map[string]any
	}
	readJSON(t, filepath.Join(dir, "scene.json"), &scene)
	if scene.General["bloom"] != true {
		t.Fatal("bloom should be on")
	}
	ortho := scene.General["orthogonalprojection"].(map[string]any)
	if ortho["width"].(float64) != 800 || ortho["height"].(float64) != 400 {
		t.Fatalf("canvas %v", ortho)
	}
	bg := scene.Objects[0]
	if bg["origin"] != "400.00000 200.00000 0.00000" || bg["size"] != "800.00000 400.00000" {
		t.Fatalf("background placement %v %v", bg["origin"], bg["size"])
	}
	// the waterwaves stay inside their area, so they run on a patch around
	// it: the area (80..320, 240..360 px) with 0.03 * 800 + 0.01 * 400 px of
	// room, widened to the layer's 2:1
	if _, ok := bg["effects"]; ok {
		t.Fatal("a local effect with an area belongs on its patch")
	}
	pt := scene.Objects[1]
	if pt["name"] != "background-patch1" || pt["size"] != "352.00000 176.00000" || pt["origin"] != "200.00000 100.00000 0.00000" {
		t.Fatalf("patch %v %v %v", pt["name"], pt["size"], pt["origin"])
	}
	data, _ := os.ReadFile(filepath.Join(dir, "materials", "background-patch1.tex"))
	_, first, err := ReadTex(data)
	if err != nil {
		t.Fatal(err)
	}
	patchImg, _, err := image.Decode(bytes.NewReader(first))
	if err != nil {
		t.Fatal(err)
	}
	if a := color.NRGBAModel.Convert(patchImg.At(176, 1)).(color.NRGBA).A; a > 40 {
		t.Fatalf("the patch should fade out above the area, alpha %d", a)
	}
	if a := color.NRGBAModel.Convert(patchImg.At(176, 88)).(color.NRGBA).A; a != 255 {
		t.Fatalf("the patch should be opaque inside the area, alpha %d", a)
	}
	fxs := pt["effects"].([]any)
	effect := fxs[0].(map[string]any)
	pass := effect["passes"].([]any)[0].(map[string]any)
	if effect["file"] != "effects/waterwaves/effect.json" {
		t.Fatalf("effect file %v", effect["file"])
	}
	tex := pass["textures"].([]any)
	if len(tex) != 2 || tex[0] != nil || tex[1] != "masks/background_waterwaves_1" {
		t.Fatalf("mask in slot 1: %v", tex)
	}
	vals := pass["constantshadervalues"].(map[string]any)
	// on a patch 800/352 times smaller the shader's coordinates shrink as
	// much: strength (squared by the shader) grows by the root, the wave
	// scale (per texture width) falls, the default included
	if vals["strength"].(float64) != 0.07538 || vals["scale"].(float64) != 88 || vals["direction"].(float64) != 1.5708 {
		t.Fatalf("values (direction in radians): %v", vals)
	}
	if pass["combos"].(map[string]any)["DUALWAVES"].(float64) != 1 {
		t.Fatal("option not written")
	}
	// switches go through a script: a plain user binding only applies when
	// the wallpaper loads
	vis := effect["visible"].(map[string]any)
	on := vis["scriptproperties"].(map[string]any)["on"].(map[string]any)
	if on["user"] != "scene_background_waterwaves" || !strings.Contains(vis["script"].(string), "scriptProperties.on") {
		t.Fatalf("effect switch %v", vis)
	}
	snow := scene.Objects[2]
	if snow["particle"] != "particles/presets/snowflat.json" || snow["origin"] != "400.00000 320.00000 0.00000" {
		t.Fatalf("particles %v at %v (y up from the bottom)", snow["particle"], snow["origin"])
	}
	over := snow["instanceoverride"].(map[string]any)
	if over["count"].(float64) != 0.5 || !strings.HasPrefix(over["colorn"].(string), "1.00000 0.93") {
		t.Fatalf("overrides %v", over)
	}

	// rebuilding keeps settings the scene does not own and drops old switches
	var proj map[string]any
	readJSON(t, filepath.Join(dir, "project.json"), &proj)
	if proj["type"] != "scene" || proj["file"] != "scene.json" || proj["title"] != "Lake" {
		t.Fatalf("project %v", proj)
	}
	props := proj["general"].(map[string]any)["properties"].(map[string]any)
	props["volume"] = map[string]any{"type": "slider", "value": 1}
	proj["workshopid"] = "123"
	data, _ = json.Marshal(proj)
	os.WriteFile(filepath.Join(dir, "project.json"), data, 0o644)

	spec2 := SceneSpec{Layers: []SceneLayer{{Image: solid(800, 400, color.NRGBA{1, 2, 3, 255})}}}
	if _, err := BuildScene(dir, cat, spec2); err != nil {
		t.Fatal(err)
	}
	readJSON(t, filepath.Join(dir, "project.json"), &proj)
	props = proj["general"].(map[string]any)["properties"].(map[string]any)
	if _, ok := props["scene_background_waterwaves"]; ok {
		t.Fatal("old effect switch should be gone")
	}
	if _, ok := props["volume"]; !ok || proj["workshopid"] != "123" || proj["title"] != "Lake" {
		t.Fatal("settings the scene does not own must survive a rebuild")
	}
	if _, err := os.Stat(filepath.Join(dir, "materials/masks")); !os.IsNotExist(err) {
		t.Fatal("old masks should be removed")
	}
}

func TestSceneErrors(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	pic := solid(100, 100, color.NRGBA{0, 0, 0, 255})
	cases := map[string]SceneSpec{
		"unknown effect":         {Title: "x", Layers: []SceneLayer{{Image: pic, Effects: []SceneEffectUse{{Effect: "ripples"}}}}},
		"unknown value":          {Title: "x", Layers: []SceneLayer{{Image: pic, Effects: []SceneEffectUse{{Effect: "waterwaves", Values: map[string]any{"power": 1.0}}}}}},
		"must be from 0.01 to 1": {Title: "x", Layers: []SceneLayer{{Image: pic, Effects: []SceneEffectUse{{Effect: "waterwaves", Values: map[string]any{"strength": 3.0}}}}}},
		"cannot be limited":      {Title: "x", Layers: []SceneLayer{{Image: pic, Effects: []SceneEffectUse{{Effect: "scroll", Area: [][][2]float64{{{0, 0}, {1, 0}, {1, 1}}}}}}}},
		"unknown option":         {Title: "x", Layers: []SceneLayer{{Image: pic, Effects: []SceneEffectUse{{Effect: "waterwaves", Options: map[string]int{"FOO": 1}}}}}},
		"unknown preset":         {Title: "x", Layers: []SceneLayer{{Image: pic}}, Particles: []SceneParticles{{Preset: "hail"}}},
		"title is required":      {Layers: []SceneLayer{{Image: pic}}},
		"two layers are named":   {Title: "x", Layers: []SceneLayer{{Image: pic, Name: "a"}, {Image: pic, Name: "A"}}},
	}
	for want, spec := range cases {
		_, _, err := CreateScene(t.TempDir(), cat, spec)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", want, err)
		}
	}
}

func TestSceneParallaxSwitch(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	spec := SceneSpec{
		Title:    "Depth",
		Layers:   []SceneLayer{{Image: solid(400, 200, color.NRGBA{9, 9, 9, 255}), Depth: 0.2}},
		Parallax: &SceneParallax{},
	}
	dir, _, err := CreateScene(t.TempDir(), cat, spec)
	if err != nil {
		t.Fatal(err)
	}
	var scene struct {
		General map[string]any
		Objects []map[string]any
	}
	readJSON(t, filepath.Join(dir, "scene.json"), &scene)
	// our scripts move the layers, so Wallpaper Engine's camera stays put
	if scene.General["cameraparallax"] != false {
		t.Fatalf("camera parallax %v", scene.General["cameraparallax"])
	}
	// off, the picture covers the canvas exactly; on, it grows to 1 + 2 *
	// 0.25 * 0.5 * 0.2 + 0.004 and follows the mouse
	bg := scene.Objects[0]
	sc, ok := bg["scale"].(map[string]any)
	if !ok || sc["value"] != "1.00000 1.00000 1.00000" || !strings.Contains(sc["script"].(string), "PG = 1.054") {
		t.Fatalf("background scale %v", bg["scale"])
	}
	or, ok := bg["origin"].(map[string]any)
	if !ok || !strings.Contains(or["script"].(string), "input.cursorWorldPosition") {
		t.Fatalf("background origin %v", bg["origin"])
	}
	bound := or["scriptproperties"].(map[string]any)["on"].(map[string]any)
	if bound["user"] != "scene_parallax" || bound["value"] != false {
		t.Fatalf("switch binding %v", bound)
	}
	var project struct {
		General struct {
			Properties map[string]map[string]any
		}
	}
	readJSON(t, filepath.Join(dir, "project.json"), &project)
	if p := project.General.Properties["scene_parallax"]; p["type"] != "bool" || p["value"] != false {
		t.Fatalf("Mouse parallax switch %v", p)
	}

	// without parallax nothing is scripted
	spec.Parallax = nil
	dir, _, err = CreateScene(t.TempDir(), cat, spec)
	if err != nil {
		t.Fatal(err)
	}
	readJSON(t, filepath.Join(dir, "scene.json"), &scene)
	if _, scripted := scene.Objects[0]["origin"].(map[string]any); scripted {
		t.Fatal("a scene without parallax needs no scripts")
	}
}

func TestScenePlacementAndSize(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	spec := SceneSpec{
		Title: "Placed", Width: 1920, Height: 1080,
		Layers: []SceneLayer{
			{Image: solid(3840, 2160, color.NRGBA{9, 9, 9, 255})},
			{Name: "cloud", Image: solid(200, 100, color.NRGBA{200, 200, 255, 0}), X: 0.25, Y: 0.25, Width: 0.1, Depth: 0.5, Motion: "drift", Speed: 0.5},
		},
		Parallax: &SceneParallax{},
	}
	dir, _, err := CreateScene(t.TempDir(), cat, spec)
	if err != nil {
		t.Fatal(err)
	}
	// the 4K background is stored at the canvas size
	data, _ := os.ReadFile(filepath.Join(dir, "materials", "background.tex"))
	info, _, err := ReadTex(data)
	if err != nil || info.ImgW > 1940 || info.ImgW < 1920 {
		t.Fatalf("background texture %+v %v", info, err)
	}
	var scene struct{ Objects []map[string]any }
	readJSON(t, filepath.Join(dir, "scene.json"), &scene)
	// at 0.25, 0.25 of the canvas, y up
	origin := scene.Objects[1]["origin"].(map[string]any)
	if origin["value"] != "480.00000 810.00000 0.00000" {
		t.Fatalf("cloud origin %v", origin["value"])
	}
	code := origin["script"].(string)
	if !strings.Contains(code, "engine.runtime") || !strings.Contains(code, "follow();") {
		t.Fatal("a drifting layer moves by a script that also follows the mouse")
	}
}

func TestFlowMap(t *testing.T) {
	m := flowMap([]SceneFlow{{Area: [][][2]float64{{{0, 0}, {0.5, 0}, {0.5, 1}, {0, 1}}}, Angle: 90}}, 200, 100)
	// left half flows down: the map stores the opposite, up (green low);
	// the right half stays still (0.5 = 127)
	l, r := m.NRGBAAt(20, 50), m.NRGBAAt(180, 50)
	if l.R != 127 || l.G != 0 || r.R != 127 || r.G != 127 {
		t.Fatalf("flow map left %v right %v", l, r)
	}
}

func TestStarsAndPixelArt(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	spec := SceneSpec{
		Title: "Night", Pixelated: true, Width: 960, Height: 540,
		Layers: []SceneLayer{{Image: solid(480, 270, color.NRGBA{9, 9, 30, 255})}},
		Stars:  []SceneStars{{Area: [][][2]float64{{{0, 0}, {1, 0}, {1, 0.4}, {0, 0.4}}}, Count: 30}},
	}
	dir, res, err := CreateScene(t.TempDir(), cat, spec)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Toggles) != 1 || res.Toggles[0].Name != "scene_stars1" {
		t.Fatalf("toggles %+v", res.Toggles)
	}
	if !ScenePixelated(dir) {
		t.Fatal("a pixel scene should say so")
	}
	data, _ := os.ReadFile(filepath.Join(dir, "materials", "background.tex"))
	info, _, _ := ReadTex(data)
	if info.Flags&texFlagPoint == 0 || info.Mips != 1 || info.ImgW != 480 {
		t.Fatalf("pixel art texture %+v", info)
	}
	var sys struct {
		Emitter []struct {
			Origin, Distancemax string
			Rate                float64
		}
	}
	readJSON(t, filepath.Join(dir, "particles", "promptpaper", "stars1.json"), &sys)
	rate := 0.0
	for _, e := range sys.Emitter {
		var x, y, z float64
		fmt.Sscan(e.Origin, &x, &y, &z)
		// y up from the canvas center: the top 40% is y > 54
		if y < 54 || y > 270 {
			t.Fatalf("emitter outside the sky: %+v", e)
		}
		rate += e.Rate
	}
	if len(sys.Emitter) == 0 || math.Abs(rate-6) > 0.01 { // 30 stars living 5 s
		t.Fatalf("emitters %d, total rate %.2f", len(sys.Emitter), rate)
	}
}

func TestPixelSize(t *testing.T) {
	// 60x40 art pixels of random colors saved at 8x
	art := image.NewNRGBA(image.Rect(0, 0, 60, 40))
	for i := range art.Pix {
		art.Pix[i] = uint8(i * 37 % 251)
	}
	for i := 3; i < len(art.Pix); i += 4 {
		art.Pix[i] = 255
	}
	big := resize(art, 480, 320, true)
	if k := PixelSize(big); k != 8 {
		t.Fatalf("pixel size %d, want 8", k)
	}
	if back := unscale(big, 8); !bytes.Equal(back.Pix, art.Pix) {
		t.Fatal("unscale does not give the art back")
	}
	if k := PixelSize(resize(art, 479, 320, false)); k != 1 {
		t.Fatalf("a smoothed picture has pixel size %d, want 1", k)
	}
}

func TestPatchTiles(t *testing.T) {
	// a lake band across an 800 x 400 layer: a row of tiles at 2:1 that
	// overlap and fade in over each other, instead of the whole layer
	band := SceneEffectUse{Effect: "waterwaves", Area: [][][2]float64{{{0, 0.7}, {1, 0.7}, {1, 0.85}, {0, 0.85}}}}
	tiles, ok := patchTiles(band, SceneLayer{}, false, 800, 400)
	if !ok || len(tiles) < 3 {
		t.Fatalf("tiles %v %v", tiles, ok)
	}
	area := 0
	for i, tl := range tiles {
		b := tl.box
		area += b.Dx() * b.Dy()
		if b.Dx() != 2*b.Dy() && b.Dx() != 2*b.Dy()+1 {
			t.Fatalf("tile %d is %dx%d, not the layer's 2:1", i, b.Dx(), b.Dy())
		}
		if b.Min.Y > 256 || b.Max.Y < 364 {
			t.Fatalf("tile %d %v misses the band", i, b)
		}
		if i == 0 && (b.Min.X != 0 || tl.fadeX != 0) {
			t.Fatalf("first tile %v fade %d", b, tl.fadeX)
		}
		if i > 0 && (tl.fadeX <= 0 || tl.fadeX != tiles[i-1].box.Max.X-b.Min.X) {
			t.Fatalf("tile %d does not fade over the one before: %d", i, tl.fadeX)
		}
	}
	if tiles[len(tiles)-1].box.Max.X != 800 || area*2 > 800*400 {
		t.Fatalf("tiles end at %d and cover %d px", tiles[len(tiles)-1].box.Max.X, area)
	}
	// a thin strip along the bottom edge, where the room below is cut off:
	// tiles stay wider than their overlap
	strip := SceneEffectUse{Effect: "waterwaves", Area: [][][2]float64{{{0, 0.995}, {1, 0.995}, {1, 1}, {0, 1}}}}
	if thin, ok := patchTiles(strip, SceneLayer{}, false, 1600, 400); !ok || len(thin) > 40 {
		t.Fatalf("thin strip: %d tiles, %v", len(thin), ok)
	}
	// effects that spread light, moving layers and pixel art stay whole
	for _, c := range []struct {
		u     SceneEffectUse
		l     SceneLayer
		pixel bool
	}{
		{SceneEffectUse{Effect: "godrays", Area: band.Area}, SceneLayer{}, false},
		{band, SceneLayer{Motion: "drift"}, false},
		{band, SceneLayer{}, true},
		{SceneEffectUse{Effect: "waterwaves"}, SceneLayer{}, false},
	} {
		if _, ok := patchTiles(c.u, c.l, c.pixel, 800, 400); ok {
			t.Fatalf("%+v should stay on the layer", c)
		}
	}
}

func TestScaledStaysInRange(t *testing.T) {
	e := &SceneEffect{ID: "waterflow", Params: []*EffectParam{
		{Name: "strength", Kind: "number", Default: "0.5", Range: []float64{0, 1}, key: "g_Strength"},
	}}
	u := SceneEffectUse{Effect: "waterflow", Values: map[string]any{"strength": 0.4}}
	got := u.scaled(e, 4).Values["strength"]
	if got != 1.0 {
		t.Fatalf("strength 0.4 on a 4x smaller patch: got %v, want the shader's most, 1", got)
	}
	if _, err := effectValue(e.Params[0], got); err != nil {
		t.Fatal(err)
	}
}

func TestFailedRebuildKeepsScene(t *testing.T) {
	install := fakeInstall(t)
	cat, err := LoadSceneCatalog(install)
	if err != nil {
		t.Fatal(err)
	}
	pic := solid(200, 100, color.NRGBA{40, 60, 80, 255})
	dir, _, err := CreateScene(t.TempDir(), cat, SceneSpec{Title: "Kept", Layers: []SceneLayer{{Image: pic,
		Effects: []SceneEffectUse{{Effect: "waterwaves"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	before := map[string][]byte{}
	for _, f := range []string{"scene.json", sceneStamp, "project.json", "materials/background.tex", "effects/waterwaves/effect.json"} {
		before[f], _ = os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
	}
	// a preset file gone from the install fails the build after the
	// layers are written
	os.Remove(filepath.Join(install, "assets", "presets", "snow", "materials", "presets", "snowflat.json"))
	_, err = BuildScene(dir, cat, SceneSpec{Title: "Kept", Layers: []SceneLayer{{Image: solid(300, 100, color.NRGBA{1, 2, 3, 255})}},
		Particles: []SceneParticles{{Preset: "snow", Variant: "Snow flat"}}})
	if err == nil {
		t.Fatal("the build should fail")
	}
	for f, data := range before {
		now, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil || !bytes.Equal(now, data) {
			t.Errorf("%s not put back: %v", f, err)
		}
	}
	for _, f := range []string{"particles", setAsideDir} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Errorf("%s left behind", f)
		}
	}
}

func TestScenePixelatedPhoto(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	dir, _, err := CreateScene(t.TempDir(), cat, SceneSpec{Title: "Photo", Layers: []SceneLayer{{Image: solid(200, 100, color.NRGBA{9, 9, 9, 255})}}})
	if err != nil {
		t.Fatal(err)
	}
	if ScenePixelated(dir) || ScenePixelated(t.TempDir()) {
		t.Fatal("photos and empty folders are not pixel art")
	}
	// a scene built here can be rebuilt until it is edited in the editor
	if err := CheckRebuild(dir); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "scene.json"), []byte(`{"edited":true}`), 0o644)
	if err := CheckRebuild(dir); err == nil {
		t.Fatal("an edited scene must not be rebuilt")
	}
	if err := CheckRebuild(t.TempDir()); err == nil {
		t.Fatal("a scene from elsewhere must not be rebuilt")
	}
}

func TestRebuildKeepsThumbnail(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	spec := SceneSpec{Title: "Thumb", Layers: []SceneLayer{{Image: solid(400, 300, color.NRGBA{200, 40, 40, 255})}}}
	dir, _, err := CreateScene(t.TempDir(), cat, spec)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "preview.jpg"))
	thumb, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil || thumb.Bounds().Dx() != 1024 || thumb.Bounds().Dy() != 576 {
		t.Fatalf("thumbnail %v %v", thumb.Bounds(), err)
	}
	// a capture saved as the thumbnail survives a rebuild
	os.WriteFile(filepath.Join(dir, "preview.jpg"), []byte("captured"), 0o644)
	if _, err := BuildScene(dir, cat, spec); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "preview.jpg")); string(data) != "captured" {
		t.Fatal("the rebuild replaced the captured thumbnail")
	}
}

func TestUnfinishedBuildRecovered(t *testing.T) {
	dir := t.TempDir()
	// a build that crashed after setting the earlier one aside
	os.MkdirAll(filepath.Join(dir, setAsideDir), 0o755)
	os.WriteFile(filepath.Join(dir, setAsideDir, "scene.json"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(dir, "scene.json"), []byte("half"), 0o644)
	restore, _, err := setAside(dir)
	if err != nil {
		t.Fatal(err)
	}
	restore()
	if data, _ := os.ReadFile(filepath.Join(dir, "scene.json")); string(data) != "old" {
		t.Fatalf("scene.json = %q, want the last whole build", data)
	}
}

func TestSceneSources(t *testing.T) {
	dir := t.TempDir()
	photo := solid(300, 200, color.NRGBA{120, 80, 40, 255})
	cutout := solid(50, 50, color.NRGBA{255, 255, 255, 0})
	if err := SaveSources(dir, map[string]Source{
		"background": {Image: photo, Crop: []float64{0, 0.1, 1, 0.9}},
		"cloud":      {Image: cutout},
	}); err != nil {
		t.Fatal(err)
	}
	// a photo as JPEG, a cut-out as PNG, each with its crop
	index := readSourceIndex(dir)
	if !strings.HasSuffix(index["background"].File, ".jpg") || !strings.HasSuffix(index["cloud"].File, ".png") {
		t.Fatalf("index %+v", index)
	}
	for _, e := range index {
		if _, err := os.Stat(filepath.Join(dir, "sources", e.File)); err != nil {
			t.Fatalf("missing sources/%s", e.File)
		}
	}
	bg, ok, err := LoadSource(dir, "background")
	if err != nil || !ok || !bg.Kept || bg.Image.Bounds().Dx() != 300 || len(bg.Crop) != 4 || bg.Crop[1] != 0.1 {
		t.Fatalf("background %+v %v %v", bg, ok, err)
	}
	bgFile := filepath.Join(dir, "sources", index["background"].File)
	info, _ := os.Stat(bgFile)
	// a kept source is not written again, and a layer that is gone loses its file
	if err := SaveSources(dir, map[string]Source{"background": bg}); err != nil {
		t.Fatal(err)
	}
	again, _ := os.Stat(bgFile)
	if again == nil || !again.ModTime().Equal(info.ModTime()) {
		t.Error("the kept picture was encoded again")
	}
	if _, err := os.Stat(filepath.Join(dir, "sources", index["cloud"].File)); err == nil {
		t.Error("the removed layer's picture is still there")
	}
	// a new picture gets a new file; the old one goes once the index names the new
	if err := SaveSources(dir, map[string]Source{"background": {Image: solid(300, 200, color.NRGBA{9, 9, 9, 255})}}); err != nil {
		t.Fatal(err)
	}
	if f := readSourceIndex(dir)["background"].File; f == index["background"].File {
		t.Error("a new picture should get a new file name")
	}
	if _, err := os.Stat(bgFile); err == nil {
		t.Error("the replaced picture is still there")
	}
	if _, ok, _ := LoadSource(dir, "cloud"); ok {
		t.Error("a removed layer has no source")
	}
}

// boxBlurRef is the plain blur boxBlur must match.
func boxBlurRef(v []float64, w, h, r int) {
	tmp := make([]float64, len(v))
	at := func(i, n int) int { return min(max(i, 0), n-1) }
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s := 0.0
			for i := -r; i <= r; i++ {
				s += v[y*w+at(x+i, w)]
			}
			tmp[y*w+x] = s / float64(2*r+1)
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			s := 0.0
			for i := -r; i <= r; i++ {
				s += tmp[at(y+i, h)*w+x]
			}
			v[y*w+x] = s / float64(2*r+1)
		}
	}
}

// A covering picture whose shown height is odd would sit half a pixel off
// the screen's grid and look soft; its texture gets the canvas's parity.
func TestCoverAlignsToPixels(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	// 5604 x 4003 covers 1920 x 1080 at 1920 x 1371.4 (odd when rounded);
	// 5001 x 2000 covers it at 2700.5 x 1080, so the wide side is bumped
	for _, size := range [][2]int{{5604, 4003}, {5001, 2000}} {
		spec := SceneSpec{Title: "Aligned", Width: 1920, Height: 1080,
			Layers: []SceneLayer{{Image: solid(size[0], size[1], color.NRGBA{40, 80, 120, 255})}}}
		dir, _, err := CreateScene(t.TempDir(), cat, spec)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(filepath.Join(dir, "materials", "background.tex"))
		info, _, err := ReadTex(data)
		if err != nil || (1920-info.ImgW)%2 != 0 || (1080-info.ImgH)%2 != 0 {
			t.Fatalf("%v: background texture %+v %v: its edges must fall on whole pixels", size, info, err)
		}
		// shown one texel to one pixel, so it still covers the canvas
		var scene struct {
			Objects []struct {
				Name  string `json:"name"`
				Scale string `json:"scale"`
			} `json:"objects"`
		}
		raw, _ := os.ReadFile(filepath.Join(dir, "scene.json"))
		if err := json.Unmarshal(raw, &scene); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, o := range scene.Objects {
			if o.Name == "background" {
				found = true
				if !strings.HasPrefix(o.Scale, "1.00000 1.00000") {
					t.Fatalf("%v: background scale %q, want 1:1", size, o.Scale)
				}
			}
		}
		if !found {
			t.Fatalf("%v: no background object in scene.json", size)
		}
	}
}

func TestSharpen(t *testing.T) {
	// a soft step gets steeper; flat areas and alpha stay as they are
	img := image.NewNRGBA(image.Rect(0, 0, 8, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 8; x++ {
			v := []uint8{50, 50, 50, 100, 150, 200, 200, 200}[x]
			img.SetNRGBA(x, y, color.NRGBA{v, v, v, 255})
		}
	}
	out := sharpen(img, 0.5)
	at := func(x int) uint8 { return out.NRGBAAt(x, 1).R }
	if at(0) != 50 || at(7) != 200 || out.NRGBAAt(3, 1).A != 255 {
		t.Fatalf("flat parts or alpha changed: %v", out.Pix[out.Stride:out.Stride*2])
	}
	if at(2) >= 50 || at(5) <= 200 {
		t.Fatalf("the step was not sharpened: %d %d", at(2), at(5))
	}
}

func TestBoxBlur(t *testing.T) {
	w, h := 37, 23
	for _, r := range []int{1, 4, 30} {
		a, b := make([]float64, w*h), make([]float64, w*h)
		for i := range a {
			a[i] = float64((i*7919)%251) / 250
			b[i] = a[i]
		}
		boxBlur(a, w, h, r)
		boxBlurRef(b, w, h, r)
		for i := range a {
			if math.Abs(a[i]-b[i]) > 1e-9 {
				t.Fatalf("r %d: pixel %d is %g, want %g", r, i, a[i], b[i])
			}
		}
	}
}

func BenchmarkBoxBlur(b *testing.B) {
	v := make([]float64, 1920*1080)
	for i := 0; i < b.N; i++ {
		boxBlur(v, 1920, 1080, 12)
	}
}

func TestCorruptProjectFailsRebuild(t *testing.T) {
	cat, err := LoadSceneCatalog(fakeInstall(t))
	if err != nil {
		t.Fatal(err)
	}
	spec := SceneSpec{Title: "Kept", Layers: []SceneLayer{{Image: solid(200, 100, color.NRGBA{40, 60, 80, 255})}}}
	dir, _, err := CreateScene(t.TempDir(), cat, spec)
	if err != nil {
		t.Fatal(err)
	}
	scene, _ := os.ReadFile(filepath.Join(dir, "scene.json"))
	bad := []byte(`{"title": "Kept", "workshopid": "123`)
	os.WriteFile(filepath.Join(dir, "project.json"), bad, 0o644)
	if _, err := BuildScene(dir, cat, spec); err == nil || !strings.Contains(err.Error(), "project.json") {
		t.Fatalf("a corrupt project.json should fail the build, got %v", err)
	}
	if now, _ := os.ReadFile(filepath.Join(dir, "project.json")); !bytes.Equal(now, bad) {
		t.Fatal("project.json was rewritten")
	}
	if now, _ := os.ReadFile(filepath.Join(dir, "scene.json")); !bytes.Equal(now, scene) {
		t.Fatal("the scene was not put back")
	}
}

func TestFailedSaveForgetsSources(t *testing.T) {
	dir := t.TempDir()
	if err := SaveSources(dir, map[string]Source{"background": {Image: solid(30, 20, color.NRGBA{1, 2, 3, 255})}}); err != nil {
		t.Fatal(err)
	}
	// saving the same picture again leaves its file as it is
	file := filepath.Join(dir, "sources", readSourceIndex(dir)["background"].File)
	before, _ := os.Stat(file)
	if err := SaveSources(dir, map[string]Source{"background": {Image: solid(30, 20, color.NRGBA{1, 2, 3, 255})}}); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.Stat(file); after == nil || !after.ModTime().Equal(before.ModTime()) {
		t.Error("the same picture was written again")
	}
	// an empty picture cannot be encoded: the old index must not survive
	// and name the previous build's pictures
	if err := SaveSources(dir, map[string]Source{"background": {Image: solid(0, 0, color.NRGBA{}), Lossless: true}}); err == nil {
		t.Fatal("an empty picture should fail")
	}
	if _, ok, _ := LoadSource(dir, "background"); ok {
		t.Error("a failed save left the previous picture as the kept one")
	}
}
