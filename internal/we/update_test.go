package we

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func newProject(t *testing.T) string {
	t.Helper()
	dir, err := CreateWeb(t.TempDir(), "Props", "", "<html></html>")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func props(t *testing.T, kv map[string]string) map[string]json.RawMessage {
	t.Helper()
	out := map[string]json.RawMessage{}
	for k, v := range kv {
		out[k] = json.RawMessage(v)
	}
	return out
}

func readGeneral(t *testing.T, dir string) map[string]map[string]any {
	t.Helper()
	p, err := ReadProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	var g map[string]map[string]any
	if err := json.Unmarshal(p.General, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestUpdateProjectMetadataAndProperties(t *testing.T) {
	dir := newProject(t)
	title, desc := "Neon Tide", "slow waves"
	got, err := UpdateProject(dir, ProjectUpdate{
		Title: &title, Description: &desc, Tags: []string{"relaxing", "Pixel Art", "Relaxing"},
		Properties: props(t, map[string]string{
			"speed":  `{"text":"Speed","type":"slider","value":1,"min":0.1,"max":3,"step":0.1,"fraction":true}`,
			"accent": `{"text":"Accent","type":"color","value":"0.2 0.6 1"}`,
			"rain":   `{"text":"Rain","type":"bool","value":true,"order":10}`,
		}),
	})
	if err != nil {
		t.Fatal(err)
	}

	p, _ := ReadProject(dir)
	if p.Title != title || p.Description != desc {
		t.Fatalf("metadata = %q / %q", p.Title, p.Description)
	}
	if strings.Join(p.Tags, ",") != "Relaxing,Pixel art" {
		t.Fatalf("tags = %v (want canonical, deduplicated)", p.Tags)
	}

	// schemecolor keeps order 0; new properties without an order follow in
	// name order (accent 1, speed 2); an explicit order is kept.
	want := []string{"schemecolor:0", "accent:1", "speed:2", "rain:10"}
	var have []string
	for _, s := range got {
		have = append(have, s.Name+":"+strconv.Itoa(s.Order))
	}
	if strings.Join(have, " ") != strings.Join(want, " ") {
		t.Fatalf("summary = %v, want %v", have, want)
	}
	if readGeneral(t, dir)["properties"]["speed"].(map[string]any)["max"] != 3.0 {
		t.Fatal("slider fields were not written")
	}

	// remove one, keep the rest
	if _, err := UpdateProject(dir, ProjectUpdate{RemoveProperties: []string{"rain"}}); err != nil {
		t.Fatal(err)
	}
	if _, ok := readGeneral(t, dir)["properties"]["rain"]; ok {
		t.Fatal("rain was not removed")
	}
}

func TestUpdateProjectKeepsUnknownFields(t *testing.T) {
	dir := t.TempDir()
	orig := "\uFEFF" + `{"title":"x","type":"web","file":"index.html","workshopid":3123456789012345678,` +
		`"contentrating":"Everyone","general":{"supportsaudioprocessing":true,"properties":{` +
		`"schemecolor":{"order":0,"text":"ui_browse_properties_scheme_color","type":"color","value":"0 0 0"}}}}`
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	title := "y"
	if _, err := UpdateProject(dir, ProjectUpdate{Title: &title}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "project.json"))
	for _, s := range []string{"3123456789012345678", `"contentrating": "Everyone"`, `"supportsaudioprocessing": true`, `"title": "y"`} {
		if !strings.Contains(string(data), s) {
			t.Errorf("missing %s in %s", s, data)
		}
	}
}

func TestUpdateProjectRejectsWithoutWriting(t *testing.T) {
	cases := map[string]ProjectUpdate{
		"bad tag":          {Tags: []string{"Vaporwave"}},
		"bad name":         {Properties: props(t, map[string]string{"Speed": `{"text":"S","type":"bool","value":true}`})},
		"unknown type":     {Properties: props(t, map[string]string{"x": `{"text":"X","type":"knob","value":1}`})},
		"no label":         {Properties: props(t, map[string]string{"x": `{"type":"bool","value":true}`})},
		"no value":         {Properties: props(t, map[string]string{"x": `{"text":"X","type":"bool"}`})},
		"slider range":     {Properties: props(t, map[string]string{"x": `{"text":"X","type":"slider","value":5,"min":0,"max":1}`})},
		"slider strings":   {Properties: props(t, map[string]string{"x": `{"text":"X","type":"slider","value":"1","min":0,"max":2}`})},
		"color format":     {Properties: props(t, map[string]string{"x": `{"text":"X","type":"color","value":"#ff0000"}`})},
		"color range":      {Properties: props(t, map[string]string{"x": `{"text":"X","type":"color","value":"1 2 0"}`})},
		"bool string":      {Properties: props(t, map[string]string{"x": `{"text":"X","type":"bool","value":"true"}`})},
		"combo no options": {Properties: props(t, map[string]string{"x": `{"text":"X","type":"combo","value":"a"}`})},
		"combo bad value":  {Properties: props(t, map[string]string{"x": `{"text":"X","type":"combo","value":"z","options":[{"label":"A","value":"a"}]}`})},
		"remove scheme":    {RemoveProperties: []string{"schemecolor"}},
		"remove missing":   {RemoveProperties: []string{"nope"}},
		"not an object":    {Properties: props(t, map[string]string{"x": `[1,2]`})},
	}
	for name, u := range cases {
		t.Run(name, func(t *testing.T) {
			dir := newProject(t)
			before, _ := os.ReadFile(filepath.Join(dir, "project.json"))
			// a valid change in the same call must not be written either
			title := "changed"
			u.Title = &title
			if _, err := UpdateProject(dir, u); err == nil {
				t.Fatal("accepted")
			}
			after, _ := os.ReadFile(filepath.Join(dir, "project.json"))
			if string(before) != string(after) {
				t.Fatal("project.json changed although the update failed")
			}
		})
	}
}

func TestUpdateProjectAudioReactive(t *testing.T) {
	dir := newProject(t)
	on := true
	if _, err := UpdateProject(dir, ProjectUpdate{AudioReactive: &on}); err != nil {
		t.Fatal(err)
	}
	g := readGeneralRaw(t, dir)
	if string(g["supportsaudioprocessing"]) != "true" {
		t.Fatalf("supportsaudioprocessing = %s", g["supportsaudioprocessing"])
	}
	if _, ok := g["properties"]; !ok {
		t.Fatal("existing properties were dropped")
	}
	off := false
	if _, err := UpdateProject(dir, ProjectUpdate{AudioReactive: &off}); err != nil {
		t.Fatal(err)
	}
	if string(readGeneralRaw(t, dir)["supportsaudioprocessing"]) != "false" {
		t.Fatal("could not turn audio off")
	}
}

func readGeneralRaw(t *testing.T, dir string) map[string]json.RawMessage {
	t.Helper()
	p, err := ReadProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	var g map[string]json.RawMessage
	if err := json.Unmarshal(p.General, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestUpdateProjectCombo(t *testing.T) {
	dir := newProject(t)
	_, err := UpdateProject(dir, ProjectUpdate{Properties: props(t, map[string]string{
		"mode": `{"text":"Mode","type":"combo","value":"calm","options":[{"label":"Calm","value":"calm"},{"label":"Storm","value":"storm"}]}`,
	})})
	if err != nil {
		t.Fatal(err)
	}
}
