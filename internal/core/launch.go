package core

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Settings the player can change.
type Settings struct {
	MemoryMB   int            `json:"memoryMB"`             // default for every instance
	JavaArgs   string         `json:"javaArgs"`
	InstMemory map[string]int `json:"instMemory,omitempty"` // per-instance overrides (instance id, or "v:<version>")
}

// For returns the settings for one instance: its own memory if it has one, else the default.
func (s Settings) For(key string) Settings {
	if mb := s.InstMemory[key]; mb >= 1024 {
		s.MemoryMB = mb
	}
	return s
}

// GameDir is the per-version folder holding saves, mods and options.
func GameDir(id string) string {
	d := filepath.Join(DataDir(), "instances", BaseID(id))
	_ = os.MkdirAll(d, 0o755)
	return d
}

// expand fills ${placeholders} in one argument.
func expand(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, "${"+k+"}", v)
	}
	return s
}

// BuildArgs returns the JVM arguments (without the java path) for the game.
func BuildArgs(v *Version, vars map[string]string, jar string, memMB int, extra string) []string {
	var libs []string
	for _, l := range libraryFiles(v) {
		if !l.native {
			libs = append(libs, l.path)
		}
	}
	// NeoForge/Forge load Minecraft themselves; the vanilla jar on the classpath
	// clashes with their own copy ("Modules minecraft and _1._21._1 export package…").
	if !strings.Contains(v.MainClass, "bootstraplauncher") {
		libs = append(libs, jar)
	}
	vars["classpath"] = strings.Join(libs, ";")
	var jvm, game []string
	add := func(dst *[]string, as []Arg) {
		for _, a := range as {
			if RulesOK(a.Rules) {
				for _, s := range a.Values {
					*dst = append(*dst, expand(s, vars))
				}
			}
		}
	}
	if v.Arguments != nil {
		add(&jvm, v.Arguments.JVM)
		add(&game, v.Arguments.Game)
	} else {
		jvm = []string{"-Djava.library.path=" + vars["natives_directory"], "-cp", vars["classpath"]}
		for _, s := range strings.Fields(v.MinecraftArguments) {
			game = append(game, expand(s, vars))
		}
	}
	out := []string{fmt.Sprintf("-Xmx%dM", memMB)}
	if strings.Contains(extra, "-XX:+Use") && strings.Contains(extra, "GC") {
		out = append(out, "-Xms512M") // the player picked their own garbage collector
	} else {
		out = append(out, PerfJVMArgs(memMB)...)
	}
	out = append(out, strings.Fields(extra)...)
	out = append(out, jvm...)
	out = append(out, v.MainClass)
	return append(out, game...)
}

// Launch installs if needed and starts the game. It returns when the game exits.
func Launch(ctx context.Context, id string, acc *Session, st Settings, emit Emit) error {
	return LaunchIn(ctx, id, GameDir(id), acc, st, emit)
}

