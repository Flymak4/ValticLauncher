package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Instance is a player-made Minecraft setup with its own name, loader, icon and mods folder.
type Instance struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MC       string `json:"mc"`
	Loader   string `json:"loader"` // vanilla, fabric, quilt, forge, neoforge
	Profile  string `json:"profile,omitempty"`
	Icon     string `json:"icon"`
	Color    string `json:"color"`
	Created  int64  `json:"created"`
	Played   int64  `json:"played"`
	Banner   string `json:"banner,omitempty"`
	Official bool   `json:"official,omitempty"`
}

var instMu sync.Mutex

func instPath() string { return filepath.Join(DataDir(), "instances.json") }

func ListInstances() []Instance {
	instMu.Lock()
	defer instMu.Unlock()
	return readInstances()
}

func readInstances() []Instance {
	var out []Instance
	if b, err := os.ReadFile(instPath()); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Official != out[j].Official {
			return out[i].Official
		}
		return max(out[i].Played, out[i].Created) > max(out[j].Played, out[j].Created)
	})
	return out
}

func writeInstances(list []Instance) error {
	b, _ := json.MarshalIndent(list, "", "  ")
	return os.WriteFile(instPath(), b, 0o644)
}

var validLoaders = map[string]bool{"vanilla": true, "fabric": true, "quilt": true, "forge": true, "neoforge": true}

func CreateInstance(name, mc, loader, icon, color string) (*Instance, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("give the instance a name")
	}
	if !validLoaders[loader] {
		return nil, fmt.Errorf("unknown loader %q", loader)
	}
	instMu.Lock()
	defer instMu.Unlock()
	list := readInstances()
	in := Instance{ID: fmt.Sprintf("i%x", time.Now().UnixNano()), Name: name, MC: mc, Loader: loader, Icon: icon, Color: color, Created: time.Now().Unix()}
	list = append(list, in)
	if err := os.MkdirAll(InstanceDir(in.ID), 0o755); err != nil {
		return nil, err
	}
	return &in, writeInstances(list)
}

func UpdateInstance(in Instance) error {
	instMu.Lock()
	defer instMu.Unlock()
	list := readInstances()
	for i := range list {
		if list[i].ID == in.ID {
			if !list[i].Official {
				list[i].Name, list[i].Icon, list[i].Color = in.Name, in.Icon, in.Color
			}
			if in.Profile != "" {
				list[i].Profile = in.Profile
			}
			if in.Played != 0 {
				list[i].Played = in.Played
			}
			return writeInstances(list)
		}
	}
	return fmt.Errorf("instance not found")
}

func DeleteInstance(id string) error {
	if id == OfficialID {
		return fmt.Errorf("the Valtic SMP pack can't be deleted")
	}
	instMu.Lock()
	defer instMu.Unlock()
	list := readInstances()
	out := list[:0]
	for _, in := range list {
		if in.ID != id {
			out = append(out, in)
		} else {
			removeInstanceBgFile(in.Banner)
		}
	}
	return writeInstances(out)
}

func GetInstance(id string) (*Instance, error) {
	for _, in := range ListInstances() {
		if in.ID == id {
			c := in
			return &c, nil
		}
	}
	return nil, fmt.Errorf("instance not found")
}

func InstanceDir(id string) string { return filepath.Join(DataDir(), "custom", id) }

// ResolveProfile installs the instance's loader if needed and returns the version id to launch.
func ResolveProfile(ctx context.Context, in *Instance, emit Emit) (string, error) {
	if in.Profile != "" {
		if _, err := os.Stat(filepath.Join(versionsDir(), in.Profile, in.Profile+".json")); err == nil {
			return in.Profile, nil
		}
	}
	emit.send("progress", map[string]any{"stage": "Setting up " + loaderName(in.Loader) + "…", "done": 0, "total": 0})
	var id string
	var err error
	switch in.Loader {
	case "vanilla":
		id = in.MC
	case "fabric":
		id, err = InstallFabric(in.MC)
	case "quilt":
		id, err = InstallQuilt(in.MC)
	case "forge", "neoforge":
		id, err = installWithInstaller(ctx, in.MC, in.Loader, emit)
	}
	if err != nil {
		return "", err
	}
	in.Profile = id
	_ = UpdateInstance(*in)
	return id, nil
}

func loaderName(l string) string {
	return map[string]string{"vanilla": "Minecraft", "fabric": "Fabric", "quilt": "Quilt", "forge": "Forge", "neoforge": "NeoForge"}[l]
}

