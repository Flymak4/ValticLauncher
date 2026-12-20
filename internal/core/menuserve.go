package core

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/binary"
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

var (
	mmu      sync.Mutex
	mName    string
	mSkinURL string
	mSlim    bool
	mSkin    image.Image
	mGameDir string
	mMC      string
	mRev     = 1
	mSig     [20]byte
	mCache   = map[string][]byte{}  // key -> encoded png
	mLayouts = map[string]MenuLayout{}
	mBG      image.Image
	mBGKey   string
)

// SetMenuProfile is called on launch so the menu shows the right player and server list.
func SetMenuProfile(name, skinURL, variant, gameDir, mc string) {
	mmu.Lock()
	changed := name != mName || skinURL != mSkinURL || gameDir != mGameDir || mc != mMC
	mName, mSkinURL, mSlim, mGameDir, mMC = name, skinURL, variant == "slim" || variant == "SLIM", gameDir, mc
	if changed {
		mSkin = nil
		bumpLocked()
	}
	mmu.Unlock()
	if skinURL != "" {
		go func() {
			res, err := httpc.Get(skinURL)
			if err != nil {
				return
			}
			defer res.Body.Close()
			img, _, err := image.Decode(res.Body)
			if err != nil {
				return
			}
			mmu.Lock()
			if mSkinURL == skinURL {
				mSkin = img
				bumpLocked()
			}
			mmu.Unlock()
		}()
	}
}

func bumpLocked() {
	mRev++
	mCache = map[string][]byte{}
	mLayouts = map[string]MenuLayout{}
}

// menuBumpBG forgets the background after the player picks a new one.
func menuBumpBG() { mmu.Lock(); mBG = nil; bumpLocked(); mmu.Unlock() }

func menuBackground() (image.Image, string) {
	if mBG != nil {
		return mBG, mBGKey
	}
	b, err := os.ReadFile(menuBgPath())
	if err != nil {
		return nil, "none"
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, "none"
	}
	h := sha1.Sum(b)
	mBG, mBGKey = img, string(h[:8])
	return mBG, mBGKey
}

// watchMenuState bumps the revision when anything the menu shows changes.
func watchMenuState() {
	for {
		st := bridgeState()
		b, _ := json.Marshal(st)
		mmu.Lock()
		dir := mGameDir
		mmu.Unlock()
		if dir != "" {
			if s := readServers(dir); s != nil {
				b = append(b, []byte(s.Name+"|"+s.IP)...)
			}
		}
		sig := sha1.Sum(b)
		mmu.Lock()
		if sig != mSig {
			mSig = sig
			bumpLocked()
		}
		mmu.Unlock()
		time.Sleep(2 * time.Second)
	}
}

func menuData() MenuData {
	st := bridgeState()
	mmu.Lock()
	defer mmu.Unlock()
	bg, _ := menuBackground()
	d := MenuData{Name: mName, Skin: mSkin, Slim: mSlim, MCLabel: mMC, BG: bg, SignedIn: FriendsSignedIn()}
	d.News, _ = st["news"].(string)
	d.Call, _ = st["call"].(CallState)
	d.Hosts, _ = st["hosts"].([]hostInfo)
	d.Online, _ = st["online"].(int)
	if mGameDir != "" {
		d.Server = readServers(mGameDir)
	}
	return d
}

func menuSize(r *http.Request) (int, int) {
	w, _ := strconv.Atoi(r.URL.Query().Get("w"))
	h, _ := strconv.Atoi(r.URL.Query().Get("h"))
	if w < 320 || h < 240 || w > 7680 || h > 4320 {
		w, h = 1280, 720
	}
	return w, h
}

var renderMu sync.Mutex

// menuFrame renders (or reuses) both layers and the layout for a window size.
func menuFrame(w, h int, layer string) ([]byte, MenuLayout) {
	renderMu.Lock()
	defer renderMu.Unlock()
	key := strconv.Itoa(w) + "x" + strconv.Itoa(h)
	if layer != "ui" {
		layer = "base"
	}
	mmu.Lock()
	if b, ok := mCache[key+"|"+layer]; ok {
		l := mLayouts[key]
		mmu.Unlock()
		return b, l
	}
	rev := mRev
	mmu.Unlock()
	d := menuData()
	mmu.Lock()
	_, bgKey := menuBackground()
	mmu.Unlock()
	base, ui, lay := RenderMenu(d, w, h, bgKey)
	lay.Rev = rev
	pb, pu := EncodeMenuPNG(base), EncodeMenuPNG(ui)
	mmu.Lock()
	if mRev == rev {
		mCache[key+"|base"] = pb
		mCache[key+"|ui"] = pu
		mLayouts[key] = lay
	}
	mmu.Unlock()
	if layer == "ui" {
		return pu, lay
	}
	return pb, lay
}

