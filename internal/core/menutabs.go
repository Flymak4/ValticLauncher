package core

// The in-game menu's tab pages: Wardrobe, Social, Servers, Stats and News.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
)

// content panel, like the design: left of the player, under the header
func panelBox(LW float64) (x, y, w, h float64) { return 14, 56, LW - 14 - 324, 720 - 56 - 38 }

func (c *mcanvas) tabPage(d MenuData, LW float64) {
	x, y, w, h := panelBox(LW)
	c.glass(x, y, w, h, 12, 0.86, 0.07)
	switch d.Tab {
	case "wardrobe":
		c.pageWardrobe(d, x, y, w, h)
	case "social":
		c.pageSocial(d, x, y, w, h)
	case "servers":
		c.pageServers(d, x, y, w, h)
	case "stats":
		c.pageStats(d, x, y, w, h)
	case "news":
		c.pageNews(d, x, y, w, h)
	}
}

func (c *mcanvas) pageTitle(x, y float64, title, sub string) {
	c.text(x+18, y+14, title, "inter-700", 16, hexc(0xe9ecf5, 1), 22, 0)
	if sub != "" {
		c.text(x+18, y+37, sub, "inter-400", 11, hexc(0x8a92ab, 1), 15, 0)
	}
}

// button draws a small button and its click area.
func (c *mcanvas) button(x, y, w, h float64, label, action string, primary bool) {
	if primary {
		c.box(x, y, w, h, 6, hexc(0x3a5bff, 1))
	} else {
		c.box(x, y, w, h, 6, color.NRGBA{255, 255, 255, 18})
	}
	lw := c.measure(label, "inter-600", 11, 0)
	c.text(x+w/2-lw/2, y, label, "inter-600", 11, hexc(0xffffff, 1), h, 0)
	hv := uint32(0x14ffffff)
	if primary {
		hv = 0x1effffff
	}
	c.hit(x, y, w, h, 6, action, hv)
}

// pager shows "Page x of y" with arrows when there is more than one page.
func (c *mcanvas) pager(x, y, w, h float64, page, pages int) {
	if pages <= 1 {
		return
	}
	by := y + h - 40
	lbl := fmt.Sprintf("Page %d of %d", page+1, pages)
	lw := c.measure(lbl, "inter-500", 11, 0)
	c.text(x+w-18-60-lw-10, by, lbl, "inter-500", 11, hexc(0x8a92ab, 1), 26, 0)
	if page > 0 {
		c.button(x+w-18-60, by, 28, 26, "‹", "page:prev", false)
	}
	if page < pages-1 {
		c.button(x+w-18-28, by, 28, 26, "›", "page:next", false)
	}
}

func clampPage(page, pages int) int {
	if pages < 1 {
		pages = 1
	}
	if page >= pages {
		page = pages - 1
	}
	if page < 0 {
		page = 0
	}
	return page
}

func letterBox(c *mcanvas, x, y, size float64, name string, col uint32) {
	c.box(x, y, size, size, size/4.5, hexc(col, 1))
	ini := strings.ToUpper(string([]rune(name + "?")[0]))
	iw := c.measure(ini, "inter-700", size*0.42, 0)
	c.text(x+size/2-iw/2, y, ini, "inter-700", size*0.42, hexc(0xffffff, 1), size, 0)
}

func nameColor(name string) uint32 {
	cols := []uint32{0x2236cc, 0x7a3bd1, 0x1f8a5b, 0xb5512a, 0x2b7fb8, 0xa33a6b}
	h := 0
	for _, r := range name {
		h = h*31 + int(r)
	}
	if h < 0 {
		h = -h
	}
	return cols[h%len(cols)]
}

// ---- Wardrobe ----

var (
	prevMu sync.Mutex
	prevs  = map[string]*image.RGBA{}
)

