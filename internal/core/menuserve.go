package core

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
	mCache   = map[string][]byte{} // key -> encoded png
	mLayouts = map[string]MenuLayout{}
	mBG      image.Image
	mBGKey   string
	mSkinRev int
	mBase    = map[string][]byte{} // scene layer by key
)

// SetMenuProfile is called on launch so the menu shows the right player and server list.
func SetMenuProfile(name, uuid, skinURL, variant, gameDir, mc string) {
	mmu.Lock()
	mUUID = uuid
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
				mSkinRev++
				bumpLocked()
			}
			mmu.Unlock()
		}()
	}
}

func bumpLocked() {
	bumpUILocked()
	mBase = map[string][]byte{}
}

// bumpUILocked redraws only the interface layer (tabs, lists); the scene is kept.
func bumpUILocked() {
	mRev++
	mCache = map[string][]byte{}
	mLayouts = map[string]MenuLayout{}
	if mLastW > 0 {
		go menuPrewarm(mLastW, mLastH)
	}
}

// mLastW/H: the game window size last asked for, so the next frame is drawn
// before the game asks for it.
var mLastW, mLastH int

func menuPrewarm(w, h int) {
	menuFrame(w, h, "base")
	menuFrame(w, h, "ui")
}

// menuBumpBG forgets the background after the player picks a new one.
func menuBumpBG() { mmu.Lock(); mBG = nil; bumpLocked(); mmu.Unlock() }

