package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOptionsSync(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("AppData", cfg)
	t.Setenv("HOME", cfg)
	neo, fab, old := t.TempDir(), t.TempDir(), t.TempDir()
	put := func(d, s string) { _ = os.WriteFile(filepath.Join(d, "options.txt"), []byte(s), 0o644) }
	want := func(what, d, k, v string) {
		t.Helper()
		if got := readOpts(filepath.Join(d, "options.txt")).val[k]; got != v {
			t.Errorf("%s: %s = %q, want %q", what, k, got, v)
		}
	}
	// settings changed in a NeoForge instance
	put(neo, "version:3955\nfov:0.5\nkey_key.sprint:key.keyboard.r\nkey_key.jei.search:key.keyboard.f:CONTROL\n")
	SyncOptionsOut(neo, true)

	// a brand new Fabric instance gets them, with a version line and keys it can read
	SyncOptionsIn(fab, "26.4.1", false)
	want("new instance", fab, "version", "3955")
	want("new instance", fab, "key_key.sprint", "key.keyboard.r")
	want("new instance", fab, "key_key.jei.search", "key.keyboard.f")

	// the launcher closes while that game runs (no SyncOptionsOut): the next launch catches up
	put(fab, "version:4700\nkey_key.sprint:key.keyboard.z\nkey_key.jei.search:key.keyboard.f\n")
	SyncOptionsIn(neo, "1.21.1", true)
	want("catch up", neo, "key_key.sprint", "key.keyboard.z")
	want("combo kept", neo, "key_key.jei.search", "key.keyboard.f:CONTROL")
	want("newest version", neo, "version", "4700")
	SyncOptionsOut(neo, true)

	// 1.12 keeps its own number keys, and they never reach the others
	put(old, "version:1343\nfov:0.1\nkey_key.sprint:29\n")
	SyncOptionsIn(old, "1.12.2", false)
	want("1.12", old, "key_key.sprint", "29")
	want("1.12", old, "fov", "0.5")
	SyncOptionsOut(old, false)
	SyncOptionsIn(fab, "26.4.1", false)
	want("after 1.12", fab, "key_key.sprint", "key.keyboard.z")
	SyncOptionsOut(fab, false)

	// shared settings saved by an older launcher build have no version line
	_ = os.WriteFile(sharedOptionsPath(), []byte("key_key.sprint:key.keyboard.x\n"), 0o644)
	fresh := t.TempDir()
	SyncOptionsIn(fresh, "1.21.1", false)
	want("old shared file", fresh, "version", fallbackOptVersion)
	want("old shared file", fresh, "key_key.sprint", "key.keyboard.x")
}
