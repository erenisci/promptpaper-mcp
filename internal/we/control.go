package we

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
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
	// Placed opens the window with its top-left corner at X, Y (screen
	// coordinates; 0, 0 is the top-left of the primary monitor). Without it
	// Wallpaper Engine picks the spot, which can be the screen of a game.
	Placed bool
	X, Y   int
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
		if win.Placed {
			args = append(args, "-x", strconv.Itoa(win.X), "-y", strconv.Itoa(win.Y))
		}
		return args
	}
	return append(args, "-monitor", strconv.Itoa(monitor))
}

// checkMonitor refuses a desktop monitor that is not connected: Wallpaper
// Engine would silently put the wallpaper on monitor 0 instead. connected is
// 0 when the count is unknown.
func checkMonitor(monitor int, win *WindowOpts, connected int) error {
	if win != nil {
		return nil
	}
	if monitor < 0 || (connected > 0 && monitor >= connected) {
		return fmt.Errorf("monitor %d is not connected: %d monitor(s) found, numbered from 0; Wallpaper Engine would put the wallpaper on monitor 0 instead", monitor, connected)
	}
	return nil
}

// Apply sends openWallpaper to the running Wallpaper Engine instance, or
// starts Wallpaper Engine with it when none is running. started reports the
// latter: Wallpaper Engine then needs several seconds before anything shows.
func Apply(ctx context.Context, inst *Install, projectDir string, monitor int, win *WindowOpts) (entry string, started bool, err error) {
	entry, err = EntryFile(projectDir)
	if err != nil {
		return "", false, err
	}
	if err := checkMonitor(monitor, win, Monitors()); err != nil {
		return "", false, err
	}
	args := ApplyArgs(entry, monitor, win)
	if !Running() {
		// With no instance to forward to, the control exe becomes Wallpaper
		// Engine itself and never exits: start it detached, do not wait on it.
		cmd := exec.Command(inst.ControlExe, args...)
		if err := cmd.Start(); err != nil {
			return "", false, fmt.Errorf("cannot start Wallpaper Engine: %w", err)
		}
		cmd.Process.Release()
		return entry, true, nil
	}
	cmdCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cmdCtx, inst.ControlExe, args...).CombinedOutput()
	if ctx.Err() != nil {
		return "", false, ctx.Err() // the caller gave up; Wallpaper Engine is not to blame
	}
	if cmdCtx.Err() != nil {
		return "", false, fmt.Errorf("Wallpaper Engine did not take the command within 30 s; check that it is not stuck on a dialog")
	}
	if err != nil {
		return "", false, fmt.Errorf("openWallpaper failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return entry, false, nil
}
