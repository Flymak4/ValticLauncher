package core

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	iofs "io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// The bridge is a tiny local web server the in-game menu mod talks to.
// It only listens on 127.0.0.1 and needs a random token given to the game.

type CallState struct {
	InCall  bool     `json:"inCall"`
	Title   string   `json:"title"`
	Members []Member `json:"members"`
	Muted   bool     `json:"muted"`
	Ring    string   `json:"ring"` // who is calling, while it rings
}

type Member struct {
	Name    string `json:"name"`
	Talking bool   `json:"talking"`
}

type hostInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Addr    string `json:"addr"`
}

var (
	brMu      sync.Mutex
	brPort    int
	brToken   string
	brCall    CallState
	brNews    = "Merry Christmas!\nfrom the Valtic team"
	brActions = map[string]func(){}
	brPrefix  = map[string]func(string){}
)

// StartBridge starts the server once and returns its port and token.
func StartBridge() (int, string) {
	brMu.Lock()
	defer brMu.Unlock()
	if brPort != 0 {
		return brPort, brToken
	}
	// Reuse the last port and token, so a game that's still open when the launcher
	// restarts (after an update, say) reconnects by itself instead of going silent.
	var saved struct {
		Port  int    `json:"port"`
		Token string `json:"token"`
	}
	bp := filepath.Join(DataDir(), "bridge.json")
	if b, err := os.ReadFile(bp); err == nil {
		_ = json.Unmarshal(b, &saved)
	}
	var ln net.Listener
	var err error
	if saved.Port > 0 && saved.Token != "" {
		if ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", saved.Port)); err == nil {
			brToken = saved.Token
		}
	}
	if ln == nil {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		brToken = hex.EncodeToString(b)
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			return 0, ""
		}
	}
	brPort = ln.Addr().(*net.TCPAddr).Port
	saved.Port, saved.Token = brPort, brToken
	if b, err := json.Marshal(saved); err == nil {
		_ = os.MkdirAll(DataDir(), 0o755)
		_ = os.WriteFile(bp, b, 0o600)
	}
	mux := http.NewServeMux()
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			brMu.Lock()
			tok := brToken
			brMu.Unlock()
			if r.Header.Get("X-Valtic-Token") != tok {
				http.Error(w, "no", http.StatusForbidden)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("/state", auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(bridgeState())
	}))
	mux.HandleFunc("/background", auth(func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile(menuBgPath())
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(b)
	}))
	mux.HandleFunc("/action", auth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST", http.StatusMethodNotAllowed)
			return
		}
		do := r.URL.Query().Get("do")
		if menuAction(do) || socialAction(do) || wardrobeAction(do) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		brMu.Lock()
		fn := brActions[do]
		if fn == nil {
			if i := strings.Index(do, ":"); i > 0 {
				if pf := brPrefix[do[:i+1]]; pf != nil {
					arg := do[i+1:]
					fn = func() { pf(arg) }
				}
			}
		}
		brMu.Unlock()
		if fn != nil {
			go fn()
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	registerMenuRoutes(mux, auth)
	registerSocialRoutes(mux, auth)
	registerNotifyRoutes(mux, auth)
	registerVoiceRoutes(mux, auth)
	registerCapeRoutes(mux, auth)
	srv := &http.Server{Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 60 * time.Second}
	go srv.Serve(ln)
	return brPort, brToken
}

// OnBridgeAction lets the app react to buttons in the game (overlay, mute, hangup).
func OnBridgeAction(name string, fn func()) { brMu.Lock(); brActions[name] = fn; brMu.Unlock() }

// OnBridgePrefix handles actions like "skin:<id>".
func OnBridgePrefix(prefix string, fn func(arg string)) {
	brMu.Lock()
	brPrefix[prefix] = fn
	brMu.Unlock()
}

func SetCallState(c CallState) { brMu.Lock(); brCall = c; brMu.Unlock(); noticeCall(c) }
func SetNews(s string) {
	if strings.TrimSpace(s) == "" {
		return
	}
	brMu.Lock()
	brNews = s
	brMu.Unlock()
}

func bridgeState() map[string]any {
	brMu.Lock()
	call, news := brCall, brNews
	brMu.Unlock()
	hosts := []hostInfo{}
	online := 0
	if FriendsSignedIn() {
		if st, err := GetFriends(); err == nil {
			for _, f := range st.Friends {
				if f.Status != "accepted" || !f.Online {
					continue
				}
				online++
				addr := f.JoinCode
				if addr == "" {
					addr = f.Server
				}
				if addr != "" && len(hosts) < 3 {
					hosts = append(hosts, hostInfo{f.Name, f.Version, addr})
				}
			}
		}
	}
	return map[string]any{"news": news, "call": call, "hosts": hosts, "online": online}
}

// FetchNews reads the board message from the friends server (table "news").
func FetchNews() {
	var rows []struct {
		Text string `json:"text"`
	}
	if rest("GET", "news?select=text&order=id.desc&limit=1", nil, &rows, "") == nil && len(rows) > 0 {
		SetNews(rows[0].Text)
	}
}

