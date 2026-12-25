package core

// The in-game Valtic menu is drawn here, by the launcher, exactly like the design
// (Inter text, glass panels, rounded corners). The game mod only shows the picture,
// draws hover highlights and sends clicks back, so it works on every Minecraft version.

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"image/draw"
)

//go:embed menufonts
var menuFonts embed.FS

// Where things sit on the background picture, as fractions of the picture.
const (
	boardX0, boardY0, boardX1, boardY1 = 0.712, 0.33, 0.968, 0.72 // flat face of the news board
	playerCX, playerFeet, playerTall   = 0.555, 0.835, 0.30
)

// MenuRect is a clickable area of the menu in window pixels.
type MenuRect struct {
	X, Y, W, H int
	R          int    `json:"r"`
	Action     string `json:"action"`
	Hover      uint32 `json:"hover"` // ARGB fill drawn on hover
}

// MenuLayout tells the mod where to click and where the live player goes.
type MenuLayout struct {
	Rev    int        `json:"rev"`
	BG     bool       `json:"bg"` // false: the game shows its own panorama behind
	W      int        `json:"w"`
	H      int        `json:"h"`
	Rects  []MenuRect `json:"rects"`
	Player struct {
		X, Y, W, H int
		Frames     int `json:"frames"`
	} `json:"player"`
	BaseKey string  `json:"baseKey"` // the scene layer only needs fetching when this changes
	Mode    string  `json:"mode"`    // "wardrobe": zoom in, drag to spin, walk-on skin changes
	Zoom    float64 `json:"zoom"`    // scene zoom around the player (1 = none)
	Panel   struct {
		X, Y, W, H int
		Key        string `json:"key"` // changes when the side panel opens (the game slides it in)
	} `json:"panel"`
	CapeKey  string                   `json:"capeKey"`
	Input    struct{ X, Y, W, H int } `json:"input"` // friends screen: where the game draws the typed text
	InputAct  string `json:"inputAct"`  // what the game sends with the typed text ("" = chat message)
	InputHint string `json:"inputHint"` // shown in the empty box
	panelImg *image.RGBA              // drawn separately so the game can animate it
	SkinKey  string                   `json:"skinKey"`
	Slim     bool                     `json:"slim"`
	Anim     struct {
		X, Y, W, H int
		Key        string `json:"key"`
	} `json:"anim"`
}

// MenuData is everything the menu shows.
type MenuData struct {
	Name     string
	Skin     image.Image // 64x64 skin, may be nil
	Slim     bool
	News     string
	Call     CallState
	Hosts    []hostInfo
	Online   int
	Server   *SavedServer // first saved server, may be nil
	MCLabel  string
	BG       image.Image // background picture
	SignedIn bool        // friends account
	FriendMsg string     // result of the last "Add friend" from the title screen
	Tab      string
	Page     int
	Skins    []SkinCard
	Friends  []Friend
	Servers  []SavedServer
	Stats    MenuStats
	Patches  []Patch
}

type SavedServer struct{ Name, IP string }

var (
	fontMu    sync.Mutex
	fontFiles = map[string]*opentype.Font{}
	faceCache = map[string]font.Face{}
)

func menuFace(name string, px float64) font.Face {
	fontMu.Lock()
	defer fontMu.Unlock()
	key := name + "@" + strconvF(px)
	if f, ok := faceCache[key]; ok {
		return f
	}
	f, ok := fontFiles[name]
	if !ok {
		b, err := menuFonts.ReadFile("menufonts/" + name + ".ttf")
		if err == nil {
			f, _ = opentype.Parse(b)
		}
		fontFiles[name] = f
	}
	if f == nil {
		return nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: px, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil
	}
	faceCache[key] = face
	return face
}

func strconvF(f float64) string { return strconv.FormatFloat(f, 'f', 2, 64) }

// ---- drawing helpers (logical units: the design is 1280x720 at scale s) ----

type mcanvas struct {
	img   *image.RGBA
	blur  *image.RGBA
	s     float64
	rects []MenuRect
	// a text box the game types into (title screen Social: Add friend)
	inX, inY, inW, inH float64
	inAct, inHint      string
}

func hexc(v uint32, a float64) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), uint8(math.Round(a * 255))}
}

type pathFn func(z *vector.Rasterizer, ox, oy float32)

// shape rasterises a path inside the pixel box and returns the mask.
func (c *mcanvas) shape(x0, y0, x1, y1 float64, p pathFn) (*image.Alpha, image.Rectangle) {
	r := image.Rect(int(math.Floor(x0))-1, int(math.Floor(y0))-1, int(math.Ceil(x1))+1, int(math.Ceil(y1))+1).Intersect(c.img.Bounds())
	if r.Empty() {
		return nil, r
	}
	z := vector.NewRasterizer(r.Dx(), r.Dy())
	z.DrawOp = draw.Src
	p(z, float32(r.Min.X), float32(r.Min.Y))
	m := image.NewAlpha(image.Rect(0, 0, r.Dx(), r.Dy()))
	z.Draw(m, m.Bounds(), image.Opaque, image.Point{})
	return m, r
}

