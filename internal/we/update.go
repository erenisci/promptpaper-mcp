package we

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// WorkshopTags are the tags Wallpaper Engine's editor and the Workshop accept.
var WorkshopTags = []string{
	"Abstract", "Animal", "Anime", "Cartoon", "CGI", "Cyberpunk", "Fantasy", "Game", "Girls", "Guys",
	"Landscape", "Medieval", "Memes", "MMD", "Music", "Nature", "Pixel art", "Relaxing", "Retro",
	"Sci-Fi", "Sports", "Technology", "Television", "Vehicle", "Unspecified",
}

// PropertyTypes are the user property types a web wallpaper can declare.
var PropertyTypes = []string{"slider", "color", "bool", "combo", "textinput", "file", "directory"}

// schemeColor is the property the editor creates for every project; it may
// be changed but not removed.
const schemeColor = "schemecolor"

var propertyName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// ProjectUpdate lists the changes to make; nil or empty fields are left alone.
type ProjectUpdate struct {
	Title       *string
	Description *string
	Tags        []string
	// Properties are added or replaced under general.properties.
	Properties map[string]json.RawMessage
	// RemoveProperties are deleted from general.properties.
	RemoveProperties []string
	// AudioReactive sets general.supportsaudioprocessing. Without it Wallpaper
	// Engine never calls the page's wallpaperRegisterAudioListener callback.
	AudioReactive *bool
}

// PropertySummary describes one user property after an update.
type PropertySummary struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Text  string `json:"text"`
	Order int    `json:"order"`
}

// UpdateProject applies u to project.json. Every field it does not touch,
// including ones this package does not know, is written back byte for byte.
// Nothing is written unless every change is valid.
func UpdateProject(projectDir string, u ProjectUpdate) ([]PropertySummary, error) {
	path := filepath.Join(projectDir, "project.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var top map[string]json.RawMessage
	if err := decodeStrict(stripBOM(data), &top); err != nil {
		return nil, fmt.Errorf("project.json: %w", err)
	}

	if u.Title != nil {
		if strings.TrimSpace(*u.Title) == "" {
			return nil, errors.New("title cannot be empty")
		}
		top["title"] = mustJSON(*u.Title)
	}
	if u.Description != nil {
		top["description"] = mustJSON(*u.Description)
	}
	if len(u.Tags) > 0 {
		tags, err := CanonicalTags(u.Tags)
		if err != nil {
			return nil, err
		}
		top["tags"] = mustJSON(tags)
	}

	general := map[string]json.RawMessage{}
	if raw, ok := top["general"]; ok {
		if err := decodeStrict(raw, &general); err != nil {
			return nil, fmt.Errorf("project.json general: %w", err)
		}
	}
	props := map[string]json.RawMessage{}
	if raw, ok := general["properties"]; ok {
		if err := decodeStrict(raw, &props); err != nil {
			return nil, fmt.Errorf("project.json general.properties: %w", err)
		}
	}

	for _, name := range u.RemoveProperties {
		if name == schemeColor {
			return nil, errors.New("schemecolor is required by Wallpaper Engine and cannot be removed")
		}
		if _, ok := props[name]; !ok {
			return nil, fmt.Errorf("no property named %q to remove", name)
		}
		delete(props, name)
	}

	// New properties without an order go after the existing ones, in name order.
	next := maxOrder(props) + 1
	names := make([]string, 0, len(u.Properties))
	for name := range u.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		prop, err := validateProperty(name, u.Properties[name])
		if err != nil {
			return nil, err
		}
		if _, ok := prop["order"]; !ok {
			prop["order"] = next
			next++
		}
		props[name] = mustJSON(prop)
	}

	if len(props) > 0 || len(u.Properties) > 0 || len(u.RemoveProperties) > 0 {
		general["properties"] = mustJSON(props)
	}
	if u.AudioReactive != nil {
		general["supportsaudioprocessing"] = mustJSON(*u.AudioReactive)
	}
	if len(general) > 0 {
		top["general"] = mustJSON(general)
	}
	if err := writeJSON(path, top); err != nil {
		return nil, err
	}
	return summarize(props), nil
}

