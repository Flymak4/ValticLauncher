package core

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Valtic Boost: a tuned set of client performance mods added to every Fabric / NeoForge
// launch. Based on OneClient's performance stack (Sodium, Lithium, FerriteCore,
// ImmediatelyFast, EntityCulling, ModernFix, C2ME, ScalableLux, Polydium, OBE, Gnetum,
// Tekst, ParticleCore …) plus MoreCulling, BadOptimizations, Krypton and Dynamic FPS.
// Mods that only matter on macOS, change how the game looks or move GLFW to another
// thread (which breaks the Valtic menu's input) are left out. Versions that a mod doesn't
// support are simply skipped, and a mod the player already has is never added twice.

var boostFabric = []string{
	"sodium", "sodium-extra", "lithium", "ferrite-core", "immediatelyfast", "entityculling",
	"modernfix-mvus", "c2me-fabric", "scalablelux", "moreculling", "badoptimizations",
	"particle-core", "obe", "gnetum", "tekst", "polydium", "krypton", "dynamic-fps",
	"fastserverpings", "quick-pack", "debugify", "asynclogger", "language-reload", "fastquit",
	"zfastnoise", "structure-layout-optimizer", "optipainting-reloaded", "windows-priority-boost",
}

var boostNeoForge = []string{
	"sodium", "lithium", "ferrite-core", "immediatelyfast", "entityculling", "modernfix-mvus",
	"scalablelux", "moreculling", "badoptimizations", "particle-core", "obe", "gnetum",
	"dynamic-fps", "quick-pack", "asynclogger", "zfastnoise", "structure-layout-optimizer",
}

const boostIndex = ".valtic-boost.json"

// Vulkan mode: VulkanMod replaces the OpenGL renderer, so the mods that hook into
// OpenGL rendering are switched off while it is on (and back on for OpenGL).
var vulkanClash = map[string]bool{"sodium": true, "sodium-extra": true, "immediatelyfast": true,
	"entityculling": true, "moreculling": true, "badoptimizations": true, "particle-core": true,
	"obe": true, "tekst": true, "polydium": true, "optipainting-reloaded": true}

var vulkanMCs = map[string]bool{"1.20": true, "1.20.1": true, "1.20.2": true, "1.20.3": true, "1.20.4": true,
	"1.20.5": true, "1.20.6": true, "1.21": true, "1.21.1": true, "1.21.2": true, "1.21.3": true, "1.21.4": true,
	"1.21.5": true, "1.21.9": true, "1.21.10": true, "1.21.11": true, "26.1": true, "26.1.1": true, "26.1.2": true}

var renderer = "opengl"

// SetRenderer picks "vulkan" or "opengl" for the next launch.
func SetRenderer(r string) { renderer = r }

// VulkanOK says whether Vulkan can be offered for this version and loader.
func VulkanOK(mc, loader string) bool {
	return vulkanMCs[mc] && (loader == "fabric" || loader == "quilt" || loader == "vanilla")
}

// EnsureBoost adds the performance mods to a mods folder (in parallel, cached after the
// first launch) and removes any that clash with a mod the player installed.
func EnsureBoost(ctx context.Context, dir, mc, loader string, emit Emit) {
	if BoostOff() {
		removeBoost(dir)
		return
	}
	var slugs []string
	switch loader {
	case "fabric", "quilt":
		slugs = boostFabric
	case "neoforge":
		slugs = boostNeoForge
	default:
		return
	}
	vk := renderer == "vulkan" && VulkanOK(mc, loader) && !userHasRenderer(dir)
	skip := func(s string) bool { return (vk && vulkanClash[s]) || (!vk && s == "vulkanmod") }
	if vk {
		slugs = append(append([]string{}, slugs...), "vulkanmod")
	}
	_ = os.MkdirAll(dir, 0o755)
	idxPath := filepath.Join(dir, boostIndex)
	idx := map[string]string{} // project -> file ("" = no build for this version)
	if b, err := os.ReadFile(idxPath); err == nil {
		_ = json.Unmarshal(b, &idx)
	}
	var mu sync.Mutex
	lj, _ := json.Marshal(modLoaders(loader))
	var want []string
	seen := map[string]bool{}
	for p, f := range idx { // switch each boost mod on or off for this launch
		if f != "" && skip(p) {
			if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
				_ = os.Rename(filepath.Join(dir, f), filepath.Join(dir, f+offSuffix))
			}
			continue
		}
		if f != "" {
			if _, err := os.Stat(filepath.Join(dir, f+offSuffix)); err == nil {
				_ = os.Rename(filepath.Join(dir, f+offSuffix), filepath.Join(dir, f))
			}
		}
	}
	for _, s := range slugs {
		if skip(s) {
			continue
		}
		if f, ok := idx[s]; ok {
			if f == "" {
				continue // checked before: no build for this version
			}
			if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
				continue
			}
		}
		want = append(want, s)
	}
	var get func(pid string)
	get = func(pid string) {
		mu.Lock()
		if seen[pid] {
			mu.Unlock()
			return
		}
		seen[pid] = true
		mu.Unlock()
		u := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version?loaders=%s&game_versions=%s",
			pid, url.QueryEscape(string(lj)), url.QueryEscape(`["`+mc+`"]`))
		var vs []modVersion
		if getJSON(u, &vs) != nil {
			return // offline: try again next launch
		}
		if len(vs) == 0 || len(vs[0].Files) == 0 {
			mu.Lock()
			idx[pid] = ""
			mu.Unlock()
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
		mu.Lock()
		idx[pid] = name
		mu.Unlock()
		for _, d := range vs[0].Deps {
			if d.Type == "required" && d.ProjectID != "" {
				get(d.ProjectID)
			}
		}
	}
	if len(want) > 0 {
		_ = pool(ctx, 6, len(want), func(i int) error { get(want[i]); return nil }, func(done int) {
			emit.send("progress", map[string]any{"stage": "Valtic Boost: getting performance mods…", "done": done, "total": len(want)})
		})
	}
	dedupeBoost(dir, idx)
	b, _ := json.Marshal(idx)
	_ = os.WriteFile(idxPath, b, 0o644)
}

