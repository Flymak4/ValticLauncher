package core

import (
	"strings"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// Valtic Voice: proximity voice chat between players who use the Valtic Launcher.
// The game mod reports where you are; the launcher shares that (only with players on
// the same server) and the launcher's web view talks to nearby players peer to peer.
// Nothing is needed on the server, so it works on any server.

type PvPos struct {
	Server string  `json:"server"`
	Dim    string  `json:"dim"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	Yaw    float64 `json:"yaw"`
	at     time.Time
}

type PvPeer struct {
	ID   string  `json:"user_id"`
	Dim  string  `json:"dim"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Z    float64 `json:"z"`
	Yaw  float64 `json:"yaw"`
	Prof struct {
		Name string `json:"name"`
	} `json:"profiles"`
}

var (
	pvMu    sync.Mutex
	pvLast  PvPos
	pvOnce  sync.Once
	PvHook  func(event string, data any) // set by the app: sends events to the web view
	pvShown string
	pvTab   map[string]bool // names in our game's player list (same world/lobby)
	pvTabAt time.Time
	pvNames []string // Minecraft names of Valtic players on the same server (for the tab list badge)

	// Valtic Voice settings, reported by the web view so the game can show and change them
	PvOn    = true
	PvMuted bool
	PvNear  int

	pvTalk   []string // Minecraft names of nearby Valtic players speaking right now
	pvMeTalk bool     // we're speaking
	pvTalkAt time.Time
)

// PvTalking is called by the web view when who is speaking changes (for the icon over heads).
func PvTalking(names []string, me bool) {
	pvMu.Lock()
	pvTalk, pvMeTalk, pvTalkAt = names, me, time.Now()
	pvMu.Unlock()
}

// PvReport is called by the web view whenever Valtic Voice is switched on/off, muted or connects.
func PvReport(on, muted bool, near int) {
	pvMu.Lock()
	PvOn, PvMuted, PvNear = on, muted, near
	pvMu.Unlock()
}

func pvEmit(ev string, d any) {
	if PvHook != nil {
		PvHook(ev, d)
	}
}

func registerVoiceRoutes(mux *http.ServeMux, auth func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("/pos", auth(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		f := func(k string) float64 { v, _ := strconv.ParseFloat(q.Get(k), 64); return v }
		p := PvPos{Server: q.Get("srv"), Dim: q.Get("dim"), X: f("x"), Y: f("y"), Z: f("z"), Yaw: f("yaw"), at: time.Now()}
		pvMu.Lock()
		pvLast = p
		pvMu.Unlock()
		pvEmit("pv-pos", p)
		pvOnce.Do(func() { go pvLoop() })
		w.WriteHeader(http.StatusNoContent)
	}))
	// who on this server uses Valtic (the game puts a V badge next to them in the tab list)
	mux.HandleFunc("/valtic/players", auth(func(w http.ResponseWriter, r *http.Request) {
		pvMu.Lock()
		names := append([]string{}, pvNames...)
		pvMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"names": names})
	}))
	// who is in the same world/lobby as us right now (the game's player list)
	mux.HandleFunc("/voice/tab", auth(func(w http.ResponseWriter, r *http.Request) {
		set := map[string]bool{}
		for _, n := range strings.Split(r.URL.Query().Get("names"), ",") {
			if n = strings.ToLower(strings.TrimSpace(n)); n != "" {
				set[n] = true
			}
		}
		pvMu.Lock()
		pvTab, pvTabAt = set, time.Now()
		pvMu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("/voice/state", auth(func(w http.ResponseWriter, r *http.Request) {
		pvMu.Lock()
		talk, me := append([]string{}, pvTalk...), pvMeTalk
		if time.Since(pvTalkAt) > 5*time.Second { // web view stopped reporting
			talk, me = nil, false
		}
		st := map[string]any{"on": PvOn, "muted": PvMuted, "near": PvNear, "players": append([]string{}, pvNames...), "talking": talk, "meTalking": me}
		pvMu.Unlock()
		st["vols"] = VoiceVolumes()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(st)
	}))
}

// pvLoop shares our position once a second and fetches who else is on the server.
func pvLoop() {
	for {
		time.Sleep(time.Second)
		pvMu.Lock()
		p := pvLast
		pvMu.Unlock()
		s, err := fauth()
		live := err == nil && p.Server != "" && time.Since(p.at) < 1500*time.Millisecond
		if !live {
			if pvShown != "" {
				if err == nil {
					_ = rest("DELETE", "voice_pos?user_id=eq."+s.UserID, nil, nil, "return=minimal")
				}
				pvShown = ""
				pvMu.Lock()
				pvNames = nil
				pvMu.Unlock()
				pvEmit("pv-peers", map[string]any{"server": ""})
			}
			continue
		}
		_ = rest("POST", "voice_pos?on_conflict=user_id", map[string]any{
			"user_id": s.UserID, "server": p.Server, "dim": p.Dim, "x": p.X, "y": p.Y, "z": p.Z, "yaw": p.Yaw,
			"updated_at": time.Now().UTC().Format(time.RFC3339),
		}, nil, "resolution=merge-duplicates,return=minimal")
		since := time.Now().Add(-3 * time.Second).UTC().Format(time.RFC3339)
		var peers []PvPeer
		q := fmt.Sprintf("voice_pos?select=user_id,dim,x,y,z,yaw,profiles(name)&server=eq.%s&user_id=neq.%s&updated_at=gt.%s",
			url.QueryEscape(p.Server), s.UserID, url.QueryEscape(since))
		if rest("GET", q, nil, &peers, "") != nil {
			continue
		}
		// only people we can actually see in-game: on big networks (Hypixel) the same address
		// is many separate lobbies with matching coordinates
		pvMu.Lock()
		tab, tabFresh := pvTab, time.Since(pvTabAt) < 10*time.Second
		pvMu.Unlock()
		if tabFresh && len(tab) > 0 {
			kept := peers[:0]
			for _, o := range peers {
				if tab[strings.ToLower(o.Prof.Name)] {
					kept = append(kept, o)
				}
			}
			peers = kept
		}
		pvShown = p.Server
		names := make([]string, 0, len(peers))
		for _, o := range peers {
			if o.Prof.Name != "" {
				names = append(names, o.Prof.Name)
			}
		}
		pvMu.Lock()
		pvNames = names
		pvMu.Unlock()
		pvEmit("pv-peers", map[string]any{"server": p.Server, "me": s.UserID, "peers": peers})
	}
}

// PvLeave drops this player out of proximity voice straight away (the game closed),
// instead of waiting for the position to time out.
func PvLeave() {
	pvMu.Lock()
	pvLast = PvPos{}
	pvNames = nil
	pvMu.Unlock()
	pvShown = ""
	if s, err := fauth(); err == nil {
		_ = rest("DELETE", "voice_pos?user_id=eq."+s.UserID, nil, nil, "return=minimal")
	}
	pvEmit("pv-peers", map[string]any{"server": ""})
}