func rrPath(x0, y0, x1, y1, r float64, rev bool) pathFn {
	return func(z *vector.Rasterizer, ox, oy float32) {
		X0, Y0, X1, Y1 := float32(x0)-ox, float32(y0)-oy, float32(x1)-ox, float32(y1)-oy
		R := float32(math.Min(r, math.Min((x1-x0)/2, (y1-y0)/2)))
		k := R * 0.4477 // 1 - 0.5523
		if !rev {
			z.MoveTo(X0+R, Y0)
			z.LineTo(X1-R, Y0)
			z.CubeTo(X1-k, Y0, X1, Y0+k, X1, Y0+R)
			z.LineTo(X1, Y1-R)
			z.CubeTo(X1, Y1-k, X1-k, Y1, X1-R, Y1)
			z.LineTo(X0+R, Y1)
			z.CubeTo(X0+k, Y1, X0, Y1-k, X0, Y1-R)
			z.LineTo(X0, Y0+R)
			z.CubeTo(X0, Y0+k, X0+k, Y0, X0+R, Y0)
		} else {
			z.MoveTo(X0+R, Y0)
			z.CubeTo(X0+k, Y0, X0, Y0+k, X0, Y0+R)
			z.LineTo(X0, Y1-R)
			z.CubeTo(X0, Y1-k, X0+k, Y1, X0+R, Y1)
			z.LineTo(X1-R, Y1)
			z.CubeTo(X1-k, Y1, X1, Y1-k, X1, Y1-R)
			z.LineTo(X1, Y0+R)
			z.CubeTo(X1, Y0+k, X1-k, Y0, X1-R, Y0)
		}
		z.ClosePath()
	}
}

func (c *mcanvas) px(v float64) float64 { return v * c.s }

func (c *mcanvas) fillMask(m *image.Alpha, r image.Rectangle, src image.Image, sp image.Point) {
	if m == nil {
		return
	}
	draw.DrawMask(c.img, r, src, sp, m, image.Point{}, draw.Over)
}

// box draws a rounded rectangle (logical coords).
func (c *mcanvas) box(x, y, w, h, r float64, col color.NRGBA) {
	X0, Y0, X1, Y1 := c.px(x), c.px(y), c.px(x+w), c.px(y+h)
	m, rr := c.shape(X0, Y0, X1, Y1, rrPath(X0, Y0, X1, Y1, c.px(r), false))
	c.fillMask(m, rr, image.NewUniform(col), image.Point{})
}

// glass is the frosted panel: blurred background, tint and a hairline border.
func (c *mcanvas) glass(x, y, w, h, r, alpha float64, border float64) {
	X0, Y0, X1, Y1 := c.px(x), c.px(y), c.px(x+w), c.px(y+h)
	R := c.px(r)
	m, rr := c.shape(X0, Y0, X1, Y1, rrPath(X0, Y0, X1, Y1, R, false))
	if m == nil {
		return
	}
	draw.DrawMask(c.img, rr, c.blur, rr.Min, m, image.Point{}, draw.Over)
	c.fillMask(m, rr, image.NewUniform(hexc(0x0e111b, alpha)), image.Point{})
	b := math.Max(1, c.s*0.75)
	ring, rr2 := c.shape(X0, Y0, X1, Y1, func(z *vector.Rasterizer, ox, oy float32) {
		rrPath(X0, Y0, X1, Y1, R, false)(z, ox, oy)
		rrPath(X0+b, Y0+b, X1-b, Y1-b, math.Max(0, R-b), true)(z, ox, oy)
	})
	c.fillMask(ring, rr2, image.NewUniform(color.NRGBA{255, 255, 255, uint8(border * 255)}), image.Point{})
}

func (c *mcanvas) circle(cx, cy, rad float64, col color.NRGBA) {
	c.box(cx-rad, cy-rad, rad*2, rad*2, rad, col)
}

// text draws a string with its top-left at (x,y) in a line box of height lh.
// Returns the logical width.
func (c *mcanvas) text(x, y float64, s, fontName string, size float64, col color.NRGBA, lh float64, spacing float64) float64 {
	face := menuFace(fontName, c.px(size))
	if face == nil {
		return 0
	}
	m := face.Metrics()
	asc := float64(m.Ascent) / 64
	desc := float64(m.Descent) / 64
	if lh == 0 {
		lh = size * 1.25
	}
	base := c.px(y) + (c.px(lh)-(asc+desc))/2 + asc
	d := &font.Drawer{Dst: c.img, Src: image.NewUniform(col), Face: face}
	start := c.px(x)
	if spacing == 0 {
		d.Dot = fixed.Point26_6{X: fixed.Int26_6(start * 64), Y: fixed.Int26_6(base * 64)}
		d.DrawString(s)
		return (float64(d.Dot.X)/64 - start) / c.s
	}
	xx := start
	for _, r := range s {
		d.Dot = fixed.Point26_6{X: fixed.Int26_6(xx * 64), Y: fixed.Int26_6(base * 64)}
		d.DrawString(string(r))
		xx = float64(d.Dot.X)/64 + c.px(spacing)
	}
	return (xx - start) / c.s
}

