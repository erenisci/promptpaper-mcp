package we

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"
)

// How a setting depends on the size of the object an effect runs on:
// shaders work in the object's texture coordinates (0 to 1 across it), so
// on a patch k times smaller than its layer the same value moves things k
// times less far and repeats noise k times less often.
type patchUnit int

const (
	unitDist    patchUnit = iota // an offset in texture coordinates: times k
	unitDistSq                   // squared by the shader before use: times sqrt(k)
	unitPerDist                  // a frequency, per texture width: divided by k
)

// localEffects change pixels only inside their mask (they move or tint what
// is there), so they can run on a patch cut around their area, with the
// settings that depend on size converted (read from each shader). Effects
// that spread light or sample far away (god rays, blurs, reflections), or
// whose settings cannot be converted (shimmer), need the whole layer.
var localEffects = map[string]map[string]patchUnit{
	"cloudmotion":   {"amount": unitDist, "granularity": unitPerDist},
	"foliagesway":   {"strength": unitDistSq, "scale": unitPerDist},
	"iris":          {"scale": unitDist},
	"pulse":         {},
	"shake":         {"strength": unitDist},
	"tint":          {},
	"watercaustics": {"granularity": unitPerDist},
	"waterflow":     {"strength": unitDist, "phasescale": unitPerDist},
	"waterripple":   {"scale": unitPerDist, "ripplestrength": unitDistSq, "animationspeed": unitDistSq, "scrollspeed": unitDistSq},
	"waterwaves":    {"strength": unitDistSq, "scale": unitPerDist, "scale2": unitPerDist},
}

// PatchUnitsMissing lists settings the unit table names that the installed
// effects no longer have (a Wallpaper Engine update renamed them): on a
// patch they would stay unconverted and look stronger or weaker.
func (c *SceneCatalog) PatchUnitsMissing() []string {
	var missing []string
	for id, units := range localEffects {
		e, ok := c.Effects[id]
		if !ok {
			continue
		}
		for name := range units {
			if e.param(name) == nil {
				missing = append(missing, id+"."+name)
			}
		}
	}
	slices.Sort(missing)
	return missing
}

// scaled converts the settings of an effect moved to a patch k times
// smaller than its layer, so it looks the same. Settings left out are
// converted from Wallpaper Engine's defaults.
func (u SceneEffectUse) scaled(e *SceneEffect, k float64) SceneEffectUse {
	units := localEffects[u.Effect]
	if len(units) == 0 || k == 1 {
		return u
	}
	vals := map[string]any{}
	for name, v := range u.Values {
		vals[name] = v
	}
	for name, unit := range units {
		p := e.param(name)
		if p == nil {
			continue
		}
		f := k
		switch unit {
		case unitDistSq:
			f = math.Sqrt(k)
		case unitPerDist:
			f = 1 / k
		}
		var nums []float64
		switch v := u.Values[p.Name].(type) {
		case nil:
			if v2, ok := u.Values[p.key]; ok {
				nums = numbers(v2)
			} else {
				for _, s := range strings.Fields(p.Default) {
					n, err := strconv.ParseFloat(s, 64)
					if err != nil {
						nums = nil
						break
					}
					nums = append(nums, n)
				}
			}
		default:
			nums = numbers(v)
		}
		if len(nums) == 0 {
			continue
		}
		delete(vals, p.key)
		if len(nums) == 1 {
			n := nums[0] * f
			// a small patch can ask for more than the shader allows; its
			// most is the closest it can come
			if len(p.Range) == 2 {
				n = min(max(n, p.Range[0]), p.Range[1])
			}
			vals[p.Name] = round5(n)
			continue
		}
		out := make([]any, len(nums))
		for i, n := range nums {
			out[i] = round5(n * f)
		}
		vals[p.Name] = out
	}
	v := u
	v.Values = vals
	return v
}

// numbers reads a setting given as a number or a list of numbers.
func numbers(v any) []float64 {
	switch x := v.(type) {
	case float64:
		return []float64{x}
	case int:
		return []float64{float64(x)}
	case []any:
		var out []float64
		for _, n := range x {
			f, ok := n.(float64)
			if !ok {
				return nil
			}
			out = append(out, f)
		}
		return out
	case []float64:
		return x
	}
	return nil
}

// patch is a part of a layer that carries the effects of one area.
type patch struct {
	tile
	uses []patchUse
}

