//go:build windows

package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	pRegisterHotKey  = user32.NewProc("RegisterHotKey")
	pGetMessageW     = user32.NewProc("GetMessageW")
	pGetForeground   = user32.NewProc("GetForegroundWindow")
	pGetWindowThread = user32.NewProc("GetWindowThreadProcessId")
)

const (
	modAlt      = 0x0001
	modControl  = 0x0002
	modShift    = 0x0004
	modNoRepeat = 0x4000
	wmHotkey    = 0x0312
)

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
}

// ListenHotkey registers Ctrl+Shift+F system-wide and calls fn each time it's pressed.
// It returns false if another program already owns the shortcut.
func ListenHotkey(fn func()) bool {
	ok := make(chan bool, 1)
	go func() {
		runtime.LockOSThread()
		r, _, _ := pRegisterHotKey.Call(0, 1, modControl|modShift|modNoRepeat, 'F')
		ok <- r != 0
		if r == 0 {
			return
		}
		var m winMsg
		for {
			r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if m.message == wmHotkey {
				go fn()
			}
		}
	}()
	return <-ok
}

// LauncherFocused reports whether one of our own windows is in the foreground.
func LauncherFocused() bool {
	h, _, _ := pGetForeground.Call()
	if h == 0 {
		return false
	}
	var pid uint32
	pGetWindowThread.Call(h, uintptr(unsafe.Pointer(&pid)))
	return int(pid) == os.Getpid()
}

const toastAppID = "Valtic.Launcher"

// registerToastApp makes Windows accept notifications from us (unpackaged apps
// need an AppUserModelID registered in the user's registry).
func registerToastApp() {
	exe, _ := os.Executable()
	icon := filepath.Join(DataDir(), "toast-icon.png")
	if _, err := os.Stat(icon); err != nil {
		_ = os.WriteFile(icon, toastIcon, 0o644)
	}
	key := `HKCU\Software\Classes\AppUserModelId\` + toastAppID
	for _, a := range [][]string{
		{"add", key, "/v", "DisplayName", "/t", "REG_SZ", "/d", "Valtic Launcher", "/f"},
		{"add", key, "/v", "IconUri", "/t", "REG_SZ", "/d", icon, "/f"},
	} {
		c := exec.Command("reg", a...)
		hideWindow(c)
		_ = c.Run()
	}
	_ = exe
}

var toastOnce = make(chan struct{}, 1)

// Notify shows a Windows notification.
func Notify(title, body string) {
	select {
	case toastOnce <- struct{}{}:
		registerToastApp()
	default:
	}
	x := func(s string) string {
		r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
		return r.Replace(s)
	}
	xml := `<toast><visual><binding template="ToastGeneric"><text>` + x(title) + `</text><text>` + x(body) + `</text></binding></visual><audio src="ms-winsoundevent:Notification.IM"/></toast>`
	ps := `[Windows.UI.Notifications.ToastNotificationManager,Windows.UI.Notifications,ContentType=WindowsRuntime]|Out-Null;` +
		`[Windows.Data.Xml.Dom.XmlDocument,Windows.Data.Xml.Dom.XmlDocument,ContentType=WindowsRuntime]|Out-Null;` +
		`$d=New-Object Windows.Data.Xml.Dom.XmlDocument;$d.LoadXml('` + strings.ReplaceAll(xml, "'", "''") + `');` +
		`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('` + toastAppID + `').Show([Windows.UI.Notifications.ToastNotification]::new($d))`
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", ps)
	hideWindow(c)
	_ = c.Start()
	go c.Wait()
}
