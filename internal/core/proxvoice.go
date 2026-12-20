package core

import (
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
)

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
}

// pvLoop shares our position once a second and fetches who else is on the server.
func pvLoop() {
	for {
		time.Sleep(time.Second)
		pvMu.Lock()
		p := pvLast
		pvMu.Unlock()
		s, err := fauth()
		live := err == nil && p.Server != "" && time.Since(p.at) < 4*time.Second
		if !live {
			if pvShown != "" {
				if err == nil {
					_ = rest("DELETE", "voice_pos?user_id=eq."+s.UserID, nil, nil, "return=minimal")
				}
				pvShown = ""
				pvEmit("pv-peers", map[string]any{"server": ""})
			}
			continue
		}
		_ = rest("POST", "voice_pos?on_conflict=user_id", map[string]any{
			"user_id": s.UserID, "server": p.Server, "dim": p.Dim, "x": p.X, "y": p.Y, "z": p.Z, "yaw": p.Yaw,
			"updated_at": time.Now().UTC().Format(time.RFC3339),
		}, nil, "resolution=merge-duplicates,return=minimal")
		since := time.Now().Add(-6 * time.Second).UTC().Format(time.RFC3339)
		var peers []PvPeer
		q := fmt.Sprintf("voice_pos?select=user_id,dim,x,y,z,yaw,profiles(name)&server=eq.%s&user_id=neq.%s&updated_at=gt.%s",
			url.QueryEscape(p.Server), s.UserID, url.QueryEscape(since))
		if rest("GET", q, nil, &peers, "") != nil {
			continue
		}
		pvShown = p.Server
		pvEmit("pv-peers", map[string]any{"server": p.Server, "me": s.UserID, "peers": peers})
	}
}