func (c *mcanvas) measure(s, fontName string, size, spacing float64) float64 {
	face := menuFace(fontName, c.px(size))
	if face == nil {
		return 0
	}
	w := float64(font.MeasureString(face, s)) / 64
	return w/c.s + spacing*float64(len([]rune(s)))
}

func (c *mcanvas) hit(x, y, w, h, r float64, action string, hover uint32) {
	c.rects = append(c.rects, MenuRect{X: int(c.px(x)), Y: int(c.px(y)), W: int(c.px(w)), H: int(c.px(h)), R: int(c.px(r)), Action: action, Hover: hover})
}

// face draws a skin's face (with hat layer) into a rounded square.
func (c *mcanvas) skinFace(skin image.Image, x, y, size, r float64) {
	c.box(x, y, size, size, r, hexc(0x2a3045, 1))
	if skin == nil || skin.Bounds().Dx() < 64 {
		return
	}
	n := int(c.px(size))
	tile := image.NewRGBA(image.Rect(0, 0, n, n))
	for py := 0; py < n; py++ {
		for px := 0; px < n; px++ {
			u, v := px*8/n, py*8/n
			draw.Draw(tile, image.Rect(px, py, px+1, py+1), image.NewUniform(skin.At(8+u, 8+v)), image.Point{}, draw.Src)
			if _, _, _, a := skin.At(40+u, 8+v).RGBA(); a > 0x8000 {
				draw.Draw(tile, image.Rect(px, py, px+1, py+1), image.NewUniform(skin.At(40+u, 8+v)), image.Point{}, draw.Over)
			}
		}
	}
	X0, Y0 := c.px(x), c.px(y)
	m, rr := c.shape(X0, Y0, X0+float64(n), Y0+float64(n), rrPath(X0, Y0, X0+float64(n), Y0+float64(n), c.px(r), false))
	if m != nil {
		draw.DrawMask(c.img, rr, tile, image.Point{rr.Min.X - int(X0), rr.Min.Y - int(Y0)}, m, image.Point{}, draw.Over)
	}
}

// ---- background ----

var (
	bgMu    sync.Mutex
	bgKey   string
	bgCover *image.RGBA
	bgBlur  *image.RGBA
	bgPlace image.Rectangle // where the picture lands (may overflow the window)
)

func coverLayers(bg image.Image, w, h int, key string) (*image.RGBA, *image.RGBA, image.Rectangle) {
	bgMu.Lock()
	defer bgMu.Unlock()
	if key == bgKey && bgCover != nil && bgCover.Bounds().Dx() == w && bgCover.Bounds().Dy() == h {
		return bgCover, bgBlur, bgPlace
	}
	cov := image.NewRGBA(image.Rect(0, 0, w, h))
	place := image.Rect(0, 0, w, h)
	if bg != nil {
		bw, bh := float64(bg.Bounds().Dx()), float64(bg.Bounds().Dy())
		sc := math.Max(float64(w)/bw, float64(h)/bh)
		dw, dh := int(math.Round(bw*sc)), int(math.Round(bh*sc))
		place = image.Rect((w-dw)/2, (h-dh)/2, (w-dw)/2+dw, (h-dh)/2+dh)
		xdraw.BiLinear.Scale(cov, place, bg, bg.Bounds(), draw.Src, nil)
	}
	// frosted copy: quarter size, three box blurs, back up
	qw, qh := max(1, w/4), max(1, h/4)
	q := image.NewRGBA(image.Rect(0, 0, qw, qh))
	xdraw.ApproxBiLinear.Scale(q, q.Bounds(), cov, cov.Bounds(), draw.Src, nil)
	rad := max(1, int(float64(h)/720*14/4/1.7))
	for i := 0; i < 3; i++ {
		boxBlur(q, rad)
	}
	bl := image.NewRGBA(cov.Bounds())
	xdraw.BiLinear.Scale(bl, bl.Bounds(), q, q.Bounds(), draw.Src, nil)
	bgKey, bgCover, bgBlur, bgPlace = key, cov, bl, place
	return cov, bl, place
}

