//go:build windows

package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// EnsureStartMenuShortcut adds "Valtic Launcher" to the Start menu (so it shows
// up in Windows search) and keeps it pointing at wherever the exe now lives.
func EnsureStartMenuShortcut() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	appdata := os.Getenv("APPDATA")
	if appdata == "" {
		return
	}
	lnk := filepath.Join(appdata, "Microsoft", "Windows", "Start Menu", "Programs", "Valtic Launcher.lnk")
	mark := filepath.Join(DataDir(), "shortcut.txt")
	if b, err := os.ReadFile(mark); err == nil && string(b) == exe {
		if _, err := os.Stat(lnk); err == nil {
			return // already there and current
		}
	}
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	script := "$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + q(lnk) + ");" +
		"$s.TargetPath=" + q(exe) + ";$s.WorkingDirectory=" + q(filepath.Dir(exe)) + ";" +
		"$s.IconLocation=" + q(exe+",0") + ";$s.Description='Valtic Launcher';$s.Save()"
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	hideWindow(c)
	if c.Run() == nil {
		os.MkdirAll(DataDir(), 0o755)
		os.WriteFile(mark, []byte(exe), 0o644)
	}
}
