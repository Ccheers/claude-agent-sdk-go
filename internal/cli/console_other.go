//go:build !windows

package cli

import "os/exec"

// HideConsoleWindow 在非 Windows 平台不改变进程属性。
func HideConsoleWindow(*exec.Cmd) {}
