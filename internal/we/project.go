package we

import (
	"bytes"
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
		case r == '\'' || r == '’':
			// apostrophes join their word: "Dragon's" is "dragons", not "dragon-s"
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
	dir, err := newProjectDir(myProjects, title)
	if err != nil {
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
		os.RemoveAll(dir)
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// VideoExts are the video containers Wallpaper Engine plays as video wallpapers.
var VideoExts = []string{".mp4", ".webm", ".m4v", ".mov", ".avi", ".wmv"}

// CreateVideo makes a video wallpaper project from a video file on disk.
// name is the file name to use inside the project (for example the name a
// download URL suggested); empty means the source file's own name.
func CreateVideo(myProjects, title, description, src, name string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", errors.New("title is required")
	}
	if name == "" {
		name = filepath.Base(src)
	}
	name = filepath.Base(filepath.Clean(name))
	if !hasExt(name, VideoExts) {
		return "", fmt.Errorf("%q is not a video Wallpaper Engine can play; use one of %s, or build a web wallpaper with a <video> tag",
			name, strings.Join(VideoExts, " "))
	}
	if st, err := os.Stat(src); err != nil || st.IsDir() {
		return "", fmt.Errorf("source video not readable: %s", src)
	}

	dir, err := newProjectDir(myProjects, title)
	if err != nil {
		return "", err
	}
	if err := copyFile(src, filepath.Join(dir, name)); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	proj := Project{
		Title:       title,
		Description: description,
		Type:        "video",
		File:        name,
		Tags:        []string{"Abstract"},
		General:     json.RawMessage(defaultGeneral),
	}
	if err := writeJSON(filepath.Join(dir, "project.json"), proj); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// newProjectDir creates an empty, never-used folder for a new project.
func newProjectDir(myProjects, title string) (string, error) {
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
	return dir, os.Mkdir(dir, 0o755)
}

func hasExt(name string, exts []string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, e := range exts {
		if ext == e {
			return true
		}
	}
	return false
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
	return writeBytes(full, []byte(content))
}

// WriteBytes writes (or replaces) one binary file inside a project.
func WriteBytes(projectDir, rel string, data []byte) (string, error) {
	if len(data) > maxFileBytes {
		return "", fmt.Errorf("file too large: %d bytes (limit %d)", len(data), maxFileBytes)
	}
	full, err := SafeJoin(projectDir, rel)
	if err != nil {
		return "", err
	}
	return writeBytes(full, data)
}

func writeBytes(full string, data []byte) (string, error) {
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	return full, os.WriteFile(full, data, 0o644)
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
	return full, copyFile(src, full)
}

// copyFile copies src to dst, replacing dst.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// SetPreview points project.json's "preview" at a file inside the project.
// The file is read as a generic map so fields this package does not know
// about (scene settings, workshop ids) survive the rewrite.
func SetPreview(projectDir, file string) error {
	if _, err := SafeJoin(projectDir, file); err != nil {
		return err
	}
	path := filepath.Join(projectDir, "project.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data = stripBOM(data)
	// RawMessage values are written back untouched, so large integers such
	// as workshop ids keep their exact digits.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("project.json: %w", err)
	}
	preview, err := json.Marshal(filepath.ToSlash(file))
	if err != nil {
		return err
	}
	raw["preview"] = preview
	return writeJSON(path, raw)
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
	data = stripBOM(data)
	var p Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// stripBOM drops a UTF-8 byte order mark; the Wallpaper Engine editor writes one.
func stripBOM(data []byte) []byte {
	return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
