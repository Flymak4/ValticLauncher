//go:build !windows

package core

import "os/exec"

func hideWindow(*exec.Cmd) {}

func boostPriority(*exec.Cmd) {}

func preferFastGPU(java string) {}