func boxBlur(m *image.RGBA, r int) {
	w, h := m.Bounds().Dx(), m.Bounds().Dy()
	tmp := make([]uint8, len(m.Pix))
	pass := func(src, dst []uint8, n, count, stride, step int) {
		for line := 0; line < count; line++ {
			base := line * stride
			var sum [4]int
			for i := -r; i <= r; i++ {
				j := min(max(i, 0), n-1)
				for k := 0; k < 4; k++ {
					sum[k] += int(src[base+j*step+k])
				}
			}
			div := 2*r + 1
			for i := 0; i < n; i++ {
				for k := 0; k < 4; k++ {
					dst[base+i*step+k] = uint8(sum[k] / div)
				}
				out := min(max(i-r, 0), n-1)
				in := min(max(i+r+1, 0), n-1)
				for k := 0; k < 4; k++ {
					sum[k] += int(src[base+in*step+k]) - int(src[base+out*step+k])
				}
			}
		}
	}
	pass(m.Pix, tmp, w, h, m.Stride, 4)
	pass(tmp, m.Pix, h, w, 4, m.Stride)
}

// ---- the menu ----

// RenderMenu draws the menu at w x h window pixels as two layers: the scene
// (background, board, name tag) and the interface on a transparent layer.
// The game draws the scene, then the live player, then the interface.
func RenderMenu(d MenuData, w, h int, bgKey string, needBase bool) (*image.RGBA, *image.RGBA, MenuLayout) {
	cov, bl, place := coverLayers(d.BG, w, h, bgKey)
	img := image.NewRGBA(cov.Bounds())
	if needBase {
		copy(img.Pix, cov.Pix)
	}
	s := float64(h) / 720
	c := &mcanvas{img: img, blur: bl, s: s}
	LW := float64(w) / s // logical width (1280 at 16:9)
	var lay MenuLayout
	lay.W, lay.H = w, h
	lay.BG = d.BG != nil

	// picture-anchored spots, in logical units
	onPic := func(fx, fy float64) (float64, float64) {
		return (float64(place.Min.X) + fx*float64(place.Dx())) / s, (float64(place.Min.Y) + fy*float64(place.Dy())) / s
	}
	picH := float64(place.Dy()) / s

	// top/bottom shade
	for y := 0; needBase && y < h; y++ {
		t := float64(y) / float64(h)
		var a float64
		switch {
		case t < 0.14:
			a = 0.75 * (1 - t/0.14)
		case t > 0.70:
			a = 0.6 * (t - 0.70) / 0.30
		}
		if a > 0 {
			draw.Draw(img, image.Rect(0, y, w, y+1), image.NewUniform(color.NRGBA{6, 8, 14, uint8(a * 255)}), image.Point{}, draw.Over)
		}
	}

	// live player spot + name tag
	pcx, pfeet := onPic(playerCX, playerFeet)
	ptall := playerTall * picH
	pw, ph := ptall*0.95, ptall*1.10
	lay.Player.X, lay.Player.Y = int(c.px(pcx-pw/2)), int(c.px(pfeet-ph))
	lay.Player.W, lay.Player.H = int(c.px(pw)), int(c.px(ph))
	lay.Player.Frames = playerFrames
	if d.Tab == "wardrobe" {
		wardrobePlayer(c, &lay, LW)
	}
	if d.Name != "" && needBase && d.Tab != "wardrobe" {
		tagS := ptall * 0.075
		tw := c.measure(d.Name, "pixelify-700", tagS, 0)
		ty := pfeet - ptall*1.16
		c.box(pcx-tw/2-tagS*0.35, ty, tw+tagS*0.7, tagS*1.35, 0, color.NRGBA{0, 0, 0, 64})
		c.text(pcx-tw/2, ty, d.Name, "pixelify-700", tagS, color.NRGBA{255, 255, 255, 255}, tagS*1.35, 0)
	}

	// everything below goes on the interface layer
	base := img
	if !needBase {
		base = nil
	}
	c.img = image.NewRGBA(img.Bounds())

	// news board (drawn above the fire smoke)
	if d.BG != nil && (d.Tab == "play" || d.Tab == "") {
		c.board(d.News, onPic, picH)
	}

	// header
	c.logo(18, 13, 18)
	c.text(18+26, 12, "VALTIC", "inter-700", 13, hexc(0xe9ecf5, 1), 20, 13*0.18)
	tabs := []struct{ label, id string }{{"Play", "play"}, {"Wardrobe", "wardrobe"}, {"Social", "social"}, {"Servers", "servers"}, {"Stats", "stats"}, {"News", "news"}}
	if d.Tab == "" {
		d.Tab = "play"
	}
	total := 0.0
	for i, t := range tabs {
		total += c.measure(t.label, "inter-500", 12, 0)
		if i > 0 {
			total += 26
		}
	}
	tx := (LW - total) / 2
	for _, t := range tabs {
		tw := c.measure(t.label, "inter-500", 12, 0)
		col := hexc(0x7c849e, 1)
		if t.id == d.Tab {
			col = hexc(0xffffff, 1)
			c.box(tx, 34, tw, 2, 1, hexc(0x3a5bff, 1))
		}
		c.text(tx, 12, t.label, "inter-500", 12, col, 20, 0)
		c.hit(tx-8, 8, tw+16, 28, 6, "tab:"+t.id, 0x14ffffff)
		tx += tw + 26
	}
	// right side: settings, quit, then the player
	rx := LW - 14
	if d.Name != "" {
		rx -= 22 + 8 + c.measure(d.Name, "inter-500", 12, 0) + 10
	}
	c.box(rx-1, 14, 1, 16, 0, color.NRGBA{255, 255, 255, 30})
	rx -= 34
	c.iconPower(rx+8, 9)
	c.hit(rx, 7, 30, 30, 7, "quit", 0x14ffffff)
	rx -= 32
	c.iconGear(rx+8, 9)
	c.hit(rx, 7, 30, 30, 7, "settings", 0x14ffffff)
	if d.Name != "" {
		nw := c.measure(d.Name, "inter-500", 12, 0)
		c.skinFace(d.Skin, LW-14-22, 11, 22, 5)
		c.text(LW-14-22-8-nw, 12, d.Name, "inter-500", 12, hexc(0xe9ecf5, 1), 20, 0)
	}

	if d.Tab == "play" {
		// bottom-left stack (built from the bottom up)
		left, width := 14.0, 290.0
		y := 720 - 38.0 - 136 - 8 // the Singleplayer / Multiplayer card sits at the bottom of this column
		// profile chip
		y -= 42
		c.glass(left, y, width, 42, 10, 0.82, 0.07)
		c.skinFace(d.Skin, left+8, y+6, 30, 6)
		name := d.Name
		if name == "" {
			name = "Player"
		}
		c.text(left+46, y+6, name, "inter-600", 12, hexc(0xe9ecf5, 1), 15, 0)
		sub, subc := "Online", uint32(0x6fd99a)
		if d.SignedIn {
			if d.Online == 1 {
				sub = "1 friend online"
			} else if d.Online > 1 {
				sub = itoa(d.Online) + " friends online"
			}
		}
		c.text(left+46, y+21, sub, "inter-400", 10, hexc(subc, 1), 14, 0)
		c.iconAddFriend(left+width-8-28, y+7)
		c.hit(left+width-8-28, y+7, 28, 28, 6, "social", 0x14ffffff)
		if d.SignedIn {
			// Add friend: type a Minecraft name, Enter sends the request
			y -= 6 + 30
			c.glass(left, y, width, 30, 8, 0.7, 0.06)
			c.iconAddFriend(left+6, y+3)
			c.inX, c.inY, c.inW, c.inH = left+40, y, width-50, 30
			c.inAct, c.inHint = "addfriend:", "Add friend: type a Minecraft name"
			if d.FriendMsg != "" {
				col := hexc(0x7fe0a0, 1)
				if strings.HasPrefix(d.FriendMsg, "Request failed") {
					col = hexc(0xff8a8a, 1)
				}
				y -= 4 + 22
				c.glass(left, y, width, 22, 7, 0.8, 0.06)
				c.text(left+10, y+4, clip(c, d.FriendMsg, "inter-500", 10, width-20), "inter-500", 10, col, 14, 0)
			}
		} else {
			// hint
			y -= 6 + 30
			c.glass(left, y, width, 30, 8, 0.7, 0.06)
			c.iconChat(left+10, y+9)
			hx := left + 30
			hx += c.text(hx, y+7, "Press ", "inter-400", 10, hexc(0x8a92ab, 1), 16, 0)
			hx += c.text(hx, y+7, "Ctrl+Shift+F", "inter-600", 10, hexc(0xdfe3ee, 1), 16, 0)
			c.text(hx, y+7, " to open Social", "inter-400", 10, hexc(0x8a92ab, 1), 16, 0)
		}
		// party
		if d.Call.InCall {
			y -= 6 + 72
			c.glass(left, y, width, 72, 10, 0.82, 0.07)
			title := d.Call.Title
			if title == "" {
				title = "Party"
			}
			c.text(left+10, y+9, title+" · "+itoa(len(d.Call.Members)), "inter-600", 11, hexc(0xcfd4e3, 1), 14, 0)
			vl := "Voice connected"
			vw := c.measure(vl, "inter-400", 10, 0)
			c.circle(left+width-10-vw-8, y+16, 3, hexc(0x3fcf6e, 1))
			c.text(left+width-10-vw, y+9, vl, "inter-400", 10, hexc(0x6fd99a, 1), 14, 0)
			mx := left + 10
			for i, m := range d.Call.Members {
				if i >= 6 {
					break
				}
				if m.Talking {
					c.box(mx-2, y+34-2, 30, 30, 8, hexc(0x3fcf6e, 1))
				}
				c.box(mx, y+34, 26, 26, 6, hexc(0x2a3045, 1))
				ini := strings.ToUpper(string([]rune(m.Name + "?")[0]))
				iw := c.measure(ini, "inter-600", 11, 0)
				c.text(mx+13-iw/2, y+34, ini, "inter-600", 11, hexc(0xdfe3ee, 1), 26, 0)
				mx += 32
			}
			bx := left + width - 10 - 28
			c.box(bx, y+34, 28, 26, 6, hexc(0xe5484d, 0.18))
			c.iconHangup(bx+7.5, y+40.5, hexc(0xff8f93, 1))
			c.hit(bx, y+34, 28, 26, 6, "hangup", 0x22ff8f93)
			bx -= 34
			if d.Call.Muted {
				c.box(bx, y+34, 28, 26, 6, hexc(0xe5484d, 0.18))
				c.iconMic(bx+7.5, y+40.5, hexc(0xff8f93, 1), true)
			} else {
				c.box(bx, y+34, 28, 26, 6, color.NRGBA{255, 255, 255, 15})
				c.iconMic(bx+7.5, y+40.5, hexc(0xdfe3ee, 1), false)
			}
			c.hit(bx, y+34, 28, 26, 6, "mute", 0x14ffffff)
		}
		// friends hosting worlds
		for i := len(d.Hosts) - 1; i >= 0; i-- {
			hst := d.Hosts[i]
			y -= 6 + 44
			c.glass(left, y, width, 44, 10, 0.82, 0.07)
			c.box(left+8, y+7, 30, 30, 7, hexc(0x2236cc, 1))
			ini := strings.ToUpper(string([]rune(hst.Name + "?")[0]))
			iw := c.measure(ini, "inter-700", 13, 0)
			c.text(left+23-iw/2, y+7, ini, "inter-700", 13, hexc(0xffffff, 1), 30, 0)
			c.text(left+46, y+7, clip(c, hst.Name, "inter-600", 12, 150), "inter-600", 12, hexc(0xe9ecf5, 1), 15, 0)
			where := "Playing"
			if hst.Version != "" {
				where += " · " + hst.Version
			}
			c.text(left+46, y+22, clip(c, where, "inter-400", 10, 150), "inter-400", 10, hexc(0x8fa5ff, 1), 14, 0)
			c.box(left+width-8-56, y+9, 56, 26, 6, hexc(0x3a5bff, 1))
			jw := c.measure("Join", "inter-600", 11, 0)
			c.text(left+width-8-28-jw/2, y+9, "Join", "inter-600", 11, hexc(0xffffff, 1), 26, 0)
			c.hit(left+width-8-56, y+9, 56, 26, 6, "join:"+hst.Addr, 0x1effffff)
		}

		// Singleplayer / Multiplayer
		cw, chh := 290.0, 136.0
		cx, cy := 14.0, 720-38-chh
		c.glass(cx, cy, cw, chh, 12, 0.82, 0.07)
		for k, b := range []struct{ l, sub, a string }{
			{"Singleplayer", "Your worlds", "worlds"},
			{"Multiplayer", "Servers and friends' worlds", "servers_mc"},
		} {
			by := cy + 12 + float64(k)*60
			if k == 0 {
				c.box(cx+12, by, cw-24, 52, 9, hexc(0x3a5bff, 1))
			} else {
				c.box(cx+12, by, cw-24, 52, 9, color.NRGBA{255, 255, 255, 16})
			}
			c.box(cx+22, by+10, 32, 32, 8, color.NRGBA{255, 255, 255, 30})
			if k == 0 {
				c.iconPlay(cx+33, by+20, 12)
			} else {
				c.logoMark(cx+29, by+17, 18, hexc(0xffffff, 1))
			}
			c.text(cx+66, by+9, b.l, "inter-600", 14, hexc(0xffffff, 1), 18, 0)
			c.text(cx+66, by+28, b.sub, "inter-400", 10, color.NRGBA{230, 234, 245, 170}, 14, 0)
			c.hit(cx+12, by, cw-24, 52, 9, b.a, 0x1effffff)
		}

	} else if d.Tab == "wardrobe" {
		c.wardrobeScene(d, LW, &lay)
	} else {
		c.tabPage(d, LW)
	}

	// footer
	mc := d.MCLabel
	if mc != "" {
		mc = " · Minecraft " + mc
	}
	c.text(18, 720-22, "VALTIC"+mc, "inter-400", 10, color.NRGBA{200, 206, 224, 115}, 12, 0)
	nm := "Not affiliated with Mojang"
	c.text(LW-18-c.measure(nm, "inter-400", 10, 0), 720-22, nm, "inter-400", 10, color.NRGBA{200, 206, 224, 115}, 12, 0)

	lay.Rects = c.rects
	if c.inW > 0 {
		lay.Input.X, lay.Input.Y, lay.Input.W, lay.Input.H = int(c.px(c.inX)), int(c.px(c.inY)), int(c.px(c.inW)), int(c.px(c.inH))
		lay.InputAct, lay.InputHint = c.inAct, c.inHint
	}
	return base, c.img, lay
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	b := []byte{}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}

