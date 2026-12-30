package core

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"net/http/httptest"
	"os"
	"testing"
)

func TestInstanceBackground(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	t.Setenv("HOME", dir)
	in, err := CreateInstance("Test", "1.21.1", "fabric", "grass", "#fff")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil)
	url := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	get := func(path string) int {
		w := httptest.NewRecorder()
		InstanceBgHandler().ServeHTTP(w, httptest.NewRequest("GET", "http://x/"+path, nil))
		if w.Code == 200 && !bytes.Equal(w.Body.Bytes(), buf.Bytes()) {
			t.Error("served a different picture")
		}
		return w.Code
	}
	banner := func() string { g, _ := GetInstance(in.ID); return g.Banner }

	if err := SetInstanceBackground(in.ID, url); err != nil {
		t.Fatal(err)
	}
	first := banner()
	if get(first) != 200 {
		t.Fatal("background isn't served")
	}
	// launching saves the instance from an older copy: the background has to survive
	in.Played = 5
	_ = UpdateInstance(*in)
	if banner() != first {
		t.Fatal("background lost on update")
	}
	if SetInstanceBackground(in.ID, "data:image/jpeg;base64,AAAA") == nil || banner() != first {
		t.Fatal("a broken picture replaced the background")
	}
	if err := SetInstanceBackground(in.ID, url); err != nil || banner() == first || get(first) != 404 {
		t.Fatal("old picture not replaced", err)
	}
	second := banner()
	if err := SetInstanceBackground(in.ID, ""); err != nil || banner() != "" || get(second) != 404 {
		t.Fatal("reset failed", err)
	}
	_ = SetInstanceBackground(in.ID, url)
	_ = DeleteInstance(in.ID)
	if left, _ := os.ReadDir(instanceBgDir()); len(left) != 0 {
		t.Fatal("picture left behind after delete")
	}
	EnsureOfficial()
	if SetInstanceBackground(OfficialID, url) == nil {
		t.Fatal("official pack background changed")
	}
	if get("instance-bg/..%2Finstances.json") != 404 || get("instance-bg/") != 404 {
		t.Fatal("served something else")
	}
}
