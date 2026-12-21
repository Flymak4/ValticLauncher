package core

import (
	"strconv"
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
	"particle-core", "obe", "gnetum", "tekst", "krypton", "dynamic-fps",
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
	purgeOneClient(dir)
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
		if isOneClient(filepath.Join(dir, name)) {
			_ = os.Remove(filepath.Join(dir, name))
			mu.Lock()
			idx[pid] = ""
			mu.Unlock()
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
	fixBoostDeps(dir, idx, loader, string(lj), mc)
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
			own, _ := tomlMods(string(b))
			ids = append(ids, own...)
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
	// Valtic's own tuning: G1 sized for a game (short pauses, young gen big enough for
	// Minecraft's short-lived objects), heap pre-touched so the OS never pauses the game
	// mid-play to hand out memory, and old objects collected in small steps.
	return []string{
		fmt.Sprintf("-Xms%dM", memMB),
		"-XX:+UnlockExperimentalVMOptions", "-XX:+UseG1GC", "-XX:G1NewSizePercent=30", "-XX:G1MaxNewSizePercent=40",
		"-XX:G1ReservePercent=20", "-XX:MaxGCPauseMillis=37", "-XX:G1HeapRegionSize=16M",
		"-XX:G1MixedGCCountTarget=4", "-XX:G1MixedGCLiveThresholdPercent=90", "-XX:G1RSetUpdatingPauseTimePercent=5",
		"-XX:InitiatingHeapOccupancyPercent=15", "-XX:SurvivorRatio=32", "-XX:MaxTenuringThreshold=1",
		"-XX:+ParallelRefProcEnabled", "-XX:+DisableExplicitGC", "-XX:+PerfDisableSharedMem", "-XX:+AlwaysPreTouch",
		"-XX:+UseStringDeduplication",
	}
}

// BoostSettings: Valtic's one-time settings tune for a folder the first time Boost runs
// there. Only the settings that cost a lot of FPS for little you'd notice are changed;
// anything the player changes afterwards is kept.
func BoostSettings(dir string) {
	if BoostOff() {
		return
	}
	mark := filepath.Join(DataDir(), "boost-tuned") // once ever: settings are shared across versions after that
	if _, err := os.Stat(mark); err == nil {
		return
	}
	p := filepath.Join(dir, "options.txt")
	o := readOpts(p)
	o.set("biomeBlendRadius", "1")    // colour blending is one of the slowest parts of building chunks
	o.set("entityShadows", "false")   // a draw for every mob and item on the ground
	o.set("renderClouds", "\"fast\"") // flat clouds instead of 3D ones
	o.set("prioritizeChunkUpdates", "0")
	if v, err := strconv.Atoi(o.val["simulationDistance"]); err != nil || v > 8 {
		o.set("simulationDistance", "8") // ticking far chunks is the biggest CPU cost
	}
	o.write(p)
	_ = os.WriteFile(mark, []byte("1"), 0o644)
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

// tomlMods splits a (neo)forge mods.toml into the mod ids it declares and the mod ids
// it needs (required / mandatory dependencies).
func tomlMods(t string) (own, need []string) {
	for _, blk := range strings.Split(t, "[[")[1:] {
		head := strings.TrimSpace(strings.SplitN(blk, "]]", 2)[0])
		m := tomlModID.FindStringSubmatch(blk)
		if m == nil {
			continue
		}
		if head == "mods" {
			own = append(own, m[1])
		} else if strings.HasPrefix(head, "dependencies") {
			req := strings.Contains(blk, `"required"`) || strings.Contains(blk, "mandatory=true") || strings.Contains(blk, "mandatory = true")
			if req {
				need = append(need, m[1])
			}
		}
	}
	return
}

var builtinIDs = map[string]bool{"minecraft": true, "java": true, "neoforge": true, "forge": true,
	"fabricloader": true, "fabric-loader": true, "quilt_loader": true, "java_version": true}

// jarNeeds lists the mod ids a jar says it can't run without.
func jarNeeds(p string) []string {
	z, err := zip.OpenReader(p)
	if err != nil {
		return nil
	}
	defer z.Close()
	var need []string
	for _, f := range z.File {
		if f.Name != "fabric.mod.json" && f.Name != "META-INF/neoforge.mods.toml" && f.Name != "META-INF/mods.toml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
		rc.Close()
		if strings.HasSuffix(f.Name, ".toml") {
			_, n := tomlMods(string(b))
			need = append(need, n...)
			continue
		}
		var j struct {
			Depends map[string]any `json:"depends"`
		}
		if json.Unmarshal(b, &j) == nil {
			for k := range j.Depends {
				need = append(need, k)
			}
		}
	}
	return need
}

// fixBoostDeps makes sure every boost mod has the mods it needs. Anything missing is
// looked up on Modrinth; if it still can't be found the boost mod is switched off,
// so a missing library can never stop the game from starting.
func fixBoostDeps(dir string, idx map[string]string, loader, lj, mc string) {
	// a boost mod built for a newer Java than this version runs on would stop the game
	// (e.g. a 1.19 build of a mod tagged for 1.17.1 needing Java 17 on Java 16)
	if v, err := LoadVersion(mc); err == nil && v.JavaVersion.MajorVersion > 0 {
		for p, f := range idx {
			if f == "" {
				continue
			}
			fp := filepath.Join(dir, f)
			if need := jarJavaMin(fp); need > v.JavaVersion.MajorVersion {
				_ = os.Remove(fp)
				idx[p] = ""
			}
		}
	}
	for round := 0; round < 3; round++ {
		have := map[string]bool{}
		es, _ := os.ReadDir(dir)
		for _, e := range es {
			if strings.HasSuffix(e.Name(), ".jar") {
				for _, id := range jarModIDs(filepath.Join(dir, e.Name())) {
					have[id] = true
				}
			}
		}
		if loader == "fabric" || loader == "quilt" {
			if have["fabric-api"] {
				have["fabric"] = true
			}
		}
		changed := false
		for p, f := range idx {
			if f == "" {
				continue
			}
			fp := filepath.Join(dir, f)
			if _, err := os.Stat(fp); err != nil {
				continue
			}
			for _, need := range jarNeeds(fp) {
				if builtinIDs[need] || have[need] || strings.HasPrefix(need, "fabric-") && have["fabric-api"] {
					continue
				}
				if name := fetchByID(dir, need, lj, mc); name != "" {
					idx["dep:"+need] = name
					have[need] = true
					changed = true
					continue
				}
				_ = os.Remove(fp) // can't satisfy it: leave this mod out
				idx[p] = ""
				changed = true
				break
			}
		}
		if !changed {
			return
		}
	}
}

// fetchByID finds a mod on Modrinth from its in-jar id (resourcefulconfig → resourceful-config …).
func fetchByID(dir, id, lj, mc string) string {
	if l := strings.ToLower(id); strings.Contains(l, "oneconfig") || strings.Contains(l, "polyfrost") || strings.HasPrefix(l, "poly") {
		return ""
	}
	cands := []string{id, strings.ReplaceAll(id, "_", "-")}
	if id == "resourcefulconfig" {
		cands = append([]string{"resourceful-config"}, cands...)
	}
	var hits struct {
		Hits []struct {
			Slug string `json:"slug"`
		} `json:"hits"`
	}
	if getJSON("https://api.modrinth.com/v2/search?limit=3&query="+url.QueryEscape(id), &hits) == nil {
		for _, h := range hits.Hits {
			cands = append(cands, h.Slug)
		}
	}
	for _, c := range cands {
		u := fmt.Sprintf("https://api.modrinth.com/v2/project/%s/version?loaders=%s&game_versions=%s",
			c, url.QueryEscape(lj), url.QueryEscape(`["`+mc+`"]`))
		var vs []modVersion
		if getJSON(u, &vs) != nil || len(vs) == 0 || len(vs[0].Files) == 0 {
			continue
		}
		f := vs[0].Files[0]
		for _, x := range vs[0].Files {
			if x.Primary {
				f = x
			}
		}
		name := filepath.Base(f.Filename)
		if download(f.URL, filepath.Join(dir, name), f.Hashes.Sha1) != nil {
			continue
		}
		for _, got := range jarModIDs(filepath.Join(dir, name)) {
			if got == id {
				return name
			}
		}
		_ = os.Remove(filepath.Join(dir, name)) // wrong mod
	}
	return ""
}

// Valtic uses its own stack: nothing from OneClient/Polyfrost (OneConfig, Polydium …).
func isOneClient(p string) bool {
	for _, id := range jarModIDs(p) {
		l := strings.ToLower(id)
		if strings.Contains(l, "oneconfig") || strings.Contains(l, "polydium") || strings.Contains(l, "polyfrost") || strings.Contains(l, "oneclient") || strings.HasPrefix(l, "poly") {
			return true
		}
	}
	return false
}

// purgeOneClient removes OneClient/Polyfrost jars that earlier Boost versions added.
func purgeOneClient(dir string) {
	idxPath := filepath.Join(dir, boostIndex)
	b, err := os.ReadFile(idxPath)
	if err != nil {
		return
	}
	idx := map[string]string{}
	_ = json.Unmarshal(b, &idx)
	changed := false
	for k, f := range idx {
		if f == "" {
			continue
		}
		for _, fp := range []string{filepath.Join(dir, f), filepath.Join(dir, f+offSuffix)} {
			if _, err := os.Stat(fp); err == nil && isOneClient(fp) {
				_ = os.Remove(fp)
				idx[k] = ""
				changed = true
			}
		}
	}
	if changed {
		b, _ = json.Marshal(idx)
		_ = os.WriteFile(idxPath, b, 0o644)
	}
}

var javaMinRe = regexp.MustCompile(`>=?\s*(\d+)`)

// jarJavaMin is the lowest Java version a Fabric/Quilt mod says it needs (0 = any).
func jarJavaMin(p string) int {
	z, err := zip.OpenReader(p)
	if err != nil {
		return 0
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name != "fabric.mod.json" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return 0
		}
		b, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
		rc.Close()
		var j struct {
			Depends map[string]any `json:"depends"`
		}
		if json.Unmarshal(b, &j) != nil {
			return 0
		}
		var specs []string
		switch v := j.Depends["java"].(type) {
		case string:
			specs = []string{v}
		case []any:
			for _, x := range v {
				if s, ok := x.(string); ok {
					specs = append(specs, s)
				}
			}
		}
		low := 0
		for _, s := range specs {
			if m := javaMinRe.FindStringSubmatch(s); m != nil {
				n, _ := strconv.Atoi(m[1])
				if low == 0 || n < low {
					low = n
				}
			}
		}
		return low
	}
	return 0
}
