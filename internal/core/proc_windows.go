//go:build windows

package core

import (
	"os/exec"
	"syscall"
)

func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

// boostPriority starts the game at above-normal priority so Windows favours it.
func boostPriority(c *exec.Cmd) {
	if c.SysProcAttr != nil {
		c.SysProcAttr.CreationFlags |= 0x00008000
	}
}
