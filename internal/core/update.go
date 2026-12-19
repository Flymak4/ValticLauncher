package core

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Build is the CI run number, set at build time with -ldflags. 0 means a local/dev build (never auto-updates).
var Build = "0"

const releasesAPI = "https://api.github.com/repos/Flymak4/ValticLauncher/releases?per_page=30"

func BuildNumber() int { n, _ := strconv.Atoi(Build); return n }

// buildFromTag reads N out of a tag like "build-N".
func buildFromTag(tag string) int {
	i := strings.LastIndexAny(tag, "-.")
	n, _ := strconv.Atoi(tag[i+1:])
	return n
}

type Update struct {
	Build int    `json:"build"`
	URL   string `json:"url"`
}

// CheckUpdate returns a newer release, or nil if this build is current.
func CheckUpdate() (*Update, error) {
	if BuildNumber() == 0 {
		return nil, nil
	}
	var rels []struct {
		Tag    string `json:"tag_name"`
		Draft  bool   `json:"draft"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := request("GET", releasesAPI, nil, map[string]string{"Accept": "application/vnd.github+json"}, &rels); err != nil {
		return nil, err
	}
	var best *Update
	for _, r := range rels {
		// Only this launcher's releases ("build-N"); the old launcher's tags are ignored.
		if r.Draft || !strings.HasPrefix(r.Tag, "build-") {
			continue
		}
		n := buildFromTag(r.Tag)
		if n <= BuildNumber() || (best != nil && n <= best.Build) {
			continue
		}
		for _, a := range r.Assets {
			if strings.EqualFold(a.Name, "Ember.exe") || strings.EqualFold(a.Name, "ValticLauncher.exe") {
				best = &Update{n, a.URL}
			}
		}
	}
	return best, nil
}

// DownloadUpdate saves the new exe next to the running one as .new.
func DownloadUpdate(u *Update) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dst := exe + ".new"
	res, err := http.Get(u.URL)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("update download: HTTP %d", res.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	n, err := io.Copy(f, res.Body)
	f.Close()
	if err != nil || n < 1<<20 {
		os.Remove(dst)
		return "", fmt.Errorf("update download incomplete")
	}
	head := make([]byte, 2)
	if g, err := os.Open(dst); err == nil {
		g.Read(head)
		g.Close()
	}
	if string(head) != "MZ" {
		os.Remove(dst)
		return "", fmt.Errorf("update is not a Windows program")
	}
	return dst, nil
}

// ApplyUpdate swaps the running exe for the downloaded one and starts it.
// Windows lets a running exe be renamed, so: exe -> exe.old, exe.new -> exe.
func ApplyUpdate(newPath string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	old := exe + ".old"
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		return err
	}
	if err := os.Rename(newPath, exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	return exec.Command(exe).Start()
}

// CleanupOldBuild removes the previous exe left behind by an update.
func CleanupOldBuild() {
	if exe, err := os.Executable(); err == nil {
		os.Remove(exe + ".old")
		os.Remove(exe + ".new")
	}
}
