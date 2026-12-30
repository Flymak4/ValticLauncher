package main

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"valtic/internal/core"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the object the UI talks to.
type App struct {
	ctx          context.Context
	mu           sync.Mutex
	session      *core.Session
	cancel       context.CancelFunc
	busy         bool
	pending      string // downloaded update waiting for the game to close
	pendingBuild int

	hotkey     bool
	overlay    bool
	saveW      int
	saveH      int
	saveX      int
	saveY      int
	overlayMu  sync.Mutex
	names      map[string]string
	seenUnread map[string]int
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	core.DiscordLauncher()
	go core.StartBridge() // a game left open across a launcher restart reconnects
	a.ctx = ctx
	a.session = core.LoadSession()
	if a.session != nil {
		core.SetMenuCapes(a.session.Capes)
	}
	core.CleanupOldBuild()
	go core.EnsureStartMenuShortcut()
	go a.updateLoop()
	go a.friendsLoop()
	go a.signalLoop()
	go a.watchLoop()
	a.hotkey = core.ListenHotkey(a.ToggleOverlay)
	core.StartBridge()
	core.WardrobeWear = func(id, variant, cape string) {
		for _, sk := range core.ListSkins() {
			if sk.ID != id {
				continue
			}
			if sk.Variant != variant {
				_, _ = core.SaveSkin(id, "", variant, sk.Data)
			}
			core.MenuSkinChanged(id)
			if err := a.ApplySkin(id, sk.Data, variant, cape); err != nil {
				core.Notify("Skin not changed", err.Error())
			}
		}
	}
	core.WardrobeAdd = func() string {
		p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
			Title:   "Choose a skin (PNG)",
			Filters: []runtime.FileFilter{{DisplayName: "PNG image", Pattern: "*.png"}},
		})
		if err != nil || p == "" {
			return ""
		}
		data, err := core.ReadSkinFile(p)
		if err != nil {
			core.Notify("Skin not added", err.Error())
			return ""
		}
		name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		sk, err := core.SaveSkin("", name, "classic", data)
		if err != nil {
			core.Notify("Skin not added", err.Error())
			return ""
		}
		a.emit("skins-changed", nil)
		return sk.ID
	}
	core.OnBridgeAction("overlay", a.ToggleOverlay)
	core.OnBridgeAction("social", a.ToggleOverlay)
	core.OnBridgePrefix("skin:", func(id string) {
		a.mu.Lock()
		s := a.session
		a.mu.Unlock()
		cape := ""
		if s != nil {
			for _, c := range s.Capes {
				if c.Active {
					cape = c.ID
				}
			}
		}
		for _, sk := range core.ListSkins() {
			if sk.ID == id {
				core.MenuSkinChanged(id)
				if err := a.ApplySkin(id, sk.Data, sk.Variant, cape); err != nil {
					core.Notify("Skin not changed", err.Error())
				}
			}
		}
	})
	core.OnBridgeAction("mute", func() { a.emit("call-action", "mute") })
	core.OnBridgeAction("pvmute", func() { a.emit("pv-mute", true) })
	core.OnBridgeAction("pvon", func() { a.emit("pv-set", true) })
	core.OnBridgeAction("pvoff", func() { a.emit("pv-set", false) })
	core.PvHook = a.emit
	core.OnBridgeAction("hangup", func() { a.emit("call-action", "hangup") })
	core.OnBridgeAction("accept", func() { a.emit("call-action", "accept") })
	core.OnBridgeAction("decline", func() { a.emit("call-action", "decline") })
	core.OnBridgePrefix("callstart:", func(arg string) { a.emit("call-action", "call:"+arg) })
	// push-to-talk from the game: "talk", "quiet", "mode:1", "mode:0"
	core.OnBridgePrefix("pvptt:", func(arg string) { a.emit("pv-ptt", arg) })
	// Add friend typed on the in-game title screen (Social tab)
	core.OnBridgePrefix("addfriend:", func(arg string) { go core.MenuAddFriend(arg) })
	// volume for one player: "<name>:<percent>"
	core.OnBridgePrefix("pvvol:", func(arg string) {
		if i := strings.LastIndex(arg, ":"); i > 0 {
			if n, err := strconv.Atoi(arg[i+1:]); err == nil {
				core.SetVoiceVolume(arg[:i], n)
			}
		}
	})
}

