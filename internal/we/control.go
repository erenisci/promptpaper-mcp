package we

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// PreviewTitle is the window title used for previews when none is given.
// capture_wallpaper looks the window up by this title.
const PreviewTitle = "Promptpaper Preview"

// WindowOpts opens the wallpaper in a pop-out window instead of the desktop.
// Used for previews: the user's real wallpaper is left alone.
type WindowOpts struct {
	Name   string
	Width  int
	Height int
}

// EntryFile picks the file openWallpaper should receive.
// Scenes go through project.json; web and video through their entry file.
// TODO(verify on WE 2.8+): whether project.json also works for web projects.
func EntryFile(projectDir string) (string, error) {
	p, err := ReadProject(projectDir)
	if err != nil {
		return "", fmt.Errorf("cannot read project.json: %w", err)
	}
	if p.Type == "scene" || p.File == "" {
		return filepath.Join(projectDir, "project.json"), nil
	}
	entry, err := SafeJoin(projectDir, p.File)
	if err != nil {
		return "", err
	}
	if !fileExists(entry) {
		return "", fmt.Errorf("entry file %q from project.json does not exist", p.File)
	}
	return entry, nil
}

// ApplyArgs builds the command line for openWallpaper. Split out for tests.
func ApplyArgs(entry string, monitor int, win *WindowOpts) []string {
	args := []string{"-control", "openWallpaper", "-file", entry}
	if win != nil {
		name := win.Name
		if name == "" {
			name = PreviewTitle
		}
		args = append(args, "-playInWindow", name)
		if win.Width > 0 {
			args = append(args, "-width", strconv.Itoa(win.Width))
		}
		if win.Height > 0 {
			args = append(args, "-height", strconv.Itoa(win.Height))
		}
		return args
	}
	return append(args, "-monitor", strconv.Itoa(monitor))
}

// Apply sends openWallpaper to the running Wallpaper Engine instance.
// If Wallpaper Engine is not running, this call starts it.
func Apply(ctx context.Context, inst *Install, projectDir string, monitor int, win *WindowOpts) (string, error) {
	entry, err := EntryFile(projectDir)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, inst.ControlExe, ApplyArgs(entry, monitor, win)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("openWallpaper failed: %w: %s", err, string(out))
	}
	return entry, nil
}