// ---- the mod itself ----

//go:embed modjars
var modJars embed.FS

type menuTarget struct {
	MC       string `json:"mc"`
	Min      string `json:"min"`
	Max      string `json:"max"`
	NeoForge string `json:"neoforge"`
}

// menuJar finds the built menu mod for a Minecraft version and loader ("" if none).
func menuJar(mc, loader string) (string, []byte) {
	if loader == "quilt" {
		loader = "fabric" // Quilt runs Fabric mods
	}
	b, err := iofs.ReadFile(modJars, "modjars/targets.json")
	if err != nil {
		return "", nil
	}
	var ts []menuTarget
	if json.Unmarshal(b, &ts) != nil {
		return "", nil
	}
	v := verCode(mc)
	for _, t := range ts {
		if v < verCode(t.Min) || v > verCode(t.Max) {
			continue
		}
		name := "valtic-menu-" + loader + "-" + t.MC + ".jar"
		data, err := iofs.ReadFile(modJars, "modjars/"+name)
		if err == nil && len(data) > 1000 {
			return name, data
		}
	}
	return "", nil
}

// verCode turns 1.21.4 into 12104 and 26.4.1 into 260401 so versions compare as numbers.
func verCode(v string) int {
	var p [3]int
	n := 0
	cur, have := 0, false
	for _, r := range v + "." {
		if r >= '0' && r <= '9' {
			cur = cur*10 + int(r-'0')
			have = true
			continue
		}
		if have && n < 3 {
			p[n] = cur
			n++
		}
		cur, have = 0, false
		if r != '.' {
			break
		}
	}
	if p[0] == 1 {
		return 10000 + p[1]*100 + p[2]
	}
	return p[0]*10000 + p[1]*100 + p[2]
}

// EnsureMenuMod puts the Valtic menu mod into a game's mods folder when one
// exists for that Minecraft version and loader, and removes old copies.
func EnsureMenuMod(modsDir, mc, loader string) {
	want, data := menuJar(mc, loader)
	if want == "" {
		return
	}
	_ = os.MkdirAll(modsDir, 0o755)
	ents, _ := os.ReadDir(modsDir)
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), "valtic-menu-") && e.Name() != want {
			_ = os.Remove(filepath.Join(modsDir, e.Name()))
		}
	}
	if loader == "fabric" || loader == "quilt" {
		EnsureMods(modsDir, mc, loader, "fabric-api")
	}
	// e4mc gives hosted worlds a public address where it's built for this version;
	// elsewhere the launcher's own tunnel (tunnel.go) does it.
	EnsureMods(modsDir, mc, loader, "e4mc")
	dst := filepath.Join(modsDir, want)
	if b, err := os.ReadFile(dst); err == nil && len(b) == len(data) && string(b) == string(data) {
		return
	}
	_ = os.WriteFile(dst, data, 0o644)
}

// HasMenuMod reports whether the Valtic menu is built for this version and loader.
func HasMenuMod(mc, loader string) bool { n, _ := menuJar(mc, loader); return n != "" }

// MenuModsOnly keeps vanilla play pure: anything except the menu and Fabric API is switched off.
func MenuModsOnly(modsDir string) {
	keep := boostFiles(modsDir) // Valtic Boost stays on: same game, more FPS
	ents, _ := os.ReadDir(modsDir)
	for _, e := range ents {
		n := strings.ToLower(e.Name())
		if keep[e.Name()] {
			continue
		}
		if strings.HasSuffix(n, ".jar") && !strings.HasPrefix(n, "valtic-menu-") && !strings.HasPrefix(n, "fabric-api") {
			_ = os.Rename(filepath.Join(modsDir, e.Name()), filepath.Join(modsDir, e.Name()+offSuffix))
		}
	}
}

const offSuffix = ".valtic-off"

// RestoreMods turns back on the mods MenuModsOnly switched off for vanilla play.
func RestoreMods(modsDir string) {
	ents, _ := os.ReadDir(modsDir)
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), offSuffix) {
			_ = os.Rename(filepath.Join(modsDir, e.Name()), filepath.Join(modsDir, strings.TrimSuffix(e.Name(), offSuffix)))
		}
	}
}

func menuBgPath() string { return filepath.Join(DataDir(), "menu-background.png") }

// HasMenuBackground reports whether the player picked a picture for the in-game menu.
func HasMenuBackground() bool { _, err := os.Stat(menuBgPath()); return err == nil }

// SetMenuBackground converts any PNG/JPEG to the PNG the game can load.
func SetMenuBackground(src string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return fmt.Errorf("that picture can't be read (use PNG or JPG)")
	}
	_ = os.MkdirAll(DataDir(), 0o755)
	out, err := os.Create(menuBgPath())
	if err != nil {
		return err
	}
	defer out.Close()
	defer menuBumpBG()
	_ = os.Remove(menuAnimPath()) // the fire loop only fits the original picture
	return png.Encode(out, img)
}

func ClearMenuBackground() { _ = os.Remove(menuBgPath()); _ = os.Remove(menuAnimPath()); menuBumpBG() }
