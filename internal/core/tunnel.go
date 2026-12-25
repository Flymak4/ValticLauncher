package core

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"
	"sync"
	"time"
)

// Host world tunnel. When a singleplayer world is opened (Host world, or the vanilla
// Open to LAN button), friends need an address that reaches it from the internet.
// e4mc gives one where it exists for the game version; otherwise (or if e4mc stays
// quiet) the launcher opens a bore tunnel itself (github.com/ekzhang/bore protocol),
// which works on every Minecraft version and loader, vanilla included.

const (
	boreHost = "bore.pub"
	borePort = 7835
)

var (
	tunMu     sync.Mutex
	tunStop   chan struct{}
	tunLocal  int    // the LAN port the world is open on
	tunAddr   string // public address once the tunnel is up
	tunErr    string // why there's no address, if it failed
	tunE4mc   time.Time
	reLanPort = regexp.MustCompile(`(?:Local game hosted on port|Started serving on) (\d{2,5})`)
)

// HostStatus is what the in-game Host world screen shows.
func HostStatus() (addr, errMsg string) {
	tunMu.Lock()
	defer tunMu.Unlock()
	return tunAddr, tunErr
}

// noteE4mc records that e4mc handed out an address, so the launcher's own tunnel isn't needed.
func noteE4mc() {
	tunMu.Lock()
	tunE4mc = time.Now()
	tunMu.Unlock()
	StopTunnel()
}

// HostOpened is called when the world is open on a local port. It waits briefly for
// e4mc, then starts the launcher's tunnel if no address came.
func HostOpened(port int) {
	if port <= 0 || port > 65535 {
		return
	}
	tunMu.Lock()
	if tunStop != nil && tunLocal == port {
		tunMu.Unlock()
		return
	}
	tunLocal, tunErr = port, ""
	opened := time.Now()
	tunMu.Unlock()
	go func() {
		// give e4mc a moment to report its address
		for i := 0; i < 24; i++ {
			time.Sleep(500 * time.Millisecond)
			tunMu.Lock()
			got := tunE4mc.After(opened.Add(-2 * time.Second))
			tunMu.Unlock()
			if got || CurrentPresence().JoinCode != "" {
				return
			}
		}
		startTunnel(port)
	}()
}

// StopTunnel closes the tunnel (the world was closed or the game quit).
func StopTunnel() {
	tunMu.Lock()
	if tunStop != nil {
		close(tunStop)
		tunStop = nil
	}
	tunAddr, tunLocal = "", 0
	tunMu.Unlock()
}

func setHostAddr(addr string) {
	p := CurrentPresence()
	p.JoinCode = addr
	if addr != "" {
		p.Activity = "Hosting a world"
	}
	SetPresence(p)
}

func boreSend(c net.Conn, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = c.Write(append(b, 0))
	return err
}

func boreRecv(r *bufio.Reader) (map[string]json.RawMessage, string, error) {
	b, err := r.ReadBytes(0)
	if err != nil {
		return nil, "", err
	}
	b = b[:len(b)-1]
	var s string // unit variants come as a bare string, e.g. "Heartbeat"
	if json.Unmarshal(b, &s) == nil {
		return nil, s, nil
	}
	m := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, "", err
	}
	return m, "", nil
}

func startTunnel(local int) {
	stop := make(chan struct{})
	tunMu.Lock()
	if tunStop != nil {
		close(tunStop)
	}
	tunStop = stop
	tunMu.Unlock()
	go func() {
		for attempt := 0; ; attempt++ {
			err := runTunnel(local, stop)
			select {
			case <-stop:
				return
			default:
			}
			msg := "Couldn't get an address"
			if err != nil {
				msg += ": " + err.Error()
			}
			tunMu.Lock()
			tunAddr, tunErr = "", msg
			tunMu.Unlock()
			setHostAddr("")
			fmt.Println("[Valtic] host tunnel:", msg)
			wait := time.Duration(min(30, 3+attempt*3)) * time.Second
			select {
			case <-stop:
				return
			case <-time.After(wait):
			}
		}
	}()
}

func runTunnel(local int, stop chan struct{}) error {
	ctl, err := net.DialTimeout("tcp", net.JoinHostPort(boreHost, strconv.Itoa(borePort)), 8*time.Second)
	if err != nil {
		return fmt.Errorf("relay unreachable")
	}
	defer ctl.Close()
	go func() { <-stop; ctl.Close() }()
	r := bufio.NewReaderSize(ctl, 512)
	if err := boreSend(ctl, map[string]int{"Hello": 0}); err != nil {
		return err
	}
	_ = ctl.SetReadDeadline(time.Now().Add(8 * time.Second))
	m, _, err := boreRecv(r)
	if err != nil {
		return fmt.Errorf("relay didn't answer")
	}
	if e, ok := m["Error"]; ok {
		var s string
		_ = json.Unmarshal(e, &s)
		return fmt.Errorf("%s", s)
	}
	if _, ok := m["Challenge"]; ok {
		return fmt.Errorf("relay wants a password")
	}
	var port int
	if h, ok := m["Hello"]; !ok || json.Unmarshal(h, &port) != nil || port == 0 {
		return fmt.Errorf("relay gave no port")
	}
	addr := fmt.Sprintf("%s:%d", boreHost, port)
	tunMu.Lock()
	tunAddr, tunErr = addr, ""
	tunMu.Unlock()
	setHostAddr(addr)
	fmt.Println("[Valtic] host tunnel open at", addr, "-> localhost:", local)
	for {
		// the relay sends a heartbeat every ~500ms; a long silence means the link died
		_ = ctl.SetReadDeadline(time.Now().Add(20 * time.Second))
		m, s, err := boreRecv(r)
		if err != nil {
			return fmt.Errorf("lost the relay")
		}
		if s == "Heartbeat" {
			continue
		}
		if e, ok := m["Error"]; ok {
			var es string
			_ = json.Unmarshal(e, &es)
			return fmt.Errorf("%s", es)
		}
		if c, ok := m["Connection"]; ok {
			var id string
			if json.Unmarshal(c, &id) == nil {
				go boreAccept(id, local)
			}
		}
	}
}

// boreAccept opens a second connection for one joining player and pipes it to the world.
func boreAccept(id string, local int) {
	rc, err := net.DialTimeout("tcp", net.JoinHostPort(boreHost, strconv.Itoa(borePort)), 8*time.Second)
	if err != nil {
		return
	}
	if boreSend(rc, map[string]string{"Accept": id}) != nil {
		rc.Close()
		return
	}
	lc, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(local)), 5*time.Second)
	if err != nil {
		rc.Close()
		return
	}
	go func() { _, _ = io.Copy(lc, rc); lc.Close(); rc.Close() }()
	_, _ = io.Copy(rc, lc)
	lc.Close()
	rc.Close()
}

// watchHostLine picks the LAN port out of the game log (Host world or Open to LAN).
func watchHostLine(line string) {
	if m := reLanPort.FindStringSubmatch(line); m != nil {
		p, _ := strconv.Atoi(m[1])
		HostOpened(p)
	}
}
