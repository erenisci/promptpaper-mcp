//go:build !windows

package we

// Running reports whether a Wallpaper Engine process is running.
// Wallpaper Engine runs only on Windows.
func Running() bool { return false }

// Monitors returns the number of connected monitors, 0 if unknown.
func Monitors() int { return 0 }

// LargestScreen returns the size of the largest monitor, 0, 0 if unknown.
func LargestScreen() (int, int) { return 0, 0 }

// steamRoot returns Steam's install folder, "" if unknown.
func steamRoot() string { return "" }
