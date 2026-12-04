package chromium

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
)

// ChromiumEnv names the Chromium executable to use, ahead of every other lookup.
const ChromiumEnv = "CS16HL_CHROMIUM"

var ErrChromiumNotFound = errors.New("chromium: no Chromium found (set " + ChromiumEnv + ")")

var pathCandidates = []string{
	"chromium", "chromium-browser", "google-chrome", "google-chrome-stable",
}

var playwrightBuild = regexp.MustCompile(`chromium-(\d+)$`)

// FindChromium returns explicit when set, else $CS16HL_CHROMIUM, else the first Chromium on
// PATH, else the newest Playwright download under home (~/.cache/ms-playwright).
func FindChromium(explicit, home string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if env := os.Getenv(ChromiumEnv); env != "" {
		return env, nil
	}
	for _, name := range pathCandidates {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	if p := newestPlaywright(home); p != "" {
		return p, nil
	}
	return "", ErrChromiumNotFound
}

func newestPlaywright(home string) string {
	if home == "" {
		return ""
	}
	matches, _ := filepath.Glob(filepath.Join(home, ".cache", "ms-playwright",
		"chromium-*", "chrome-linux*", "chrome"))
	type build struct {
		rev  int
		path string
	}
	var builds []build
	for _, m := range matches {
		sub := playwrightBuild.FindStringSubmatch(filepath.Base(filepath.Dir(filepath.Dir(m))))
		if sub == nil {
			continue
		}
		rev, err := strconv.Atoi(sub[1])
		if err != nil {
			continue
		}
		builds = append(builds, build{rev, m})
	}
	if len(builds) == 0 {
		return ""
	}
	sort.Slice(builds, func(i, j int) bool { return builds[i].rev > builds[j].rev })
	return builds[0].path
}

func userHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}