// LaunchIn is Launch with a chosen game folder (used by custom instances).
func LaunchIn(ctx context.Context, id, dir string, acc *Session, st Settings, emit Emit) error {
	v, jar, err := Install(ctx, id, emit)
	if err != nil {
		return err
	}
	java, err := EnsureJava(ctx, v.JavaVersion.Component, emit)
	if err != nil {
		return err
	}
	if st.MemoryMB < 1024 {
		st.MemoryMB = 4096
	}
	_ = os.MkdirAll(dir, 0o755)
	removeSimpleVoiceChat(dir)
	vars := map[string]string{
		"auth_player_name": acc.Name, "auth_uuid": acc.UUID, "auth_access_token": acc.Token,
		"auth_xuid": "", "clientid": "", "user_type": "msa", "version_name": id,
		"version_type": "release", "game_directory": dir, "assets_root": assetsDir(),
		"assets_index_name": v.AssetIndex.ID, "natives_directory": filepath.Join(DataDir(), "natives", id),
		"launcher_name": "ValticLauncher", "launcher_version": "1.0", "library_directory": libsDir(),
		"classpath_separator": ";", "user_properties": "{}", "game_assets": filepath.Join(assetsDir(), "virtual", "legacy"),
	}
	args := BuildArgs(v, vars, jar, st.MemoryMB, st.JavaArgs)
	args = append(args, takeJoin()...)
	emit.send("progress", map[string]any{"stage": "Launching Minecraft…", "done": 0, "total": 0})
	cmd := exec.CommandContext(ctx, java, args...)
	cmd.Dir = dir
	if acc != nil {
		SetMenuProfile(acc.Name, acc.UUID, acc.Skin, acc.Variant, dir, launchMC(id))
	}
	if port, tok := StartBridge(); port != 0 {
		cmd.Env = append(os.Environ(), fmt.Sprintf("VALTIC_PORT=%d", port), "VALTIC_TOKEN="+tok)
	}
	if !BoostOff() { // switches on Valtic Boost's own in-game optimisations in the Valtic mod
		if cmd.Env == nil {
			cmd.Env = os.Environ()
		}
		cmd.Env = append(cmd.Env, "VALTIC_BOOST=1")
	}
	forge := isForgeID(id)
	SyncOptionsIn(dir, launchMC(id), forge)
	SyncServersIn(dir)
	BoostSettings(dir)
	defer SyncOptionsOut(dir, forge)
	defer SyncServersOut(dir)
	defer PvLeave() // leave proximity voice the moment the game closes
	hideWindow(cmd)
	if !BoostOff() {
		boostPriority(cmd)
		preferFastGPU(java)
	}
	out, _ := cmd.StdoutPipe()
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return err
	}
	emit.send("running", id)
	DiscordGame(launchMC(id))
	defer DiscordLauncher()
	started := time.Now()
	defer func() { AddPlayTime(time.Since(started)) }()
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	var tail []string
	for sc.Scan() {
		line := redact(sc.Text(), acc.Token)
		tail = append(tail, line)
		if len(tail) > 40 {
			tail = tail[1:]
		}
		emit.send("log", line)
		WatchGameLine(line, launchMC(id))
	}
	StopTunnel() // the game closed: the hosted world is gone
	if err := cmd.Wait(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("Minecraft closed unexpectedly (%v)\n%s", err, strings.Join(tail[max(0, len(tail)-8):], "\n"))
	}
	return nil
}

var (
	joinMu   sync.Mutex
	joinArgs []string
)

// SetNextJoin makes the next launch connect straight to a server.
func SetNextJoin(args []string) { joinMu.Lock(); joinArgs = args; joinMu.Unlock() }
func takeJoin() []string {
	joinMu.Lock()
	defer joinMu.Unlock()
	a := joinArgs
	joinArgs = nil
	return a
}

var launchVer string

// SetLaunchMC records the Minecraft version of the next launch (for presence).
func SetLaunchMC(v string) { joinMu.Lock(); launchVer = v; joinMu.Unlock() }
func launchMC(id string) string {
	joinMu.Lock()
	defer joinMu.Unlock()
	if launchVer != "" {
		return launchVer
	}
	return id
}

func redact(s, token string) string {
	if token != "" {
		s = strings.ReplaceAll(s, token, "<token>")
	}
	return s
}

// removeSimpleVoiceChat takes Simple Voice Chat out of an instance: Valtic has its own
// proximity voice chat, and the two would both grab the microphone.
func removeSimpleVoiceChat(dir string) {
	mods := filepath.Join(dir, "mods")
	ents, err := os.ReadDir(mods)
	if err != nil {
		return
	}
	for _, e := range ents {
		n := strings.ToLower(e.Name())
		if strings.HasPrefix(n, "voicechat-") && strings.HasSuffix(n, ".jar") {
			_ = os.Remove(filepath.Join(mods, e.Name()))
		}
	}
}
