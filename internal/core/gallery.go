package core

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ---- live player count ----

type PlayingCount struct {
	Playing int `json:"playing"`
	Online  int `json:"online"`
}

// PlayingNow asks the friends server how many people are in Minecraft through Valtic right now.
func PlayingNow() PlayingCount {
	var out PlayingCount
	_ = request("POST", sbURL+"/rest/v1/rpc/valtic_playing", map[string]any{}, map[string]string{"apikey": sbKey}, &out)
	return out
}

// ---- news ----

type NewsPost struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	At   string `json:"created_at"`
}

// ValticNews returns the Valtic team's posts, newest first.
func ValticNews() []NewsPost {
	var rows []NewsPost
	_ = request("GET", sbURL+"/rest/v1/news?select=id,text,created_at&order=id.desc&limit=30", nil, map[string]string{"apikey": sbKey}, &rows)
	if rows == nil {
		rows = []NewsPost{}
	}
	return rows
}

// ---- screenshot gallery ----

type Screenshot struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Instance string `json:"instance"`
	Time     int64  `json:"time"`
	Size     int64  `json:"size"`
}

// ListScreenshots finds every screenshot in every version and instance, newest first.
func ListScreenshots() []Screenshot {
	names := map[string]string{}
	for _, in := range ListInstances() {
		names[in.ID] = in.Name
	}
	var out []Screenshot
	seen := map[string]bool{}
	add := func(pattern string, label func(string) string) {
		ms, _ := filepath.Glob(pattern)
		for _, p := range ms {
			if seen[p] {
				continue
			}
			ext := strings.ToLower(filepath.Ext(p))
			if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
				continue
			}
			st, err := os.Stat(p)
			if err != nil || st.IsDir() {
				continue
			}
			seen[p] = true
			out = append(out, Screenshot{Path: p, Name: filepath.Base(p), Instance: label(p), Time: st.ModTime().UnixMilli(), Size: st.Size()})
		}
	}
	root := DataDir()
	add(filepath.Join(root, "instances", "*", "screenshots", "*"), func(p string) string {
		return filepath.Base(filepath.Dir(filepath.Dir(p)))
	})
	for _, pat := range []string{filepath.Join(root, "custom", "*", "screenshots", "*"), filepath.Join(root, "custom", "*", "*", "screenshots", "*")} {
		add(pat, func(p string) string {
			rel, _ := filepath.Rel(filepath.Join(root, "custom"), p)
			id := strings.Split(filepath.ToSlash(rel), "/")[0]
			if n := names[id]; n != "" {
				return n
			}
			return id
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	if out == nil {
		out = []Screenshot{}
	}
	return out
}

func inGallery(p string) bool {
	p = filepath.Clean(p)
	root := filepath.Clean(DataDir()) + string(filepath.Separator)
	return strings.HasPrefix(p, root) && strings.Contains(filepath.ToSlash(p), "/screenshots/")
}

var (
	thumbMu    sync.Mutex
	thumbCache = map[string]string{}
)

// ScreenshotThumb returns a small JPEG of a screenshot as a data URL (cached).
func ScreenshotThumb(p string) string {
	if !inGallery(p) {
		return ""
	}
	st, err := os.Stat(p)
	if err != nil {
		return ""
	}
	key := p + "|" + st.ModTime().String()
	thumbMu.Lock()
	if v, ok := thumbCache[key]; ok {
		thumbMu.Unlock()
		return v
	}
	thumbMu.Unlock()
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return ""
	}
	b := src.Bounds()
	tw := 480
	if b.Dx() < tw {
		tw = b.Dx()
	}
	th := b.Dy() * tw / max(1, b.Dx())
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	// box-average downscale: smooth enough for thumbnails, no extra packages
	sx, sy := float64(b.Dx())/float64(tw), float64(b.Dy())/float64(th)
	for y := 0; y < th; y++ {
		y0, y1 := b.Min.Y+int(float64(y)*sy), b.Min.Y+int(float64(y+1)*sy)
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < tw; x++ {
			x0, x1 := b.Min.X+int(float64(x)*sx), b.Min.X+int(float64(x+1)*sx)
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, bl, n uint32
			stepY, stepX := max(1, (y1-y0)/3), max(1, (x1-x0)/3)
			for yy := y0; yy < y1; yy += stepY {
				for xx := x0; xx < x1; xx += stepX {
					cr, cg, cb, _ := src.At(xx, yy).RGBA()
					r, g, bl, n = r+cr, g+cg, bl+cb, n+1
				}
			}
			i := dst.PixOffset(x, y)
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = uint8(r/n>>8), uint8(g/n>>8), uint8(bl/n>>8), 255
		}
	}
	var buf bytes.Buffer
	if jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 78}) != nil {
		return ""
	}
	v := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	thumbMu.Lock()
	if len(thumbCache) > 400 {
		thumbCache = map[string]string{}
	}
	thumbCache[key] = v
	thumbMu.Unlock()
	return v
}

// ScreenshotFull returns the whole screenshot as a data URL, for the big viewer.
func ScreenshotFull(p string) string {
	if !inGallery(p) {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	mime := "image/png"
	if e := strings.ToLower(filepath.Ext(p)); e == ".jpg" || e == ".jpeg" {
		mime = "image/jpeg"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)
}

// DeleteScreenshot moves a screenshot into the launcher's "deleted screenshots" folder
// (so a slip of the finger can be undone by hand).
func DeleteScreenshot(p string) error {
	if !inGallery(p) {
		return os.ErrPermission
	}
	bin := filepath.Join(DataDir(), "deleted-screenshots")
	_ = os.MkdirAll(bin, 0o755)
	dst := filepath.Join(bin, time.Now().Format("20060102-150405-")+filepath.Base(p))
	if err := os.Rename(p, dst); err != nil {
		return os.Remove(p)
	}
	return nil
}

// ---- Valtic Voice: volume for each player (set from the game's Right Shift menu) ----

var (
	volMu sync.Mutex
	vols  map[string]int
)

func volPath() string { return filepath.Join(DataDir(), "voice-volume.json") }

// VoiceVolumes returns each player's volume in percent (100 = normal), by lower-case name.
func VoiceVolumes() map[string]int {
	volMu.Lock()
	defer volMu.Unlock()
	if vols == nil {
		vols = map[string]int{}
		if b, err := os.ReadFile(volPath()); err == nil {
			_ = json.Unmarshal(b, &vols)
		}
	}
	out := make(map[string]int, len(vols))
	for k, v := range vols {
		out[k] = v
	}
	return out
}

// SetVoiceVolume sets one player's volume (0-200%).
func SetVoiceVolume(name string, pct int) {
	VoiceVolumes()
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return
	}
	pct = max(0, min(200, pct))
	volMu.Lock()
	if pct == 100 {
		delete(vols, name)
	} else {
		vols[name] = pct
	}
	b, _ := json.Marshal(vols)
	volMu.Unlock()
	_ = os.WriteFile(volPath(), b, 0o644)
	pvEmit("pv-vol", map[string]any{"name": name, "pct": pct})
}