type patchUse struct {
	u   SceneEffectUse
	id  string
	vis map[string]any // its switch: tiles of one area share it
}

// areas is every polygon of the patch's effects, in layer fractions.
func (p patch) areas() [][][2]float64 {
	var all [][][2]float64
	for _, pu := range p.uses {
		all = append(all, pu.u.Area...)
		for _, f := range pu.u.Flows {
			all = append(all, f.Area...)
		}
	}
	return all
}

// patchPad is the room left around an area, as a fraction of the layer's
// longer side: what an effect moves into its area comes from up to there
// (waterflow at strength 0.5 samples about 2.5% away).
const patchPad = 0.03

// patchDilate is how far past its areas a patch stays opaque.
const patchDilate = 0.01

// tile is one patch of an area: its box in layer texture pixels and the
// overlap at its start, where it fades in over the tile before it.
type tile struct {
	box          image.Rectangle
	fadeX, fadeY int
}

// patchTiles is where an effect can run on its own instead of on the whole
// w x h layer: boxes at the layer's proportions (so its settings convert by
// one factor on both axes) around a local effect's area, on a still layer.
// A long area (a lake, a band of sky) gets a row of overlapping tiles. Not
// worth it when they would cover more than two thirds of the layer.
func patchTiles(u SceneEffectUse, l SceneLayer, pixel bool, w, h int) ([]tile, bool) {
	if _, ok := localEffects[u.Effect]; !ok || pixel || (l.Motion != "" && l.Motion != "none") {
		return nil, false
	}
	polys := append([][][2]float64{}, u.Area...)
	feather := u.Feather
	for _, f := range u.Flows {
		polys = append(polys, f.Area...)
		feather = math.Max(feather, f.Feather)
	}
	if len(polys) == 0 {
		return nil, false
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, poly := range polys {
		for _, p := range poly {
			x0, x1 = math.Min(x0, p[0]), math.Max(x1, p[0])
			y0, y1 = math.Min(y0, p[1]), math.Max(y1, p[1])
		}
	}
	fw, fh := float64(w), float64(h)
	pad := patchPad*math.Max(fw, fh) + feather*math.Min(fw, fh)
	bx0, by0 := math.Max(0, x0*fw-pad), math.Max(0, y0*fh-pad)
	bx1, by1 := math.Min(fw, x1*fw+pad), math.Min(fh, y1*fh+pad)
	bw, bh := bx1-bx0, by1-by0
	overlap := patchPad * math.Max(fw, fh)

	// a box of the layer's proportions centred at cx, cy, inside the layer
	box := func(tw, cx, cy float64) image.Rectangle {
		pw := min(w, max(8, int(math.Round(tw))))
		ph := min(h, max(8, int(math.Round(float64(pw)*fh/fw))))
		x := min(max(0, int(math.Round(cx-float64(pw)/2))), w-pw)
		y := min(max(0, int(math.Round(cy-float64(ph)/2))), h-ph)
		return image.Rect(x, y, x+pw, y+ph)
	}
	cx, cy := (bx0+bx1)/2, (by0+by1)/2
	tiles := []tile{{box: box(math.Max(bw, bh*fw/fh), cx, cy)}}
	// a row of tiles as tall as the area (or a column as wide), when that
	// is clearly smaller than one box around it
	var line []tile
	if bw*fh >= bh*fw {
		if tw := bh * fw / fh; tw < bw-1 {
			overlap := math.Min(overlap, tw/3)
			n := int(math.Ceil((bw - overlap) / (tw - overlap)))
			step := (bw - tw) / float64(max(1, n-1))
			for i := 0; i < n; i++ {
				t := tile{box: box(tw, bx0+tw/2+float64(i)*step, cy)}
				if i > 0 {
					t.fadeX = line[i-1].box.Max.X - t.box.Min.X
				}
				line = append(line, t)
			}
		}
	} else if th := bw * fh / fw; th < bh-1 {
		overlap := math.Min(overlap, th/3)
		n := int(math.Ceil((bh - overlap) / (th - overlap)))
		step := (bh - th) / float64(max(1, n-1))
		for i := 0; i < n; i++ {
			t := tile{box: box(bw, cx, by0+th/2+float64(i)*step)}
			if i > 0 {
				t.fadeY = line[i-1].box.Max.Y - t.box.Min.Y
			}
			line = append(line, t)
		}
	}
	size := func(ts []tile) (a int) {
		for _, t := range ts {
			a += t.box.Dx() * t.box.Dy()
		}
		return a
	}
	if len(line) > 1 && size(line)*5 < size(tiles)*4 {
		tiles = line
	}
	if size(tiles)*3 > w*h*2 {
		return nil, false
	}
	return tiles, true
}

// within moves an effect's areas from layer fractions to fractions of the
// box b, with feathers kept the same size in pixels.
func (u SceneEffectUse) within(b image.Rectangle, w, h int) SceneEffectUse {
	conv := func(polys [][][2]float64) [][][2]float64 {
		out := make([][][2]float64, len(polys))
		for i, poly := range polys {
			out[i] = make([][2]float64, len(poly))
			for j, p := range poly {
				out[i][j] = [2]float64{
					(p[0]*float64(w) - float64(b.Min.X)) / float64(b.Dx()),
					(p[1]*float64(h) - float64(b.Min.Y)) / float64(b.Dy()),
				}
			}
		}
		return out
	}
	k := float64(min(w, h)) / float64(min(b.Dx(), b.Dy()))
	v := u
	if u.Area != nil {
		v.Area = conv(u.Area)
		v.Feather = u.Feather * k
	}
	v.Flows = nil
	for _, f := range u.Flows {
		g := f
		g.Area = conv(f.Area)
		if g.Feather == 0 {
			g.Feather = 0.02
		}
		g.Feather *= k
		v.Flows = append(v.Flows, g)
	}
	return v
}

// cropPatch cuts a tile out of the layer picture, transparent away from
// the areas and fading in over the tile before it.
func cropPatch(pic *image.NRGBA, t tile, areas [][][2]float64) *image.NRGBA {
	b := t.box
	w, h := pic.Rect.Dx(), pic.Rect.Dy()
	sub := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		copy(sub.Pix[y*sub.Stride:(y+1)*sub.Stride], pic.Pix[(b.Min.Y+y)*pic.Stride+b.Min.X*4:])
	}
	local := SceneEffectUse{Area: areas}.within(b, w, h).Area
	m := polygonMask(local, b.Dx(), b.Dy(), 0)
	mw, mh := m.Rect.Dx(), m.Rect.Dy()
	cov := make([]float64, mw*mh)
	for i, c := range m.Pix {
		cov[i] = float64(c) / 255
	}
	// about 1% of the layer around the areas stays, so what an effect
	// shifts in at their edges is there; beyond it the patch fades out,
	// so neighbouring patches do not hide each other's motion
	r := int(math.Round(patchDilate * float64(max(w, h)) * float64(mw) / float64(b.Dx()) / 2))
	for pass := 0; pass < 2 && r > 0; pass++ {
		boxBlur(cov, mw, mh, r)
	}
	ramp := func(v, n int) float64 {
		if n <= 0 || v >= n {
			return 1
		}
		f := float64(v) / float64(n)
		return f * f * (3 - 2*f)
	}
	for y := 0; y < b.Dy(); y++ {
		my := min(mh-1, y*mh/b.Dy())
		for x := 0; x < b.Dx(); x++ {
			a := math.Min(1, cov[my*mw+min(mw-1, x*mw/b.Dx())]*3) * ramp(x, t.fadeX) * ramp(y, t.fadeY)
			i := y*sub.Stride + x*4 + 3
			sub.Pix[i] = uint8(math.Round(float64(sub.Pix[i]) * a))
		}
	}
	return sub
}

// writePicture writes a picture with the material and model that show it.
func writePicture(dir, name string, pic *image.NRGBA, o TexOptions) error {
	tex, err := EncodeTexWith(pic, o)
	if err != nil {
		return err
	}
	if err := writeOwned(dir, "materials/"+name+".tex", tex); err != nil {
		return err
	}
	mat := map[string]any{"passes": []any{map[string]any{
		"blending": "translucent", "combos": map[string]any{"VERSION": 2}, "cullmode": "nocull",
		"depthtest": "disabled", "depthwrite": "disabled", "shader": "genericimage2", "textures": []any{name},
	}}}
	if err := writeOwnedJSON(dir, "materials/"+name+".json", mat); err != nil {
		return err
	}
	if err := writeOwnedJSON(dir, "models/"+name+".json", map[string]any{"autosize": true, "material": "materials/" + name + ".json"}); err != nil {
		return fmt.Errorf("%s: %v", name, err)
	}
	return nil
}