func skinPreview(id string, skin image.Image, slim bool, w, h int) *image.RGBA {
	key := fmt.Sprintf("%s@%dx%d", id, w, h)
	prevMu.Lock()
	defer prevMu.Unlock()
	if p, ok := prevs[key]; ok {
		return p
	}
	big := renderPlayer(skin, slim, skin.Bounds().Dy() == 32, w*2, h*2, -0.35, 0, 0)
	p := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(p, p.Bounds(), big, big.Bounds(), xdraw.Src, nil)
	prevs[key] = p
	return p
}

func (c *mcanvas) pageWardrobe(d MenuData, x, y, w, h float64) {
	c.pageTitle(x, y, "Wardrobe", "Your saved skins. Pick one, choose arms and a cape, then wear it.")
	if len(d.Skins) == 0 {
		c.text(x+18, y+80, "Your wardrobe is empty. Add skins in the launcher's Wardrobe.", "inter-400", 12, hexc(0xb7bdd0, 1), 18, 0)
		return
	}
	ed := wardrobeEdit(d.Skins)
	ew := 250.0
	c.wardrobeEditor(ed, x+w-ew-14, y+60, ew, h-60-14)
	w -= ew + 14
	cw, ch, gap := 120.0, 184.0, 10.0
	cols := int((w - 36 + gap) / (cw + gap))
	rows := int((h - 70 - 46 + gap) / (ch + gap))
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	per := cols * rows
	pages := (len(d.Skins) + per - 1) / per
	page := clampPage(d.Page, pages)
	for i, sk := range d.Skins[page*per : min(len(d.Skins), (page+1)*per)] {
		cx := x + 18 + float64(i%cols)*(cw+gap)
		cy := y + 66 + float64(i/cols)*(ch+gap)
		bg := color.NRGBA{255, 255, 255, 10}
		if sk.Active {
			bg = hexc(0x3a5bff, 0.16)
		}
		if sk.ID == ed.ID {
			c.box(cx-2, cy-2, cw+4, ch+4, 12, hexc(0x3a5bff, 0.9))
		}
		c.box(cx, cy, cw, ch, 10, bg)
		if sk.Active {
			c.box(cx+cw-62, cy+8, 54, 18, 9, hexc(0x3a5bff, 1))
			c.text(cx+cw-62+8, cy+8, "Wearing", "inter-600", 9, hexc(0xffffff, 1), 18, 0)
		}
		pw, ph := int(c.px(cw-30)), int(c.px(ch-50))
		if sk.Img != nil && sk.Img.Bounds().Dx() == 64 && pw > 4 && ph > 4 {
			p := skinPreview(sk.ID, sk.Img, sk.Slim, pw, ph)
			px, py := int(c.px(cx+15)), int(c.px(cy+12))
			xdraw.Draw(c.img, image.Rect(px, py, px+pw, py+ph), p, image.Point{}, xdraw.Over)
		}
		c.text(cx+10, cy+ch-32, clip(c, sk.Name, "inter-600", 11, cw-20), "inter-600", 11, hexc(0xe9ecf5, 1), 14, 0)
		v := "Classic arms"
		if sk.Slim {
			v = "Slim arms"
		}
		c.text(cx+10, cy+ch-17, v, "inter-400", 9, hexc(0x8a92ab, 1), 12, 0)
		c.hit(cx, cy, cw, ch, 10, "w:sel:"+sk.ID, 0x14ffffff)
	}
	c.pager(x, y, w, h, page, pages)
}

// ---- Social ----

