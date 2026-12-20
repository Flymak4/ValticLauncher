package core

import (
	"bytes"
	"image"
	"image/color"
	_ "image/png"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	xdraw "golang.org/x/image/draw"
)

// In-game wardrobe editing: pick a skin, switch arms, pick a cape, then wear it.

type CapeCard struct {
	ID, Name string
	Img      image.Image // cape texture (64x32), may be nil
}

var (
	wMu      sync.Mutex
	wSel     string // skin being edited ("" = the one being worn)
	wVariant string // "classic" / "slim" ("" = the skin's own)
	wCape    string // cape id, "none", or "" = the one being worn
	wCapes   []Cape
	wCapeImg = map[string]image.Image{}

	// WardrobeWear is set by the app: uploads the skin with arms + cape to the account.
	WardrobeWear func(id, variant, cape string)
)

// SetMenuCapes keeps the account's capes for the in-game wardrobe.
func SetMenuCapes(c []Cape) {
	wMu.Lock()
	wCapes = append([]Cape(nil), c...)
	wMu.Unlock()
	go func() {
		for _, cp := range c {
			wMu.Lock()
			_, have := wCapeImg[cp.ID]
			wMu.Unlock()
			if have || cp.URL == "" {
				continue
			}
			cl := &http.Client{Timeout: 15 * time.Second}
			res, err := cl.Get(cp.URL)
			if err != nil {
				continue
			}
			b, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if img, _, err := image.Decode(bytes.NewReader(b)); err == nil {
				wMu.Lock()
				wCapeImg[cp.ID] = img
				wMu.Unlock()
				mmu.Lock()
				bumpUILocked()
				mmu.Unlock()
			}
		}
	}()
}

func wardrobeAction(do string) bool {
	if !strings.HasPrefix(do, "w:") {
		return false
	}
	if wardrobeToggle(do) {
		return true
	}
	do = do[2:]
	wMu.Lock()
	switch {
	case strings.HasPrefix(do, "sel:"):
		wSel, wVariant, wCape = do[4:], "", ""
	case strings.HasPrefix(do, "arms:"):
		wVariant = do[5:]
	case strings.HasPrefix(do, "cape:"):
		wCape = do[5:]
	case do == "wear":
		id, v, cp := wSel, wVariant, wCape
		wMu.Unlock()
		d := wardrobeEdit(wardrobeCards())
		if id == "" {
			id = d.ID
		}
		if v == "" {
			v = d.Variant
		}
		if cp == "" {
			cp = d.Cape
		}
		if cp == "none" {
			cp = ""
		}
		if fn := WardrobeWear; fn != nil && id != "" {
			go fn(id, v, cp)
		}
		wMu.Lock()
		wVariant, wCape = "", ""
	}
	wMu.Unlock()
	mmu.Lock()
	bumpUILocked()
	mmu.Unlock()
	return true
}

// WardrobeEdit is what the editor shows right now.
type WardrobeEdit struct {
	ID, Name, Variant, Cape string // Cape: id or "none"
	Img                     image.Image
	Capes                   []CapeCard
	Changed                 bool
}

func wardrobeEdit(cards []SkinCard) WardrobeEdit {
	wMu.Lock()
	defer wMu.Unlock()
	var e WardrobeEdit
	pick := -1
	for i, c := range cards {
		if (wSel != "" && c.ID == wSel) || (wSel == "" && c.Active) {
			pick = i
		}
	}
	if pick < 0 && len(cards) > 0 {
		pick = 0
	}
	worn := "none"
	for _, c := range wCapes {
		if c.Active {
			worn = c.ID
		}
		e.Capes = append(e.Capes, CapeCard{ID: c.ID, Name: c.Name, Img: wCapeImg[c.ID]})
	}
	e.Cape = worn
	if wCape != "" {
		e.Cape = wCape
		e.Changed = wCape != worn
	}
	if pick >= 0 {
		c := cards[pick]
		e.ID, e.Name, e.Img = c.ID, c.Name, c.Img
		e.Variant = "classic"
		if c.Slim {
			e.Variant = "slim"
		}
		if wVariant != "" && wVariant != e.Variant {
			e.Variant, e.Changed = wVariant, true
		}
		if !c.Active {
			e.Changed = true
		}
	}
	return e
}

