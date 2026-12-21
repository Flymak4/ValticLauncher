package core

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Browse: mods, shader packs, resource packs and data packs from Modrinth, for an instance
// ("i:<id>") or a default version ("v:<mc>").

type Target struct {
	Dir    string `json:"dir"`
	MC     string `json:"mc"`
	Loader string `json:"loader"` // loader mods should be built for
	Name   string `json:"name"`
}

// ResolveTarget turns "i:<id>" or "v:<mc>" into a game folder. A default version
// always takes Fabric mods (it launches with Fabric when it has any).
func ResolveTarget(t string) (*Target, error) {
	switch {
	case strings.HasPrefix(t, "i:"):
		in, err := GetInstance(t[2:])
		if err != nil {
			return nil, err
		}
		return &Target{Dir: InstanceDir(in.ID), MC: in.MC, Loader: in.Loader, Name: in.Name}, nil
	case strings.HasPrefix(t, "v:"):
		mc := t[2:]
		return &Target{Dir: GameDir(mc), MC: mc, Loader: "fabric", Name: "Minecraft " + mc}, nil
	}
	return nil, fmt.Errorf("pick where to add it first")
}

func kindDir(kind string) string {
	switch kind {
	case "shader":
		return "shaderpacks"
	case "datapack":
		return "datapacks"
	case "resourcepack":
		return "resourcepacks"
	}
	return "mods"
}

// SearchContent finds compatible projects of one kind.
func SearchContent(query, kind, target string) ([]ModHit, error) {
	t, err := ResolveTarget(target)
	if err != nil {
		return nil, err
	}
	var facets string
	switch kind {
	case "shader":
		facets = fmt.Sprintf(`[["project_type:shader"],["versions:%s"]]`, t.MC)
	case "datapack":
		facets = fmt.Sprintf(`[["project_type:datapack"],["versions:%s"]]`, t.MC)
	case "resourcepack":
		facets = fmt.Sprintf(`[["project_type:resourcepack"],["versions:%s"]]`, t.MC)
	default:
		if t.Loader == "vanilla" {
			return nil, fmt.Errorf("vanilla instances can't use mods. Pick a Fabric, Quilt, Forge or NeoForge one, or a default version")
		}
		var cats []string
		for _, l := range modLoaders(t.Loader) {
			cats = append(cats, fmt.Sprintf("%q", "categories:"+l))
		}
		facets = fmt.Sprintf(`[["project_type:mod"],[%s],["versions:%s"]]`, strings.Join(cats, ","), t.MC)
	}
	idx := "relevance"
	if query == "" {
		idx = "downloads"
	}
	u := "https://api.modrinth.com/v2/search?limit=30&index=" + idx + "&query=" + url.QueryEscape(query) + "&facets=" + url.QueryEscape(facets)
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
	if kind == "datapack" && len(r.Hits) == 0 {
		alt := fmt.Sprintf(`[["categories:datapack"],["versions:%s"]]`, t.MC)
		_ = getJSON(strings.Replace(u, url.QueryEscape(facets), url.QueryEscape(alt), 1), &r)
	}
	out := []ModHit{}
	for _, h := range r.Hits {
		out = append(out, ModHit{h.ProjectID, h.Title, h.Description, h.IconURL, h.Downloads})
	}
	return out, nil
}

// ListWorlds returns the save folders of a target (data packs go into a world).
func ListWorlds(target string) []string {
	t, err := ResolveTarget(target)
	if err != nil {
		return []string{}
	}
	ents, _ := os.ReadDir(filepath.Join(t.Dir, "saves"))
	out := []string{}
	for _, e := range ents {
		if e.IsDir() {
			if _, err := os.Stat(filepath.Join(t.Dir, "saves", e.Name(), "level.dat")); err == nil {
				out = append(out, e.Name())
			}
		}
	}
	sort.Strings(out)
	return out
}

