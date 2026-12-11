//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

func exeSuffix() string { return ".exe" }

// hideConsole keeps a console window from appearing for a program the app starts.
func hideConsole(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
