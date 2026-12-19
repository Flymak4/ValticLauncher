package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// ---- Official Minecraft art (Mojang's own patch-note feed, fetched on the player's PC) ----

type Art2 struct {
	Version string `json:"version"`
	Type    string `json:"type"`
	Title   string `json:"title"`
	Image   string `json:"image"`
	Text    string `json:"text"`
	Date    string `json:"date"`
}

const mojangContent = "https://launchercontent.mojang.com"

func absURL(u string) string {
	if u == "" || strings.HasPrefix(u, "http") {
		return u
	}
	return mojangContent + u
}

// PatchNoteArt returns Mojang's Java patch notes (version, short text, image).
func PatchNoteArt() ([]Art2, error) {
	var feed struct {
		Entries []struct {
			Title     string `json:"title"`
			Type      string `json:"type"`
			Version   string `json:"version"`
			Date      string `json:"date"`
			ShortText string `json:"shortText"`
			Image     struct {
				URL string `json:"url"`
			} `json:"image"`
		} `json:"entries"`
	}
	if err := getJSON(mojangContent+"/v2/javaPatchNotes.json", &feed); err != nil {
		return nil, err
	}
	var out []Art2
	for _, e := range feed.Entries {
		out = append(out, Art2{e.Version, e.Type, e.Title, absURL(e.Image.URL), e.ShortText, e.Date})
	}
	return out, nil
}

// NewsArt returns large official key art from Mojang's launcher news feed (Java entries first).
func NewsArt() ([]Art2, error) {
	var feed struct {
		Entries []struct {
			Title    string   `json:"title"`
			Category string   `json:"category"`
			Date     string   `json:"date"`
			Text     string   `json:"text"`
			NewsType []string `json:"newsType"`
			Play     struct {
				URL string `json:"url"`
			} `json:"playPageImage"`
			Page struct {
				URL string `json:"url"`
			} `json:"newsPageImage"`
		} `json:"entries"`
	}
	if err := getJSON(mojangContent+"/v2/news.json", &feed); err != nil {
		return nil, err
	}
	var java, other []Art2
	for _, e := range feed.Entries {
		img := e.Page.URL
		if img == "" {
			img = e.Play.URL
		}
		if img == "" {
			continue
		}
		a := Art2{Title: e.Title, Image: absURL(img), Text: e.Text, Date: e.Date, Type: "news"}
		isJava := strings.Contains(e.Category, "Java")
		for _, t := range e.NewsType {
			if t == "Java" {
				isJava = true
			}
		}
		if isJava {
			java = append(java, a)
		} else {
			other = append(other, a)
		}
	}
	return append(java, other...), nil
}

// ---- Mods (Modrinth) ----

type ModHit struct {
	ID, Title, Description, Icon string
	Downloads                    int
}

func SearchMods(query, mc string) ([]ModHit, error) {
	facets := `[["project_type:mod"],["categories:fabric"]`
	if mc != "" {
		facets += fmt.Sprintf(`,["versions:%s"]`, mc)
	}
	facets += "]"
	u := "https://api.modrinth.com/v2/search?limit=24&index=downloads&query=" + url.QueryEscape(query) + "&facets=" + url.QueryEscape(facets)
	var r struct {
		Hits []struct {
			ProjectID   string `json:"project_id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			IconURL     string `json:"icon_url"`
			Downloads   int    `json:"downloads"`
		} `json:"hits"`
	}
	if err := getJSON(u, &r); err != nil {
		return nil, err
	}
	var out []ModHit
	for _, h := range r.Hits {
		out = append(out, ModHit{h.ProjectID, h.Title, h.Description, h.IconURL, h.Downloads})
	}
	return out, nil
}

// InstallMod saves the newest Fabric build of a mod into the profile's mods folder.
func InstallMod(projectID, profile string) (string, error) {
	mc := BaseID(profile)
	u := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version?loaders=%s&game_versions=%s",
		projectID, url.QueryEscape(`["fabric"]`), url.QueryEscape(`["`+mc+`"]`))
	var vs []struct {
		Files []struct {
			URL      string                `json:"url"`
			Filename string                `json:"filename"`
			Primary  bool                  `json:"primary"`
			Hashes   struct{ Sha1 string } `json:"hashes"`
		} `json:"files"`
	}
	if err := getJSON(u, &vs); err != nil {
		return "", err
	}
	if len(vs) == 0 || len(vs[0].Files) == 0 {
		return "", fmt.Errorf("no Fabric build of this mod for Minecraft %s", mc)
	}
	f := vs[0].Files[0]
	for _, c := range vs[0].Files {
		if c.Primary {
			f = c
		}
	}
	dst := filepath.Join(GameDir(profile), "mods", filepath.Base(f.Filename))
	return f.Filename, download(f.URL, dst, f.Hashes.Sha1)
}

// ---- Skins and capes ----

func (s *Session) SetSkin(pngPath, variant string) error {
	data, err := os.ReadFile(pngPath)
	if err != nil {
		return err
	}
	if len(data) < 8 || string(data[1:4]) != "PNG" {
		return fmt.Errorf("that file is not a PNG image")
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("variant", variant)
	fw, _ := w.CreateFormFile("file", "skin.png")
	_, _ = io.Copy(fw, bytes.NewReader(data))
	w.Close()
	req, _ := http.NewRequest("POST", "https://api.minecraftservices.com/minecraft/profile/skins", &buf)
	req.Header.Set("Authorization", "Bearer "+s.Token)
	req.Header.Set("Content-Type", w.FormDataContentType())
	res, err := httpc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		b, _ := io.ReadAll(res.Body)
		return &HTTPError{res.StatusCode, string(b)}
	}
	return s.loadProfile()
}

func (s *Session) SetCape(id string) error {
	var err error
	if id == "" {
		err = request("DELETE", "https://api.minecraftservices.com/minecraft/profile/capes/active", nil, s.auth(), nil)
	} else {
		err = request("PUT", "https://api.minecraftservices.com/minecraft/profile/capes/active", map[string]string{"capeId": id}, s.auth(), nil)
	}
	if err != nil {
		return err
	}
	return s.loadProfile()
}

// ---- Settings file ----

func LoadSettings() Settings {
	st := Settings{MemoryMB: 4096}
	if b, err := os.ReadFile(filepath.Join(DataDir(), "settings.json")); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	return st
}

func SaveSettings(st Settings) {
	b, _ := json.Marshal(st)
	_ = os.WriteFile(filepath.Join(DataDir(), "settings.json"), b, 0o644)
}
