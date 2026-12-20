package core

// Data behind the in-game menu's tabs: wardrobe, friends, servers, stats, news,
// plus play time tracking and the animated background loop.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	iofs2 "io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type SkinCard struct {
	ID, Name string
	Slim     bool
	Active   bool
	Img      image.Image
}

type MenuStats struct {
	PlayHours   float64
	Mined       int64
	MobKills    int64
	PlayerKills int64
	Deaths      int64
	DistanceKm  float64
	Jumps       int64
	Crafted     int64
	Worlds      int
}

type Patch struct {
	Version string `json:"version"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Date    string `json:"created_at"`
}

var (
	mTab   = "play"
	mPage  = 0
	mUUID  string
	patMu  sync.Mutex
	pats   []Patch
	stMu   sync.Mutex
	stAt   time.Time
	stLast MenuStats
	frMu   sync.Mutex
	frAt   time.Time
	frLast []Friend
)

// menuAction handles buttons that only change what the menu shows.
func menuAction(do string) bool {
	switch {
	case strings.HasPrefix(do, "tab:"):
		mmu.Lock()
		mTab, mPage = strings.TrimPrefix(do, "tab:"), 0
		bumpUILocked()
		mmu.Unlock()
		return true
	case do == "page:next" || do == "page:prev":
		mmu.Lock()
		if do == "page:next" {
			mPage++
		} else if mPage > 0 {
			mPage--
		}
		bumpUILocked()
		mmu.Unlock()
		return true
	}
	return false
}

// MenuSkinChanged shows a wardrobe skin on the menu player straight away.
func MenuSkinChanged(id string) {
	b, err := os.ReadFile(filepath.Join(skinsDir(), id+".png"))
	if err != nil {
		return
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return
	}
	slim := false
	for _, s := range readSkinIndex() {
		if s.ID == id {
			slim = s.Variant == "slim"
		}
	}
	mmu.Lock()
	mSkin, mSlim = img, slim
	mSkinRev++
	bumpLocked()
	mmu.Unlock()
}

func wardrobeCards() []SkinCard {
	var out []SkinCard
	for _, s := range readSkinIndex() {
		b, err := os.ReadFile(filepath.Join(skinsDir(), s.ID+".png"))
		if err != nil {
			continue
		}
		img, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			continue
		}
		out = append(out, SkinCard{ID: s.ID, Name: s.Name, Slim: s.Variant == "slim", Active: s.Active, Img: img})
	}
	return out
}

func menuFriends() []Friend {
	frMu.Lock()
	defer frMu.Unlock()
	if time.Since(frAt) < 3*time.Second {
		return frLast
	}
	frAt = time.Now()
	if !FriendsSignedIn() {
		frLast = nil
		return nil
	}
	if st, err := GetFriends(); err == nil {
		var list []Friend
		for _, f := range st.Friends {
			if f.Status == "accepted" {
				list = append(list, f)
			}
		}
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Online != list[j].Online {
				return list[i].Online
			}
			return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
		})
		frLast = list
	}
	return frLast
}

// ---- play time (all Minecraft sessions started from the launcher) ----

func playFile() string { return filepath.Join(DataDir(), "playtime.json") }

func AddPlayTime(d time.Duration) {
	if d < 10*time.Second {
		return
	}
	var p struct{ Seconds int64 }
	if b, err := os.ReadFile(playFile()); err == nil {
		_ = json.Unmarshal(b, &p)
	}
	p.Seconds += int64(d.Seconds())
	b, _ := json.Marshal(p)
	_ = os.WriteFile(playFile(), b, 0o644)
}

func playSeconds() int64 {
	var p struct{ Seconds int64 }
	if b, err := os.ReadFile(playFile()); err == nil {
		_ = json.Unmarshal(b, &p)
	}
	return p.Seconds
}

// ---- stats from every world save the launcher knows about ----

func menuStats(uuid string) MenuStats {
	stMu.Lock()
	defer stMu.Unlock()
	if time.Since(stAt) < 20*time.Second && !stAt.IsZero() {
		return stLast
	}
	stAt = time.Now()
	var s MenuStats
	dashed := uuid
	if len(uuid) == 32 {
		dashed = uuid[:8] + "-" + uuid[8:12] + "-" + uuid[12:16] + "-" + uuid[16:20] + "-" + uuid[20:]
	}
	var worldTicks int64
	root := DataDir()
	_ = filepath.WalkDir(root, func(p string, d iofs2.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		depth := strings.Count(rel, string(filepath.Separator))
		if d.IsDir() {
			n := d.Name()
			if depth > 6 || n == "mods" || n == "assets" || n == "libraries" || n == "versions" || n == "runtime" || n == "region" || n == "skins" {
				return iofs2.SkipDir
			}
			return nil
		}
		if filepath.Base(filepath.Dir(p)) != "stats" || !strings.HasSuffix(p, ".json") {
			return nil
		}
		base := strings.TrimSuffix(filepath.Base(p), ".json")
		if uuid != "" && !strings.EqualFold(base, dashed) && !strings.EqualFold(base, uuid) {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		var f struct {
			Stats map[string]map[string]int64 `json:"stats"`
		}
		if json.Unmarshal(b, &f) != nil || f.Stats == nil {
			return nil
		}
		s.Worlds++
		c := f.Stats["minecraft:custom"]
		worldTicks += c["minecraft:play_time"] + c["minecraft:play_one_minute"]
		s.MobKills += c["minecraft:mob_kills"]
		s.PlayerKills += c["minecraft:player_kills"]
		s.Deaths += c["minecraft:deaths"]
		s.Jumps += c["minecraft:jump"]
		cm := c["minecraft:walk_one_cm"] + c["minecraft:sprint_one_cm"] + c["minecraft:crouch_one_cm"] + c["minecraft:swim_one_cm"]
		s.DistanceKm += float64(cm) / 100000
		for _, v := range f.Stats["minecraft:mined"] {
			s.Mined += v
		}
		for _, v := range f.Stats["minecraft:crafted"] {
			s.Crafted += v
		}
		return nil
	})
	h := float64(playSeconds()) / 3600
	if w := float64(worldTicks) / 20 / 3600; w > h {
		h = w
	}
	s.PlayHours = h
	stLast = s
	return s
}

// ---- patch notes (table "patch_notes" on the friends server) ----

func FetchPatchNotes() {
	var rows []Patch
	if rest("GET", "patch_notes?select=version,title,body,created_at&order=id.desc&limit=12", nil, &rows, "") == nil {
		patMu.Lock()
		changed := len(rows) != len(pats) || (len(rows) > 0 && len(pats) > 0 && rows[0] != pats[0])
		pats = rows
		patMu.Unlock()
		if changed {
			mmu.Lock()
			bumpUILocked()
			mmu.Unlock()
		}
	}
}

func menuPatches() []Patch { patMu.Lock(); defer patMu.Unlock(); return pats }

// ---- full server list from servers.dat ----

func readServerList(gameDir string) []SavedServer {
	var out []SavedServer
	walkServers(gameDir, func(s SavedServer) { out = append(out, s) })
	return out
}

// ---- background animation loop (menu-anim.bin next to menu-background.png) ----

func menuAnimPath() string { return filepath.Join(DataDir(), "menu-anim.bin") }

type animHeader struct {
	PicW, PicH, X, Y, W, H, N, FPS int
}

func readAnimHeader() (animHeader, bool) {
	var h animHeader
	f, err := os.Open(menuAnimPath())
	if err != nil {
		return h, false
	}
	defer f.Close()
	b := make([]byte, 44)
	if _, err := f.Read(b); err != nil || string(b[:4]) != "VANM" {
		return h, false
	}
	v := func(i int) int { return int(int32(binary.BigEndian.Uint32(b[4+i*4:]))) }
	h = animHeader{v(0), v(1), v(2), v(3), v(4), v(5), v(6), v(7)}
	return h, h.W > 0 && h.H > 0 && h.N > 0
}
