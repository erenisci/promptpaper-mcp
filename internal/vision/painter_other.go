//go:build !windows

package vision

import "os/exec"

func quiet(*exec.Cmd) {}
