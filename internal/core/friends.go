package core

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Friends backend (Supabase). The publishable key is meant to be public;
// every table is protected by row-level security.
const (
	sbURL = "https://hduxmfydywfiaswwtwjp.supabase.co"
	sbKey = "sb_publishable_MUQfuA0OuL0r-xDJWKX8pw_DGp60MCG"
)

type fsess struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
	Expires int64  `json:"expires_at"`
	UserID  string `json:"user_id"`
	Name    string `json:"name"`
	MCUUID  string `json:"mc_uuid"`
}

var (
	fmu sync.Mutex
	fs  *fsess
)

// Profile is a player as seen by the friends system.
type Profile struct {
	ID       string `json:"id"`
	MCUUID   string `json:"mc_uuid"`
	Name     string `json:"name"`
	Activity string `json:"activity"`
	Server   string `json:"server"`
	JoinCode string `json:"join_code"`
	Version  string `json:"version"`
	CallRoom string `json:"call_room"`
	LastSeen string `json:"last_seen"`
	Online   bool   `json:"online"`
}

type Friend struct {
	Profile
	Status string `json:"status"` // accepted, incoming, outgoing
	Unread int    `json:"unread"`
}

type Message struct {
	ID        int64  `json:"id"`
	Sender    string `json:"sender"`
	Recipient string `json:"recipient,omitempty"`
	GroupID   string `json:"group_id,omitempty"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}

type FriendsState struct {
	Me      *Profile `json:"me"`
	Friends []Friend `json:"friends"`
}

// FriendsLogin swaps the Minecraft token for a friends session.
func FriendsLogin(s *Session) error {
	if s == nil || s.Token == "" {
		return fmt.Errorf("sign in first")
	}
	var out fsess
	err := request("POST", sbURL+"/functions/v1/mc-login", map[string]string{"mc_token": s.Token},
		map[string]string{"apikey": sbKey, "Authorization": "Bearer " + sbKey}, &out)
	if err != nil {
		return err
	}
	fmu.Lock()
	fs = &out
	fmu.Unlock()
	return nil
}

func FriendsSignedIn() bool { fmu.Lock(); defer fmu.Unlock(); return fs != nil }
func FriendsLogout()        { fmu.Lock(); fs = nil; fmu.Unlock() }

func fauth() (*fsess, error) {
	fmu.Lock()
	defer fmu.Unlock()
	if fs == nil {
		return nil, fmt.Errorf("friends not connected")
	}
	if time.Now().Unix() > fs.Expires-120 {
		var out struct {
			Access  string `json:"access_token"`
			Refresh string `json:"refresh_token"`
			Expires int64  `json:"expires_at"`
		}
		err := request("POST", sbURL+"/auth/v1/token?grant_type=refresh_token",
			map[string]string{"refresh_token": fs.Refresh}, map[string]string{"apikey": sbKey}, &out)
		if err != nil {
			return nil, err
		}
		fs.Access, fs.Refresh, fs.Expires = out.Access, out.Refresh, out.Expires
	}
	c := *fs
	return &c, nil
}

func rest(method, path string, body any, out any, prefer string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	h := map[string]string{"apikey": sbKey, "Authorization": "Bearer " + s.Access}
	if prefer != "" {
		h["Prefer"] = prefer
	}
	return request(method, sbURL+"/rest/v1/"+path, body, h, out)
}

func online(p *Profile) {
	t, err := time.Parse(time.RFC3339Nano, p.LastSeen)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05.999999-07:00", p.LastSeen)
	}
	p.Online = err == nil && time.Since(t) < 2*time.Minute
	if !p.Online {
		p.Activity, p.Server, p.JoinCode, p.CallRoom = "", "", "", ""
	}
}

// GetFriends returns me plus every friend / request with presence.
func GetFriends() (*FriendsState, error) {
	s, err := fauth()
	if err != nil {
		return nil, err
	}
	var links []struct {
		A, B, Status string
	}
	if err := rest("GET", "friendships?select=a,b,status", nil, &links, ""); err != nil {
		return nil, err
	}
	ids := []string{s.UserID}
	kind := map[string]string{}
	for _, l := range links {
		other, k := l.B, "outgoing"
		if l.B == s.UserID {
			other, k = l.A, "incoming"
		}
		if l.Status == "accepted" {
			k = "accepted"
		}
		kind[other] = k
		ids = append(ids, other)
	}
	var ps []Profile
	if err := rest("GET", "profiles?select=*&id=in.("+strings.Join(ids, ",")+")", nil, &ps, ""); err != nil {
		return nil, err
	}
	st := &FriendsState{Friends: []Friend{}}
	unread := unreadCounts(s.UserID)
	for _, p := range ps {
		p := p
		online(&p)
		if p.ID == s.UserID {
			p.Online = true
			st.Me = &p
			continue
		}
		st.Friends = append(st.Friends, Friend{Profile: p, Status: kind[p.ID], Unread: unread[p.ID]})
	}
	rank := map[string]int{"incoming": 0, "accepted": 1, "outgoing": 2}
	sort.SliceStable(st.Friends, func(i, j int) bool {
		a, b := st.Friends[i], st.Friends[j]
		if rank[a.Status] != rank[b.Status] {
			return rank[a.Status] < rank[b.Status]
		}
		if a.Online != b.Online {
			return a.Online
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	noticeFriends(st)
	return st, nil
}

// AddFriend sends a request to a player who has used Valtic at least once.
func AddFriend(name string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	name = strings.TrimSpace(name)
	var ps []Profile
	if err := rest("GET", "profiles?select=id,name&name=ilike."+url.QueryEscape(name), nil, &ps, ""); err != nil {
		return err
	}
	if len(ps) == 0 {
		return fmt.Errorf("%s hasn't opened Valtic Launcher yet", name)
	}
	other := ps[0].ID
	if other == s.UserID {
		return fmt.Errorf("that's you")
	}
	// If they already asked us, accept instead.
	var back []struct{ A string }
	_ = rest("GET", "friendships?select=a&a=eq."+other+"&b=eq."+s.UserID, nil, &back, "")
	if len(back) > 0 {
		return AcceptFriend(other)
	}
	err = rest("POST", "friendships", map[string]string{"a": s.UserID, "b": other}, nil, "return=minimal")
	if he, ok := err.(*HTTPError); ok && he.Code == 409 {
		return fmt.Errorf("request already sent")
	}
	return err
}

func AcceptFriend(id string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	return rest("PATCH", "friendships?a=eq."+id+"&b=eq."+s.UserID, map[string]string{"status": "accepted"}, nil, "return=minimal")
}

// RemoveFriend removes a friend, cancels or declines a request.
func RemoveFriend(id string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	q := fmt.Sprintf("friendships?or=(and(a.eq.%s,b.eq.%s),and(a.eq.%s,b.eq.%s))", s.UserID, id, id, s.UserID)
	return rest("DELETE", q, nil, nil, "return=minimal")
}

// ---- chat ----

var (
	readMu   sync.Mutex
	lastRead = loadRead() // friend id (or "g:"+group id) -> newest message id seen
)

func unreadCounts(me string) map[string]int {
	out := map[string]int{}
	var ms []Message
	since := time.Now().Add(-7 * 24 * time.Hour).UTC().Format(time.RFC3339)
	if rest("GET", "messages?select=id,sender&recipient=eq."+me+"&created_at=gt."+since+"&order=id.desc&limit=200", nil, &ms, "") != nil {
		return out
	}
	readMu.Lock()
	defer readMu.Unlock()
	for _, m := range ms {
		if m.ID > lastRead[m.Sender] {
			out[m.Sender]++
		}
	}
	return out
}

// GetMessages returns the conversation with a friend (newest 100), oldest first.
func GetMessages(friend string, after int64) ([]Message, error) {
	s, err := fauth()
	if err != nil {
		return nil, err
	}
	q := fmt.Sprintf("messages?select=*&or=(and(sender.eq.%s,recipient.eq.%s),and(sender.eq.%s,recipient.eq.%s))&id=gt.%d&order=id.desc&limit=100",
		s.UserID, friend, friend, s.UserID, after)
	var ms []Message
	if err := rest("GET", q, nil, &ms, ""); err != nil {
		return nil, err
	}
	for i, j := 0, len(ms)-1; i < j; i, j = i+1, j-1 {
		ms[i], ms[j] = ms[j], ms[i]
	}
	if len(ms) > 0 {
		readMu.Lock()
		if id := ms[len(ms)-1].ID; id > lastRead[friend] {
			lastRead[friend] = id
			saveRead()
		}
		readMu.Unlock()
	}
	return ms, nil
}

func SendMessage(friend, body string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return nil
	}
	if len(body) > 1000 {
		body = body[:1000]
	}
	return rest("POST", "messages", map[string]string{"sender": s.UserID, "recipient": friend, "body": body}, nil, "return=minimal")
}

// ---- presence ----

type Presence struct {
	Activity string `json:"activity"`
	Server   string `json:"server"`
	JoinCode string `json:"join_code"`
	Version  string `json:"version"`
}

var (
	presMu sync.Mutex
	pres   Presence
)

func SetPresence(p Presence) {
	presMu.Lock()
	pres = p
	presMu.Unlock()
	go Heartbeat()
	switch {
	case p.Server != "":
		discordState("On " + p.Server)
	case p.Activity != "":
		discordState(p.Activity)
	}
}
func CurrentPresence() Presence {
	presMu.Lock()
	defer presMu.Unlock()
	return pres
}

// Heartbeat marks us online and publishes what we're doing.
func Heartbeat() {
	s, err := fauth()
	if err != nil {
		return
	}
	p := CurrentPresence()
	presMu.Lock()
	room := callRoom
	presMu.Unlock()
	_ = rest("PATCH", "profiles?id=eq."+s.UserID, map[string]string{
		"activity": p.Activity, "server": p.Server, "join_code": p.JoinCode, "version": p.Version, "call_room": room,
		"last_seen": time.Now().UTC().Format(time.RFC3339),
	}, nil, "return=minimal")
}

var (
	reConnect = regexp.MustCompile(`Connecting to ([A-Za-z0-9.\-]+), (\d+)`)
	reE4mc    = regexp.MustCompile(`([a-z0-9\-]+\.[a-z0-9\-]+\.e4mc\.link)`)
)

// WatchGameLine updates presence from Minecraft's log output.
func WatchGameLine(line, version string) {
	p := CurrentPresence()
	changed := false
	switch {
	case reE4mc.MatchString(line):
		p.JoinCode = reE4mc.FindStringSubmatch(line)[1]
		p.Activity = "Hosting a world"
		changed = true
		noteE4mc()
	case strings.Contains(line, "Starting integrated minecraft server"):
		p.Activity, p.Server, p.JoinCode = "Singleplayer", "", ""
		changed = true
	case reConnect.MatchString(line):
		m := reConnect.FindStringSubmatch(line)
		p.Server = m[1]
		if m[2] != "25565" {
			p.Server += ":" + m[2]
		}
		p.Activity, p.JoinCode = "Multiplayer", ""
		changed = true
	case strings.Contains(line, "Stopping singleplayer server") || strings.Contains(line, "Disconnected from server"):
		p.Activity, p.Server, p.JoinCode = "In menus", "", ""
		changed = true
		StopTunnel()
	default:
		watchHostLine(line)
	}
	if changed {
		p.Version = version
		SetPresence(p)
	}
}

// JoinArgs returns the extra game arguments that connect straight to addr.
func JoinArgs(mc, addr string) []string {
	host, port := addr, "25565"
	if i := strings.LastIndex(addr, ":"); i > 0 {
		host, port = addr[:i], addr[i+1:]
	}
	if versionAtLeast(mc, "1.20") {
		return []string{"--quickPlayMultiplayer", host + ":" + port}
	}
	return []string{"--server", host, "--port", port}
}

func versionAtLeast(v, min string) bool {
	a, b := strings.Split(v, "."), strings.Split(min, ".")
	for i := 0; i < 3; i++ {
		x, y := 0, 0
		if i < len(a) {
			x, _ = strconv.Atoi(a[i])
		}
		if i < len(b) {
			y, _ = strconv.Atoi(b[i])
		}
		if x != y {
			return x > y
		}
	}
	return true
}

// ---- groups ----

type Group struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Owner   string    `json:"owner"`
	Members []Profile `json:"members"`
	Unread  int       `json:"unread"`
}

func ListGroups() ([]Group, error) {
	s, err := fauth()
	if err != nil {
		return nil, err
	}
	var gs []struct {
		ID, Name, Owner string
		Members         []struct {
			UserID string `json:"user_id"`
		} `json:"group_members"`
	}
	if err := rest("GET", "groups?select=id,name,owner,group_members(user_id)&order=created_at", nil, &gs, ""); err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	for _, g := range gs {
		for _, m := range g.Members {
			ids[m.UserID] = true
		}
	}
	prof := map[string]Profile{}
	if len(ids) > 0 {
		list := make([]string, 0, len(ids))
		for id := range ids {
			list = append(list, id)
		}
		var ps []Profile
		if err := rest("GET", "profiles?select=*&id=in.("+strings.Join(list, ",")+")", nil, &ps, ""); err == nil {
			for _, p := range ps {
				p := p
				online(&p)
				if p.ID == s.UserID {
					p.Online = true
				}
				prof[p.ID] = p
			}
		}
	}
	out := []Group{}
	for _, g := range gs {
		gr := Group{ID: g.ID, Name: g.Name, Owner: g.Owner, Members: []Profile{}, Unread: groupUnread(g.ID, s.UserID)}
		for _, m := range g.Members {
			if p, ok := prof[m.UserID]; ok {
				gr.Members = append(gr.Members, p)
			}
		}
		out = append(out, gr)
	}
	return out, nil
}

func CreateGroup(name string, members []string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("give the group a name")
	}
	var id string
	err := rest("POST", "rpc/create_group", map[string]any{"gname": name, "members": members}, &id, "")
	return id, err
}

func AddToGroup(gid, uid string) error {
	return rest("POST", "group_members", map[string]string{"group_id": gid, "user_id": uid}, nil, "return=minimal")
}

func LeaveGroup(gid string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	var g []struct{ Owner string }
	_ = rest("GET", "groups?select=owner&id=eq."+gid, nil, &g, "")
	if len(g) > 0 && g[0].Owner == s.UserID {
		return rest("DELETE", "groups?id=eq."+gid, nil, nil, "return=minimal")
	}
	return rest("DELETE", "group_members?group_id=eq."+gid+"&user_id=eq."+s.UserID, nil, nil, "return=minimal")
}

func groupUnread(gid, me string) int {
	var ms []Message
	if rest("GET", "messages?select=id,sender&group_id=eq."+gid+"&order=id.desc&limit=50", nil, &ms, "") != nil {
		return 0
	}
	readMu.Lock()
	defer readMu.Unlock()
	n := 0
	for _, m := range ms {
		if m.Sender != me && m.ID > lastRead["g:"+gid] {
			n++
		}
	}
	return n
}

func GroupMessages(gid string, after int64) ([]Message, error) {
	var ms []Message
	q := fmt.Sprintf("messages?select=*&group_id=eq.%s&id=gt.%d&order=id.desc&limit=100", gid, after)
	if err := rest("GET", q, nil, &ms, ""); err != nil {
		return nil, err
	}
	for i, j := 0, len(ms)-1; i < j; i, j = i+1, j-1 {
		ms[i], ms[j] = ms[j], ms[i]
	}
	if len(ms) > 0 {
		readMu.Lock()
		if id := ms[len(ms)-1].ID; id > lastRead["g:"+gid] {
			lastRead["g:"+gid] = id
			saveRead()
		}
		readMu.Unlock()
	}
	return ms, nil
}

func SendGroupMessage(gid, body string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return nil
	}
	if len(body) > 1000 {
		body = body[:1000]
	}
	return rest("POST", "messages", map[string]string{"sender": s.UserID, "group_id": gid, "body": body}, nil, "return=minimal")
}

// ---- calls (WebRTC signalling) ----

type Signal struct {
	ID      int64  `json:"id"`
	Sender  string `json:"sender"`
	Room    string `json:"room"`
	Kind    string `json:"kind"`
	Payload string `json:"payload"`
}

func SendSignal(to, room, kind, payload string) error {
	s, err := fauth()
	if err != nil {
		return err
	}
	return rest("POST", "call_signals", map[string]string{
		"sender": s.UserID, "recipient": to, "room": room, "kind": kind, "payload": payload,
	}, nil, "return=minimal")
}

// PollSignals returns (and removes) signals sent to us.
func PollSignals() ([]Signal, error) {
	s, err := fauth()
	if err != nil {
		return nil, err
	}
	var out []Signal
	if err := rest("GET", "call_signals?select=id,sender,room,kind,payload&recipient=eq."+s.UserID+"&order=id&limit=50", nil, &out, ""); err != nil {
		return nil, err
	}
	if len(out) > 0 {
		_ = rest("DELETE", fmt.Sprintf("call_signals?recipient=eq.%s&id=lte.%d", s.UserID, out[len(out)-1].ID), nil, nil, "return=minimal")
	}
	return out, nil
}

var callRoom string

func SetCallRoom(room string) {
	presMu.Lock()
	callRoom = room
	presMu.Unlock()
	go Heartbeat()
}

func MyID() string {
	fmu.Lock()
	defer fmu.Unlock()
	if fs == nil {
		return ""
	}
	return fs.UserID
}

// Read markers are saved so opened chats stay read after a restart.
func readPath() string { return filepath.Join(DataDir(), "read.json") }

func loadRead() map[string]int64 {
	m := map[string]int64{}
	if b, err := os.ReadFile(readPath()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

// saveRead is called with readMu held.
func saveRead() {
	b, _ := json.Marshal(lastRead)
	_ = os.MkdirAll(DataDir(), 0o755)
	_ = os.WriteFile(readPath(), b, 0o644)
}