// updateLoop installs an update found at startup straight away (so a new
// launch is always current). Updates found while Ember is open are only
// downloaded; the UI shows an "Update now" button for them.
func (a *App) updateLoop() {
	a.autoUpdate(true)
	for {
		time.Sleep(3 * time.Minute)
		a.autoUpdate(false)
	}
}

// PendingUpdate lets the UI show the button if it missed the event.
func (a *App) PendingUpdate() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pending == "" {
		return 0
	}
	return a.pendingBuild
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
	a.mu.Lock()
	already := a.pending != "" && a.pendingBuild >= u.Build
	a.mu.Unlock()
	if already {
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
	a.pendingBuild = u.Build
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
func (a *App) BoostOn() bool                { return !core.BoostOff() }
func (a *App) SetBoost(on bool)             { core.SetBoost(on) }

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

// SetRenderer picks Vulkan or OpenGL for the next launch.
func (a *App) SetRenderer(r string) { core.SetRenderer(r) }

// VulkanOK says whether the Vulkan choice should be offered.
func (a *App) VulkanOK(mc, loader string) bool { return core.VulkanOK(mc, loader) }

// Play quick-launches a plain version (optionally with Fabric) in its shared folder.
func (a *App) Play(version string, fabric bool) string {
	return a.run(func(ctx context.Context, s *core.Session) error {
		id := version
		if fabric {
			var err error
			if id, err = core.InstallFabric(version); err != nil {
				return err
			}
			a.emit("progress", map[string]any{"stage": "Adding world sharing & voice chat…", "done": 0, "total": 0})
			core.RestoreMods(filepath.Join(core.GameDir(id), "mods"))
			core.EnsureMods(filepath.Join(core.GameDir(id), "mods"), version, "fabric", "e4mc")
			core.EnsureMenuMod(filepath.Join(core.GameDir(id), "mods"), version, "fabric")
			core.EnsureBoost(ctx, filepath.Join(core.GameDir(id), "mods"), version, "fabric", a.emit)
		}
		core.SetLaunchMC(version)
		if !fabric && core.HasMenuMod(version, "fabric") {
			// Vanilla gets the Valtic menu through a hidden Fabric loader: same game,
			// same saves and options, no other mods.
			if fid, err := core.InstallFabric(version); err == nil {
				mods := filepath.Join(core.GameDir(version), "mods")
				core.EnsureMenuMod(mods, version, "fabric")
				core.EnsureBoost(ctx, mods, version, "fabric", a.emit)
				core.MenuModsOnly(mods)
				return core.LaunchIn(ctx, fid, core.GameDir(version), s, core.LoadSettings().For("v:"+version), a.emit)
			}
		}
		return core.Launch(ctx, id, s, core.LoadSettings().For("v:"+version), a.emit)
	})
}

// PlayInstance launches a custom instance in its own folder with its own mods.
func (a *App) PlayInstance(instanceID string) string {
	return a.run(func(ctx context.Context, s *core.Session) error {
		in, err := core.GetInstance(instanceID)
		if err != nil {
			return err
		}
		id, err := core.ResolveProfile(ctx, in, a.emit)
		if err != nil {
			return err
		}
		if in.Official {
			if err := core.SyncOfficialMods(ctx, a.emit); err != nil {
				return err
			}
			core.EnsureMenuMod(filepath.Join(core.InstanceDir(in.ID), "mods"), in.MC, in.Loader)
			core.EnsureBoost(ctx, filepath.Join(core.InstanceDir(in.ID), "mods"), in.MC, in.Loader, a.emit)
		} else if in.Loader != "vanilla" {
			a.emit("progress", map[string]any{"stage": "Adding world sharing & voice chat…", "done": 0, "total": 0})
			core.RestoreMods(filepath.Join(core.InstanceDir(in.ID), "mods"))
			core.EnsureMods(filepath.Join(core.InstanceDir(in.ID), "mods"), in.MC, in.Loader, "e4mc")
			core.EnsureMenuMod(filepath.Join(core.InstanceDir(in.ID), "mods"), in.MC, in.Loader)
			core.EnsureBoost(ctx, filepath.Join(core.InstanceDir(in.ID), "mods"), in.MC, in.Loader, a.emit)
		}
		core.SetLaunchMC(in.MC)
		in.Played = time.Now().Unix()
		_ = core.UpdateInstance(*in)
		if in.Loader == "vanilla" && core.HasMenuMod(in.MC, "fabric") {
			if fid, err := core.InstallFabric(in.MC); err == nil {
				mods := filepath.Join(core.InstanceDir(in.ID), "mods")
				core.EnsureMenuMod(mods, in.MC, "fabric")
				core.EnsureBoost(ctx, mods, in.MC, "fabric", a.emit)
				core.MenuModsOnly(mods)
				id = fid
			}
		}
		return core.LaunchIn(ctx, id, core.InstanceDir(in.ID), s, core.LoadSettings().For(in.ID), a.emit)
	})
}

// run does the shared busy/sign-in/refresh bookkeeping around a launch.
func (a *App) run(launch func(ctx context.Context, s *core.Session) error) string {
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
			core.SetPresence(core.Presence{Activity: "In the launcher"})
			a.emit("exited", nil)
		}()
		ns, err := core.Refresh(s)
		if err != nil {
			a.emit("error", err.Error())
			return
		}
		a.mu.Lock()
		a.session = ns
		a.mu.Unlock()
		if core.FriendsSignedIn() {
			p := core.CurrentPresence()
			p.Activity = "Playing Minecraft"
			core.SetPresence(p)
		} else {
			go a.connectFriends()
		}
		if err := launch(ctx, ns); err != nil && ctx.Err() == nil {
			a.emit("error", err.Error())
		}
	}()
	return ""
}

