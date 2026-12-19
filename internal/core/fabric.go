package core

import (
	"fmt"
	"os"
	"path/filepath"
)

// InstallFabric writes a Fabric profile for the given Minecraft version and returns its id.
func InstallFabric(mc string) (string, error) {
	var loaders []struct {
		Version string `json:"version"`
		Stable  bool   `json:"stable"`
	}
	if err := getJSON("https://meta.fabricmc.net/v2/versions/loader", &loaders); err != nil {
		return "", err
	}
	loader := ""
	for _, l := range loaders {
		if l.Stable {
			loader = l.Version
			break
		}
	}
	if loader == "" {
		return "", fmt.Errorf("no stable Fabric loader found")
	}
	id := "fabric-loader-" + loader + "-" + mc
	dst := filepath.Join(versionsDir(), id, id+".json")
	if _, err := os.Stat(dst); err == nil {
		return id, nil
	}
	url := fmt.Sprintf("https://meta.fabricmc.net/v2/versions/loader/%s/%s/profile/json", mc, loader)
	return id, download(url, dst, "")
}