func menuBackground() (image.Image, string) {
	if mBG != nil {
		return mBG, mBGKey
	}
	b, err := os.ReadFile(menuBgPath())
	if err != nil {
		b = defaultMenuBG // no picture picked on this PC: Valtic's own
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, "none"
	}
	h := sha1.Sum(b)
	mBG, mBGKey = cropBars(img), string(h[:8])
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
	def := DefaultServer // Valtic is always the server the Play button joins
	d.Server = &def
	d.Tab, d.Page = mTab, mPage
	tab, dir, uuid := mTab, mGameDir, mUUID
	mmu.Unlock()
	d.FriendMsg = menuFriendMsg() // takes mmu itself, so only after it's released
	switch tab {
	case "wardrobe":
		d.Skins = wardrobeCards()
	case "social":
		d.Friends = menuFriends()
		d.FriendMsg = menuFriendMsg()
	case "servers":
		var saved []SavedServer
		if dir != "" {
			saved = readServerList(dir)
		}
		d.Servers = withDefault(saved)
	case "stats":
		d.Stats = menuStats(uuid)
	case "news":
		d.Patches = menuPatches()
	}
	mmu.Lock()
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

// menuFrame renders (or reuses) a layer and the layout for a window size.
// The scene layer only changes with the picture, size or player name.
func menuFrame(w, h int, layer string) ([]byte, MenuLayout) {
	renderMu.Lock()
	defer renderMu.Unlock()
	key := strconv.Itoa(w) + "x" + strconv.Itoa(h)
	mmu.Lock()
	_, bgKey := menuBackground()
	baseKey := key + "|" + bgKey + "|" + mName
	if mTab == "wardrobe" {
		baseKey += "|w" // no name tag over the scene
	}
	if layer == "base" {
		if b, ok := mBase[baseKey]; ok {
			l, hasL := mLayouts[key]
			if hasL {
				mmu.Unlock()
				return b, l
			}
		}
	} else if b, ok := mCache[key+"|"+layer]; ok {
		l := mLayouts[key]
		mmu.Unlock()
		return b, l
	}
	rev := mRev
	mmu.Unlock()
	d := menuData()
	mmu.Lock()
	_, needBase := mBase[baseKey]
	needBase = !needBase
	mmu.Unlock()
	base, ui, lay := RenderMenu(d, w, h, bgKey, needBase)
	lay.Rev = rev
	lay.BaseKey = baseKey
	if ah, ok := readAnimHeader(); ok && d.BG != nil && ah.PicW > 0 && ah.PicH > 0 {
		pl := bgPlaceFor(d.BG, w, h)
		sx, sy := float64(pl.Dx())/float64(ah.PicW), float64(pl.Dy())/float64(ah.PicH)
		lay.Anim.X = pl.Min.X + int(float64(ah.X)*sx)
		lay.Anim.Y = pl.Min.Y + int(float64(ah.Y)*sy)
		lay.Anim.W = int(float64(ah.W) * sx)
		lay.Anim.H = int(float64(ah.H) * sy)
		lay.Anim.Key = strconv.FormatInt(fileStamp(menuAnimPath()), 10)
	}
	var pp []byte
	if lay.Mode == "wardrobe" {
		if _, slim, k, _, ck := wardrobePreview(); k != "" {
			lay.SkinKey, lay.Slim, lay.CapeKey = k, slim, ck
		}
		if lay.panelImg != nil {
			pp = EncodeMenuPNG(lay.panelImg)
		}
	}
	mmu.Lock()
	if lay.SkinKey == "" {
		lay.SkinKey = strconv.Itoa(mSkinRev)
		lay.Slim = mSlim
	}
	pu := EncodeMenuPNG(ui)
	var pb []byte
	if base != nil {
		pb = EncodeMenuPNG(base)
		mBase[baseKey] = pb
	} else {
		pb = mBase[baseKey]
	}
	if mRev == rev {
		mCache[key+"|ui"] = pu
		mCache[key+"|panel"] = pp
		mLayouts[key] = lay
	}
	mmu.Unlock()
	if layer == "ui" {
		return pu, lay
	}
	if layer == "panel" {
		return pp, lay
	}
	return pb, lay
}

func fileStamp(p string) int64 {
	if st, err := os.Stat(p); err == nil {
		return st.ModTime().Unix()*1000 + st.Size()%1000
	}
	return 0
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
		mmu.Lock()
		mLastW, mLastH = w2, h2
		mmu.Unlock()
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
	mux.HandleFunc("/menu/cape.raw", auth(func(w http.ResponseWriter, r *http.Request) {
		_, _, _, cape, _ := wardrobePreview()
		if cape == nil {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(rawARGB(cape))
	}))
	mux.HandleFunc("/menu/skin.raw", auth(func(w http.ResponseWriter, r *http.Request) {
		mmu.Lock()
		skin, tab := mSkin, mTab
		mmu.Unlock()
		if tab == "wardrobe" {
			if p, _, k, _, _ := wardrobePreview(); k != "" {
				skin = p
			}
		}
		if skin == nil {
			http.NotFound(w, r)
			return
		}
		b := skin.Bounds()
		out := make([]byte, 8, 8+b.Dx()*b.Dy()*4)
		binary.BigEndian.PutUint32(out[0:], uint32(b.Dx()))
		binary.BigEndian.PutUint32(out[4:], uint32(b.Dy()))
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				c := color.NRGBAModel.Convert(skin.At(x, y)).(color.NRGBA)
				out = append(out, c.A, c.R, c.G, c.B)
			}
		}
		_, _ = w.Write(out)
	}))
	mux.HandleFunc("/menu/anim.bin", auth(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, menuAnimPath())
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
	var first *SavedServer
	walkServers(gameDir, func(sv SavedServer) {
		if first == nil {
			c := sv
			first = &c
		}
	})
	return first
}

func walkServers(gameDir string, fn func(SavedServer)) {
	f, err := os.Open(filepath.Join(gameDir, "servers.dat"))
	if err != nil {
		return
	}
	defer f.Close()
	var rd io.Reader = f
	head := make([]byte, 2)
	if _, err := io.ReadFull(f, head); err != nil {
		return
	}
	_, _ = f.Seek(0, 0)
	if head[0] == 0x1f && head[1] == 0x8b {
		if g, err := gzip.NewReader(f); err == nil {
			rd = g
		}
	}
	b, err := io.ReadAll(io.LimitReader(rd, 4<<20))
	if err != nil {
		return
	}
	n := &nbt{b: b}
	if n.u8() != 10 {
		return
	}
	n.str()
	n.compound(func(tag byte, name string) bool {
		if tag == 9 && name == "servers" {
			et := n.u8()
			cnt := int(n.i32())
			for i := 0; i < cnt && n.ok(); i++ {
				if et != 10 {
					n.skip(et)
					continue
				}
				sv := SavedServer{}
				n.compound(func(t byte, k string) bool {
					if t == 8 && (k == "name" || k == "ip") {
						v := n.str()
						if k == "name" {
							sv.Name = v
						} else {
							sv.IP = v
						}
						return true
					}
					return false
				})
				if sv.IP != "" {
					if sv.Name == "" {
						sv.Name = sv.IP
					}
					fn(sv)
				}
			}
			return true
		}
		return false
	})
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

// DefaultServer is Valtic's own server: the Play button joins it and it tops the Servers tab.
var DefaultServer = SavedServer{Name: "Valtic", IP: "valticsmp.ultramc.co"}

func withDefault(list []SavedServer) []SavedServer {
	out := []SavedServer{DefaultServer}
	for _, s := range list {
		if !strings.EqualFold(strings.TrimSpace(s.IP), DefaultServer.IP) {
			out = append(out, s)
		}
	}
	return out
}

// rawARGB is width, height (big-endian int32) then A R G B bytes per pixel.
func rawARGB(img image.Image) []byte {
	b := img.Bounds()
	out := make([]byte, 8, 8+b.Dx()*b.Dy()*4)
	binary.BigEndian.PutUint32(out[0:], uint32(b.Dx()))
	binary.BigEndian.PutUint32(out[4:], uint32(b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			out = append(out, c.A, c.R, c.G, c.B)
		}
	}
	return out
}

// ---- Add friend from the title screen's Social tab ----
var (
	mfMsg string
	mfAt  time.Time
)

func menuFriendMsg() string {
	mmu.Lock()
	defer mmu.Unlock()
	if time.Since(mfAt) > 8*time.Second {
		return ""
	}
	return mfMsg
}

// FriendRequestResult sends a friend request and says how it went, in words for the player.
func FriendRequestResult(name string) string {
	if err := AddFriend(name); err != nil {
		return "Request failed: " + err.Error()
	}
	return "Request sent to " + name
}

// MenuAddFriend handles "addfriend:<name>" typed on the title screen.
func MenuAddFriend(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	msg := FriendRequestResult(name)
	mmu.Lock()
	mfMsg, mfAt = msg, time.Now()
	bumpUILocked()
	mmu.Unlock()
	go func() { time.Sleep(9 * time.Second); mmu.Lock(); bumpUILocked(); mmu.Unlock() }()
}
