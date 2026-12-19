package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const manifestURL = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"

type ManifestEntry struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	URL         string `json:"url"`
	ReleaseTime string `json:"releaseTime"`
}

type Manifest struct {
	Latest   struct{ Release, Snapshot string } `json:"latest"`
	Versions []ManifestEntry                    `json:"versions"`
}

func FetchManifest() (*Manifest, error) {
	var m Manifest
	return &m, getJSON(manifestURL, &m)
}

type Rule struct {
	Action   string                       `json:"action"`
	OS       *struct{ Name, Arch string } `json:"os"`
	Features map[string]bool              `json:"features"`
}

func mojangArch() string {
	if runtime.GOARCH == "arm64" {
		return "arm64"
	}
	return "x64" // Mojang only writes "x86" (32-bit) or "arm64", so x64 matches neither.
}

// RulesOK evaluates Mojang's allow/disallow rules for 64-bit Windows with no optional features.
func RulesOK(rs []Rule) bool {
	if len(rs) == 0 {
		return true
	}
	allowed := false
	for _, r := range rs {
		m := true
		if r.OS != nil {
			if r.OS.Name != "" && r.OS.Name != "windows" {
				m = false
			}
			if r.OS.Arch != "" && r.OS.Arch != mojangArch() {
				m = false
			}
		}
		for _, on := range r.Features {
			if on {
				m = false
			}
		}
		if m {
			allowed = r.Action == "allow"
		}
	}
	return allowed
}

// Arg is a launch argument that may be conditional.
type Arg struct {
	Values []string
	Rules  []Rule
}

func (a *Arg) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		a.Values = []string{s}
		return nil
	}
	var o struct {
		Rules []Rule          `json:"rules"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		return err
	}
	a.Rules = o.Rules
	if json.Unmarshal(o.Value, &s) == nil {
		a.Values = []string{s}
		return nil
	}
	return json.Unmarshal(o.Value, &a.Values)
}

type Art struct {
	Path string `json:"path"`
	URL  string `json:"url"`
	SHA1 string `json:"sha1"`
}

type Lib struct {
	Name      string            `json:"name"`
	URL       string            `json:"url"`
	Rules     []Rule            `json:"rules"`
	Natives   map[string]string `json:"natives"`
	Downloads *struct {
		Artifact    *Art           `json:"artifact"`
		Classifiers map[string]Art `json:"classifiers"`
	} `json:"downloads"`
}

type Version struct {
	ID                 string `json:"id"`
	Type               string `json:"type"`
	MainClass          string `json:"mainClass"`
	MinecraftArguments string `json:"minecraftArguments"`
	InheritsFrom       string `json:"inheritsFrom"`
	Arguments          *struct {
		Game []Arg `json:"game"`
		JVM  []Arg `json:"jvm"`
	} `json:"arguments"`
	Libraries  []Lib `json:"libraries"`
	AssetIndex struct {
		ID   string `json:"id"`
		URL  string `json:"url"`
		SHA1 string `json:"sha1"`
	} `json:"assetIndex"`
	Assets    string `json:"assets"`
	Downloads struct {
		Client Art `json:"client"`
	} `json:"downloads"`
	JavaVersion struct {
		Component    string `json:"component"`
		MajorVersion int    `json:"majorVersion"`
	} `json:"javaVersion"`
}

// MavenPath turns "group:artifact:version[:classifier]" into a repository path.
func MavenPath(name string) string {
	p := strings.Split(name, ":")
	if len(p) < 3 {
		return name
	}
	file := p[1] + "-" + p[2]
	if len(p) > 3 {
		file += "-" + p[3]
	}
	return strings.ReplaceAll(p[0], ".", "/") + "/" + p[1] + "/" + p[2] + "/" + file + ".jar"
}

// Merge layers a child profile (Fabric) over its parent (vanilla).
func Merge(parent, child *Version) *Version {
	out := *parent
	out.ID = child.ID
	if child.MainClass != "" {
		out.MainClass = child.MainClass
	}
	seen := map[string]bool{}
	var libs []Lib
	for _, l := range append(append([]Lib{}, child.Libraries...), parent.Libraries...) {
		p := strings.Split(l.Name, ":")
		key := l.Name
		if len(p) >= 3 {
			key = p[0] + ":" + p[1]
			if len(p) > 3 {
				key += ":" + p[3]
			}
		}
		if !seen[key] {
			seen[key] = true
			libs = append(libs, l)
		}
	}
	out.Libraries = libs
	if child.Arguments != nil {
		if out.Arguments == nil {
			out.Arguments = child.Arguments
		} else {
			a := *out.Arguments
			a.Game = append(append([]Arg{}, a.Game...), child.Arguments.Game...)
			a.JVM = append(append([]Arg{}, a.JVM...), child.Arguments.JVM...)
			out.Arguments = &a
		}
	}
	return &out
}

func versionsDir() string { return filepath.Join(DataDir(), "versions") }

// LoadVersion reads (downloading if needed) a version profile and resolves inheritance.
func LoadVersion(id string) (*Version, error) {
	local := filepath.Join(versionsDir(), id, id+".json")
	if _, err := os.Stat(local); err != nil {
		m, err := FetchManifest()
		if err != nil {
			return nil, err
		}
		url := ""
		for _, v := range m.Versions {
			if v.ID == id {
				url = v.URL
			}
		}
		if url == "" {
			return nil, fmt.Errorf("unknown Minecraft version %q", id)
		}
		if err := download(url, local, ""); err != nil {
			return nil, err
		}
	}
	b, err := os.ReadFile(local)
	if err != nil {
		return nil, err
	}
	var v Version
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, err
	}
	if v.InheritsFrom != "" {
		p, err := LoadVersion(v.InheritsFrom)
		if err != nil {
			return nil, err
		}
		return Merge(p, &v), nil
	}
	return &v, nil
}

// BaseID is the vanilla Minecraft version a profile ultimately runs.
func BaseID(id string) string {
	b, err := os.ReadFile(filepath.Join(versionsDir(), id, id+".json"))
	if err == nil {
		var v struct {
			InheritsFrom string `json:"inheritsFrom"`
		}
		if json.Unmarshal(b, &v) == nil && v.InheritsFrom != "" {
			return v.InheritsFrom
		}
	}
	return id
}

// InstalledProfiles lists profile ids that exist on disk.
func InstalledProfiles() []string {
	ents, _ := os.ReadDir(versionsDir())
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			if _, err := os.Stat(filepath.Join(versionsDir(), e.Name(), e.Name()+".json")); err == nil {
				out = append(out, e.Name())
			}
		}
	}
	return out
}
