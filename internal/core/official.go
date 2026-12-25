package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	iofs "io/fs"
	"os"
	"path/filepath"
	"time"
)

// The official Valtic SMP modpack: always present, listed first and selected when the launcher opens.
const OfficialID = "valtic-smp"

type packMod struct{ File, URL, SHA1 string }

var officialMods = []packMod{
	{"bookofdragons-1.4.2-1.21.1.jar", "https://cdn.modrinth.com/data/fJee0CPJ/versions/j1PQ6mlI/bookofdragons-1.4.2-1.21.1.jar", "71a874cb55e5b2a9072e9e7639ad4ccb0e12a096"},
	{"cloth-config-15.0.140-neoforge.jar", "https://cdn.modrinth.com/data/9s6osm5g/versions/izKINKFg/cloth-config-15.0.140-neoforge.jar", "c3e5733ba4503b102589a026000fd5ce0212f6f2"},
	{"entityculling-neoforge-1.12.3-mc1.21.1.jar", "https://cdn.modrinth.com/data/NNAgCjsB/versions/pp9lpd91/entityculling-neoforge-1.12.3-mc1.21.1.jar", "70b0e98f8f44c7b2d00d9249a2c88b07ae2cf604"},
	{"faunaengine-1.3+1.21.1-neoforge.jar", "https://cdn.modrinth.com/data/94WRYNtT/versions/jSD5oqK8/faunaengine-1.3%2B1.21.1-neoforge.jar", "6895a5e4324930dd9538cff249fde2e434f67e58"},
	{"ferritecore-7.0.3-neoforge.jar", "https://cdn.modrinth.com/data/uXXizFIs/versions/x7kQWVju/ferritecore-7.0.3-neoforge.jar", "9563692efb708b6b568df27a01ec52f6311928ef"},
	{"forgified-fabric-api-0.116.15+2.3.6+1.21.1.jar", "https://cdn.modrinth.com/data/Aqlf1Shp/versions/C4eskNuR/forgified-fabric-api-0.116.15%2B2.3.6%2B1.21.1.jar", "1fe1ca9f440cd30c86186e42505694b70ececc11"},
	{"iris-neoforge-1.8.12+mc1.21.1.jar", "https://cdn.modrinth.com/data/YL57xq9U/versions/t3ruzodq/iris-neoforge-1.8.12%2Bmc1.21.1.jar", "a3e6355915c7d3b2bc392724795113e51d289378"}, // pairs with Sodium 0.6.13 (Voxy needs it)
	{"lithium-neoforge-0.15.4+mc1.21.1.jar", "https://cdn.modrinth.com/data/gvQqBUqZ/versions/DDUrRVCA/lithium-neoforge-0.15.4%2Bmc1.21.1.jar", "97212e45c963730bbfc7c44780df99317814c21b"},
	{"modernfix-neoforge-5.28.0+mc1.21.1.jar", "https://cdn.modrinth.com/data/nmDcB62a/versions/bxqTIGhS/modernfix-neoforge-5.28.0%2Bmc1.21.1.jar", "394ceee6751bb4139972337828d6b2fb61272a85"},
	{"resourcefulconfig-neoforge-1.21-3.0.11.jar", "https://cdn.modrinth.com/data/M1953qlQ/versions/lSbyRD6v/resourcefulconfig-neoforge-1.21-3.0.11.jar", "6bf2b6ea9c071c00a2abcdc552667fb6f7d21031"},
	{"smallships-neoforge-1.21.1-2.0.2.jar", "https://cdn.modrinth.com/data/rGWEHQrP/versions/2iLK0Wz6/smallships-neoforge-1.21.1-2.0.2.jar", "4d5235f78d94a0feddb58d27546350ca3c999f1e"},
	{"smallships_viking_addon-1.0.1-neoforge-1.21.1.jar", "https://cdn.modrinth.com/data/mhNU1iPX/versions/iymXVKli/smallships_viking_addon-1.0.1-neoforge-1.21.1.jar", "33a1751c1ec73ec1d7ccc19b33c6b2d8e574f126"},
	{"sodium-neoforge-0.6.13+mc1.21.1.jar", "https://cdn.modrinth.com/data/AANobbMI/versions/Pb3OXVqC/sodium-neoforge-0.6.13%2Bmc1.21.1.jar", "38af70fa4dc4b2aaac636e92fdba3bedd5a025e1"}, // the Voxy NeoForge port is built for 0.6.13
}

