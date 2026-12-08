// Package libs embeds third-party JavaScript libraries that wallpapers may use.
// Wallpapers must work offline, so instead of loading a CDN the server copies
// the library into the project. The files under dist/ are produced by
// `go run ./tools/fetchlibs` from the versions pinned in libs.json.
package libs

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
)

//go:embed libs.json
var manifest []byte

//go:embed dist
var dist embed.FS

// Library describes one embedded library.
type Library struct {
	Name    string            `json:"name"`
	Version string            `json:"version"`
	License string            `json:"license"`
	Summary string            `json:"summary"`
	Usage   string            `json:"usage"`
	Sources map[string]string `json:"files"` // path in the npm package -> file name in dist/<name>
}

// All returns every embedded library, sorted by name.
func All() ([]Library, error) {
	var list []Library
	if err := json.Unmarshal(manifest, &list); err != nil {
		return nil, fmt.Errorf("libs.json: %w", err)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// Get returns the library with the given name.
func Get(name string) (*Library, error) {
	list, err := All()
	if err != nil {
		return nil, err
	}
	var names []string
	for i := range list {
		if strings.EqualFold(list[i].Name, name) {
			return &list[i], nil
		}
		names = append(names, list[i].Name)
	}
	return nil, fmt.Errorf("unknown library %q; available: %s", name, strings.Join(names, ", "))
}

// ProjectFiles returns the library's files keyed by their path inside a project,
// which is lib/<name>/<file>.
func (l *Library) ProjectFiles() (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, file := range l.Sources {
		data, err := dist.ReadFile(path.Join("dist", l.Name, file))
		if err != nil {
			return nil, fmt.Errorf("%s is missing from the build; run go run ./tools/fetchlibs: %w", file, err)
		}
		out[path.Join("lib", l.Name, file)] = data
	}
	return out, nil
}
