package vision

import (
	"os/exec"
	"syscall"
)

// quiet runs a program without a console window, below normal priority.
func quiet(cmd *exec.Cmd) {
	const noWindow, belowNormal = 0x08000000, 0x00004000
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: noWindow | belowNormal}
}
