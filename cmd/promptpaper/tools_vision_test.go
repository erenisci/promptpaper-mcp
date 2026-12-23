package main

import (
	"strings"
	"testing"

	"github.com/erenisci/promptpaper-mcp/internal/fx"
	"github.com/erenisci/promptpaper-mcp/internal/vision"
)

func analysis() *living {
	return &living{study: &vision.Study{
		Effects: []map[string]any{
			{"type": "blink", "style": "person"},
			{"type": "strands", "size": 0.02},
			{"type": "strands", "size": 0.01},
		},
		Areas: map[string]vision.Area{
			"sea": {Area: [][]vision.Point{{{0, 0.5}, {1, 0.5}, {1, 1}}}},
			"sky": {Area: [][]vision.Point{{{0, 0}, {1, 0}, {1, 0.4}}}},
		},
	}}
}

// What the call says wins over what the analysis found, and the rest stays.
func TestMergeAnalysis(t *testing.T) {
	cat, err := fx.Load()
	if err != nil {
		t.Fatal(err)
	}
	in := animateIn{LeaveOut: []string{"strands"}, Effects: []map[string]any{
		{"id": "strands_2", "amount": 0.5},
		{"type": "blink", "style": "animal"},
		{"type": "strands", "size": 0.03},
	}}
	if err := analysis().merge(cat, &in); err != nil {
		t.Fatal(err)
	}
	if len(in.Effects) != 3 {
		t.Fatalf("%v", in.Effects)
	}
	if e := in.Effects[0]; e["size"] != 0.01 || e["amount"] != 0.5 {
		t.Errorf("strands_2 should keep its size and get the amount: %v", e)
	}
	if in.Effects[1]["style"] != "animal" || in.Effects[2]["size"] != 0.03 {
		t.Errorf("own effects: %v", in.Effects)
	}
	if err := analysis().merge(cat, &animateIn{LeaveOut: []string{"wings"}}); err == nil {
		t.Error("leaving out what is not there must fail")
	}
}

func TestNameAreas(t *testing.T) {
	cat, _ := fx.Load()
	given := map[string]any{"type": "water", "area": "sea"}
	list := []map[string]any{given, {"type": "fog", "area": []any{"sea", "sky"}}, {"type": "sway", "area": []any{0.0, 0.0, 1.0, 1.0}}}
	if err := nameAreas(cat, list, analysis().study); err != nil {
		t.Fatal(err)
	}
	if a := list[0]["area"].([]any); len(a) != 1 || given["area"] != "sea" {
		t.Errorf("sea: %v; the caller's effect must not change: %v", a, given)
	}
	if a := list[1]["area"].([]any); len(a) != 2 {
		t.Errorf("both: %v", a)
	}
	if a := list[2]["area"].([]any); a[2] != 1.0 {
		t.Errorf("coordinates must stay: %v", a)
	}
	cfg := fx.Config{Effects: list}
	if err := cat.Normalize(&cfg); err != nil {
		t.Error(err)
	}
	err := nameAreas(cat, []map[string]any{{"type": "water", "area": "lake"}}, analysis().study)
	if err == nil || !strings.Contains(err.Error(), "sea, sky") {
		t.Errorf("an unknown name must list the known ones: %v", err)
	}
	if err := nameAreas(cat, []map[string]any{{"type": "water", "area": "lake"}}, nil); err == nil {
		t.Error("a name without an analysis must fail")
	}
}

// A tower in front of a moving sky stays out of it, but the area named as the
// moving thing itself does not.
func TestThingsInFrontStayStill(t *testing.T) {
	st := &vision.Study{Areas: map[string]vision.Area{
		"tower": {Area: [][]vision.Point{{{0.4, 0.2}, {0.5, 0.2}, {0.5, 0.9}, {0.4, 0.9}}}},
		"smoke": {Area: [][]vision.Point{{{0, 0}, {1, 0}, {1, 0.5}, {0, 0.5}}}},
	}}
	rect := []any{0.0, 0.1, 1.0, 0.45}
	poly := []any{[]any{0.0, 0.1}, []any{1.0, 0.1}, []any{1.0, 0.45}, []any{0.0, 0.45}}
	for _, area := range []any{rect, poly, []any{poly}} {
		if got := inFront("billow", map[string]any{"area": area}, nil, st); len(got) != 1 {
			t.Errorf("%v: %v", area, got)
		}
	}
	if got := inFront("billow", map[string]any{"area": rect, "except": []any{}}, nil, st); got != nil {
		t.Errorf("what the call says wins: %v", got)
	}
	if got := inFront("billow", map[string]any{}, []any{0.0, 0.5, 1.0, 1.0}, st); len(got) != 1 {
		t.Errorf("the usual area: %v", got)
	}
	if got := inFront("water", map[string]any{"area": rect}, nil, st); got != nil {
		t.Errorf("water: %v", got)
	}
}

func TestTooStill(t *testing.T) {
	sway := fx.Spec{"type": "sway", "area": []float64{0.1, 0.4, 0.3, 0.8}}
	sky := fx.Spec{"type": "billow", "area": []any{[]float64{0, 0}, []float64{1, 0}, []float64{1, 0.3}, []float64{0, 0.3}}}
	lights := fx.Spec{"type": "lights"}
	for _, c := range []struct {
		name    string
		effects []fx.Spec
		still   bool
	}{
		{"lights only", []fx.Spec{lights}, true},
		{"one tree", []fx.Spec{sway, lights}, true},
		{"a tree and the sky", []fx.Spec{sway, sky}, false},
		{"the camera moves", []fx.Spec{{"type": "depth_camera"}}, false},
	} {
		if got := tooStill(fx.Config{Image: "a.jpg", Effects: c.effects}); (got != "") != c.still {
			t.Errorf("%s: %q", c.name, got)
		}
	}
}
