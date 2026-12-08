package we

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// Project is the subset of project.json we read and write.
type Project struct {
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	Type        string          `json:"type"`
	File        string          `json:"file"`
	Preview     string          `json:"preview,omitempty"`
	Tags        []string        `json:"tags,omitempty"`
	General     json.RawMessage `json:"general,omitempty"`
}

// Summary is what list_wallpapers returns per project.
type Summary struct {
	Name  string `json:"name"` // folder name, used as the project id
	Title string `json:"title"`
	Type  string `json:"type"`
	Path  string `json:"path"`
}

// projectPrefix marks folders created by this server.
const projectPrefix = "promptpaper-"

// maxFileBytes caps a single written file so a runaway generation cannot fill the disk.
const maxFileBytes = 20 << 20

// defaultGeneral gives every web wallpaper the scheme color property the editor expects.
const defaultGeneral = `{"properties":{"schemecolor":{"order":0,"text":"ui_browse_properties_scheme_color","type":"color","value":"0 0 0"}}}`

// translit maps common non-ASCII letters (Turkish first) to ASCII for folder names.
var translit = map[rune]rune{
	'ş': 's', 'ı': 'i', 'ğ': 'g', 'ü': 'u', 'ö': 'o', 'ç': 'c',
	'á': 'a', 'à': 'a', 'â': 'a', 'ä': 'a', 'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'î': 'i', 'ï': 'i', 'ó': 'o', 'ô': 'o', 'ú': 'u', 'û': 'u', 'ñ': 'n',
}

// Slugify turns a title into a safe folder name.
func Slugify(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		if t, ok := translit[r]; ok {
			r = t
		}
		switch {
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if len(s) > 48 {
		s = strings.Trim(s[:48], "-")
	}
	if s == "" {
		s = "wallpaper"
	}
	return s
}

// CreateWeb writes a new web wallpaper project and returns its folder.
// It never overwrites: a taken name gets a numeric suffix.
func CreateWeb(myProjects, title, description, html string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", errors.New("title is required")
	}
	if strings.TrimSpace(html) == "" {
		return "", errors.New("html is required")
	}
	if err := os.MkdirAll(myProjects, 0o755); err != nil {
		return "", err
	}

	base := projectPrefix + strings.TrimPrefix(Slugify(title), projectPrefix)
	if base == projectPrefix {
		base += "wallpaper"
	}
	dir := filepath.Join(myProjects, base)
	for i := 2; dirExists(dir); i++ {
		dir = filepath.Join(myProjects, fmt.Sprintf("%s-%d", base, i))
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return "", err
	}

	proj := Project{
		Title:       title,
		Description: description,
		Type:        "web",
		File:        "index.html",
		Tags:        []string{"Abstract"},
		General:     json.RawMessage(defaultGeneral),
	}
	if err := writeJSON(filepath.Join(dir, "project.json"), proj); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		return "", err
	}
	return dir, nil
}

// Resolve maps a project name (folder name) to its folder inside myprojects.
func Resolve(myProjects, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return "", fmt.Errorf("%w: invalid name %q", ErrNotFound, name)
	}
	dir := filepath.Join(myProjects, name)
	if !fileExists(filepath.Join(dir, "project.json")) {
		return "", fmt.Errorf("%w: %q", ErrNotFound, name)
	}
	return dir, nil
}

// SafeJoin joins rel onto dir and refuses anything that escapes dir.
func SafeJoin(dir, rel string) (string, error) {
	rel = filepath.FromSlash(strings.TrimSpace(rel))
	// On Windows `\x` is not absolute (no drive) but is still rooted, so reject it too.
	if rel == "" || filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" || os.IsPathSeparator(rel[0]) {
		return "", fmt.Errorf("path must be relative to the project: %q", rel)
	}
	full := filepath.Join(dir, rel)
	inside, err := filepath.Rel(dir, full)
	if err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes the project folder: %q", rel)
	}
	return full, nil
}

// WriteFile writes (or replaces) one file inside a project.
func WriteFile(projectDir, rel, content string) (string, error) {
	if len(content) > maxFileBytes {
		return "", fmt.Errorf("file too large: %d bytes (limit %d)", len(content), maxFileBytes)
	}
	full, err := SafeJoin(projectDir, rel)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(filepath.Base(full), "project.json") {
		var p map[string]any
		if err := json.Unmarshal([]byte(content), &p); err != nil {
			return "", fmt.Errorf("project.json is not valid JSON: %w", err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	return full, os.WriteFile(full, []byte(content), 0o644)
}

// ImportAsset copies a file from anywhere on disk into the project.
func ImportAsset(projectDir, src, destRel string) (string, error) {
	st, err := os.Stat(src)
	if err != nil {
		return "", fmt.Errorf("source not readable: %w", err)
	}
	if st.IsDir() {
		return "", fmt.Errorf("source is a folder, not a file: %s", src)
	}
	if destRel == "" {
		destRel = filepath.Join("assets", filepath.Base(src))
	}
	full, err := SafeJoin(projectDir, destRel)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.Create(full)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return "", err
	}
	return full, out.Close()
}

// List returns every project in myprojects, sorted by name.
func List(myProjects string) ([]Summary, error) {
	entries, err := os.ReadDir(myProjects)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Summary
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(myProjects, e.Name())
		p, err := ReadProject(dir)
		if err != nil {
			continue
		}
		out = append(out, Summary{Name: e.Name(), Title: p.Title, Type: p.Type, Path: dir})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ReadProject parses project.json, tolerating a UTF-8 BOM (the editor writes one).
func ReadProject(dir string) (*Project, error) {
	data, err := os.ReadFile(filepath.Join(dir, "project.json"))
	if err != nil {
		return nil, err
	}
	data = []byte(strings.TrimPrefix(string(data), "\xef\xbb\xbf"))
	var p Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