// ---- instances ----

func (a *App) ListInstances() []core.Instance { core.EnsureOfficial(); return core.ListInstances() }
func (a *App) CreateInstance(name, mc, loader, icon, color string) (*core.Instance, error) {
	return core.CreateInstance(name, mc, loader, icon, color)
}
func (a *App) UpdateInstance(in core.Instance) error { return core.UpdateInstance(in) }
func (a *App) DeleteInstance(id string) error        { return core.DeleteInstance(id) }

// SetInstanceBackground changes a custom instance's picture on Home ("" resets it).
func (a *App) SetInstanceBackground(id, dataURL string) error {
	return core.SetInstanceBackground(id, dataURL)
}
func (a *App) InstalledMods(id string) []string      { return core.InstalledMods(id) }
func (a *App) OpenDataFolder() { _ = exec.Command("explorer", core.DataDir()).Start() }

func (a *App) OpenInstanceFolder(id string) {
	_ = exec.Command("explorer", core.InstanceDir(id)).Start()
}
func (a *App) SearchModsFor(q, mc, loader string) ([]core.ModHit, error) {
	return core.SearchModsFor(q, mc, loader)
}
func (a *App) InstallModTo(projectID, instanceID string) ([]string, error) {
	return core.InstallModTo(projectID, instanceID)
}

// ---- wardrobe ----

func (a *App) ListSkins() []core.SavedSkin {
	a.mu.Lock()
	s := a.session
	a.mu.Unlock()
	core.ImportCurrentSkin(s)
	return core.ListSkins()
}

// PickSkinFile opens a file dialog and returns the PNG as a data URL ("" if cancelled).
func (a *App) PickSkinFile() (string, error) {
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a skin (PNG)",
		Filters: []runtime.FileFilter{{DisplayName: "PNG image", Pattern: "*.png"}},
	})
	if err != nil || p == "" {
		return "", err
	}
	return core.ReadSkinFile(p)
}

func (a *App) SaveSkin(id, name, variant, data string) (*core.SavedSkin, error) {
	return core.SaveSkin(id, name, variant, data)
}
func (a *App) DeleteSkin(id string) error { return core.DeleteSkin(id) }