func clip(c *mcanvas, s, f string, size, maxW float64) string {
	if c.measure(s, f, size, 0) <= maxW {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && c.measure(string(r)+"…", f, size, 0) > maxW {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// board writes the news on the wooden board like painted lettering.
func (c *mcanvas) board(news string, onPic func(fx, fy float64) (float64, float64), picH float64) {
	lines := strings.Split(strings.TrimSpace(news), "\n")
	if len(lines) == 0 || lines[0] == "" {
		return
	}
	x0, y0 := onPic(boardX0, boardY0)
	x1, y1 := onPic(boardX1, boardY1)
	cx, bw, bh := (x0+x1)/2, (x1-x0)*0.82, y1-y0
	// pick the biggest title size that fits in at most 3 lines
	size := bh * 0.16
	var rows []string
	for ; size > 8; size *= 0.92 {
		rows = rows[:0]
		cur := ""
		for _, wd := range strings.Fields(lines[0]) {
			try := strings.TrimSpace(cur + " " + wd)
			if cur != "" && c.measure(try, "pixelify-700", size, 0) > bw {
				rows = append(rows, cur)
				cur = wd
			} else {
				cur = try
			}
		}
		rows = append(rows, cur)
		wide := false
		for _, r := range rows {
			if c.measure(r, "pixelify-700", size, 0) > bw {
				wide = true
			}
		}
		if !wide && len(rows) <= 3 {
			break
		}
	}
	sub := []string{}
	for _, l := range lines[1:] {
		if l = strings.TrimSpace(l); l != "" {
			sub = append(sub, l)
		}
	}
	ss := size * 0.42
	lh := size * 1.08
	total := float64(len(rows))*lh + size*0.55 + float64(len(sub))*ss*1.4
	y := y0 + (bh-total)/2
	o := math.Max(1, size*0.06) // outline thickness
	ink := hexc(0xfff1cf, 1)
	edge := color.NRGBA{38, 22, 8, 230}
	accents := []uint32{0xd9473f, 0x4fbf6a}
	for i, r := range rows {
		w := c.measure(r, "pixelify-700", size, 0)
		x := cx - w/2
		c.text(x+o*2.2, y+o*2.2, r, "pixelify-700", size, color.NRGBA{10, 6, 2, 110}, lh, 0)
		for _, d := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, 1}, {-1, 1}, {1, -1}} {
			c.text(x+d[0]*o, y+d[1]*o, r, "pixelify-700", size, edge, lh, 0)
		}
		c.text(x+o*1.3, y+o*1.3, r, "pixelify-700", size, hexc(accents[i%2], 1), lh, 0)
		c.text(x, y, r, "pixelify-700", size, ink, lh, 0)
		y += lh
	}
	// string lights
	dots := []uint32{0xff5a5a, 0xffd34d, 0x5be08a, 0x6fa3ff, 0xff5a5a, 0xffd34d, 0x5be08a}
	ds := size * 0.16
	dw := float64(len(dots))*ds + float64(len(dots)-1)*ds*1.6
	for i, d := range dots {
		dx := cx - dw/2 + float64(i)*ds*2.6
		c.box(dx-ds*0.4, y+size*0.2-ds*0.4, ds*1.8, ds*1.8, ds*0.9, hexc(d, 0.25))
		c.box(dx, y+size*0.2, ds, ds, 0, hexc(d, 1))
	}
	y += size * 0.55
	for _, l := range sub {
		w := c.measure(l, "pixelify-700", ss, 0)
		x := cx - w/2
		for _, d := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			c.text(x+d[0]*o*0.6, y+d[1]*o*0.6, l, "pixelify-700", ss, edge, ss*1.4, 0)
		}
		c.text(x, y, l, "pixelify-700", ss, hexc(0xe9d9b4, 1), ss*1.4, 0)
		y += ss * 1.4
	}
}

