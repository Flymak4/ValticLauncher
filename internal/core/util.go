// Package core holds all launcher logic. It has no UI dependencies.
package core

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var httpc = &http.Client{Timeout: 90 * time.Second}

// Emit is how the core reports progress to whatever UI is attached.
type Emit func(event string, data any)

func (e Emit) send(event string, data any) {
	if e != nil {
		e(event, data)
	}
}

// DataDir is where everything the launcher stores lives.
func DataDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	p := filepath.Join(d, "ValticLauncher")
	_ = os.MkdirAll(p, 0o755)
	return p
}

func request(method, url string, body any, hdr map[string]string, out any) error {
	var rd io.Reader
	if b, ok := body.(string); ok {
		rd = bytes.NewBufferString(b)
	} else if body != nil {
		j, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(j)
	}
	req, err := http.NewRequest(method, url, rd)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "ValticLauncher/1.0")
	if _, ok := body.(string); !ok && body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	res, err := httpc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		return &HTTPError{res.StatusCode, string(data)}
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

// HTTPError keeps the status code so callers can react to e.g. 400 while polling.
type HTTPError struct {
	Code int
	Body string
}

func (e *HTTPError) Error() string { return fmt.Sprintf("HTTP %d: %.200s", e.Code, e.Body) }

func getJSON(url string, out any) error { return request("GET", url, nil, nil, out) }

func sha1File(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha1.New()
	_, _ = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}

// download fetches url to dst unless dst already exists with the right hash.
func download(url, dst, sha string) error {
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 && (sha == "" || sha1File(dst) == sha) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	var last error
	for try := 0; try < 3; try++ {
		last = func() error {
			res, err := httpc.Get(url)
			if err != nil {
				return err
			}
			defer res.Body.Close()
			if res.StatusCode != 200 {
				return fmt.Errorf("download %s: HTTP %d", url, res.StatusCode)
			}
			tmp := dst + ".part"
			f, err := os.Create(tmp)
			if err != nil {
				return err
			}
			h := sha1.New()
			if _, err := io.Copy(io.MultiWriter(f, h), res.Body); err != nil {
				f.Close()
				return err
			}
			f.Close()
			if sha != "" && hex.EncodeToString(h.Sum(nil)) != sha {
				_ = os.Remove(tmp)
				return fmt.Errorf("download %s: checksum mismatch", url)
			}
			return os.Rename(tmp, dst)
		}()
		if last == nil {
			return nil
		}
		time.Sleep(time.Duration(try+1) * 500 * time.Millisecond)
	}
	return last
}

// pool runs jobs on n workers, stopping at the first error or when ctx ends.
func pool(ctx context.Context, n int, total int, job func(i int) error, tick func(done int)) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	next, done := 0, 0
	for w := 0; w < n; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				mu.Lock()
				if first != nil || ctx.Err() != nil || next >= total {
					mu.Unlock()
					return
				}
				i := next
				next++
				mu.Unlock()
				err := job(i)
				mu.Lock()
				if err != nil && first == nil {
					first = err
				}
				done++
				d := done
				mu.Unlock()
				if tick != nil {
					tick(d)
				}
			}
		}()
	}
	wg.Wait()
	if first == nil {
		first = ctx.Err()
	}
	return first
}