func (c *mcanvas) pageSocial(d MenuData, x, y, w, h float64) {
	online := 0
	for _, f := range d.Friends {
		if f.Online {
			online++
		}
	}
	c.pageTitle(x, y, "Friends", fmt.Sprintf("%d online · %d friends", online, len(d.Friends)))
	c.button(x+w-18-110, y+16, 110, 28, "Open chat", "chat:", true)
	if d.SignedIn {
		// Add friend: the game draws what you type in this box; Enter sends it
		bw := 220.0
		bx := x + w - 18 - 110 - 10 - bw
		c.box(bx, y+16, bw, 28, 8, color.NRGBA{255, 255, 255, 18})
		c.inX, c.inY, c.inW, c.inH = bx+10, y+16, bw-20, 28
		c.inAct, c.inHint = "addfriend:", "+ Add friend (Minecraft name)"
		if d.FriendMsg != "" {
			col := hexc(0x7fe0a0, 1)
			if strings.HasPrefix(d.FriendMsg, "Request failed") {
				col = hexc(0xff8a8a, 1)
			}
			c.text(bx, y+48, clip(c, d.FriendMsg, "inter-400", 10, bw+120), "inter-400", 10, col, 12, 0)
		}
	}
	if !d.SignedIn {
		c.text(x+18, y+80, "Sign in to friends in the launcher to see them here.", "inter-400", 12, hexc(0xb7bdd0, 1), 18, 0)
		return
	}
	if len(d.Friends) == 0 {
		c.text(x+18, y+80, "No friends yet. Type a Minecraft name in the box above to add one.", "inter-400", 12, hexc(0xb7bdd0, 1), 18, 0)
		return
	}
	rh := 50.0
	per := int((h - 70 - 46) / rh)
	if per < 1 {
		per = 1
	}
	pages := (len(d.Friends) + per - 1) / per
	page := clampPage(d.Page, pages)
	for i, f := range d.Friends[page*per : min(len(d.Friends), (page+1)*per)] {
		ry := y + 64 + float64(i)*rh
		c.box(x+12, ry, w-24, rh-6, 8, color.NRGBA{255, 255, 255, 8})
		letterBox(c, x+20, ry+6, 32, f.Name, nameColor(f.Name))
		dot := hexc(0x5d6478, 1)
		if f.Online {
			dot = hexc(0x3fcf6e, 1)
		}
		c.circle(x+20+30, ry+6+30, 5, hexc(0x141826, 1))
		c.circle(x+20+30, ry+6+30, 3.5, dot)
		c.text(x+62, ry+7, f.Name, "inter-600", 12, hexc(0xe9ecf5, 1), 15, 0)
		st := "Offline"
		col := uint32(0x6f7792)
		addr := f.JoinCode
		if addr == "" {
			addr = f.Server
		}
		if f.Online {
			col = 0x6fd99a
			switch {
			case f.Server != "":
				st = "Playing on " + f.Server
			case f.JoinCode != "":
				st = "Hosting a world"
			case f.Activity != "":
				st = f.Activity
			default:
				st = "Online"
			}
			if f.Version != "" {
				st += " · " + f.Version
			}
		}
		c.text(x+62, ry+23, clip(c, st, "inter-400", 10, w-62-150), "inter-400", 10, hexc(col, 1), 13, 0)
		bx := x + w - 24 - 8
		if f.Online && addr != "" {
			bx -= 58
			c.button(bx, ry+9, 58, 26, "Join", "join:"+addr, true)
		}
		bx -= 74 + 6
		c.button(bx, ry+9, 74, 26, "Message", "chat:"+f.ID, false)
	}
	c.pager(x, y, w, h, page, pages)
}

// ---- Servers ----

func (c *mcanvas) pageServers(d MenuData, x, y, w, h float64) {
	c.pageTitle(x, y, "Servers", "Your saved servers for this version.")
	c.button(x+w-18-110, y+16, 110, 28, "Manage servers", "servers_mc", false)
	if len(d.Servers) == 0 {
		c.text(x+18, y+80, "No servers saved yet. Use Manage servers to add one.", "inter-400", 12, hexc(0xb7bdd0, 1), 18, 0)
		return
	}
	rh := 54.0
	per := int((h - 70 - 46) / rh)
	if per < 1 {
		per = 1
	}
	pages := (len(d.Servers) + per - 1) / per
	page := clampPage(d.Page, pages)
	for i, sv := range d.Servers[page*per : min(len(d.Servers), (page+1)*per)] {
		ry := y + 64 + float64(i)*rh
		c.box(x+12, ry, w-24, rh-6, 8, color.NRGBA{255, 255, 255, 8})
		letterBox(c, x+20, ry+7, 34, sv.Name, 0x2236cc)
		c.text(x+64, ry+8, clip(c, sv.Name, "inter-600", 13, w-64-120), "inter-600", 13, hexc(0xe9ecf5, 1), 17, 0)
		c.text(x+64, ry+26, clip(c, sv.IP, "inter-400", 10, w-64-120), "inter-400", 10, hexc(0x8a92ab, 1), 13, 0)
		c.button(x+w-24-8-64, ry+11, 64, 26, "Join", "join:"+sv.IP, true)
		c.hit(x+12, ry, w-24-80, rh-6, 8, "join:"+sv.IP, 0x0affffff)
	}
	c.pager(x, y, w, h, page, pages)
}