// userHasRenderer: the player installed their own Sodium/Iris/Embeddium, so VulkanMod would clash.
func userHasRenderer(dir string) bool {
	mine := boostFiles(dir)
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if mine[e.Name()] || !strings.HasSuffix(e.Name(), ".jar") {
			continue
		}
		for _, id := range jarModIDs(filepath.Join(dir, e.Name())) {
			if id == "sodium" || id == "iris" || id == "embeddium" || id == "rubidium" {
				return true
			}
		}
	}
	return false
}

// dedupeBoost deletes a boost mod when another jar in the folder is the same mod
// (the player's own copy, or the Valtic SMP pack's), so the game never sees it twice.
func dedupeBoost(dir string, idx map[string]string) {
	ours := map[string]string{} // file -> project
	for p, f := range idx {
		if f != "" {
			ours[f] = p
		}
	}
	others := map[string]bool{}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".jar") {
			continue
		}
		if _, mine := ours[n]; mine {
			continue
		}
		for _, id := range jarModIDs(filepath.Join(dir, n)) {
			others[id] = true
		}
	}
	for f, p := range ours {
		for _, id := range jarModIDs(filepath.Join(dir, f)) {
			if others[id] {
				_ = os.Remove(filepath.Join(dir, f))
				idx[p] = "" // the player's own copy wins; don't fetch it again
				break
			}
		}
	}
}

func removeBoost(dir string) {
	idxPath := filepath.Join(dir, boostIndex)
	b, err := os.ReadFile(idxPath)
	if err != nil {
		return
	}
	idx := map[string]string{}
	_ = json.Unmarshal(b, &idx)
	for _, f := range idx {
		if f != "" {
			_ = os.Remove(filepath.Join(dir, f))
		}
	}
	_ = os.Remove(idxPath)
}

var tomlModID = regexp.MustCompile(`(?m)^\s*modId\s*=\s*"([^"]+)"`)

// jarModIDs reads the mod ids a jar declares (Fabric/Quilt json, NeoForge/Forge toml).
func jarModIDs(p string) []string {
	z, err := zip.OpenReader(p)
	if err != nil {
		return nil
	}
	defer z.Close()
	var ids []string
	for _, f := range z.File {
		switch f.Name {
		case "fabric.mod.json", "quilt.mod.json", "META-INF/neoforge.mods.toml", "META-INF/mods.toml":
		default:
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
		rc.Close()
		if strings.HasSuffix(f.Name, ".toml") {
			for _, m := range tomlModID.FindAllSubmatch(b, -1) {
				ids = append(ids, string(m[1]))
			}
			continue
		}
		var j struct {
			ID       string   `json:"id"`
			Provides []string `json:"provides"`
			Quilt    struct {
				ID string `json:"id"`
			} `json:"quilt_loader"`
		}
		if json.Unmarshal(b, &j) == nil {
			for _, id := range append([]string{j.ID, j.Quilt.ID}, j.Provides...) {
				if id != "" && id != "minecraft" && id != "java" {
					ids = append(ids, id)
				}
			}
		}
	}
	return ids
}

// ---- on/off switch (Settings → Valtic Boost) ----

func boostFlagPath() string { return filepath.Join(DataDir(), "boost-off") }

func BoostOff() bool { _, err := os.Stat(boostFlagPath()); return err == nil }

func SetBoost(on bool) {
	if on {
		_ = os.Remove(boostFlagPath())
	} else {
		_ = os.WriteFile(boostFlagPath(), []byte("1"), 0o644)
	}
}

// PerfJVMArgs are tuned garbage-collector flags for a smooth client (short pauses, less
// stutter): G1 with a bigger young generation and 50 ms pause target, a fixed heap so it
// never stops to resize, and no explicit GCs from mods.
func PerfJVMArgs(memMB int) []string {
	return []string{
		fmt.Sprintf("-Xms%dM", memMB),
		"-XX:+UnlockExperimentalVMOptions", "-XX:+UseG1GC", "-XX:G1NewSizePercent=20",
		"-XX:G1ReservePercent=20", "-XX:MaxGCPauseMillis=50", "-XX:G1HeapRegionSize=32M",
		"-XX:+ParallelRefProcEnabled", "-XX:+DisableExplicitGC", "-XX:+PerfDisableSharedMem",
	}
}

// boostFiles lists the jars Valtic Boost put in a folder.
func boostFiles(dir string) map[string]bool {
	out := map[string]bool{}
	if b, err := os.ReadFile(filepath.Join(dir, boostIndex)); err == nil {
		idx := map[string]string{}
		_ = json.Unmarshal(b, &idx)
		for _, f := range idx {
			if f != "" {
				out[f] = true
			}
		}
	}
	return out
}