func registerMenuRoutes(mux *http.ServeMux, auth func(http.HandlerFunc) http.HandlerFunc) {
	go watchMenuState()
	mux.HandleFunc("/menu/rev", auth(func(w http.ResponseWriter, r *http.Request) {
		mmu.Lock()
		rev := mRev
		mmu.Unlock()
		_, _ = w.Write([]byte(strconv.Itoa(rev)))
	}))
	mux.HandleFunc("/menu/layout", auth(func(w http.ResponseWriter, r *http.Request) {
		w2, h2 := menuSize(r)
		_, lay := menuFrame(w2, h2, "base")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(lay)
	}))
	mux.HandleFunc("/menu/frame.png", auth(func(w http.ResponseWriter, r *http.Request) {
		w2, h2 := menuSize(r)
		b, _ := menuFrame(w2, h2, r.URL.Query().Get("layer"))
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(b)
	}))
	mux.HandleFunc("/menu/player.png", auth(func(w http.ResponseWriter, r *http.Request) {
		fw, _ := strconv.Atoi(r.URL.Query().Get("fw"))
		fh, _ := strconv.Atoi(r.URL.Query().Get("fh"))
		if fw < 8 || fh < 8 || fw > 2000 || fh > 2000 {
			fw, fh = 200, 280
		}
		mmu.Lock()
		skin, slim := mSkin, mSlim
		mmu.Unlock()
		sheet := RenderPlayerSheet(skin, slim, fw, fh, -0.45)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(EncodeMenuPNG(sheet))
	}))
}

// ---- servers.dat (first saved server) ----

func readServers(gameDir string) *SavedServer {
	f, err := os.Open(filepath.Join(gameDir, "servers.dat"))
	if err != nil {
		return nil
	}
	defer f.Close()
	var rd io.Reader = f
	head := make([]byte, 2)
	if _, err := io.ReadFull(f, head); err != nil {
		return nil
	}
	_, _ = f.Seek(0, 0)
	if head[0] == 0x1f && head[1] == 0x8b {
		if g, err := gzip.NewReader(f); err == nil {
			rd = g
		}
	}
	b, err := io.ReadAll(io.LimitReader(rd, 4<<20))
	if err != nil {
		return nil
	}
	n := &nbt{b: b}
	if n.u8() != 10 {
		return nil
	}
	n.str()
	var first *SavedServer
	n.compound(func(tag byte, name string) bool {
		if tag == 9 && name == "servers" {
			et := n.u8()
			cnt := int(n.i32())
			for i := 0; i < cnt && n.ok(); i++ {
				if et != 10 {
					n.skip(et)
					continue
				}
				s := SavedServer{}
				n.compound(func(t byte, k string) bool {
					if t == 8 && (k == "name" || k == "ip") {
						v := n.str()
						if k == "name" {
							s.Name = v
						} else {
							s.IP = v
						}
						return true
					}
					return false
				})
				if first == nil && s.IP != "" {
					if s.Name == "" {
						s.Name = s.IP
					}
					first = &s
				}
			}
			return true
		}
		return false
	})
	return first
}

type nbt struct {
	b   []byte
	p   int
	bad bool
}

func (n *nbt) ok() bool { return !n.bad && n.p <= len(n.b) }
func (n *nbt) take(k int) []byte {
	if n.bad || k < 0 || n.p+k > len(n.b) {
		n.bad = true
		return make([]byte, max(k, 0))
	}
	s := n.b[n.p : n.p+k]
	n.p += k
	return s
}
func (n *nbt) u8() byte    { return n.take(1)[0] }
func (n *nbt) i16() int16  { return int16(binary.BigEndian.Uint16(n.take(2))) }
func (n *nbt) i32() int32  { return int32(binary.BigEndian.Uint32(n.take(4))) }
func (n *nbt) str() string { return string(n.take(int(uint16(n.i16())))) }

// compound walks a compound; fn returns true if it consumed the payload itself.
func (n *nbt) compound(fn func(tag byte, name string) bool) {
	for n.ok() {
		t := n.u8()
		if t == 0 || n.bad {
			return
		}
		name := n.str()
		if !fn(t, name) {
			n.skip(t)
		}
	}
}

func (n *nbt) skip(t byte) {
	switch t {
	case 1:
		n.take(1)
	case 2:
		n.take(2)
	case 3, 5:
		n.take(4)
	case 4, 6:
		n.take(8)
	case 7:
		n.take(int(n.i32()))
	case 8:
		n.str()
	case 9:
		et := n.u8()
		c := int(n.i32())
		for i := 0; i < c && n.ok(); i++ {
			n.skip(et)
		}
	case 10:
		n.compound(func(byte, string) bool { return false })
	case 11:
		n.take(int(n.i32()) * 4)
	case 12:
		n.take(int(n.i32()) * 8)
	default:
		n.bad = true
	}
}
