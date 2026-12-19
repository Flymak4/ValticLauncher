//go:build !windows

package core

func ListenHotkey(fn func()) bool { return false }
func LauncherFocused() bool       { return true }
func Notify(title, body string)   {}