// ApplySkin saves the skin and puts it (and the cape) on the Minecraft account.
func (a *App) ApplySkin(skinID, data, variant, capeID string) error {
	a.mu.Lock()
	s := a.session
	a.mu.Unlock()
	if s == nil {
		return fmt.Errorf("sign in to change your skin")
	}
	ns, err := core.Refresh(s)
	if err != nil {
		return err
	}
	if err := ns.ApplySkin(skinID, data, variant, capeID); err != nil {
		return err
	}
	a.mu.Lock()
	a.session = ns
	a.mu.Unlock()
	core.SaveSession(ns)
	a.emit("login", map[string]any{"session": a.safe()})
	return nil
}

func (a *App) Stop() {
	if a.cancel != nil {
		a.cancel()
	}
}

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

// ---- friends ----

func (a *App) connectFriends() error {
	a.mu.Lock()
	s := a.session
	a.mu.Unlock()
	if s == nil {
		return fmt.Errorf("sign in first")
	}
	if ns, err := core.Refresh(s); err == nil {
		s = ns
		a.mu.Lock()
		a.session = ns
		a.mu.Unlock()
	}
	if err := core.FriendsLogin(s); err != nil {
		return err
	}
	if core.CurrentPresence().Activity == "" {
		core.SetPresence(core.Presence{Activity: "In the launcher"})
	}
	return nil
}

func (a *App) friendsLoop() {
	time.Sleep(3 * time.Second)
	for {
		if !core.FriendsSignedIn() {
			_ = a.connectFriends()
		} else {
			core.Heartbeat()
		}
		time.Sleep(45 * time.Second)
	}
}

func (a *App) FriendsConnect() string {
	if err := a.connectFriends(); err != nil {
		return err.Error()
	}
	return ""
}
func (a *App) Friends() (*core.FriendsState, error) {
	if !core.FriendsSignedIn() {
		if err := a.connectFriends(); err != nil {
			return nil, err
		}
	}
	return core.GetFriends()
}
func (a *App) AddFriend(name string) string       { return errStr(core.AddFriend(name)) }
func (a *App) AcceptFriend(id string) string      { return errStr(core.AcceptFriend(id)) }
func (a *App) RemoveFriend(id string) string      { return errStr(core.RemoveFriend(id)) }
func (a *App) SendMessage(to, body string) string { return errStr(core.SendMessage(to, body)) }
func (a *App) Messages(friend string, after int64) ([]core.Message, error) {
	return core.GetMessages(friend, after)
}

// JoinFriend launches the friend's Minecraft version and connects to where they are.
func (a *App) JoinFriend(id string) string {
	st, err := core.GetFriends()
	if err != nil {
		return err.Error()
	}
	for _, f := range st.Friends {
		if f.ID != id {
			continue
		}
		addr := f.JoinCode
		if addr == "" {
			addr = f.Server
		}
		if addr == "" || !f.Online {
			return f.Name + " isn't in a world you can join right now."
		}
		ver := f.Version
		if ver == "" {
			return "Can't tell which version " + f.Name + " is on."
		}
		// Prefer one of our instances on the same version, else plain vanilla.
		for _, in := range core.ListInstances() {
			if in.MC == ver {
				core.SetNextJoin(core.JoinArgs(ver, addr))
				return a.PlayInstance(in.ID)
			}
		}
		core.SetNextJoin(core.JoinArgs(ver, addr))
		return a.Play(ver, false)
	}
	return "Friend not found."
}

func errStr(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}

// ---- groups & calls ----

func (a *App) Groups() ([]core.Group, error) { return core.ListGroups() }
func (a *App) CreateGroup(name string, members []string) (string, error) {
	return core.CreateGroup(name, members)
}
func (a *App) AddToGroup(gid, uid string) string { return errStr(core.AddToGroup(gid, uid)) }
func (a *App) LeaveGroup(gid string) string      { return errStr(core.LeaveGroup(gid)) }
func (a *App) GroupMessages(gid string, after int64) ([]core.Message, error) {
	return core.GroupMessages(gid, after)
}
func (a *App) SendGroupMessage(gid, body string) string {
	return errStr(core.SendGroupMessage(gid, body))
}
// PvReport tells the launcher Valtic Voice's state so the in-game menu can show it.
func (a *App) PvReport(on, muted bool, near int) { core.PvReport(on, muted, near) }

