package core

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// The in-game friends screen (Right Shift). The launcher draws it as one transparent
// picture over the game; the mod sends clicks and typed keys back as actions.

var (
	soMu     sync.Mutex
	soSel    string // friend id whose chat is open
	soDraft  string
	soMsgs   []Message
	soMsgFor string
	soMsgAt  time.Time
	soStatus string
	soRev    int
	soLast   string
	soCache  = map[string][]byte{}
	soLay    = map[string]MenuLayout{}
)

// socialAction handles everything the screen can do without the launcher window.
func socialAction(do string) bool {
	if !strings.HasPrefix(do, "s:") {
		return false
	}
	do = do[2:]
	soMu.Lock()
	switch {
	case strings.HasPrefix(do, "sel:"):
		soSel, soDraft, soMsgs, soMsgFor, soStatus = do[4:], "", nil, "", ""
	case strings.HasPrefix(do, "send:"):
		body, to := strings.TrimSpace(do[5:]), soSel
		if body != "" && to != "" {
			soMu.Unlock()
			err := SendMessage(to, body)
			soMu.Lock()
			if err != nil {
				soStatus = "Couldn't send: " + err.Error()
			} else {
				soStatus = ""
			}
			soMsgAt = time.Time{}
		}
	case strings.HasPrefix(do, "invite:"):
		// from the in-game Host world screen: message the friend the address of the world you're hosting
		to, code := do[7:], CurrentPresence().JoinCode
		if to != "" && code != "" {
			soMu.Unlock()
			_ = SendMessage(to, "Join my world! Click Join on me in Valtic, or add this server: "+code)
			soMu.Lock()
			soMsgAt = time.Time{}
		}
	case strings.HasPrefix(do, "type:"):
		if utf8.RuneCountInString(soDraft) < 300 {
			soDraft += do[5:]
		}
	case do == "back":
		if soDraft != "" {
			_, n := utf8.DecodeLastRuneInString(soDraft)
			soDraft = soDraft[:len(soDraft)-n]
		}
	case do == "enter":
		body, to := strings.TrimSpace(soDraft), soSel
		if body != "" && to != "" {
			soDraft = ""
			soMu.Unlock()
			err := SendMessage(to, body)
			soMu.Lock()
			if err != nil {
				soStatus = "Couldn't send: " + err.Error()
			}
			soMsgAt = time.Time{} // fetch again
		}
	}
	soMu.Unlock()
	return true
}

func socialMessages(sel string) []Message {
	soMu.Lock()
	fresh := soMsgFor == sel && time.Since(soMsgAt) < 2*time.Second
	msgs := soMsgs
	soMu.Unlock()
	if fresh || sel == "" {
		return msgs
	}
	ms, err := GetMessages(sel, 0)
	soMu.Lock()
	defer soMu.Unlock()
	soMsgAt = time.Now()
	if err == nil && soSel == sel {
		soMsgs, soMsgFor = ms, sel
	}
	return soMsgs
}

// socialState gathers what the picture shows; its hash is the revision.
type socialView struct {
	SignedIn bool
	Friends  []Friend
	Sel      string
	Draft    string
	Msgs     []Message
	Status   string
	Call     CallState
	Me       string
}

func socialData() socialView {
	v := socialView{SignedIn: FriendsSignedIn(), Me: MyID()}
	if v.SignedIn {
		v.Friends = menuFriends()
	}
	soMu.Lock()
	if soSel == "" && len(v.Friends) > 0 {
		soSel = v.Friends[0].ID
	}
	v.Sel, v.Draft, v.Status = soSel, soDraft, soStatus
	soMu.Unlock()
	v.Msgs = socialMessages(v.Sel)
	brMu.Lock()
	v.Call = brCall
	brMu.Unlock()
	return v
}

func socialRev(v socialView) int {
	b, _ := json.Marshal(v)
	h := fnv.New32a()
	_, _ = h.Write(b)
	key := strconv.Itoa(int(h.Sum32()))
	soMu.Lock()
	defer soMu.Unlock()
	if key != soLast {
		soLast = key
		soRev++
		soCache = map[string][]byte{}
		soLay = map[string]MenuLayout{}
	}
	return soRev
}