// capeFront draws the front of a cape texture (10x16 at 1,1 on a 64x32 sheet).
func (c *mcanvas) capeFront(img image.Image, x, y, w, h float64) {
	if img == nil {
		c.box(x, y, w, h, 3, color.NRGBA{255, 255, 255, 30})
		return
	}
	b := img.Bounds()
	k := b.Dx() / 64
	if k < 1 {
		k = 1
	}
	src := image.Rect(b.Min.X+1*k, b.Min.Y+1*k, b.Min.X+11*k, b.Min.Y+17*k)
	dst := image.Rect(int(c.px(x)), int(c.px(y)), int(c.px(x+w)), int(c.px(y+h)))
	xdraw.NearestNeighbor.Scale(c.img, dst, img, src, xdraw.Over, nil)
}

func (c *mcanvas) wardrobeEditor(e WardrobeEdit, x, y, w, h float64) {
	c.box(x, y, w, h, 10, color.NRGBA{255, 255, 255, 10})
	if e.ID == "" {
		return
	}
	c.text(x+14, y+10, clip(c, e.Name, "inter-700", 13, w-28), "inter-700", 13, hexc(0xe9ecf5, 1), 20, 0)
	// preview
	pw, ph := int(c.px(w-120)), int(c.px(190))
	if e.Img != nil && e.Img.Bounds().Dx() == 64 && pw > 4 && ph > 4 {
		p := skinPreview(e.ID+"/"+e.Variant, e.Img, e.Variant == "slim", pw, ph)
		px, py := int(c.px(x+60)), int(c.px(y+36))
		xdraw.Draw(c.img, image.Rect(px, py, px+pw, py+ph), p, image.Point{}, xdraw.Over)
	}
	yy := y + 236
	c.text(x+14, yy, "Arms", "inter-600", 11, hexc(0x8a92ab, 1), 16, 0)
	yy += 20
	half := (w - 28 - 8) / 2
	c.button(x+14, yy, half, 28, "Wide", "w:arms:classic", e.Variant == "classic")
	c.button(x+14+half+8, yy, half, 28, "Slim", "w:arms:slim", e.Variant == "slim")
	yy += 42
	c.text(x+14, yy, "Cape", "inter-600", 11, hexc(0x8a92ab, 1), 16, 0)
	yy += 20
	opts := append([]CapeCard{{ID: "none", Name: "No cape"}}, e.Capes...)
	sz, gap := 40.0, 8.0
	per := int((w - 28 + gap) / (sz + gap))
	if per < 1 {
		per = 1
	}
	for i, cp := range opts {
		cx := x + 14 + float64(i%per)*(sz+gap)
		cy := yy + float64(i/per)*(sz+gap)
		if cy+sz > y+h-50 {
			break
		}
		bg := color.NRGBA{255, 255, 255, 14}
		if cp.ID == e.Cape {
			bg = hexc(0x3a5bff, 0.85)
		}
		c.box(cx, cy, sz, sz, 7, bg)
		if cp.ID == "none" {
			c.line(cx+12, cy+12, cx+sz-12, cy+sz-12, 2, hexc(0xb7bdd0, 1))
			c.line(cx+sz-12, cy+12, cx+12, cy+sz-12, 2, hexc(0xb7bdd0, 1))
		} else {
			c.capeFront(cp.Img, cx+(sz-20)/2, cy+4, 20, 32)
		}
		c.hit(cx, cy, sz, sz, 7, "w:cape:"+cp.ID, 0x14ffffff)
	}
	if len(e.Capes) == 0 {
		c.text(x+14+sz+gap, yy+12, "No capes on this account", "inter-400", 10, hexc(0x6f7792, 1), 16, 0)
	}
	label := "Wearing"
	if e.Changed {
		label = "Wear this"
	}
	c.button(x+14, y+h-42, w-28, 30, label, "w:wear", e.Changed)
}

// ---- the wardrobe scene: zoomed-in player, Edit / Previous skins, side panel ----

