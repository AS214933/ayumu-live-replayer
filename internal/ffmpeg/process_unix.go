//go:build !windows

package ffmpeg

import (
	"os/exec"
	"syscall"
)

func applyProcessGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func terminateProcessTree(pid int) error {
	return syscall.Kill(-pid, syscall.SIGTERM)
}

func killProcessTree(pid int) error {
	return syscall.Kill(-pid, syscall.SIGKILL)
}
