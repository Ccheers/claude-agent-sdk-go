//go:build windows

package cli

import (
	"os/exec"
	"syscall"
)

// HideConsoleWindow 防止无控制台的宿主每次查版本或启动 CLI 时弹出黑窗。
func HideConsoleWindow(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
}
