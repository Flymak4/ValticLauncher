package core

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRules(t *testing.T) {
	var rs []Rule
	_ = json.Unmarshal([]byte(`[{"action":"allow"},{"action":"disallow","os":{"name":"osx"}}]`), &rs)
	if !RulesOK(rs) {
		t.Fatal("windows should be allowed")
	}
	_ = json.Unmarshal([]byte(`[{"action":"allow","os":{"name":"windows","arch":"x86"}}]`), &rs)
	if RulesOK(rs) {
		t.Fatal("32-bit rule must not match 64-bit PC")
	}
	_ = json.Unmarshal([]byte(`[{"action":"allow","features":{"is_demo_user":true}}]`), &rs)
	if RulesOK(rs) {
		t.Fatal("demo feature must not match")
	}
}

func TestMavenPath(t *testing.T) {
	if got := MavenPath("net.fabricmc:fabric-loader:0.16.9"); got != "net/fabricmc/fabric-loader/0.16.9/fabric-loader-0.16.9.jar" {
		t.Fatal(got)
	}
	if got := MavenPath("org.lwjgl:lwjgl:3.3.3:natives-windows"); !strings.HasSuffix(got, "lwjgl-3.3.3-natives-windows.jar") {
		t.Fatal(got)
	}
}

const modern = `{"id":"1.21.1","mainClass":"net.minecraft.client.main.Main","arguments":{
"game":["--username","${auth_player_name}",{"rules":[{"action":"allow","features":{"is_demo_user":true}}],"value":"--demo"}],
"jvm":[{"rules":[{"action":"allow","os":{"name":"windows"}}],"value":"-XX:HeapDumpPath=x"},{"rules":[{"action":"allow","os":{"name":"osx"}}],"value":["-XstartOnFirstThread"]},"-Djava.library.path=${natives_directory}","-cp","${classpath}"]},
"libraries":[{"name":"a:b:1","downloads":{"artifact":{"path":"a/b/1/b-1.jar","url":"u","sha1":"s"}}}]}`

func TestBuildArgs(t *testing.T) {
	var v Version
	if err := json.Unmarshal([]byte(modern), &v); err != nil {
		t.Fatal(err)
	}
	a := BuildArgs(&v, map[string]string{"auth_player_name": "Steve", "natives_directory": "N"}, "client.jar", 2048, "-Dx=1")
	s := strings.Join(a, " ")
	for _, want := range []string{"-Xmx2048M", "-Dx=1", "-XX:HeapDumpPath=x", "-Djava.library.path=N", "client.jar", "net.minecraft.client.main.Main --username Steve"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in %s", want, s)
		}
	}
	for _, bad := range []string{"--demo", "XstartOnFirstThread"} {
		if strings.Contains(s, bad) {
			t.Errorf("unexpected %q", bad)
		}
	}
}

func TestMergeFabric(t *testing.T) {
	var p, c Version
	_ = json.Unmarshal([]byte(modern), &p)
	_ = json.Unmarshal([]byte(`{"id":"fabric-loader-0.16-1.21.1","inheritsFrom":"1.21.1","mainClass":"net.fabricmc.loader.impl.launch.knot.KnotClient","libraries":[{"name":"net.fabricmc:fabric-loader:0.16","url":"https://maven.fabricmc.net/"},{"name":"a:b:2"}]}`), &c)
	m := Merge(&p, &c)
	if m.MainClass != c.MainClass || m.ID != c.ID {
		t.Fatal("child must win")
	}
	if len(m.Libraries) != 2 || m.Libraries[1].Name != "a:b:2" {
		t.Fatalf("libs: %+v", m.Libraries)
	}
}

func TestBuildFromTag(t *testing.T) {
	if buildFromTag("build-42") != 42 || buildFromTag("v1.0.7") != 7 {
		t.Fatal("tag parse")
	}
}
