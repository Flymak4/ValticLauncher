package core

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Valtic capes: owned capes live in the friends backend (table capes), the one you wear is
// profiles.cape. The game asks the launcher who wears what and fetches the texture from here.

//go:embed cape-og.png
var capeOG []byte

var capeTextures = map[string][]byte{"og": capeOG}

// CapeInfo is what you own and wear; Rank is your OG number (1-10).
type CapeInfo struct {
	Owned    []string `json:"owned"`
	Equipped string   `json:"equipped"`
	Rank     int      `json:"rank"`
}

func MyCapes() (*CapeInfo, error) {
	s, err := fauth()
	if err != nil {
		return nil, err
	}
	out := &CapeInfo{Owned: []string{}}
	var rows []struct {
		Cape string `json:"cape"`
	}
	if err := rest("GET", "capes?select=cape&user_id=eq."+s.UserID, nil, &rows, ""); err != nil {
		return nil, err
	}
	for _, r := range rows {
		if _, ok := capeTextures[r.Cape]; ok {
			out.Owned = append(out.Owned, r.Cape)
		}
	}
	var me []struct {
		Cape *string `json:"cape"`
	}
	if rest("GET", "profiles?select=cape&id=eq."+s.UserID, nil, &me, "") == nil && len(me) > 0 && me[0].Cape != nil {
		out.Equipped = *me[0].Cape
	}
	for _, c := range out.Owned {
		if c == "og" {
			var all []struct {
				UserID string `json:"user_id"`
			}
			if rest("GET", "capes?select=user_id&cape=eq.og&order=granted_at.asc,user_id.asc", nil, &all, "") == nil {
				for i, a := range all {
					if a.UserID == s.UserID {
						out.Rank = i + 1
					}
				}
			}
		}
	}
	return out, nil
}

// SetCape wears a cape you own ("" takes it off).
func SetCape(id string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	var v any
	if id != "" {
		v = id
	}
	err = rest("PATCH", "profiles?id=eq."+s.UserID, map[string]any{"cape": v}, nil, "return=minimal")
	capeMu.Lock()
	capeAt = time.Time{}
	capeMu.Unlock()
	return err
}

// CapeImage is a cape's texture as a data URL, for the wardrobe's 3D preview.
func CapeImage(id string) string {
	b, ok := capeTextures[id]
	if !ok {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
}

var (
	capeMu  sync.Mutex
	capeAt  time.Time
	capeMap = map[string]string{}
)

// equippedCapes maps lower-case Minecraft names to the cape they wear.
func equippedCapes() map[string]string {
	capeMu.Lock()
	defer capeMu.Unlock()
	if time.Since(capeAt) < 20*time.Second {
		return capeMap
	}
	var rows []struct {
		Name string `json:"name"`
		Cape string `json:"cape"`
	}
	if rest("GET", "profiles?select=name,cape&cape=not.is.null", nil, &rows, "") == nil {
		m := map[string]string{}
		for _, r := range rows {
			if _, ok := capeTextures[r.Cape]; ok && r.Name != "" {
				m[strings.ToLower(r.Name)] = r.Cape
			}
		}
		capeMap = m
	}
	capeAt = time.Now()
	return capeMap
}

func registerCapeRoutes(mux *http.ServeMux, auth func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("/capes", auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"players": equippedCapes()})
	}))
	mux.HandleFunc("/cape/tex", auth(func(w http.ResponseWriter, r *http.Request) {
		b, ok := capeTextures[r.URL.Query().Get("id")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(b)
	}))
	mux.HandleFunc("/cape/mine", auth(func(w http.ResponseWriter, r *http.Request) {
		ci, err := MyCapes()
		if err != nil {
			ci = &CapeInfo{Owned: []string{}}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ci)
	}))
	mux.HandleFunc("/cape/set", auth(func(w http.ResponseWriter, r *http.Request) {
		if err := SetCape(r.URL.Query().Get("id")); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}