func renderSocial(v socialView, w, h int) (*image.RGBA, MenuLayout) {
	s := float64(h) / 720
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c := &mcanvas{img: img, s: s}
	LW := float64(w) / s
	var lay MenuLayout
	lay.W, lay.H = w, h

	pw, ph := 860.0, 540.0
	if pw > LW-40 {
		pw = LW - 40
	}
	px, py := (LW-pw)/2, (720-ph)/2
	c.box(px-1, py-1, pw+2, ph+2, 15, color.NRGBA{255, 255, 255, 22})
	c.box(px, py, pw, ph, 14, color.NRGBA{12, 15, 26, 236})

	// header
	c.logo(px+18, py+16, 16)
	c.text(px+42, py+12, "Friends", "inter-700", 15, hexc(0xe9ecf5, 1), 24, 0)
	c.text(px+pw-210, py+14, "Right Shift or Esc to close", "inter-400", 10, hexc(0x6f7792, 1), 20, 0)
	c.box(px, py+50, pw, 1, 0, color.NRGBA{255, 255, 255, 16})

	if !v.SignedIn {
		c.text(px+24, py+80, "Sign in to friends in the Valtic launcher to chat here.", "inter-400", 13, hexc(0xb7bdd0, 1), 20, 0)
		return img, lay
	}

	// friends column
	lx, lw := px+10, 230.0
	c.box(px+lw+20, py+50, 1, ph-50, 0, color.NRGBA{255, 255, 255, 16})
	rowH := 46.0
	maxRows := int((ph - 64) / rowH)
	var sel *Friend
	for i, f := range v.Friends {
		f := f
		if f.ID == v.Sel {
			sel = &v.Friends[i]
		}
		if i >= maxRows {
			continue
		}
		ry := py + 60 + float64(i)*rowH
		if f.ID == v.Sel {
			c.box(lx, ry, lw, rowH-4, 8, color.NRGBA{58, 91, 255, 60})
		}
		letterBox(c, lx+8, ry+6, 30, f.Name, nameColor(f.Name))
		dot := hexc(0x5d6478, 1)
		if f.Online {
			dot = hexc(0x3fcf6e, 1)
		}
		c.circle(lx+8+28, ry+6+28, 5, hexc(0x0c0f1a, 1))
		c.circle(lx+8+28, ry+6+28, 3.5, dot)
		c.text(lx+48, ry+5, clip(c, f.Name, "inter-600", 12, lw-56), "inter-600", 12, hexc(0xe9ecf5, 1), 16, 0)
		st, col := "Offline", uint32(0x6f7792)
		if f.Online {
			st, col = "Online", 0x6fd99a
			if f.Server != "" {
				st = "On " + f.Server
			} else if f.JoinCode != "" {
				st = "Hosting a world"
			}
		}
		if f.Unread > 0 && f.ID != v.Sel {
			st, col = fmt.Sprintf("%d new message(s)", f.Unread), 0x8fa6ff
		}
		c.text(lx+48, ry+21, clip(c, st, "inter-400", 10, lw-56), "inter-400", 10, hexc(col, 1), 14, 0)
		c.hit(lx, ry, lw, rowH-4, 8, "s:sel:"+f.ID, 0x14ffffff)
	}
	if len(v.Friends) == 0 {
		c.text(lx+8, py+70, "No friends yet.", "inter-400", 12, hexc(0xb7bdd0, 1), 18, 0)
	}

	// chat column
	cx, cw := px+lw+36, pw-lw-52
	top := py + 60
	if v.Call.Ring != "" {
		c.box(cx, top, cw, 44, 8, color.NRGBA{63, 207, 110, 40})
		c.text(cx+12, top, "Incoming call · "+v.Call.Ring, "inter-600", 12, hexc(0xe9ecf5, 1), 44, 0)
		c.button(cx+cw-170, top+9, 76, 26, "Accept", "accept", true)
		c.button(cx+cw-86, top+9, 76, 26, "Decline", "decline", false)
		top += 52
	}
	if v.Call.InCall {
		c.box(cx, top, cw, 44, 8, color.NRGBA{58, 91, 255, 40})
		who := []string{}
		for _, m := range v.Call.Members {
			who = append(who, m.Name)
		}
		c.text(cx+12, top, clip(c, "In call · "+strings.Join(who, ", "), "inter-600", 12, cw-200), "inter-600", 12, hexc(0xe9ecf5, 1), 44, 0)
		ml := "Mute"
		if v.Call.Muted {
			ml = "Unmute"
		}
		c.button(cx+cw-170, top+9, 76, 26, ml, "mute", false)
		c.button(cx+cw-86, top+9, 76, 26, "Leave", "hangup", true)
		top += 52
	}
	if sel == nil {
		c.text(cx, top+10, "Pick a friend to chat.", "inter-400", 13, hexc(0xb7bdd0, 1), 20, 0)
		lay.Rects = c.rects
		return img, lay
	}
	c.text(cx, top, sel.Name, "inter-700", 14, hexc(0xe9ecf5, 1), 30, 0)
	bx := cx + cw
	if !v.Call.InCall {
		bx -= 70
		c.button(bx, top+2, 70, 26, "Call", "callstart:"+sel.ID+":"+sel.Name, true)
	}
	addr := sel.JoinCode
	if addr == "" {
		addr = sel.Server
	}
	if sel.Online && addr != "" {
		bx -= 70 + 6
		c.button(bx, top+2, 70, 26, "Join", "join:"+addr, false)
	}
	top += 38

	// messages, newest at the bottom
	inputH := 40.0
	bottom := py + ph - inputH - 22
	y := bottom
	for i := len(v.Msgs) - 1; i >= 0 && y > top+20; i-- {
		m := v.Msgs[i]
		lines := wrapText(c, m.Body, "inter-400", 12, cw*0.7-20)
		bh := float64(len(lines))*16 + 12
		y -= bh + 6
		if y < top {
			break
		}
		bw := 0.0
		for _, l := range lines {
			bw = max(bw, c.measure(l, "inter-400", 12, 0))
		}
		bw += 20
		mine := m.Sender == v.Me
		x := cx
		col := color.NRGBA{255, 255, 255, 20}
		if mine {
			x = cx + cw - bw
			col = color.NRGBA{58, 91, 255, 200}
		}
		c.box(x, y, bw, bh, 9, col)
		for k, l := range lines {
			c.text(x+10, y+6+float64(k)*16, l, "inter-400", 12, hexc(0xf1f3fa, 1), 16, 0)
		}
	}
	if len(v.Msgs) == 0 {
		c.text(cx, bottom-24, "No messages yet. Say hi!", "inter-400", 12, hexc(0x6f7792, 1), 18, 0)
	}

	// input line: the game draws what you type itself (instant), the launcher only the box
	iy := py + ph - inputH - 12
	c.box(cx, iy, cw, inputH, 10, color.NRGBA{255, 255, 255, 16})
	lay.Input.X, lay.Input.Y, lay.Input.W, lay.Input.H = int(c.px(cx+12)), int(c.px(iy)), int(c.px(cw-24)), int(c.px(inputH))
	if v.Status != "" {
		c.text(cx, iy-18, clip(c, v.Status, "inter-400", 10, cw), "inter-400", 10, hexc(0xff8a8a, 1), 14, 0)
	}
	lay.Rects = c.rects
	return img, lay
}