// ---- Stats ----

func commas(n int64) string {
	s := fmt.Sprint(n)
	if n < 0 {
		return s
	}
	var b []byte
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b = append(b, ',')
		}
		b = append(b, s[i])
	}
	return string(b)
}

func (c *mcanvas) pageStats(d MenuData, x, y, w, h float64) {
	c.pageTitle(x, y, "Your stats", "Everything you've done in worlds played from Valtic.")
	s := d.Stats
	hours := fmt.Sprintf("%.1f h", s.PlayHours)
	if s.PlayHours >= 100 {
		hours = fmt.Sprintf("%.0f h", s.PlayHours)
	}
	tiles := []struct {
		label, value string
		accent       uint32
	}{
		{"Hours played", hours, 0x3a5bff},
		{"Blocks mined", commas(s.Mined), 0xd9a441},
		{"Mobs killed", commas(s.MobKills), 0xe5484d},
		{"Player kills", commas(s.PlayerKills), 0xb5512a},
		{"Deaths", commas(s.Deaths), 0x8a92ab},
		{"Distance walked", fmt.Sprintf("%.1f km", s.DistanceKm), 0x3fcf6e},
		{"Jumps", commas(s.Jumps), 0x7a3bd1},
		{"Items crafted", commas(s.Crafted), 0x2b7fb8},
		{"Worlds", commas(int64(s.Worlds)), 0x6fd99a},
	}
	cols := 3
	gap := 12.0
	tw := (w - 36 - gap*float64(cols-1)) / float64(cols)
	th := math.Min(120, (h-80-gap*2)/3)
	for i, t := range tiles {
		tx := x + 18 + float64(i%cols)*(tw+gap)
		ty := y + 66 + float64(i/cols)*(th+gap)
		c.box(tx, ty, tw, th, 10, color.NRGBA{255, 255, 255, 9})
		c.box(tx+14, ty+16, 22, 4, 2, hexc(t.accent, 1))
		c.text(tx+14, ty+th/2-16, t.value, "inter-700", 26, hexc(0xffffff, 1), 34, 0)
		c.text(tx+14, ty+th-30, t.label, "inter-500", 11, hexc(0x8a92ab, 1), 16, 0)
	}
}

// ---- News ----