var (
	wEdit  bool // side panel open
	wHeads bool // previous-skins strip open

	// WardrobeAdd is set by the app: asks for a skin file and saves it (returns its id).
	WardrobeAdd func() string
)

func wardrobeToggle(do string) bool {
	switch do {
	case "w:edit":
		wMu.Lock()
		wEdit = !wEdit
		wMu.Unlock()
	case "w:heads":
		wMu.Lock()
		wHeads = !wHeads
		wMu.Unlock()
	case "w:add":
		if fn := WardrobeAdd; fn != nil {
			go func() {
				if id := fn(); id != "" {
					wardrobeAction("w:sel:" + id)
				}
			}()
		}
	default:
		return false
	}
	mmu.Lock()
	bumpUILocked()
	mmu.Unlock()
	return true
}

const wFeet, wTall = 628.0, 430.0

func wardrobePlayer(c *mcanvas, lay *MenuLayout, LW float64) {
	pw, ph := wTall*0.95, wTall*1.10
	cx := LW / 2
	wMu.Lock()
	if wEdit {
		cx = (LW - 320) / 2 // make room for the panel
	}
	wMu.Unlock()
	lay.Player.X, lay.Player.Y = int(c.px(cx-pw/2)), int(c.px(wFeet-ph))
	lay.Player.W, lay.Player.H = int(c.px(pw)), int(c.px(ph))
	lay.Mode, lay.Zoom = "wardrobe", 1.18
}

// tbox is a see-through box with a thin edge.
func (c *mcanvas) tbox(x, y, w, h, r float64) {
	c.box(x, y, w, h, r, color.NRGBA{255, 255, 255, 34})
	c.box(x+1, y+1, w-2, h-2, r-1, color.NRGBA{12, 15, 26, 150})
}

