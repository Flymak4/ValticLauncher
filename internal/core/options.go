package core

import (
	"os"
	"path/filepath"
	"strconv"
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

// Minecraft reads the "version" line to know how old the file is. Without it the game treats
// the settings as ancient, fails to convert the keybinds and resets everything. So it always
// has to be there: the newest one seen, or 1.21.1's when none is known yet.
const fallbackOptVersion = "3955"

func newerOptVersion(a, b string) string {
	x, _ := strconv.Atoi(a)
	y, _ := strconv.Atoi(b)
	if y > x {
		return b
	}
	return a
}

// Before 1.13 keybinds were numbers ("17"); since then they're names ("key.keyboard.w").
// The two can't be mixed, so old versions keep their own.
func numericKey(v string) bool {
	_, err := strconv.Atoi(plainKey(v))
	return err == nil
}

func legacyKeys(mc string) bool {
	p := strings.Split(mc, ".")
	if len(p) < 2 || p[0] != "1" {
		return false
	}
	n, err := strconv.Atoi(p[1])
	return err == nil && n < 13
}

// plainKey drops the Ctrl/Shift/Alt part Forge and NeoForge add ("key.keyboard.c:CONTROL").
// Vanilla, Fabric and Quilt can't read it and would reset their settings.
func plainKey(v string) string { k, _, _ := strings.Cut(v, ":"); return k }

func isForgeID(id string) bool { return strings.Contains(strings.ToLower(id), "forge") }

// The folder whose settings still have to be copied back. It only survives when the launcher
// was closed or updated while the game was running; the next launch then catches up.
func optionsPendingPath() string { return filepath.Join(DataDir(), "options-pending.txt") }

// SyncOptionsIn copies the shared settings into a game folder before launching.
func SyncOptionsIn(dir, mc string, forge bool) {
	if b, err := os.ReadFile(optionsPendingPath()); err == nil {
		if kind, old, ok := strings.Cut(string(b), "\n"); ok {
			SyncOptionsOut(old, kind == "forge")
		}
	}
	p := filepath.Join(dir, "options.txt")
	local := readOpts(p)
	shared := readOpts(sharedOptionsPath())
	if len(shared.keys) == 0 && len(local.keys) > 0 {
		SyncOptionsOut(dir, forge) // first time: this folder's settings become the shared ones
		shared = readOpts(sharedOptionsPath())
	}
	legacy := legacyKeys(mc)
	for _, k := range shared.keys {
		v := shared.val[k]
		if optionsLocal[k] {
			continue
		}
		if strings.HasPrefix(k, "key_") {
			if numericKey(v) != legacy {
				continue
			}
			if !forge {
				v = plainKey(v)
			}
		}
		local.set(k, v)
	}
	ver := newerOptVersion(local.val["version"], shared.val["version"])
	if ver == "" && !legacy {
		ver = fallbackOptVersion
	}
	if ver != "" {
		local.set("version", ver)
	}
	// dark loading screens (Mojang + NeoForge/Forge) to match the launcher
	local.set("darkMojangStudiosBackground", "true")
	local.write(p)
	kind := "plain"
	if forge {
		kind = "forge"
	}
	_ = os.WriteFile(optionsPendingPath(), []byte(kind+"\n"+dir), 0o644)
}

// SyncOptionsOut saves a game folder's settings as the shared ones after the game closes.
func SyncOptionsOut(dir string, forge bool) {
	defer os.Remove(optionsPendingPath())
	local := readOpts(filepath.Join(dir, "options.txt"))
	if len(local.keys) == 0 {
		return
	}
	shared := readOpts(sharedOptionsPath())
	for _, k := range local.keys {
		v := local.val[k]
		if optionsLocal[k] {
			continue
		}
		if strings.HasPrefix(k, "key_") {
			if numericKey(v) {
				continue
			}
			// same key as before: keep the Ctrl/Shift/Alt part this loader can't store
			if !forge && plainKey(shared.val[k]) == v {
				continue
			}
		}
		shared.set(k, v)
	}
	if ver := newerOptVersion(shared.val["version"], local.val["version"]); ver != "" {
		shared.set("version", ver)
	}
	shared.write(sharedOptionsPath())
}
