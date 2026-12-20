package core

import (
	"os"
	"path/filepath"
	"strings"
)

// Settings sync: like Modrinth, one set of game options (video, controls, sound,
// keybinds…) follows you into every version and instance. Before a launch the shared
// options are copied into the game folder; when the game closes they are copied back.

var optionsLocal = map[string]bool{ // stay per folder
	"version": true, "resourcePacks": true, "incompatibleResourcePacks": true, "lastServer": true,
}

func sharedOptionsPath() string { return filepath.Join(DataDir(), "shared-options.txt") }

type optLines struct {
	keys []string
	val  map[string]string
}

func readOpts(p string) optLines {
	o := optLines{val: map[string]string{}}
	b, err := os.ReadFile(p)
	if err != nil {
		return o
	}
	for _, ln := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		i := strings.Index(ln, ":")
		if i <= 0 {
			continue
		}
		k, v := ln[:i], ln[i+1:]
		if _, ok := o.val[k]; !ok {
			o.keys = append(o.keys, k)
		}
		o.val[k] = v
	}
	return o
}

func (o *optLines) set(k, v string) {
	if _, ok := o.val[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.val[k] = v
}

func (o optLines) write(p string) {
	var sb strings.Builder
	for _, k := range o.keys {
		sb.WriteString(k + ":" + o.val[k] + "\n")
	}
	_ = os.WriteFile(p, []byte(sb.String()), 0o644)
}

// SyncOptionsIn copies the shared settings into a game folder before launching.
func SyncOptionsIn(dir string) {
	p := filepath.Join(dir, "options.txt")
	local := readOpts(p)
	shared := readOpts(sharedOptionsPath())
	if len(shared.keys) == 0 && len(local.keys) > 0 {
		SyncOptionsOut(dir) // first time: this folder's settings become the shared ones
		shared = readOpts(sharedOptionsPath())
	}
	for _, k := range shared.keys {
		if !optionsLocal[k] {
			local.set(k, shared.val[k])
		}
	}
	// dark loading screens (Mojang + NeoForge/Forge) to match the launcher
	local.set("darkMojangStudiosBackground", "true")
	local.write(p)
}

// SyncOptionsOut saves a game folder's settings as the shared ones after the game closes.
func SyncOptionsOut(dir string) {
	local := readOpts(filepath.Join(dir, "options.txt"))
	if len(local.keys) == 0 {
		return
	}
	shared := readOpts(sharedOptionsPath())
	for _, k := range local.keys {
		if !optionsLocal[k] {
			shared.set(k, local.val[k])
		}
	}
	shared.write(sharedOptionsPath())
}
