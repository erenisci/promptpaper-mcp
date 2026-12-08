// Package we contains everything that talks to a local Wallpaper Engine
// installation: finding it, writing projects into it and controlling it.
// It has no external dependencies so it can be tested on any OS.
package we

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// Install describes a Wallpaper Engine installation on disk.
type Install struct {
	Root       string // .../steamapps/common/wallpaper_engine
	ControlExe string // executable used for -control commands
	MyProjects string // .../projects/myprojects, where our wallpapers live
	Workshop   string // .../steamapps/workshop/content/431960, empty if missing
}

// EnvOverride lets the user point at an install explicitly.
const EnvOverride = "WE_INSTALL_PATH"

const appFolder = "wallpaper_engine"

// Locate finds the Wallpaper Engine installation. Order: env override,
// every Steam library listed in libraryfolders.vdf, common default paths.
func Locate() (*Install, error) {
	var tried []string

	if p := strings.TrimSpace(os.Getenv(EnvOverride)); p != "" {
		if inst, ok := fromRoot(p); ok {
			return inst, nil
		}
		tried = append(tried, p+" (from "+EnvOverride+")")
	}

	for _, root := range candidateRoots() {
		if inst, ok := fromRoot(root); ok {
			return inst, nil
		}
		tried = append(tried, root)
	}

	return nil, fmt.Errorf("wallpaper engine installation not found; tried: %s; set %s to the wallpaper_engine folder",
		strings.Join(tried, ", "), EnvOverride)
}

func fromRoot(root string) (*Install, bool) {
	root = filepath.Clean(root)
	exe := ""
	// Either exe forwards -control to the running instance; prefer 64-bit.
	for _, name := range []string{"wallpaper64.exe", "wallpaper32.exe"} {
		if fileExists(filepath.Join(root, name)) {
			exe = filepath.Join(root, name)
			break
		}
	}
	if exe == "" {
		return nil, false
	}
	inst := &Install{
		Root:       root,
		ControlExe: exe,
		MyProjects: filepath.Join(root, "projects", "myprojects"),
	}
	// workshop lives next to steamapps/common
	ws := filepath.Join(root, "..", "..", "workshop", "content", "431960")
	if dirExists(ws) {
		inst.Workshop = filepath.Clean(ws)
	}
	return inst, true
}

func candidateRoots() []string {
	seen := map[string]bool{}
	var out []string
	add := func(p string) {
		key := strings.ToLower(filepath.Clean(p))
		if !seen[key] {
			seen[key] = true
			out = append(out, filepath.Clean(p))
		}
	}

	if steam := steamRoot(); steam != "" {
		libs := []string{steam}
		if data, err := os.ReadFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf")); err == nil {
			libs = append(libs, ParseLibraryFolders(string(data))...)
		}
		for _, lib := range libs {
			add(filepath.Join(lib, "steamapps", "common", appFolder))
		}
	}

	for _, p := range []string{
		`C:\Program Files (x86)\Steam\steamapps\common\wallpaper_engine`,
		`C:\Program Files\Steam\steamapps\common\wallpaper_engine`,
		`C:\SteamLibrary\steamapps\common\wallpaper_engine`,
		`D:\SteamLibrary\steamapps\common\wallpaper_engine`,
		`E:\SteamLibrary\steamapps\common\wallpaper_engine`,
	} {
		add(p)
	}
	return out
}

// steamRoot reads Steam's install folder from the registry on Windows.
// It shells out to reg.exe so the package needs no Windows-only imports.
func steamRoot() string {
	if runtime.GOOS != "windows" {
		return ""
	}
	out, err := exec.Command("reg", "query", `HKCU\Software\Valve\Steam`, "/v", "SteamPath").Output()
	if err != nil {
		return ""
	}
	return parseRegValue(string(out), "SteamPath")
}

// parseRegValue extracts a REG_SZ value from `reg query` output.
func parseRegValue(out, name string) string {
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 3 && strings.EqualFold(fields[0], name) && strings.HasPrefix(fields[1], "REG_") {
			// value may contain spaces, so take everything after the type column
			line := sc.Text()
			idx := strings.Index(line, fields[1])
			val := strings.TrimSpace(line[idx+len(fields[1]):])
			return filepath.FromSlash(val)
		}
	}
	return ""
}

var vdfPath = regexp.MustCompile(`"path"\s+"((?:[^"\\]|\\.)*)"`)

// ParseLibraryFolders returns the library paths listed in Steam's
// libraryfolders.vdf. Backslashes in the file are escaped as "\\".
func ParseLibraryFolders(vdf string) []string {
	var out []string
	for _, m := range vdfPath.FindAllStringSubmatch(vdf, -1) {
		p := strings.ReplaceAll(m[1], `\\`, `\`)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ErrNotFound is returned when a project name does not resolve.
var ErrNotFound = errors.New("project not found")

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