// InstallQuilt writes a Quilt profile, like InstallFabric.
func InstallQuilt(mc string) (string, error) {
	var loaders []struct {
		Version string `json:"version"`
	}
	if err := getJSON("https://meta.quiltmc.org/v3/versions/loader", &loaders); err != nil {
		return "", err
	}
	loader := ""
	for _, l := range loaders {
		if !strings.Contains(l.Version, "beta") && !strings.Contains(l.Version, "pre") {
			loader = l.Version
			break
		}
	}
	if loader == "" {
		return "", fmt.Errorf("no Quilt loader found")
	}
	id := "quilt-loader-" + loader + "-" + mc
	dst := filepath.Join(versionsDir(), id, id+".json")
	if _, err := os.Stat(dst); err == nil {
		return id, nil
	}
	url := fmt.Sprintf("https://meta.quiltmc.org/v3/versions/loader/%s/%s/profile/json", mc, loader)
	if err := download(url, dst, ""); err != nil {
		return "", fmt.Errorf("Quilt doesn't support Minecraft %s yet", mc)
	}
	return id, nil
}

// Forge and NeoForge ship an installer that patches the game; run it headless into our folder.
func installWithInstaller(ctx context.Context, mc, loader string, emit Emit) (string, error) {
	var url, want string
	switch loader {
	case "forge":
		var promos struct {
			Promos map[string]string `json:"promos"`
		}
		if err := getJSON("https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json", &promos); err != nil {
			return "", err
		}
		v := promos.Promos[mc+"-recommended"]
		if v == "" {
			v = promos.Promos[mc+"-latest"]
		}
		if v == "" {
			return "", fmt.Errorf("Forge doesn't support Minecraft %s", mc)
		}
		full := mc + "-" + v
		url = fmt.Sprintf("https://maven.minecraftforge.net/net/minecraftforge/forge/%s/forge-%s-installer.jar", full, full)
		want = mc + "-forge-" + v
	case "neoforge":
		var res struct {
			Versions []string `json:"versions"`
		}
		if err := getJSON("https://maven.neoforged.net/api/maven/versions/releases/net/neoforged/neoforge", &res); err != nil {
			return "", err
		}
		prefix := strings.TrimPrefix(mc, "1.")
		if !strings.Contains(prefix, ".") {
			prefix += ".0"
		}
		prefix += "."
		v := ""
		for _, x := range res.Versions {
			if strings.HasPrefix(x, prefix) && !strings.Contains(x, "beta") {
				v = x
			}
		}
		if v == "" {
			for _, x := range res.Versions {
				if strings.HasPrefix(x, prefix) {
					v = x
				}
			}
		}
		if v == "" {
			return "", fmt.Errorf("NeoForge doesn't support Minecraft %s", mc)
		}
		url = fmt.Sprintf("https://maven.neoforged.net/releases/net/neoforged/neoforge/%s/neoforge-%s-installer.jar", v, v)
		want = "neoforge-" + v
	}
	if _, err := os.Stat(filepath.Join(versionsDir(), want, want+".json")); err == nil {
		return want, nil
	}
	// The installer needs Java and the vanilla game present.
	base, err := LoadVersion(mc)
	if err != nil {
		return "", err
	}
	java, err := EnsureJava(ctx, base.JavaVersion.Component, emit)
	if err != nil {
		return "", err
	}
	if _, _, err := Install(ctx, mc, emit); err != nil {
		return "", err
	}
	inst := filepath.Join(DataDir(), "installers", filepath.Base(url))
	if err := download(url, inst, ""); err != nil {
		return "", err
	}
	lp := filepath.Join(DataDir(), "launcher_profiles.json")
	if _, err := os.Stat(lp); err != nil {
		_ = os.WriteFile(lp, []byte(`{"profiles":{}}`), 0o644)
	}
	emit.send("progress", map[string]any{"stage": "Installing " + loaderName(loader) + "…", "done": 0, "total": 0})
	cmd := exec.CommandContext(ctx, java, "-jar", inst, "--installClient", DataDir())
	cmd.Dir = filepath.Join(DataDir(), "installers")
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if _, serr := os.Stat(filepath.Join(versionsDir(), want, want+".json")); serr == nil {
		return want, nil
	}
	tail := string(out)
	if len(tail) > 600 {
		tail = tail[len(tail)-600:]
	}
	return "", fmt.Errorf("%s installer failed (%v)\n%s", loaderName(loader), err, tail)
}
