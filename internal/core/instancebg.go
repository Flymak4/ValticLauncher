package core

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/jpeg"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Player-chosen backgrounds for custom instances. The picture is a JPEG in the backgrounds
// folder, and Instance.Banner holds the address the UI loads it from (instance-bg/<file>).
const instanceBgPrefix = "instance-bg/"

func instanceBgDir() string { return filepath.Join(DataDir(), "backgrounds") }

func removeInstanceBgFile(banner string) {
	if name, ok := strings.CutPrefix(banner, instanceBgPrefix); ok && name == filepath.Base(name) {
		_ = os.Remove(filepath.Join(instanceBgDir(), name))
	}
}

// SetInstanceBackground saves a JPEG data URL as the instance's background; "" goes back to the version's art.
func SetInstanceBackground(id, dataURL string) error {
	var pic []byte
	if dataURL != "" {
		b64, ok := strings.CutPrefix(dataURL, "data:image/jpeg;base64,")
		if !ok {
			return fmt.Errorf("that picture can't be read")
		}
		var err error
		if pic, err = base64.StdEncoding.DecodeString(b64); err != nil {
			return fmt.Errorf("that picture can't be read")
		}
		if _, err = jpeg.DecodeConfig(bytes.NewReader(pic)); err != nil {
			return fmt.Errorf("that picture can't be read")
		}
	}
	instMu.Lock()
	defer instMu.Unlock()
	list := readInstances()
	for i := range list {
		if list[i].ID != id {
			continue
		}
		if list[i].Official {
			return fmt.Errorf("the Valtic SMP pack keeps its own background")
		}
		old := list[i].Banner
		list[i].Banner = ""
		if pic != nil {
			if err := os.MkdirAll(instanceBgDir(), 0o755); err != nil {
				return err
			}
			// a new name each time, so the UI never shows the old picture from its cache
			name := fmt.Sprintf("%s-%x.jpg", id, time.Now().UnixNano())
			if err := os.WriteFile(filepath.Join(instanceBgDir(), name), pic, 0o644); err != nil {
				return err
			}
			list[i].Banner = instanceBgPrefix + name
		}
		if err := writeInstances(list); err != nil {
			removeInstanceBgFile(list[i].Banner)
			return err
		}
		removeInstanceBgFile(old)
		return nil
	}
	return fmt.Errorf("instance not found")
}

// InstanceBgHandler serves the saved backgrounds to the UI (it runs for files not built into the app).
func InstanceBgHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ok := strings.CutPrefix(r.URL.Path, "/"+instanceBgPrefix)
		if !ok || name == "" || strings.ContainsAny(name, `/\:`) || !strings.HasSuffix(name, ".jpg") {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile(filepath.Join(instanceBgDir(), name))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(b)
	})
}