// ---- icons (drawn as filled shapes) ----

func (c *mcanvas) poly(col color.NRGBA, pts ...[2]float64) {
	if len(pts) < 3 {
		return
	}
	x0, y0, x1, y1 := 1e9, 1e9, -1e9, -1e9
	for _, p := range pts {
		x0, y0, x1, y1 = math.Min(x0, c.px(p[0])), math.Min(y0, c.px(p[1])), math.Max(x1, c.px(p[0])), math.Max(y1, c.px(p[1]))
	}
	m, r := c.shape(x0, y0, x1, y1, func(z *vector.Rasterizer, ox, oy float32) {
		z.MoveTo(float32(c.px(pts[0][0]))-ox, float32(c.px(pts[0][1]))-oy)
		for _, p := range pts[1:] {
			z.LineTo(float32(c.px(p[0]))-ox, float32(c.px(p[1]))-oy)
		}
		z.ClosePath()
	})
	c.fillMask(m, r, image.NewUniform(col), image.Point{})
}

// line draws a thick segment.
func (c *mcanvas) line(x0, y0, x1, y1, t float64, col color.NRGBA) {
	dx, dy := x1-x0, y1-y0
	l := math.Hypot(dx, dy)
	if l == 0 {
		return
	}
	nx, ny := -dy/l*t/2, dx/l*t/2
	c.poly(col, [2]float64{x0 + nx, y0 + ny}, [2]float64{x1 + nx, y1 + ny}, [2]float64{x1 - nx, y1 - ny}, [2]float64{x0 - nx, y0 - ny})
}