// validateProperty checks one property against what Wallpaper Engine's
// settings panel can show, and returns it as a generic object.
func validateProperty(name string, raw json.RawMessage) (map[string]any, error) {
	if !propertyName.MatchString(name) {
		return nil, fmt.Errorf("property name %q must be lowercase letters, digits and underscores, starting with a letter (the page reads it as props.%s)", name, name)
	}
	var p map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&p); err != nil || p == nil {
		return nil, fmt.Errorf("property %q must be a JSON object", name)
	}
	fail := func(format string, args ...any) (map[string]any, error) {
		return nil, fmt.Errorf("property %q: "+format, append([]any{name}, args...)...)
	}

	typ, _ := p["type"].(string)
	if !contains(PropertyTypes, typ) {
		return fail("type must be one of %s", strings.Join(PropertyTypes, ", "))
	}
	if text, _ := p["text"].(string); strings.TrimSpace(text) == "" {
		return fail("text (the label shown in Wallpaper Engine) is required")
	}
	value, hasValue := p["value"]
	if !hasValue {
		return fail("value (the default) is required")
	}
	if o, ok := p["order"]; ok {
		if _, err := toFloat(o); err != nil {
			return fail("order must be a number")
		}
	}

	switch typ {
	case "slider":
		lo, err1 := toFloat(p["min"])
		hi, err2 := toFloat(p["max"])
		v, err3 := toFloat(value)
		if err1 != nil || err2 != nil || err3 != nil {
			return fail("a slider needs numeric min, max and value")
		}
		if lo >= hi || v < lo || v > hi {
			return fail("needs min < max and min <= value <= max (got %v, %v, %v)", lo, hi, v)
		}
		if step, ok := p["step"]; ok {
			if s, err := toFloat(step); err != nil || s <= 0 {
				return fail("step must be a positive number")
			}
		}
	case "color":
		s, _ := value.(string)
		if !isColor(s) {
			return fail(`a color value is three numbers from 0 to 1 separated by spaces, like "0.2 0.6 1"`)
		}
	case "bool":
		if _, ok := value.(bool); !ok {
			return fail("a bool value must be true or false")
		}
	case "combo":
		opts, ok := p["options"].([]any)
		if !ok || len(opts) == 0 {
			return fail(`a combo needs options: [{"label": "...", "value": "..."}]`)
		}
		found := false
		for _, o := range opts {
			m, ok := o.(map[string]any)
			if !ok || m["label"] == nil || m["value"] == nil {
				return fail("every combo option needs a label and a value")
			}
			found = found || fmt.Sprint(m["value"]) == fmt.Sprint(value)
		}
		if !found {
			return fail("the value must be one of the options' values")
		}
	case "textinput", "file", "directory":
		if _, ok := value.(string); !ok {
			return fail("value must be a string")
		}
	}
	return p, nil
}

func isColor(s string) bool {
	parts := strings.Fields(s)
	if len(parts) != 3 {
		return false
	}
	for _, f := range parts {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil || v < 0 || v > 1 {
			return false
		}
	}
	return true
}

// CanonicalTags checks tags against WorkshopTags, ignoring case and
// repeats, and returns them spelled as Wallpaper Engine spells them.
func CanonicalTags(in []string) ([]string, error) {
	var out []string
	for _, t := range in {
		match := ""
		for _, known := range WorkshopTags {
			if strings.EqualFold(strings.TrimSpace(t), known) {
				match = known
			}
		}
		if match == "" {
			return nil, fmt.Errorf("unknown tag %q; Wallpaper Engine accepts: %s", t, strings.Join(WorkshopTags, ", "))
		}
		if !contains(out, match) {
			out = append(out, match)
		}
	}
	return out, nil
}

func maxOrder(props map[string]json.RawMessage) int {
	top := 0
	for _, raw := range props {
		var p struct {
			Order json.Number `json:"order"`
		}
		if json.Unmarshal(raw, &p) == nil {
			if f, err := p.Order.Float64(); err == nil && int(f) > top {
				top = int(f)
			}
		}
	}
	return top
}

func summarize(props map[string]json.RawMessage) []PropertySummary {
	out := make([]PropertySummary, 0, len(props))
	for name, raw := range props {
		var p struct {
			Type  string      `json:"type"`
			Text  string      `json:"text"`
			Order json.Number `json:"order"`
		}
		json.Unmarshal(raw, &p)
		order, _ := p.Order.Float64()
		out = append(out, PropertySummary{Name: name, Type: p.Type, Text: p.Text, Order: int(order)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// decodeStrict decodes JSON keeping numbers exact.
func decodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return dec.Decode(v)
}

func toFloat(v any) (float64, error) {
	switch n := v.(type) {
	case json.Number:
		return n.Float64()
	case float64:
		return n, nil
	case int:
		return float64(n), nil
	}
	return 0, fmt.Errorf("not a number: %v", v)
}

func mustJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err) // only called with values built from valid JSON
	}
	return data
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
