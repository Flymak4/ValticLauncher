package core

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// In-game notifications: messages, friend requests and calls, picked up by the mod
// and shown sliding in on the right side of the screen.

type Notice struct {
	ID    int    `json:"id"`
	Kind  string `json:"kind"` // msg, call, friend
	Title string `json:"title"`
	Sub   string `json:"sub"`
	At    int64  `json:"at"`
}

var (
	ntMu       sync.Mutex
	ntList     []Notice
	ntNext     = 1
	ntUnread   = map[string]int{}
	ntRequests = map[string]bool{}
	ntSeeded   bool
	ntRing     string
)

func notify(kind, title, sub string) {
	ntMu.Lock()
	defer ntMu.Unlock()
	ntList = append(ntList, Notice{ID: ntNext, Kind: kind, Title: title, Sub: sub, At: time.Now().Unix()})
	ntNext++
	if len(ntList) > 30 {
		ntList = ntList[len(ntList)-30:]
	}
}

// noticeFriends compares a fresh friends list with the last one and queues what's new.
func noticeFriends(st *FriendsState) {
	if st == nil {
		return
	}
	type ev struct{ kind, title, sub string }
	var evs []ev
	ntMu.Lock()
	for _, f := range st.Friends {
		if f.Status == "incoming" && !ntRequests[f.ID] {
			ntRequests[f.ID] = true
			if ntSeeded {
				evs = append(evs, ev{"friend", f.Name, "wants to be friends"})
			}
		}
		if f.Unread > ntUnread[f.ID] && ntSeeded {
			n := f.Unread - ntUnread[f.ID]
			sub := "sent you a message"
			if n > 1 {
				sub = "sent you " + strconv.Itoa(n) + " messages"
			}
			evs = append(evs, ev{"msg", f.Name, sub})
		}
		ntUnread[f.ID] = f.Unread
	}
	ntSeeded = true
	ntMu.Unlock()
	for _, e := range evs {
		notify(e.kind, e.title, e.sub)
	}
}

// noticeCall queues a notification when a call starts ringing.
func noticeCall(c CallState) {
	ntMu.Lock()
	start := c.Ring != "" && c.Ring != ntRing
	ntRing = c.Ring
	ntMu.Unlock()
	if start {
		notify("call", c.Ring, "is calling you · Right Shift to answer")
	}
}

func registerNotifyRoutes(mux *http.ServeMux, auth func(http.HandlerFunc) http.HandlerFunc) {
	// GET /notify?after=N → notices newer than N (the game remembers the last id it showed)
	mux.HandleFunc("/notify", auth(func(w http.ResponseWriter, r *http.Request) {
		after, _ := strconv.Atoi(r.URL.Query().Get("after"))
		ntMu.Lock()
		out := []Notice{}
		for _, n := range ntList {
			if n.ID > after {
				out = append(out, n)
			}
		}
		last := ntNext - 1
		ntMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"last": last, "items": out})
	}))
}
