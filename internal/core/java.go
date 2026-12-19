package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

const javaIndexURL = "https://launchermeta.mojang.com/v1/products/java-runtime/2ec0cc96c44e5a76b9c8b7c39df7210883d12871/all.json"

// EnsureJava downloads Mojang's own Java runtime for the version and returns the java.exe path.
func EnsureJava(ctx context.Context, component string, emit Emit) (string, error) {
	if component == "" {
		component = "jre-legacy"
	}
	root := filepath.Join(DataDir(), "runtime", component)
	exe := filepath.Join(root, "bin", "java.exe")
	if _, err := os.Stat(exe + ".ok"); err == nil {
		return exe, nil
	}
	var all map[string]map[string][]struct {
		Manifest struct{ URL, SHA1 string } `json:"manifest"`
	}
	if err := getJSON(javaIndexURL, &all); err != nil {
		return "", err
	}
	plat := all["windows-x64"][component]
	if len(plat) == 0 {
		return "", fmt.Errorf("no Java runtime %q for this PC", component)
	}
	var man struct {
		Files map[string]struct {
			Type      string `json:"type"`
			Downloads struct {
				Raw Art `json:"raw"`
			} `json:"downloads"`
		} `json:"files"`
	}
	if err := getJSON(plat[0].Manifest.URL, &man); err != nil {
		return "", err
	}
	type job struct{ path, url, sha string }
	var jobs []job
	for p, f := range man.Files {
		if f.Type == "directory" {
			_ = os.MkdirAll(filepath.Join(root, p), 0o755)
		} else if f.Type == "file" {
			jobs = append(jobs, job{filepath.Join(root, p), f.Downloads.Raw.URL, f.Downloads.Raw.SHA1})
		}
	}
	emit.send("progress", map[string]any{"stage": "Setting up Java…", "done": 0, "total": len(jobs)})
	err := pool(ctx, 8, len(jobs), func(i int) error { return download(jobs[i].url, jobs[i].path, jobs[i].sha) },
		func(d int) {
			if d%20 == 0 || d == len(jobs) {
				emit.send("progress", map[string]any{"stage": "Setting up Java…", "done": d, "total": len(jobs)})
			}
		})
	if err != nil {
		return "", err
	}
	return exe, os.WriteFile(exe+".ok", []byte("ok"), 0o644)
}
