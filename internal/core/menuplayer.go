package core

// A small renderer for the player's skin (orthographic, like Minecraft's inventory
// view). The menu mod gets a strip of frames with the head turned left to right,
// and shows the one that looks toward the mouse.

import (
	"image"
	"image/color"
	"math"
	"sort"

	xdraw "golang.org/x/image/draw"
)

const playerFrames = 9

type vec3 struct{ x, y, z float64 }

type skinFace struct {
	p00, p10, p01 vec3 // corners at uv (0,0), (1,0), (0,1)
	u, v, w, h    int  // texture rect
	n             vec3 // normal
	shade         float64
}

// box adds the six faces of a Minecraft model box.
// x0..x1 etc in model units (y up, +z = front), (tu,tv) texture origin, inflate grows it.
func skinBox(out []skinFace, x0, y0, z0, w, h, d float64, tu, tv int, inflate float64) []skinFace {
	W, H, D := int(w), int(h), int(d)
	x0, y0, z0 = x0-inflate, y0-inflate, z0-inflate
	x1, y1, z1 := x0+w+2*inflate, y0+h+2*inflate, z0+d+2*inflate
	add := func(p00, p10, p01, n vec3, u, v, fw, fh int, sh float64) {
		out = append(out, skinFace{p00, p10, p01, u, v, fw, fh, n, sh})
	}
	// front (z1): u along +x, v down
	add(vec3{x0, y1, z1}, vec3{x1, y1, z1}, vec3{x0, y0, z1}, vec3{0, 0, 1}, tu+D, tv+D, W, H, 1)
	// back (z0): u along -x
	add(vec3{x1, y1, z0}, vec3{x0, y1, z0}, vec3{x1, y0, z0}, vec3{0, 0, -1}, tu+2*D+W, tv+D, W, H, 0.8)
	// player's right (x0): u from back to front
	add(vec3{x0, y1, z0}, vec3{x0, y1, z1}, vec3{x0, y0, z0}, vec3{-1, 0, 0}, tu, tv+D, D, H, 0.78)
	// player's left (x1): u from front to back
	add(vec3{x1, y1, z1}, vec3{x1, y1, z0}, vec3{x1, y0, z1}, vec3{1, 0, 0}, tu+D+W, tv+D, D, H, 0.78)
	// top (y1): u along +x, v from back to front
	add(vec3{x0, y1, z0}, vec3{x1, y1, z0}, vec3{x0, y1, z1}, vec3{0, 1, 0}, tu+D, tv, W, D, 1.08)
	// bottom (y0)
	add(vec3{x0, y0, z1}, vec3{x1, y0, z1}, vec3{x0, y0, z0}, vec3{0, -1, 0}, tu+D+W, tv, W, D, 0.6)
	return out
}

func rotY(p vec3, a float64) vec3 {
	s, c := math.Sin(a), math.Cos(a)
	return vec3{p.x*c + p.z*s, p.y, -p.x*s + p.z*c}
}
func rotX(p vec3, a float64) vec3 {
	s, c := math.Sin(a), math.Cos(a)
	return vec3{p.x, p.y*c - p.z*s, p.y*s + p.z*c}
}

// RenderPlayerSheet draws playerFrames views side by side, each fw x fh pixels.
// bodyYaw turns the whole player (radians, + turns their front to the viewer's left).
func RenderPlayerSheet(skin image.Image, slim bool, fw, fh int, bodyYaw float64) *image.RGBA {
	sheet := image.NewRGBA(image.Rect(0, 0, fw*playerFrames, fh))
	if skin == nil || skin.Bounds().Dx() != 64 || fw < 4 || fh < 4 {
		return sheet
	}
	legacy := skin.Bounds().Dy() == 32
	for i := 0; i < playerFrames; i++ {
		t := float64(i)/float64(playerFrames-1)*2 - 1 // -1 .. 1, left .. right
		headYaw := t * 0.75
		headPitch := 0.0
		fr := renderPlayer(skin, slim, legacy, fw*2, fh*2, bodyYaw, headYaw, headPitch)
		xdraw.ApproxBiLinear.Scale(sheet, image.Rect(i*fw, 0, (i+1)*fw, fh), fr, fr.Bounds(), xdraw.Src, nil)
	}
	return sheet
}

