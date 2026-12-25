package core

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"image"
	_ "image/png"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Valtic capes: owned capes live in the friends backend (table capes), the one you wear is
// profiles.cape. The game asks the launcher who wears what and fetches the texture from here.

//go:embed cape-og.png
var capeOG []byte

//go:embed cape-xmas26-0.png
var capeX0 []byte

//go:embed cape-xmas26-1.png
var capeX1 []byte

//go:embed cape-xmas26-2.png
var capeX2 []byte

//go:embed cape-xmas26-3.png
var capeX3 []byte

//go:embed cape-xmas26-4.png
var capeX4 []byte

//go:embed cape-xmas26-5.png
var capeX5 []byte

//go:embed cape-xmas26-6.png
var capeX6 []byte

//go:embed cape-xmas26-7.png
var capeX7 []byte

// capeTextures: "<id>" is the still picture, "<id>_<n>" the frames of animated capes.
var capeTextures = map[string][]byte{
	"og": capeOG, "xmas26": capeX0,
	"xmas26_0": capeX0, "xmas26_1": capeX1, "xmas26_2": capeX2, "xmas26_3": capeX3,
	"xmas26_4": capeX4, "xmas26_5": capeX5, "xmas26_6": capeX6, "xmas26_7": capeX7,
}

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

// capePreview is the back of a cape as a small grid of ARGB colours, so the game menu can
// draw a picture of it with plain rectangles (works the same on every version).
func capePreview(id string, w, h int) []int32 {
	b, ok := capeTextures[id]
	if !ok {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	bd := img.Bounds()
	// the cape's outside face sits at (1,1)-(11,17) on the 64x32 cape layout
	fx0, fy0 := bd.Min.X+bd.Dx()*1/64, bd.Min.Y+bd.Dy()*1/32
	fw, fh := bd.Dx()*10/64, bd.Dy()*16/32
	out := make([]int32, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, bl, a, n uint32
			for sy := 0; sy < 3; sy++ {
				for sx := 0; sx < 3; sx++ {
					px := fx0 + (x*3+sx)*fw/(w*3)
					py := fy0 + (y*3+sy)*fh/(h*3)
					cr, cg, cb, ca := img.At(px, py).RGBA()
					r, g, bl, a, n = r+cr, g+cg, bl+cb, a+ca, n+1
				}
			}
			out[y*w+x] = int32(uint32(a/n>>8)<<24 | uint32(r/n>>8)<<16 | uint32(g/n>>8)<<8 | uint32(bl/n>>8))
		}
	}
	return out
}

func registerCapeRoutes(mux *http.ServeMux, auth func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("/cape/preview", auth(func(w http.ResponseWriter, r *http.Request) {
		px := capePreview(r.URL.Query().Get("id"), 30, 48)
		if px == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"w": 30, "h": 48, "px": px})
	}))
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
