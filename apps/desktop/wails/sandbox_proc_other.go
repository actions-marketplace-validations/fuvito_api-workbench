//go:build !windows

package main

import "os/exec"

func exeSuffix() string { return "" }

func hideConsole(*exec.Cmd) {}
