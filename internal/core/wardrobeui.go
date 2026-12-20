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
			c.capeFront(cp.Img, cx+12.5, cy+4, 15, 32)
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