// PvTalking tells the launcher who is speaking in Valtic Voice (the game shows an icon over their heads).
func (a *App) PvTalking(names []string, me bool) { core.PvTalking(names, me) }

func (a *App) SendSignal(to, room, kind, payload string) string {
	return errStr(core.SendSignal(to, room, kind, payload))
}
func (a *App) PollSignals() ([]core.Signal, error) { return core.PollSignals() }
func (a *App) SetCallRoom(room string)             { core.SetCallRoom(room) }
func (a *App) MyID() string                        { return core.MyID() }

// ---- in-game overlay & notifications ----

func (a *App) HotkeyReady() bool { return a.hotkey }

// ToggleOverlay turns the window into a small always-on-top friends panel
// (Ctrl+Shift+F), and back again.
func (a *App) ToggleOverlay() {
	a.overlayMu.Lock()
	defer a.overlayMu.Unlock()
	ctx := a.ctx
	if !a.overlay {
		a.saveW, a.saveH = runtime.WindowGetSize(ctx)
		a.saveX, a.saveY = runtime.WindowGetPosition(ctx)
		sw, sh := 1920, 1080
		if screens, err := runtime.ScreenGetAll(ctx); err == nil {
			for _, sc := range screens {
				if sc.IsPrimary || sc.IsCurrent {
					sw, sh = sc.Size.Width, sc.Size.Height
					break
				}
			}
		}
		w, h := 380, sh-160
		if h > 760 {
			h = 760
		}
		runtime.WindowUnminimise(ctx)
		runtime.WindowSetMinSize(ctx, 300, 400)
		runtime.WindowSetSize(ctx, w, h)
		runtime.WindowSetPosition(ctx, sw-w-24, 60)
		runtime.WindowSetAlwaysOnTop(ctx, true)
		runtime.WindowShow(ctx)
		a.overlay = true
		a.emit("overlay", true)
		return
	}
	a.overlay = false
	a.emit("overlay", false)
	runtime.WindowSetAlwaysOnTop(ctx, false)
	runtime.WindowSetMinSize(ctx, 980, 640)
	runtime.WindowSetSize(ctx, a.saveW, a.saveH)
	runtime.WindowSetPosition(ctx, a.saveX, a.saveY)
	a.mu.Lock()
	playing := a.busy
	a.mu.Unlock()
	if playing {
		runtime.WindowMinimise(ctx) // hand focus back to the game
	}
}

func (a *App) Notify(title, body string) {
	if !core.LauncherFocused() {
		core.Notify(title, body)
	}
}

func (a *App) nameOf(id string) string {
	a.overlayMu.Lock()
	defer a.overlayMu.Unlock()
	if n, ok := a.names[id]; ok {
		return n
	}
	return "Someone"
}

// signalLoop fetches call signals in Go so calls still ring while the window
// is minimised (the web view slows its own timers down when hidden).
func (a *App) signalLoop() {
	for {
		time.Sleep(1500 * time.Millisecond)
		if !core.FriendsSignedIn() {
			continue
		}
		list, err := core.PollSignals()
		if err != nil || len(list) == 0 {
			continue
		}
		for _, s := range list {
			if s.Kind == "ring" && !core.LauncherFocused() {
				who := a.nameOf(s.Sender)
				msg := who + " is calling you"
				if len(s.Room) > 2 && s.Room[:2] == "g:" {
					msg = who + " started a call in " + s.Payload
				}
				hint := "Open Valtic to answer"
				if a.hotkey {
					hint = "Press Ctrl+Shift+F to answer"
				}
				core.Notify(msg, hint)
			}
		}
		a.emit("signals", list)
	}
}

