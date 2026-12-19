package main

import (
	"context"
	"os/exec"
	"sync"
	"time"

	"valtic/internal/core"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the object the UI talks to.
type App struct {
	ctx     context.Context
	mu      sync.Mutex
	session *core.Session
	cancel  context.CancelFunc
	busy    bool
	pending string // downloaded update waiting for the game to close
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.session = core.LoadSession()
	core.CleanupOldBuild()
	go a.updateLoop()
}

// updateLoop installs an update found at startup straight away (so a new
// launch is always current). Updates found while Ember is open are only
// downloaded; the UI shows an "Update now" button for them.
func (a *App) updateLoop() {
	a.autoUpdate(true)
	for {
		time.Sleep(20 * time.Minute)
		a.mu.Lock()
		have := a.pending != ""
		a.mu.Unlock()
		if !have {
			a.autoUpdate(false)
		}
	}
}

// InstallUpdate is the "Update now" button.
func (a *App) InstallUpdate() string {
	a.mu.Lock()
	busy, have := a.busy, a.pending != ""
	a.mu.Unlock()
	if !have {
		return "No update is ready yet."
	}
	if busy {
		return "Close Minecraft first. The update installs when the game closes."
	}
	go a.installPending()
	return ""
}

// autoUpdate checks GitHub for a newer build, downloads it and restarts into it.
// If Minecraft is running, the swap waits until the game closes.
func (a *App) autoUpdate(atStartup bool) {
	u, err := core.CheckUpdate()
	if err != nil || u == nil {
		return
	}
	if atStartup {
		a.emit("update", map[string]any{"stage": "downloading", "build": u.Build})
	}
	p, err := core.DownloadUpdate(u)
	if err != nil {
		if atStartup {
			a.emit("update", map[string]any{"stage": "failed", "error": err.Error()})
		}
		return
	}
	a.mu.Lock()
	busy := a.busy
	a.pending = p
	a.mu.Unlock()
	if atStartup && !busy {
		a.installPending()
		return
	}
	a.emit("update", map[string]any{"stage": "ready", "build": u.Build})
}

func (a *App) installPending() {
	a.mu.Lock()
	p := a.pending
	a.pending = ""
	a.mu.Unlock()
	if p == "" {
		return
	}
	a.emit("update", map[string]any{"stage": "restarting"})
	if err := core.ApplyUpdate(p); err != nil {
		a.emit("update", map[string]any{"stage": "failed", "error": err.Error()})
		return
	}
	runtime.Quit(a.ctx)
}

func (a *App) BuildNumber() int { return core.BuildNumber() }

func (a *App) emit(event string, data any) { runtime.EventsEmit(a.ctx, event, data) }

type Boot struct {
	Session   *core.Session `json:"session"`
	Settings  core.Settings `json:"settings"`
	Installed []string      `json:"installed"`
	Busy      bool          `json:"busy"`
}

func (a *App) Boot() Boot {
	return Boot{Session: a.safe(), Settings: core.LoadSettings(), Installed: core.InstalledProfiles(), Busy: a.busy}
}

// safe hides tokens from the UI.
func (a *App) safe() *core.Session {
	if a.session == nil {
		return nil
	}
	s := *a.session
	s.Token, s.Refresh = "", ""
	return &s
}

func (a *App) Versions() (*core.Manifest, error) { return core.FetchManifest() }
func (a *App) Art() ([]core.Art2, error)         { return core.PatchNoteArt() }
func (a *App) News() ([]core.Art2, error)        { return core.NewsArt() }

func (a *App) SaveSettings(s core.Settings) { core.SaveSettings(s) }

// StartLogin returns the code to show; the result arrives as a "login" event.
func (a *App) StartLogin() (*core.DeviceCode, error) {
	d, err := core.StartDeviceLogin()
	if err != nil {
		return nil, err
	}
	go func() {
		s, err := core.FinishDeviceLogin(a.ctx, d)
		if err != nil {
			a.emit("login", map[string]any{"error": err.Error()})
			return
		}
		a.mu.Lock()
		a.session = s
		a.mu.Unlock()
		a.emit("login", map[string]any{"session": a.safe()})
	}()
	return d, nil
}

func (a *App) OpenURL(u string) { runtime.BrowserOpenURL(a.ctx, u) }

func (a *App) SignOut() {
	a.mu.Lock()
	a.session = nil
	a.mu.Unlock()
	core.SaveSession(nil)
}

// Play installs (if needed) and starts a version. fabric adds the Fabric loader.
func (a *App) Play(version string, fabric bool) string {
	a.mu.Lock()
	if a.busy {
		a.mu.Unlock()
		return "Minecraft is already starting or running."
	}
	if a.session == nil {
		a.mu.Unlock()
		return "Sign in with Microsoft first."
	}
	a.busy = true
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	s := a.session
	a.mu.Unlock()
	a.emit("progress", map[string]any{"stage": "Preparing Minecraft…", "done": 0, "total": 0})
	go func() {
		defer func() {
			cancel()
			a.mu.Lock()
			a.busy = false
			a.mu.Unlock()
			a.emit("exited", nil)
		}()
		fail := func(err error) { a.emit("error", err.Error()) }
		ns, err := core.Refresh(s)
		if err != nil {
			fail(err)
			return
		}
		a.mu.Lock()
		a.session = ns
		a.mu.Unlock()
		id := version
		if fabric {
			if id, err = core.InstallFabric(version); err != nil {
				fail(err)
				return
			}
		}
		if err := core.Launch(ctx, id, ns, core.LoadSettings(), a.emit); err != nil && ctx.Err() == nil {
			fail(err)
		}
	}()
	return ""
}

func (a *App) Stop() {
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *App) SearchMods(q, mc string) ([]core.ModHit, error) { return core.SearchMods(q, mc) }

func (a *App) InstallMod(id, profile string) (string, error) { return core.InstallMod(id, profile) }

func (a *App) PickSkin(variant string) (string, error) {
	if a.session == nil {
		return "Sign in first.", nil
	}
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a skin (PNG)",
		Filters: []runtime.FileFilter{{DisplayName: "PNG image", Pattern: "*.png"}},
	})
	if err != nil || p == "" {
		return "", err
	}
	ns, err := core.Refresh(a.session)
	if err != nil {
		return "", err
	}
	if err := ns.SetSkin(p, variant); err != nil {
		return "", err
	}
	a.session = ns
	core.SaveSession(ns)
	a.emit("login", map[string]any{"session": a.safe()})
	return "", nil
}

func (a *App) SetCape(id string) error {
	ns, err := core.Refresh(a.session)
	if err != nil {
		return err
	}
	if err := ns.SetCape(id); err != nil {
		return err
	}
	a.session = ns
	core.SaveSession(ns)
	a.emit("login", map[string]any{"session": a.safe()})
	return nil
}

func (a *App) OpenGameFolder(profile string) {
	_ = exec.Command("explorer", core.GameDir(profile)).Start()
}