func registerSocialRoutes(mux *http.ServeMux, auth func(http.HandlerFunc) http.HandlerFunc) {
	// plain friend list for the game's own Right Shift menu (drawn by the mod, no pictures)
	mux.HandleFunc("/social/addfriend", auth(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSpace(r.URL.Query().Get("name"))
		msg := "Request failed: type a name first"
		if name != "" {
			msg = FriendRequestResult(name)
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(msg))
	}))
	mux.HandleFunc("/social/friends", auth(func(w http.ResponseWriter, r *http.Request) {
		type row struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Online bool   `json:"online"`
			Where  string `json:"where"`
			Unread int    `json:"unread"`
		}
		out := []row{}
		for _, f := range menuFriends() {
			where := "Offline"
			if f.Online {
				where = "Online"
				if f.Server != "" {
					where = "On " + f.Server
				} else if f.Activity != "" {
					where = f.Activity
				}
			}
			out = append(out, row{f.ID, f.Name, f.Online, where, f.Unread})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"signedIn": FriendsSignedIn(), "friends": out})
	}))
	frame := func(r *http.Request) ([]byte, MenuLayout, int) {
		w, h := menuSize(r)
		v := socialData()
		rev := socialRev(v)
		key := strconv.Itoa(w) + "x" + strconv.Itoa(h)
		soMu.Lock()
		b, ok := soCache[key]
		l := soLay[key]
		soMu.Unlock()
		if !ok {
			img, lay := renderSocial(v, w, h)
			lay.Rects = append(lay.Rects[:0:0], lay.Rects...)
			b, l = EncodeMenuPNG(img), lay
			soMu.Lock()
			if soRev == rev {
				soCache[key], soLay[key] = b, l
			}
			soMu.Unlock()
		}
		l.Rev, l.BaseKey = rev, "social"
		return b, l, rev
	}
	// in-game Host world screen: the address e4mc gave this world, once it's open
	mux.HandleFunc("/host/state", auth(func(w http.ResponseWriter, r *http.Request) {
		if port, _ := strconv.Atoi(r.URL.Query().Get("port")); port > 0 {
			HostOpened(port) // the mod says which port the world opened on
		}
		p := CurrentPresence()
		_, herr := HostStatus()
		if p.JoinCode != "" {
			herr = ""
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"code": p.JoinCode, "hosting": p.JoinCode != "", "error": herr})
	}))
	mux.HandleFunc("/social/rev", auth(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, socialRev(socialData()))
	}))
	mux.HandleFunc("/social/layout", auth(func(w http.ResponseWriter, r *http.Request) {
		_, l, _ := frame(r)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(l)
	}))
	mux.HandleFunc("/social/frame.png", auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		if r.URL.Query().Get("layer") == "base" {
			_, _ = w.Write(EncodeMenuPNG(image.NewRGBA(image.Rect(0, 0, 2, 2))))
			return
		}
		b, _, _ := frame(r)
		_, _ = w.Write(b)
	}))
}