// watchLoop notices new messages and friend requests and tells the player.
func (a *App) watchLoop() {
	for {
		time.Sleep(10 * time.Second)
		if !core.FriendsSignedIn() {
			continue
		}
		st, err := core.GetFriends()
		if err != nil {
			continue
		}
		core.FetchNews()
		core.FetchPatchNotes()
		groups, _ := core.ListGroups()
		names := map[string]string{}
		now := map[string]int{}
		for _, f := range st.Friends {
			names[f.ID] = f.Name
			now["m:"+f.ID] = f.Unread
			if f.Status == "incoming" {
				now["r:"+f.ID] = 1
			}
		}
		gname := map[string]string{}
		for _, g := range groups {
			gname[g.ID] = g.Name
			now["g:"+g.ID] = g.Unread
			for _, m := range g.Members {
				names[m.ID] = m.Name
			}
		}
		a.overlayMu.Lock()
		first := a.seenUnread == nil
		prev := a.seenUnread
		a.seenUnread = now
		a.names = names
		a.overlayMu.Unlock()
		if first {
			continue
		}
		changed := false
		for k, n := range now {
			if n <= prev[k] {
				continue
			}
			changed = true
			if core.LauncherFocused() {
				continue
			}
			id := k[2:]
			switch k[:2] {
			case "m:":
				core.Notify(names[id], "sent you a message")
			case "g:":
				core.Notify(gname[id], "New message in the group")
			case "r:":
				core.Notify("Friend request", names[id]+" wants to be friends")
			}
		}
		if changed {
			a.emit("friends-update", nil)
		}
	}
}

// ---- Browse (mods, shader packs, data packs) ----

func (a *App) SearchContent(q, kind, target string) ([]core.ModHit, error) {
	return core.SearchContent(q, kind, target)
}
func (a *App) InstallContent(id, kind, target, world string) ([]string, error) {
	return core.InstallContent(id, kind, target, world)
}
func (a *App) InstalledContent(kind, target, world string) []string {
	return core.InstalledContent(kind, target, world)
}
func (a *App) ListWorlds(target string) []string { return core.ListWorlds(target) }

// ListContentFiles / RemoveContentFile back the Browse page's "Installed" view.
func (a *App) ListContentFiles(kind, target, world string) []core.ContentFile {
	return core.ListContentFiles(kind, target, world)
}
func (a *App) RemoveContentFile(kind, target, world, file string) string {
	if err := core.RemoveContentFile(kind, target, world, file); err != nil {
		return err.Error()
	}
	return ""
}

// SetCallState is called by the UI so the in-game menu can show the party.
func (a *App) SetCallState(c core.CallState) { core.SetCallState(c) }

func (a *App) HasMenuBackground() bool { return core.HasMenuBackground() }
func (a *App) ClearMenuBackground()    { core.ClearMenuBackground() }

// PickMenuBackground lets the player choose the picture behind the in-game menu.
func (a *App) PickMenuBackground() string {
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose your menu background",
		Filters: []runtime.FileFilter{{DisplayName: "Pictures", Pattern: "*.png;*.jpg;*.jpeg"}},
	})
	if err != nil || p == "" {
		return "cancel"
	}
	return errStr(core.SetMenuBackground(p))
}

// Valtic capes (OG cape for the first 10 players)
func (a *App) MyCapes() (*core.CapeInfo, error) { return core.MyCapes() }
func (a *App) SetValticCape(id string) string      { return errStr(core.SetCape(id)) }
func (a *App) CapeImage(id string) string          { return core.CapeImage(id) }

// Home: how many people are playing through Valtic right now
func (a *App) PlayingNow() core.PlayingCount { return core.PlayingNow() }

// News tab
func (a *App) ValticNews() []core.NewsPost { return core.ValticNews() }

// Screenshot gallery
func (a *App) Screenshots() []core.Screenshot      { return core.ListScreenshots() }
func (a *App) ScreenshotThumb(p string) string     { return core.ScreenshotThumb(p) }
func (a *App) ScreenshotFull(p string) string      { return core.ScreenshotFull(p) }
func (a *App) DeleteScreenshot(p string) string    { return errStr(core.DeleteScreenshot(p)) }
func (a *App) ShowScreenshot(p string)             { _ = exec.Command("explorer", "/select,", p).Start() }

// Valtic Voice volume for each player (percent, by lower-case name)
func (a *App) VoiceVolumes() map[string]int { return core.VoiceVolumes() }