// EnsureOfficial makes sure the Valtic SMP instance exists and has its fixed name, version and look.
func EnsureOfficial() {
	instMu.Lock()
	defer instMu.Unlock()
	list := readInstances()
	want := Instance{ID: OfficialID, Name: "Valtic SMP", MC: "1.21.1", Loader: "neoforge",
		Icon: "pack/valtic-smp-icon.webp", Color: "#1b2a55", Banner: "pack/valtic-smp.webp", Official: true}
	for i := range list {
		if list[i].ID == OfficialID {
			want.Created, want.Played = list[i].Created, list[i].Played
			if list[i].MC == want.MC && list[i].Loader == want.Loader {
				want.Profile = list[i].Profile
			}
			if list[i] == want {
				return
			}
			list[i] = want
			_ = writeInstances(list)
			return
		}
	}
	want.Created = time.Now().Unix()
	_ = os.MkdirAll(InstanceDir(OfficialID), 0o755)
	_ = writeInstances(append(list, want))
}

// SyncOfficialMods downloads any missing pack mods and removes ones dropped from the pack.
// Mods the player added themselves are left alone.
func SyncOfficialMods(ctx context.Context, emit Emit) error {
	dir := filepath.Join(InstanceDir(OfficialID), "mods")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	idxPath := filepath.Join(dir, ".valtic-pack.json")
	var old []string
	if b, err := os.ReadFile(idxPath); err == nil {
		_ = json.Unmarshal(b, &old)
	}
	keep := map[string]bool{}
	for _, m := range officialMods {
		keep[m.File] = true
	}
	for _, f := range old {
		if !keep[f] {
			_ = os.Remove(filepath.Join(dir, f))
		}
	}
	err := pool(ctx, 4, len(officialMods), func(i int) error {
		m := officialMods[i]
		if err := download(m.URL, filepath.Join(dir, m.File), m.SHA1); err != nil {
			return fmt.Errorf("couldn't download %s: %w", m.File, err)
		}
		return nil
	}, func(done int) {
		emit.send("progress", map[string]any{"stage": "Getting the Valtic SMP mods…", "done": done, "total": len(officialMods)})
	})
	if err != nil {
		return err
	}
	names := make([]string, 0, len(officialMods)+1)
	for _, m := range officialMods {
		names = append(names, m.File)
	}
	if f := syncVoxy(dir); f != "" {
		names = append(names, f)
	}
	b, _ := json.Marshal(names)
	return os.WriteFile(idxPath, b, 0o644)
}

// Voxy (far view, LOD) is built from source by CI and shipped inside the launcher (it has no
// download). It's being tried out first: it goes into the pack when voxyForEveryone is true, or on a
// PC that has a ".voxy-test" file in the Valtic SMP folder.
const voxyForEveryone = true

const voxyFile = "voxy-neoforge-1.21.1.jar"

func syncVoxy(dir string) string {
	on := voxyForEveryone
	if _, err := os.Stat(filepath.Join(InstanceDir(OfficialID), ".voxy-test")); err == nil {
		on = true
	}
	dst := filepath.Join(dir, voxyFile)
	if !on {
		_ = os.Remove(dst)
		return ""
	}
	data, err := iofs.ReadFile(modJars, "modjars/extra-voxy-neoforge-1.21.1.jar")
	if err != nil || len(data) < 1000 {
		return ""
	}
	if old, err := os.ReadFile(dst); err == nil && bytes.Equal(old, data) {
		return voxyFile
	}
	if os.WriteFile(dst, data, 0o644) != nil {
		return ""
	}
	return voxyFile
}