func wrapText(c *mcanvas, s, f string, size, maxW float64) []string {
	var out []string
	cur := ""
	for _, wd := range strings.Fields(s) {
		t := strings.TrimSpace(cur + " " + wd)
		if cur != "" && c.measure(t, f, size, 0) > maxW {
			out = append(out, cur)
			cur = wd
		} else {
			cur = t
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func (c *mcanvas) pageNews(d MenuData, x, y, w, h float64) {
	c.pageTitle(x, y, "News", "Valtic updates and patch notes.")
	if len(d.Patches) == 0 {
		c.text(x+18, y+80, "No patch notes yet.", "inter-400", 12, hexc(0xb7bdd0, 1), 18, 0)
		return
	}
	// lay cards out into pages by height
	type card struct {
		p     Patch
		lines []string
		h     float64
	}
	var cards []card
	bodyW := w - 36 - 28
	for _, p := range d.Patches {
		var lines []string
		for _, l := range strings.Split(p.Body, "\n") {
			l = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "-•*"))
			if l == "" {
				continue
			}
			for k, wl := range wrapText(c, l, "inter-400", 11, bodyW-14) {
				if k == 0 {
					lines = append(lines, "• "+wl)
				} else {
					lines = append(lines, "  "+wl)
				}
			}
		}
		cards = append(cards, card{p, lines, 52 + float64(len(lines))*16 + 10})
	}
	avail := h - 66 - 46
	var pages [][]card
	var cur []card
	used := 0.0
	for _, cd := range cards {
		if cd.h > avail {
			n := int((avail - 62) / 16)
			if n < 1 {
				n = 1
			}
			if n < len(cd.lines) {
				cd.lines = append(cd.lines[:n], "  …")
			}
			cd.h = 52 + float64(len(cd.lines))*16 + 10
		}
		if used+cd.h > avail && len(cur) > 0 {
			pages = append(pages, cur)
			cur, used = nil, 0
		}
		cur = append(cur, cd)
		used += cd.h + 10
	}
	if len(cur) > 0 {
		pages = append(pages, cur)
	}
	page := clampPage(d.Page, len(pages))
	cy := y + 64
	for _, cd := range pages[page] {
		c.box(x+18, cy, w-36, cd.h, 10, color.NRGBA{255, 255, 255, 9})
		vx := x + 32
		if cd.p.Version != "" {
			vw := c.measure(cd.p.Version, "inter-600", 10, 0) + 14
			c.box(vx, cy+14, vw, 18, 9, hexc(0x3a5bff, 0.25))
			c.text(vx+7, cy+14, cd.p.Version, "inter-600", 10, hexc(0x9db0ff, 1), 18, 0)
			vx += vw + 8
		}
		c.text(vx, cy+13, clip(c, cd.p.Title, "inter-700", 13, w-36-(vx-x)-120), "inter-700", 13, hexc(0xe9ecf5, 1), 20, 0)
		if len(cd.p.Date) >= 10 {
			ds := cd.p.Date[:10]
			dw := c.measure(ds, "inter-400", 10, 0)
			c.text(x+w-32-dw, cy+14, ds, "inter-400", 10, hexc(0x6f7792, 1), 18, 0)
		}
		ly := cy + 42
		for _, l := range cd.lines {
			c.text(x+32, ly, l, "inter-400", 11, hexc(0xc3c8d8, 1), 16, 0)
			ly += 16
		}
		cy += cd.h + 10
	}
	c.pager(x, y, w, h, page, len(pages))
}

// ---- header icons ----

func (c *mcanvas) iconGear(x, y float64) {
	col := hexc(0xb7bdd0, 1)
	cx, cy := x+7, y+7
	for k := 0; k < 8; k++ {
		a := float64(k) * math.Pi / 4
		c.line(cx+math.Cos(a)*4.2, cy+math.Sin(a)*4.2, cx+math.Cos(a)*7, cy+math.Sin(a)*7, 2.2, col)
	}
	c.ring(cx, cy, 5, 1.6, col)
}

func (c *mcanvas) iconPower(x, y float64) {
	col := hexc(0xb7bdd0, 1)
	cx, cy := x+7, y+7.5
	// open ring: draw segments of a circle leaving a gap at the top
	n := 20
	for k := 0; k < n; k++ {
		a0 := -math.Pi/2 + 0.55 + float64(k)*(2*math.Pi-1.1)/float64(n)
		a1 := -math.Pi/2 + 0.55 + float64(k+1)*(2*math.Pi-1.1)/float64(n)
		c.line(cx+math.Cos(a0)*5.5, cy+math.Sin(a0)*5.5, cx+math.Cos(a1)*5.5, cy+math.Sin(a1)*5.5, 1.6, col)
	}
	c.line(cx, cy-7, cx, cy-1, 1.6, col)
}

// bgPlaceFor is where the background picture lands in a w x h window.
func bgPlaceFor(bg image.Image, w, h int) image.Rectangle {
	if bg == nil {
		return image.Rect(0, 0, w, h)
	}
	bw, bh := float64(bg.Bounds().Dx()), float64(bg.Bounds().Dy())
	sc := math.Max(float64(w)/bw, float64(h)/bh)
	dw, dh := int(math.Round(bw*sc)), int(math.Round(bh*sc))
	return image.Rect((w-dw)/2, (h-dh)/2, (w-dw)/2+dw, (h-dh)/2+dh)
}
