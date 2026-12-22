package core

import (
	_ "embed"
	_ "golang.org/x/image/webp"
	"image"
	"image/draw"
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
)

// Server list sync: one multiplayer list follows you into every version and instance,
// with Valtic always at the top. Before a launch the shared list is merged into the game
// folder's servers.dat; when the game closes the folder's list becomes the shared one.

func sharedServersPath() string { return filepath.Join(DataDir(), "shared-servers.dat") }

func sameIP(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func writeServerList(p string, list []SavedServer) {
	var b bytes.Buffer
	str := func(s string) {
		_ = binary.Write(&b, binary.BigEndian, uint16(len(s)))
		b.WriteString(s)
	}
	b.WriteByte(10)
	str("")
	b.WriteByte(9)
	str("servers")
	b.WriteByte(10)
	_ = binary.Write(&b, binary.BigEndian, int32(len(list)))
	for _, s := range list {
		b.WriteByte(8)
		str("name")
		str(s.Name)
		b.WriteByte(8)
		str("ip")
		str(s.IP)
		b.WriteByte(0)
	}
	b.WriteByte(0)
	_ = os.WriteFile(p, b.Bytes(), 0o644)
}

// SyncServersIn gives a game folder the shared server list (plus anything only it had).
func SyncServersIn(dir string) {
	sh :=readServersFile(sharedServersPath())
	local := readServerList(dir)
	out := []SavedServer{DefaultServer}
	add := func(s SavedServer) {
		for _, o := range out {
			if sameIP(o.IP, s.IP) {
				return
			}
		}
		out = append(out, s)
	}
	for _, s := range sh {
		add(s)
	}
	for _, s := range local {
		add(s)
	}
	writeServerList(filepath.Join(dir, "servers.dat"), out)
	writeServerList(sharedServersPath(), out)
}

// SyncServersOut saves a game folder's server list as the shared one after the game closes.
func SyncServersOut(dir string) {
	local := readServerList(dir)
	if len(local) == 0 {
		return
	}
	out := []SavedServer{DefaultServer}
	for _, s := range local {
		if !sameIP(s.IP, DefaultServer.IP) {
			out = append(out, s)
		}
	}
	writeServerList(sharedServersPath(), out)
}

// readServersFile reads a servers.dat-format file at any path.
func readServersFile(p string) []SavedServer {
	tmp, err := os.MkdirTemp("", "vsv")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(tmp)
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	if os.WriteFile(filepath.Join(tmp, "servers.dat"), b, 0o644) != nil {
		return nil
	}
	return readServerList(tmp)
}

// cropBars trims the black letterbox bands a screenshot or video still often has, so
// the menu picture fills the window instead of showing dark stripes.
func cropBars(img image.Image) image.Image {
	b := img.Bounds()
	if b.Dx() < 64 || b.Dy() < 64 {
		return img
	}
	dark := func(x, y int) bool {
		r, g, bl, _ := img.At(x, y).RGBA()
		return r>>8 < 24 && g>>8 < 24 && bl>>8 < 24
	}
	rowDark := func(y int) bool {
		n := 0
		for x := b.Min.X; x < b.Max.X; x += 4 {
			if !dark(x, y) {
				n++
			}
		}
		return n*4 < b.Dx()/50
	}
	colDark := func(x, y0, y1 int) bool {
		n := 0
		for y := y0; y < y1; y += 4 {
			if !dark(x, y) {
				n++
			}
		}
		return n*4 < (y1-y0)/50
	}
	top, bot := b.Min.Y, b.Max.Y
	for top < bot-b.Dy()/2 && rowDark(top) {
		top++
	}
	for bot > top+b.Dy()/2 && rowDark(bot-1) {
		bot--
	}
	left, right := b.Min.X, b.Max.X
	for left < right-b.Dx()/2 && colDark(left, top, bot) {
		left++
	}
	for right > left+b.Dx()/2 && colDark(right-1, top, bot) {
		right--
	}
	r := image.Rect(left, top, right, bot)
	if r == b || r.Dx() < b.Dx()/2 || r.Dy() < b.Dy()/2 {
		return img
	}
	// skip a couple of edge rows/cols so no dark seam is left behind
	r = r.Inset(2)
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), img, r.Min, draw.Src)
	return out
}

// defaultMenuBG is the in-game menu picture everyone gets until they pick their own.
//
//go:embed default-menu.webp
var defaultMenuBG []byte
