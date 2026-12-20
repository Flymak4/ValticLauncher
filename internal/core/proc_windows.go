//go:build windows

package core

import (
	"os/exec"
	"path/filepath"
	"strings"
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

// preferFastGPU tells Windows to run Java on the high-performance graphics card.
// Laptops otherwise often run Minecraft on the slow built-in GPU.
func preferFastGPU(java string) {
	exes := []string{java}
	if strings.HasSuffix(strings.ToLower(java), "javaw.exe") {
		exes = append(exes, filepath.Join(filepath.Dir(java), "java.exe"))
	} else {
		exes = append(exes, filepath.Join(filepath.Dir(java), "javaw.exe"))
	}
	for _, e := range exes {
		c := exec.Command("reg", "add", `HKCU\Software\Microsoft\DirectX\UserGpuPreferences`, "/v", e, "/t", "REG_SZ", "/d", "GpuPreference=2;", "/f")
		hideWindow(c)
		_ = c.Run()
	}
}