func (c *mcanvas) ring(cx, cy, r, t float64, col color.NRGBA) {
	X0, Y0, X1, Y1 := c.px(cx-r), c.px(cy-r), c.px(cx+r), c.px(cy+r)
	T := c.px(t)
	m, rr := c.shape(X0, Y0, X1, Y1, func(z *vector.Rasterizer, ox, oy float32) {
		rrPath(X0, Y0, X1, Y1, c.px(r), false)(z, ox, oy)
		rrPath(X0+T, Y0+T, X1-T, Y1-T, c.px(r)-T, true)(z, ox, oy)
	})
	c.fillMask(m, rr, image.NewUniform(col), image.Point{})
}

// logo: white rounded square with the V mark.
func (c *mcanvas) logo(x, y, size float64) {
	c.box(x, y, size, size, size/4, hexc(0xffffff, 1))
	c.logoMark(x, y, size, hexc(0x0a0d16, 1))
}

func (c *mcanvas) logoMark(x, y, size float64, col color.NRGBA) {
	k := size / 32
	p := func(a, b float64) [2]float64 { return [2]float64{x + a*k, y + b*k} }
	c.poly(col, p(7.8, 8.2), p(12.6, 8.2), p(16, 19.1), p(19.4, 8.2), p(24.2, 8.2), p(18.2, 24.8), p(13.8, 24.8))
}

