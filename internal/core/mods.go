package core

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// modLoaders lists which Modrinth loaders work in an instance (Quilt also runs Fabric mods).
func modLoaders(loader string) []string {
	if loader == "quilt" {
		return []string{"quilt", "fabric"}
	}
	return []string{loader}
}

// SearchModsFor returns only mods that have a build for this Minecraft version and loader.
func SearchModsFor(query, mc, loader string) ([]ModHit, error) {
	if loader == "vanilla" || loader == "" {
		return nil, fmt.Errorf("vanilla instances can't use mods")
	}
	var cats []string
	for _, l := range modLoaders(loader) {
		cats = append(cats, fmt.Sprintf("%q", "categories:"+l))
	}
	facets := fmt.Sprintf(`[["project_type:mod"],[%s],["versions:%s"]]`, strings.Join(cats, ","), mc)
	u := "https://api.modrinth.com/v2/search?limit=30&index=relevance&query=" + url.QueryEscape(query) + "&facets=" + url.QueryEscape(facets)
	if query == "" {
		u = strings.Replace(u, "index=relevance", "index=downloads", 1)
	}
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
	out := []ModHit{}
	for _, h := range r.Hits {
		out = append(out, ModHit{h.ProjectID, h.Title, h.Description, h.IconURL, h.Downloads})
	}
	return out, nil
}

type modVersion struct {
	Files []struct {
		URL      string                `json:"url"`
		Filename string                `json:"filename"`
		Primary  bool                  `json:"primary"`
		Hashes   struct{ Sha1 string } `json:"hashes"`
	} `json:"files"`
	Deps []struct {
		ProjectID string `json:"project_id"`
		Type      string `json:"dependency_type"`
	} `json:"dependencies"`
}

// InstallModTo downloads the newest compatible build of a mod (and its required
// dependencies) straight into the instance's mods folder. Returns the file names added.
func InstallModTo(projectID, instanceID string) ([]string, error) {
	in, err := GetInstance(instanceID)
	if err != nil {
		return nil, err
	}
	if in.Loader == "vanilla" {
		return nil, fmt.Errorf("vanilla instances can't use mods")
	}
	dir := filepath.Join(InstanceDir(in.ID), "mods")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var added []string
	var get func(pid string, top bool) error
	get = func(pid string, top bool) error {
		if seen[pid] {
			return nil
		}
		seen[pid] = true
		lj, _ := json.Marshal(modLoaders(in.Loader))
		u := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version?loaders=%s&game_versions=%s",
			pid, url.QueryEscape(string(lj)), url.QueryEscape(`["`+in.MC+`"]`))
		var vs []modVersion
		if err := getJSON(u, &vs); err != nil {
			return err
		}
		if len(vs) == 0 || len(vs[0].Files) == 0 {
			if top {
				return fmt.Errorf("this mod has no %s build for Minecraft %s", loaderName(in.Loader), in.MC)
			}
			return nil
		}
		f := vs[0].Files[0]
		for _, c := range vs[0].Files {
			if c.Primary {
				f = c
			}
		}
		if err := download(f.URL, filepath.Join(dir, filepath.Base(f.Filename)), f.Hashes.Sha1); err != nil {
			return err
		}
		added = append(added, f.Filename)
		recordMod(in.ID, pid, f.Filename)
		for _, d := range vs[0].Deps {
			if d.Type == "required" && d.ProjectID != "" {
				if err := get(d.ProjectID, false); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return added, get(projectID, true)
}

func modIndexPath(instanceID string) string {
	return filepath.Join(InstanceDir(instanceID), "mods.json")
}

// recordMod remembers which Modrinth project a downloaded jar came from.
func recordMod(instanceID, projectID, file string) {
	idx := map[string]string{}
	if b, err := os.ReadFile(modIndexPath(instanceID)); err == nil {
		_ = json.Unmarshal(b, &idx)
	}
	idx[projectID] = file
	b, _ := json.Marshal(idx)
	_ = os.WriteFile(modIndexPath(instanceID), b, 0o644)
}

// InstalledMods returns the Modrinth project IDs whose jar is still in the mods folder.
func InstalledMods(instanceID string) []string {
	idx := map[string]string{}
	if b, err := os.ReadFile(modIndexPath(instanceID)); err == nil {
		_ = json.Unmarshal(b, &idx)
	}
	out := []string{}
	for pid, file := range idx {
		if _, err := os.Stat(filepath.Join(InstanceDir(instanceID), "mods", file)); err == nil {
			out = append(out, pid)
		}
	}
	return out
}

// EnsureMods quietly installs helper mods (e4mc for world sharing, plus any
// required dependencies) into a mods folder if a compatible build exists.
// Already-present jars are left alone. Errors are ignored: the game still launches.
func EnsureMods(dir, mc, loader string, slugs ...string) {
	if loader == "" || loader == "vanilla" {
		return
	}
	_ = os.MkdirAll(dir, 0o755)
	idxPath := filepath.Join(dir, ".valtic-auto.json")
	idx := map[string]string{}
	if b, err := os.ReadFile(idxPath); err == nil {
		_ = json.Unmarshal(b, &idx)
	}
	user := map[string]string{} // mods the player installed themselves
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(dir), "mods.json")); err == nil {
		_ = json.Unmarshal(b, &user)
	}
	for k, v := range readIndex(dir) { // added from Browse
		user[k] = v
	}
	lj, _ := json.Marshal(modLoaders(loader))
	seen := map[string]bool{}
	var get func(pid string)
	get = func(pid string) {
		if seen[pid] {
			return
		}
		seen[pid] = true
		if f, ok := user[pid]; ok {
			if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
				return
			}
		}
		if f, ok := idx[pid]; ok {
			if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
				return
			}
		}
		u := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version?loaders=%s&game_versions=%s",
			pid, url.QueryEscape(string(lj)), url.QueryEscape(`["`+mc+`"]`))
		var vs []modVersion
		if getJSON(u, &vs) != nil || len(vs) == 0 || len(vs[0].Files) == 0 {
			return
		}
		f := vs[0].Files[0]
		for _, c := range vs[0].Files {
			if c.Primary {
				f = c
			}
		}
		name := filepath.Base(f.Filename)
		if download(f.URL, filepath.Join(dir, name), f.Hashes.Sha1) != nil {
			return
		}
		idx[pid] = name
		for _, d := range vs[0].Deps {
			if d.Type == "required" && d.ProjectID != "" {
				get(d.ProjectID)
			}
		}
	}
	for _, s := range slugs {
		get(s)
	}
	b, _ := json.Marshal(idx)
	_ = os.WriteFile(idxPath, b, 0o644)
}
