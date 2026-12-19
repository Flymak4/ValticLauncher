package core

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// SavedSkin is a skin kept in the launcher's wardrobe.
type SavedSkin struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Variant string `json:"variant"` // classic or slim
	Data    string `json:"data,omitempty"`
	Active  bool   `json:"active"`
}

var skinMu sync.Mutex

func skinsDir() string { return filepath.Join(DataDir(), "skins") }

func readSkinIndex() []SavedSkin {
	var out []SavedSkin
	if b, err := os.ReadFile(filepath.Join(skinsDir(), "index.json")); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

func writeSkinIndex(list []SavedSkin) error {
	_ = os.MkdirAll(skinsDir(), 0o755)
	for i := range list {
		list[i].Data = ""
	}
	b, _ := json.MarshalIndent(list, "", "  ")
	return os.WriteFile(filepath.Join(skinsDir(), "index.json"), b, 0o644)
}

const pngPrefix = "data:image/png;base64,"

// decodeSkin checks a data URL is a valid 64x64 or 64x32 PNG skin.
func decodeSkin(dataURL string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, pngPrefix))
	if err != nil {
		return nil, fmt.Errorf("that skin file is damaged")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("skins must be PNG images")
	}
	if cfg.Width != 64 || (cfg.Height != 64 && cfg.Height != 32) {
		return nil, fmt.Errorf("skins must be 64×64 or 64×32 pixels (this one is %d×%d)", cfg.Width, cfg.Height)
	}
	return raw, nil
}

func ListSkins() []SavedSkin {
	skinMu.Lock()
	defer skinMu.Unlock()
	list := readSkinIndex()
	for i := range list {
		if b, err := os.ReadFile(filepath.Join(skinsDir(), list[i].ID+".png")); err == nil {
			list[i].Data = pngPrefix + base64.StdEncoding.EncodeToString(b)
		}
	}
	return list
}

// ReadSkinFile loads a PNG from disk as a data URL (for "Add skin" / "Replace texture").
func ReadSkinFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	d := pngPrefix + base64.StdEncoding.EncodeToString(b)
	if _, err := decodeSkin(d); err != nil {
		return "", err
	}
	return d, nil
}

// SaveSkin adds or updates a wardrobe skin. An empty id creates a new one.
func SaveSkin(id, name, variant, dataURL string) (*SavedSkin, error) {
	raw, err := decodeSkin(dataURL)
	if err != nil {
		return nil, err
	}
	if variant != "slim" {
		variant = "classic"
	}
	skinMu.Lock()
	defer skinMu.Unlock()
	list := readSkinIndex()
	if id == "" {
		id = fmt.Sprintf("s%x", time.Now().UnixNano())
		if name == "" {
			name = fmt.Sprintf("Skin %d", len(list)+1)
		}
		list = append(list, SavedSkin{ID: id, Name: name, Variant: variant})
	}
	for i := range list {
		if list[i].ID == id {
			list[i].Variant = variant
			if name != "" {
				list[i].Name = name
			}
		}
	}
	_ = os.MkdirAll(skinsDir(), 0o755)
	if err := os.WriteFile(filepath.Join(skinsDir(), id+".png"), raw, 0o644); err != nil {
		return nil, err
	}
	if err := writeSkinIndex(list); err != nil {
		return nil, err
	}
	return &SavedSkin{ID: id, Name: name, Variant: variant, Data: dataURL}, nil
}

func DeleteSkin(id string) error {
	skinMu.Lock()
	defer skinMu.Unlock()
	list := readSkinIndex()
	out := list[:0]
	for _, s := range list {
		if s.ID != id {
			out = append(out, s)
		}
	}
	os.Remove(filepath.Join(skinsDir(), id+".png"))
	return writeSkinIndex(out)
}

func markActive(id string) {
	skinMu.Lock()
	defer skinMu.Unlock()
	list := readSkinIndex()
	for i := range list {
		list[i].Active = list[i].ID == id
	}
	_ = writeSkinIndex(list)
}

// ImportCurrentSkin copies the account's current Mojang skin into an empty wardrobe.
func ImportCurrentSkin(s *Session) {
	if s == nil || s.Skin == "" || len(readSkinIndex()) > 0 {
		return
	}
	res, err := httpc.Get(s.Skin)
	if err != nil {
		return
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	v := strings.ToLower(s.Variant)
	if sk, err := SaveSkin("", "Current skin", v, pngPrefix+base64.StdEncoding.EncodeToString(b)); err == nil {
		markActive(sk.ID)
	}
}

// ApplySkin uploads a skin to the Minecraft profile and sets the cape ("" = no cape).
func (s *Session) ApplySkin(skinID, dataURL, variant, capeID string) error {
	raw, err := decodeSkin(dataURL)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("variant", variant)
	fw, _ := w.CreateFormFile("file", "skin.png")
	_, _ = fw.Write(raw)
	w.Close()
	req, _ := http.NewRequest("POST", "https://api.minecraftservices.com/minecraft/profile/skins", &buf)
	req.Header.Set("Authorization", "Bearer "+s.Token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, err := httpc.Do(req)
	if err != nil {
		return err
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode >= 400 {
		return &HTTPError{res.StatusCode, string(b)}
	}
	if err := s.SetCape(capeID); err != nil {
		return err
	}
	if skinID != "" {
		markActive(skinID)
	}
	return nil
}