func (c *mcanvas) iconPlay(x, y, s float64) {
	c.poly(hexc(0xffffff, 1), [2]float64{x + s*0.29, y + s*0.19}, [2]float64{x + s*0.29, y + s*0.81}, [2]float64{x + s*0.79, y + s*0.5})
}

func (c *mcanvas) iconChat(x, y float64) {
	col := hexc(0x8a92ab, 1)
	k := 12.0 / 24
	p := func(a, b float64) (float64, float64) { return x + a*k, y + b*k }
	ax, ay := p(4, 5)
	bx, by := p(20, 5)
	cx, cy := p(20, 16)
	dx, dy := p(9, 16)
	ex, ey := p(4, 20)
	c.line(ax, ay, bx, by, 1.6, col)
	c.line(bx, by, cx, cy, 1.6, col)
	c.line(cx, cy, dx, dy, 1.6, col)
	c.line(dx, dy, ex, ey, 1.6, col)
	c.line(ex, ey, ax, ay, 1.6, col)
}

func (c *mcanvas) iconAddFriend(x, y float64) {
	col := hexc(0xb7bdd0, 1)
	k := 14.0 / 24
	ox, oy := x+7, y+7
	c.ring(ox+10*k, oy+8*k, 3.5*k, 1.4, col)
	c.line(ox+3*k, oy+19*k, ox+10*k, oy+13.5*k, 1.4, col)
	c.line(ox+10*k, oy+13.5*k, ox+15*k, oy+15*k, 1.4, col)
	c.line(ox+18*k, oy+10*k, ox+18*k, oy+16*k, 1.4, col)
	c.line(ox+15*k, oy+13*k, ox+21*k, oy+13*k, 1.4, col)
}

func (c *mcanvas) iconMic(x, y float64, col color.NRGBA, muted bool) {
	k := 13.0 / 24
	c.box(x+9*k, y+3*k, 6*k, 11*k, 3*k, col)
	c.line(x+5*k, y+11*k, x+7*k, y+16*k, 1.6, col)
	c.line(x+19*k, y+11*k, x+17*k, y+16*k, 1.6, col)
	c.line(x+7*k, y+16*k, x+17*k, y+16*k, 1.6, col)
	c.line(x+12*k, y+16*k, x+12*k, y+21*k, 1.6, col)
	if muted {
		c.line(x+3*k, y+3*k, x+21*k, y+21*k, 1.8, col)
	}
}

func (c *mcanvas) iconHangup(x, y float64, col color.NRGBA) {
	k := 13.0 / 24
	p := func(a, b float64) [2]float64 { return [2]float64{x + a*k, y + b*k} }
	c.poly(col, p(3, 14), p(7.5, 10), p(12, 9), p(16.5, 10), p(21, 14), p(19, 17), p(15, 16), p(15, 13), p(12, 12.4), p(9, 13), p(9, 16), p(5, 17))
}

// EncodeMenuPNG encodes fast (the picture is made again whenever something changes).
func EncodeMenuPNG(img image.Image) []byte {
	var b bytes.Buffer
	// Uncompressed: it only travels over localhost, and skipping compression makes every
	// menu change show up about 3x sooner.
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	_ = enc.Encode(&b, img)
	return b.Bytes()
}