func contentFolder(t *Target, kind, world string) (string, error) {
	if kind == "datapack" {
		if world == "" || strings.ContainsAny(world, `/\`) || world == ".." {
			return "", fmt.Errorf("pick a world for the data pack")
		}
		return filepath.Join(t.Dir, "saves", world, "datapacks"), nil
	}
	return filepath.Join(t.Dir, kindDir(kind)), nil
}

func indexPath(dir string) string { return filepath.Join(dir, ".valtic-index.json") }

func readIndex(dir string) map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(indexPath(dir)); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func writeIndex(dir string, m map[string]string) {
	b, _ := json.Marshal(m)
	_ = os.WriteFile(indexPath(dir), b, 0o644)
}

// InstalledContent lists Modrinth project IDs already in that folder.
func InstalledContent(kind, target, world string) []string {
	t, err := ResolveTarget(target)
	if err != nil {
		return []string{}
	}
	dir, err := contentFolder(t, kind, world)
	if err != nil {
		return []string{}
	}
	out := []string{}
	idx := readIndex(dir)
	if kind == "mod" && strings.HasPrefix(target, "i:") {
		for _, id := range InstalledMods(target[2:]) {
			idx[id] = ""
		}
	}
	for id, f := range idx {
		if f == "" {
			out = append(out, id)
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			out = append(out, id)
		}
	}
	return out
}

// shaderLoaderMods is what a game needs to run shader packs.
func shaderLoaderMods(loader string) ([]string, error) {
	switch loader {
	case "fabric", "quilt", "neoforge":
		return []string{"iris"}, nil
	case "forge":
		return []string{"oculus"}, nil
	}
	return nil, fmt.Errorf("shaders need a modded game: pick a Fabric, Quilt, NeoForge or Forge instance, or a default version")
}

// InstallContent downloads the newest compatible build into the target. Shader
// packs also bring the shader mod (Iris or Oculus) and its requirements.
func InstallContent(projectID, kind, target, world string) ([]string, error) {
	t, err := ResolveTarget(target)
	if err != nil {
		return nil, err
	}
	if kind == "mod" && t.Loader == "vanilla" {
		return nil, fmt.Errorf("vanilla instances can't use mods")
	}
	added := []string{}
	if kind == "shader" {
		need, err := shaderLoaderMods(t.Loader)
		if err != nil {
			return nil, err
		}
		EnsureMods(filepath.Join(t.Dir, "mods"), t.MC, t.Loader, need...)
	}
	dir, err := contentFolder(t, kind, world)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var loaders []string
	switch kind {
	case "shader":
		loaders = []string{"iris", "optifine"}
	case "datapack":
		loaders = []string{"datapack"}
	case "resourcepack":
		loaders = []string{"minecraft"}
	default:
		loaders = modLoaders(t.Loader)
	}
	idx := readIndex(dir)
	seen := map[string]bool{}
	var get func(pid string, top bool) error
	get = func(pid string, top bool) error {
		if seen[pid] {
			return nil
		}
		seen[pid] = true
		if f, ok := idx[pid]; ok && f != "" {
			if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
				return nil
			}
		}
		lj, _ := json.Marshal(loaders)
		u := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version?loaders=%s&game_versions=%s",
			pid, url.QueryEscape(string(lj)), url.QueryEscape(`["`+t.MC+`"]`))
		var vs []modVersion
		if err := getJSON(u, &vs); err != nil {
			return err
		}
		if len(vs) == 0 && (kind == "shader" || kind == "resourcepack") {
			// many shader packs don't list every game version: take the newest
			u = fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version?loaders=%s", pid, url.QueryEscape(string(lj)))
			_ = getJSON(u, &vs)
		}
		if len(vs) == 0 || len(vs[0].Files) == 0 {
			if top {
				return fmt.Errorf("no build of this for Minecraft %s", t.MC)
			}
			return nil
		}
		f := vs[0].Files[0]
		for _, c := range vs[0].Files {
			if c.Primary {
				f = c
			}
		}
		name := filepath.Base(f.Filename)
		if err := download(f.URL, filepath.Join(dir, name), f.Hashes.Sha1); err != nil {
			return err
		}
		idx[pid] = name
		added = append(added, name)
		if kind == "mod" {
			for _, d := range vs[0].Deps {
				if d.Type == "required" && d.ProjectID != "" {
					if err := get(d.ProjectID, false); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	err = get(projectID, true)
	writeIndex(dir, idx)
	if strings.HasPrefix(target, "i:") && kind == "mod" {
		for pid, f := range idx {
			recordMod(target[2:], pid, f)
		}
	}
	return added, err
}

// ContentFile is one file in a mods / resource packs / shaders / data packs folder.
type ContentFile struct {
	File  string `json:"file"`
	Name  string `json:"name"`
	Boost bool   `json:"boost"` // added by Valtic Boost (comes back while Boost is on)
}

// ListContentFiles lists what's actually installed in that folder (anything, not only
// what came from the Browse page), for the "Installed" view.
func ListContentFiles(kind, target, world string) []ContentFile {
	out := []ContentFile{}
	t, err := ResolveTarget(target)
	if err != nil {
		return out
	}
	dir, err := contentFolder(t, kind, world)
	if err != nil {
		return out
	}
	boost := boostFiles(dir)
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		n := e.Name()
		low := strings.ToLower(n)
		if strings.HasPrefix(n, ".") || strings.HasSuffix(low, offSuffix) || strings.HasPrefix(low, "valtic-menu") {
			continue
		}
		if !e.IsDir() && !strings.HasSuffix(low, ".jar") && !strings.HasSuffix(low, ".zip") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimSuffix(n, ".jar"), ".zip")
		out = append(out, ContentFile{File: n, Name: name, Boost: boost[n]})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// RemoveContentFile deletes one installed file from that folder.
func RemoveContentFile(kind, target, world, file string) error {
	if file == "" || strings.ContainsAny(file, `/\`) || file == "." || file == ".." {
		return fmt.Errorf("bad file name")
	}
	t, err := ResolveTarget(target)
	if err != nil {
		return err
	}
	dir, err := contentFolder(t, kind, world)
	if err != nil {
		return err
	}
	p := filepath.Join(dir, file)
	if err := os.RemoveAll(p); err != nil {
		return err
	}
	idx := readIndex(dir)
	for id, f := range idx {
		if f == file {
			delete(idx, id)
		}
	}
	writeIndex(dir, idx)
	return nil
}
