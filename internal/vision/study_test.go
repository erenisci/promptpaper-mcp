package vision

import (
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func newStudier() *studier {
	return &studier{img: image.NewRGBA(image.Rect(0, 0, 1600, 900)), asp: 16.0 / 9, out: &Study{Areas: map[string]Area{}}, count: map[string]int{}}
}

func TestCheckParts(t *testing.T) {
	ok := Part{Kind: "hair", At: []float64{0.5, 0.1}, Tip: []float64{0.4, 0.5}}
	if err := Check([]Part{ok}); err != nil {
		t.Error(err)
	}
	for _, p := range []Part{
		{Kind: "hat", At: []float64{0.5, 0.5}},
		{Kind: "face", At: []float64{0.5, 0.5}},
		{Kind: "face", At: []float64{400, 200}, Size: 0.1},
		{Kind: "hair", At: []float64{0.5, 0.1}},
		{Kind: "hair", At: []float64{0.5, 0.1}, Tip: []float64{0.5, 0.1}},
		{Kind: "thing", At: []float64{0.5, 0.5}},
		{Kind: "head", At: []float64{0.5, 0.5}, Size: 0.1, Style: "wind"},
	} {
		if Check([]Part{p}) == nil {
			t.Errorf("%+v must fail", p)
		}
	}
	if Check(nil) == nil || Check(make([]Part, 30)) == nil {
		t.Error("none and too many must fail")
	}
}

// A long lock swings wider and slower than a short one, two locks never in
// step, and none of them bends the face.
func TestStrandsFollowTheirLength(t *testing.T) {
	s := newStudier()
	s.faces = []*Face{{Left: Point{0.44, 0.3}, Right: Point{0.56, 0.3}, Brow: Point{0.5, 0.22}, Chin: Point{0.5, 0.42}, Width: 0.12}}
	s.strand(Part{Kind: "hair"}, Point{0.57, 0.2}, Point{0.6, 0.35})
	s.strand(Part{Kind: "hair"}, Point{0.43, 0.2}, Point{0.36, 0.7})
	s.strand(Part{Kind: "hair"}, Point{0.45, 0.2}, Point{0.52, 0.5}) // across the face
	if len(s.out.Effects) != 3 {
		t.Fatalf("%d effects, notes %v", len(s.out.Effects), s.out.Notes)
	}
	short, long := s.out.Effects[0], s.out.Effects[1]
	if short["size"].(float64) >= long["size"].(float64) || short["period"].(float64) >= long["period"].(float64) {
		t.Errorf("short %v %v, long %v %v", short["size"], short["period"], long["size"], long["period"])
	}
	for i, e := range s.out.Effects {
		var line []Point
		for _, p := range e["area"].([]any) {
			line = append(line, Point{p.([]any)[0].(float64), p.([]any)[1].(float64)})
		}
		if contains(line, 0.5, 0.32) {
			t.Errorf("strand %d bends the middle of the face", i)
		}
	}
}

func TestLimitsAreNoted(t *testing.T) {
	s := newStudier()
	for i := 0; i < 11; i++ {
		x := 0.05 + 0.08*float64(i)
		s.strand(Part{Kind: "cloth"}, Point{x, 0.2}, Point{x, 0.6})
	}
	if len(s.out.Effects) != 8 || len(s.out.Notes) != 1 {
		t.Errorf("%d strands, notes %v", len(s.out.Effects), s.out.Notes)
	}
}

func TestSaveAndOpen(t *testing.T) {
	t.Setenv("PROMPTPAPER_TOOLS", filepath.Join(t.TempDir(), "tools"))
	st := &Study{Crop: []float64{0, 0, 1, 0.9}, Effects: []map[string]any{{"type": "blink"}}, Maps: []image.Image{weights(disc(40, 20, 20, 10, 8, 8), nil)}, Cutouts: []*Mask{disc(40, 20, 20, 10, 8, 8)}, Plate: image.NewRGBA(image.Rect(0, 0, 40, 20))}
	name, err := st.Save()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Open(name)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Cutouts) != 1 || len(got.Maps) != 1 || got.Plate == "" || got.Study.Crop[3] != 0.9 || len(got.Study.Effects) != 1 {
		t.Errorf("%+v", got)
	}
	for _, bad := range []string{"", "../../x", "0123456789"} {
		if _, err := Open(bad); err == nil {
			t.Errorf("%q must fail", bad)
		}
	}
	// only the latest stay, and nothing that is not ours goes
	dir, _ := studiesDir()
	keep := filepath.Join(dir, "my notes")
	if err := os.Mkdir(keep, 0o755); err != nil {
		t.Fatal(err)
	}
	small := &Study{}
	for i := 0; i < keepStudies+3; i++ {
		if _, err := small.Save(); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := os.ReadDir(dir)
	if _, err := os.Stat(keep); err != nil || len(list) != keepStudies+1 {
		t.Errorf("%d folders, notes %v", len(list), err)
	}
}

func TestSmoothKeepsTheOriginal(t *testing.T) {
	m := disc(64, 32, 32, 16, 6, 6)
	before := m.Cover()
	if got := m.Smooth(); got.Cover() <= before || math.Abs(m.Cover()-before) > 1e-9 {
		t.Errorf("smoothed %v, original %v was %v", got.Cover(), m.Cover(), before)
	}
}

func TestNotLeavesAnEyeOut(t *testing.T) {
	f := &Face{Width: 0.12, Eyes: [2]Point{{0.47, 0.3}, {0.53, 0.3}}}
	for _, c := range []struct {
		at          []float64
		left, right bool
	}{
		{[]float64{0.475, 0.31}, true, false},
		{[]float64{0.54, 0.29}, false, true},
		{[]float64{0.2, 0.3}, false, false}, // elsewhere in the picture
	} {
		if l, r := f.leftOut(0, [][]float64{c.at}), f.leftOut(1, [][]float64{c.at}); l != c.left || r != c.right {
			t.Errorf("%v leaves out left %v, right %v", c.at, l, r)
		}
	}
}

func TestWhatStandsInFrontIsCutOnce(t *testing.T) {
	back, front, beside := disc(200, 100, 100, 50, 80, 40), disc(100, 50, 40, 25, 12, 12), disc(200, 100, 180, 50, 30, 30)
	ear := func(p Point) bool { return p[1] < 0.5 }
	got := back.without(front, ear)
	if v := got.At(0.4, 0.42); v > 0.01 {
		t.Errorf("the cat's ear is on the girl's cut-out too: %.2f", v)
	}
	if v := got.At(0.4, 0.6); v < 0.99 {
		t.Errorf("a gap would open where the cat hardly moves: %.2f", v)
	}
	if v := got.At(0.7, 0.5); v < 0.99 {
		t.Errorf("the girl lost a part: %.2f", v)
	}
	if back.At(0.4, 0.5) < 0.99 {
		t.Error("the mask itself must stay as it is")
	}
	if back.without(beside, ear) != back {
		t.Error("what only touches is no part of it")
	}
}

func TestHeadTurnsAtTheNeck(t *testing.T) {
	s := newStudier()
	horse, cat := disc(160, 90, 60, 40, 50, 30), disc(160, 90, 135, 60, 20, 20)
	s.masks = []*Mask{horse, cat}
	s.parts = []Part{{Kind: "animal", At: []float64{0.85, 0.7}}, {Kind: "animal", At: []float64{0.3, 0.45}}, {Kind: "head", At: []float64{0.6, 0.5}}}
	if b, ok := s.bodyOf(Point{0.6, 0.5}, 0.2); !ok || b != (Point{0.3, 0.45}) {
		t.Errorf("the horse's head hangs on %v, %v", b, ok)
	}
	if _, ok := s.bodyOf(Point{0.84, 0.66}, 0.2); ok {
		t.Error("a head on its own middle tells no direction")
	}
	if b := both(horse, cat); b.At(0.3, 0.45) < 0.99 || b.At(0.85, 0.66) < 0.99 || b.At(0.7, 0.05) > 0 {
		t.Error("both must hold the two of them")
	}
}

// A cut-out takes the fur around its outline along, but nothing of the
// thing beside it.
func TestFurStaysOn(t *testing.T) {
	const w, h = 1280, 720
	block := func(x0, x1 int) *Mask {
		m := &Mask{W: w, H: h, A: make([]float32, w*h)}
		for y := 200; y < 500; y++ {
			for x := x0; x < x1; x++ {
				m.A[y*w+x] = 1
			}
		}
		return m
	}
	cat, dog := block(400, 700), block(700, 900)
	got := cat.furry([]*Mask{dog})
	at := func(x int) float32 { return got.A[350*w+x] }
	if at(550) != 1 || cat.A[350*w+390] != 0 {
		t.Error("the cut-out itself changed")
	}
	if at(394) < 0.9 {
		t.Errorf("fur just outside the outline is lost: %.2f", at(394))
	}
	if v := at(386); v < 0.2 || v > 0.8 {
		t.Errorf("the strip has no soft edge: %.2f", v)
	}
	// it must end inside the hole Fill makes, or fur would show twice
	if at(374) != 0 {
		t.Errorf("the strip is wider than what Fill clears: %.2f", at(374))
	}
	if at(705) != 0 {
		t.Errorf("it took %.2f of its neighbour", at(705))
	}
}