func (c *mcanvas) wardrobeScene(d MenuData, LW float64, lay *MenuLayout) {
	wMu.Lock()
	edit, heads := wEdit, wHeads
	wMu.Unlock()
	cx := LW / 2
	if edit {
		cx = (LW - 320) / 2
	}
	// buttons under the character
	bw := 300.0
	c.tbox(cx-bw/2, wFeet+14, bw, 44, 12)
	el := "Edit"
	if edit {
		el = "Done"
	}
	c.button(cx-bw/2+8, wFeet+22, 120, 28, el, "w:edit", true)
	hl := "Previous skins"
	if heads {
		hl = "Hide skins"
	}
	c.button(cx-bw/2+136, wFeet+22, bw-144, 28, hl, "w:heads", false)
	hw := c.measure("Drag the character to spin it", "inter-500", 10, 0)
	c.text(cx-hw/2, wFeet+62, "Drag the character to spin it", "inter-500", 10, hexc(0xcfd4e3, 0.85), 14, 0)

	// previous skins: heads on the left
	if heads && len(d.Skins) > 0 {
		cols, sz, gap := 3, 56.0, 10.0
		rows := (len(d.Skins) + cols - 1) / cols
		maxRows := int((560 - 60) / (sz + 24 + gap))
		if rows > maxRows {
			rows = maxRows
		}
		pw := float64(cols)*(sz+gap) + gap + 8
		ph := 44 + float64(rows)*(sz+24+gap)
		x0, y0 := 24.0, 92.0
		c.tbox(x0, y0, pw, ph, 14)
		c.text(x0+14, y0+12, "Previous skins", "inter-700", 12, hexc(0xe9ecf5, 1), 18, 0)
		ed := wardrobeEdit(d.Skins)
		for i, sk := range d.Skins {
			if i >= rows*cols {
				break
			}
			hx := x0 + gap + 4 + float64(i%cols)*(sz+gap)
			hy := y0 + 40 + float64(i/cols)*(sz+24+gap)
			if sk.ID == ed.ID {
				c.box(hx-3, hy-3, sz+6, sz+6, 10, hexc(0x3a5bff, 0.95))
			}
			if sk.Img != nil {
				c.skinFace(sk.Img, hx, hy, sz, 8)
			}
			c.text(hx, hy+sz+3, clip(c, sk.Name, "inter-500", 9, sz+8), "inter-500", 9, hexc(0xcfd4e3, 1), 14, 0)
			c.hit(hx-3, hy-3, sz+6, sz+22, 8, "w:sel:"+sk.ID, 0x14ffffff)
		}
	}

	// the side panel, on its own layer so the game can slide it in
	if edit {
		px, py, pw, ph := LW-24-296, 76.0, 296.0, 600.0
		ui := c.img
		rects := len(c.rects)
		c.img = image.NewRGBA(ui.Bounds())
		c.tbox(px, py, pw, ph, 16)
		e := wardrobeEdit(d.Skins)
		c.text(px+18, py+14, "Edit skin", "inter-700", 15, hexc(0xe9ecf5, 1), 22, 0)
		c.text(px+18, py+38, clip(c, e.Name, "inter-500", 11, pw-36), "inter-500", 11, hexc(0x8a92ab, 1), 16, 0)
		yy := py + 70
		c.text(px+18, yy, "Arms", "inter-600", 11, hexc(0x8a92ab, 1), 16, 0)
		yy += 20
		half := (pw - 36 - 8) / 2
		c.button(px+18, yy, half, 30, "Wide", "w:arms:classic", e.Variant == "classic")
		c.button(px+18+half+8, yy, half, 30, "Slim", "w:arms:slim", e.Variant == "slim")
		yy += 48
		c.text(px+18, yy, "Cape", "inter-600", 11, hexc(0x8a92ab, 1), 16, 0)
		yy += 20
		opts := append([]CapeCard{{ID: "none", Name: "No cape"}}, e.Capes...)
		sz, gap := 46.0, 8.0
		per := int((pw - 36 + gap) / (sz + gap))
		for i, cp := range opts {
			bx := px + 18 + float64(i%per)*(sz+gap)
			by := yy + float64(i/per)*(sz+gap)
			if by+sz > py+ph-150 {
				break
			}
			bg := color.NRGBA{255, 255, 255, 16}
			if cp.ID == e.Cape {
				bg = hexc(0x3a5bff, 0.9)
			}
			c.box(bx, by, sz, sz, 8, bg)
			if cp.ID == "none" {
				c.line(bx+14, by+14, bx+sz-14, by+sz-14, 2, hexc(0xb7bdd0, 1))
				c.line(bx+sz-14, by+14, bx+14, by+sz-14, 2, hexc(0xb7bdd0, 1))
			} else {
				ch := sz - 10
				cw := ch * 10 / 16 // capes are 10x16
				c.capeFront(cp.Img, bx+(sz-cw)/2, by+5, cw, ch)
			}
			c.hit(bx, by, sz, sz, 8, "w:cape:"+cp.ID, 0x14ffffff)
		}
		if len(e.Capes) == 0 {
			c.text(px+18+sz+gap, yy+14, "No capes on this account", "inter-400", 10, hexc(0x6f7792, 1), 16, 0)
		}
		c.button(px+18, py+ph-128, pw-36, 32, "+ Add another skin", "w:add", false)
		c.text(px+18, py+ph-88, "Pick a PNG skin file. It walks in when it's added.", "inter-400", 9, hexc(0x6f7792, 1), 14, 0)
		label := "Wearing"
		if e.Changed {
			label = "Wear this skin"
		}
		c.button(px+18, py+ph-54, pw-36, 36, label, "w:wear", e.Changed)
		lay.panelImg = c.img
		lay.Panel.X, lay.Panel.Y, lay.Panel.W, lay.Panel.H = int(c.px(px)), int(c.px(py)), int(c.px(pw)), int(c.px(ph))
		lay.Panel.Key = "edit"
		c.img = ui
		_ = rects
	}
}

// wardrobePreview is the skin (and cape) the wardrobe shows on the live player.
func wardrobePreview() (skin image.Image, slim bool, key string, cape image.Image, capeKey string) {
	e := wardrobeEdit(wardrobeCards())
	if e.Img == nil {
		return nil, false, "", nil, ""
	}
	wMu.Lock()
	if e.Cape != "none" {
		cape, capeKey = wCapeImg[e.Cape], e.Cape
		if cape == nil {
			capeKey = ""
		}
	}
	wMu.Unlock()
	return e.Img, e.Variant == "slim", "w:" + e.ID + ":" + e.Variant, cape, capeKey
}
