package core

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func libsDir() string   { return filepath.Join(DataDir(), "libraries") }
func assetsDir() string { return filepath.Join(DataDir(), "assets") }

type libFile struct {
	art     Art
	path    string
	native  bool
	exclude []string
}

// libraryFiles lists every jar this profile needs on this PC.
func libraryFiles(v *Version) []libFile {
	var out []libFile
	for _, l := range v.Libraries {
		if !RulesOK(l.Rules) {
			continue
		}
		if l.Downloads == nil {
			// Maven-style entry (Fabric): url is the repository root.
			base := l.URL
			if base == "" {
				base = "https://libraries.minecraft.net/"
			}
			if !strings.HasSuffix(base, "/") {
				base += "/"
			}
			p := MavenPath(l.Name)
			out = append(out, libFile{art: Art{Path: p, URL: base + p}, path: filepath.Join(libsDir(), filepath.FromSlash(p))})
			continue
		}
		if a := l.Downloads.Artifact; a != nil && (a.URL != "" || a.Path != "") {
			out = append(out, libFile{art: *a, path: filepath.Join(libsDir(), filepath.FromSlash(a.Path))})
		}
		if cls, ok := l.Natives["windows"]; ok {
			cls = strings.ReplaceAll(cls, "${arch}", "64")
			if a, ok := l.Downloads.Classifiers[cls]; ok {
				out = append(out, libFile{art: a, path: filepath.Join(libsDir(), filepath.FromSlash(a.Path)), native: true, exclude: []string{"META-INF/"}})
			}
		}
	}
	return out
}

// Install makes sure everything needed to run profile id is on disk.
func Install(ctx context.Context, id string, emit Emit) (*Version, string, error) {
	v, err := LoadVersion(id)
	if err != nil {
		return nil, "", err
	}
	base := BaseID(id)
	emit.send("progress", map[string]any{"stage": "Checking game files…", "done": 0, "total": 0})
	jar := filepath.Join(versionsDir(), base, base+".jar")
	if err := download(v.Downloads.Client.URL, jar, v.Downloads.Client.SHA1); err != nil {
		return nil, "", err
	}
	libs := libraryFiles(v)
	var missing []libFile
	for _, l := range libs {
		if _, err := os.Stat(l.path); err != nil {
			if l.art.URL == "" {
				return nil, "", fmt.Errorf("missing generated library %s; reinstall the loader", filepath.Base(l.path))
			}
			missing = append(missing, l)
		}
	}
	if len(missing) > 0 {
		emit.send("progress", map[string]any{"stage": "Downloading game files…", "done": 0, "total": len(missing)})
		err := pool(ctx, 8, len(missing), func(i int) error { return download(missing[i].art.URL, missing[i].path, missing[i].art.SHA1) },
			func(d int) {
				emit.send("progress", map[string]any{"stage": "Downloading game files…", "done": d, "total": len(missing)})
			})
		if err != nil {
			return nil, "", err
		}
	}
	// assets
	idx := filepath.Join(assetsDir(), "indexes", v.AssetIndex.ID+".json")
	if err := download(v.AssetIndex.URL, idx, v.AssetIndex.SHA1); err != nil {
		return nil, "", err
	}
	var ai struct {
		Objects map[string]struct {
			Hash string `json:"hash"`
		} `json:"objects"`
	}
	b, _ := os.ReadFile(idx)
	if err := json.Unmarshal(b, &ai); err != nil {
		return nil, "", err
	}
	type obj struct{ path, url, hash string }
	var objs []obj
	for _, o := range ai.Objects {
		p := filepath.Join(assetsDir(), "objects", o.Hash[:2], o.Hash)
		if _, err := os.Stat(p); err != nil {
			objs = append(objs, obj{p, "https://resources.download.minecraft.net/" + o.Hash[:2] + "/" + o.Hash, o.Hash})
		}
	}
	if len(objs) > 0 {
		emit.send("progress", map[string]any{"stage": "Installing missing files…", "done": 0, "total": len(objs)})
		err := pool(ctx, 16, len(objs), func(i int) error { return download(objs[i].url, objs[i].path, objs[i].hash) },
			func(d int) {
				if d%25 == 0 || d == len(objs) {
					emit.send("progress", map[string]any{"stage": "Installing missing files…", "done": d, "total": len(objs)})
				}
			})
		if err != nil {
			return nil, "", err
		}
	}
	// natives for old versions
	nat := filepath.Join(DataDir(), "natives", id)
	_ = os.RemoveAll(nat)
	_ = os.MkdirAll(nat, 0o755)
	for _, l := range libs {
		if l.native {
			if err := unzip(l.path, nat, l.exclude); err != nil {
				return nil, "", err
			}
		}
	}
	return v, jar, nil
}

func unzip(src, dst string, exclude []string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		skip := f.FileInfo().IsDir()
		for _, ex := range exclude {
			if strings.HasPrefix(f.Name, ex) {
				skip = true
			}
		}
		clean := filepath.Join(dst, filepath.Base(f.Name))
		if skip || !strings.HasPrefix(clean, dst) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(clean)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(w, rc)
		w.Close()
		rc.Close()
		if err != nil {
			return fmt.Errorf("extract %s: %w", f.Name, err)
		}
	}
	return nil
}
