package core

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"time"
)

// DiscordAppID is the Discord application "Valtic Launcher": its name is what Discord shows after "Playing".
const DiscordAppID = ""

const discordLogo = "https://raw.githubusercontent.com/Flymak4/ValticLauncher/valtic-go/assets/discord-logo.png"

// Discord Rich Presence over Discord's local pipe. Everything here is best-effort:
// if Discord isn't running, nothing happens and it tries again later.
var dcs struct {
	sync.Mutex
	conn    io.ReadWriteCloser
	details string
	state   string
	start   int64
	sent    string
	once    sync.Once
}

// DiscordLauncher shows "Playing Valtic Launcher · In the launcher".
func DiscordLauncher() { discordSet("In the launcher", "", time.Now()) }

// DiscordGame shows the Minecraft version being played, with a timer from now.
func DiscordGame(version string) { discordSet("Playing Minecraft "+version, "In menus", time.Now()) }

// discordState updates the second line (server, singleplayer, menus) and keeps the timer.
func discordState(state string) {
	dcs.Lock()
	d, st := dcs.details, dcs.start
	dcs.Unlock()
	if d == "" || d == "In the launcher" {
		return
	}
	discordSet(d, state, time.Unix(st, 0))
}

func discordSet(details, state string, start time.Time) {
	if DiscordAppID == "" || runtime.GOOS != "windows" {
		return
	}
	dcs.Lock()
	dcs.details, dcs.state, dcs.start = details, state, start.Unix()
	dcs.Unlock()
	dcs.once.Do(func() { go discordLoop() })
	go discordPush()
}

func discordLoop() {
	for {
		time.Sleep(20 * time.Second)
		discordPush()
	}
}

func discordFrame(w io.Writer, op uint32, v any) error {
	b, _ := json.Marshal(v)
	h := make([]byte, 8)
	binary.LittleEndian.PutUint32(h[0:], op)
	binary.LittleEndian.PutUint32(h[4:], uint32(len(b)))
	_, err := w.Write(append(h, b...))
	return err
}

func discordConnect() io.ReadWriteCloser {
	for i := 0; i < 10; i++ {
		f, err := os.OpenFile(fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i), os.O_RDWR, 0)
		if err != nil {
			continue
		}
		if discordFrame(f, 0, map[string]any{"v": 1, "client_id": DiscordAppID}) != nil {
			f.Close()
			continue
		}
		// drain everything Discord sends so the pipe never fills up
		go func(r io.Reader) {
			h := make([]byte, 8)
			for {
				if _, err := io.ReadFull(r, h); err != nil {
					return
				}
				if _, err := io.CopyN(io.Discard, r, int64(binary.LittleEndian.Uint32(h[4:]))); err != nil {
					return
				}
			}
		}(f)
		return f
	}
	return nil
}

func discordPush() {
	dcs.Lock()
	defer dcs.Unlock()
	act := map[string]any{
		"details":    dcs.details,
		"timestamps": map[string]any{"start": dcs.start},
		"assets":     map[string]any{"large_image": discordLogo, "large_text": "Valtic Launcher"},
	}
	if dcs.state != "" {
		act["state"] = dcs.state
	}
	key, _ := json.Marshal(act)
	if dcs.conn != nil && string(key) == dcs.sent {
		return
	}
	if dcs.conn == nil {
		dcs.conn = discordConnect()
		dcs.sent = ""
		if dcs.conn == nil {
			return
		}
	}
	err := discordFrame(dcs.conn, 1, map[string]any{
		"cmd":   "SET_ACTIVITY",
		"args":  map[string]any{"pid": os.Getpid(), "activity": act},
		"nonce": fmt.Sprint(time.Now().UnixNano()),
	})
	if err != nil {
		dcs.conn.Close()
		dcs.conn = nil
		return
	}
	dcs.sent = string(key)
}