func renderPlayer(skin image.Image, slim, legacy bool, w, h int, bodyYaw, headYaw, headPitch float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	aw := 4.0
	if slim {
		aw = 3
	}
	type part struct {
		faces []skinFace
		head  bool
	}
	var parts []part
	mk := func(head bool, f []skinFace) { parts = append(parts, part{f, head}) }
	mk(true, skinBox(nil, -4, 24, -4, 8, 8, 8, 0, 0, 0))
	mk(true, skinBox(nil, -4, 24, -4, 8, 8, 8, 32, 0, 0.5))
	mk(false, skinBox(nil, -4, 12, -2, 8, 12, 4, 16, 16, 0))
	mk(false, skinBox(nil, -4-aw, 12, -2, aw, 12, 4, 40, 16, 0)) // right arm
	mk(false, skinBox(nil, -4, 0, -2, 4, 12, 4, 0, 16, 0))        // right leg
	if legacy {
		mk(false, skinBox(nil, 4, 12, -2, aw, 12, 4, 40, 16, 0))
		mk(false, skinBox(nil, 0, 0, -2, 4, 12, 4, 0, 16, 0))
	} else {
		mk(false, skinBox(nil, 4, 12, -2, aw, 12, 4, 32, 48, 0))
		mk(false, skinBox(nil, 0, 0, -2, 4, 12, 4, 16, 48, 0))
		mk(false, skinBox(nil, -4, 12, -2, 8, 12, 4, 16, 32, 0.25))
		mk(false, skinBox(nil, -4-aw, 12, -2, aw, 12, 4, 40, 32, 0.25))
		mk(false, skinBox(nil, 4, 12, -2, aw, 12, 4, 48, 48, 0.25))
		mk(false, skinBox(nil, -4, 0, -2, 4, 12, 4, 0, 32, 0.25))
		mk(false, skinBox(nil, 0, 0, -2, 4, 12, 4, 0, 48, 0.25))
	}
	pitch := 0.12 // camera looks down a little
	ppu := float64(h) / 36.0
	ox, oy := float64(w)/2, float64(h)-2*ppu
	xf := func(p vec3, head bool) vec3 {
		if head {
			p.y -= 24
			p = rotX(p, headPitch)
			p = rotY(p, headYaw)
			p.y += 24
		}
		p = rotY(p, bodyYaw)
		return rotX(p, pitch)
	}
	type drawFace struct {
		a, b, c vec3
		f       skinFace
		depth   float64
		light   float64
	}
	var list []drawFace
	for _, pt := range parts {
		for _, f := range pt.faces {
			a, b, cc := xf(f.p00, pt.head), xf(f.p10, pt.head), xf(f.p01, pt.head)
			n := xf(vec3{f.n.x, f.n.y, f.n.z}, pt.head)
			if n.z <= 0.001 {
				continue
			}
			if f.w == 0 || f.h == 0 {
				continue
			}
			ctr := vec3{(b.x + cc.x) / 2, (b.y + cc.y) / 2, (b.z + cc.z) / 2}
			light := 0.55 + 0.45*math.Max(0, n.z*0.8+n.y*0.5+n.x*0.1)
			list = append(list, drawFace{a, b, cc, f, ctr.z, light * f.shade})
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].depth < list[j].depth })
	for _, df := range list {
		// screen-space parallelogram
		P := func(v vec3) (float64, float64) { return ox + v.x*ppu, oy - v.y*ppu }
		x0, y0 := P(df.a)
		x1, y1 := P(df.b)
		x2, y2 := P(df.c)
		e1x, e1y := x1-x0, y1-y0
		e2x, e2y := x2-x0, y2-y0
		det := e1x*e2y - e1y*e2x
		if math.Abs(det) < 1e-6 {
			continue
		}
		minx := int(math.Floor(math.Min(math.Min(x0, x1), math.Min(x2, x1+x2-x0))))
		maxx := int(math.Ceil(math.Max(math.Max(x0, x1), math.Max(x2, x1+x2-x0))))
		miny := int(math.Floor(math.Min(math.Min(y0, y1), math.Min(y2, y1+y2-y0))))
		maxy := int(math.Ceil(math.Max(math.Max(y0, y1), math.Max(y2, y1+y2-y0))))
		for py := max(miny, 0); py < min(maxy, h); py++ {
			for px := max(minx, 0); px < min(maxx, w); px++ {
				qx, qy := float64(px)+0.5-x0, float64(py)+0.5-y0
				a := (qx*e2y - qy*e2x) / det
				b := (e1x*qy - e1y*qx) / det
				if a < 0 || a >= 1 || b < 0 || b >= 1 {
					continue
				}
				tu := df.f.u + int(a*float64(df.f.w))
				tv := df.f.v + int(b*float64(df.f.h))
				r, g, bl, al := skin.At(tu, tv).RGBA()
				if al < 0x8000 {
					continue
				}
				l := df.light
				img.SetRGBA(px, py, color.RGBA{clamp8(float64(r>>8) * l), clamp8(float64(g>>8) * l), clamp8(float64(bl>>8) * l), 255})
			}
		}
	}
	return img
}

func clamp8(v float64) uint8 {
	if v > 255 {
		return 255
	}
	if v < 0 {
		return 0
	}
	return uint8(v)
}
