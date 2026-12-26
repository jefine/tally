package version

import (
	"os"
	"strings"
)

// Version and Repo are injected at build time via -ldflags.
var (
	Version = "v1.0.0"
	Repo    = "jefine/tally"
)

// EffectiveRepo returns the configured GitHub repository ("owner/repo") for OTA checks.
func EffectiveRepo() string {
	if v := strings.TrimSpace(os.Getenv("TALLY_UPDATE_REPO")); v != "" {
		return v
	}
	return Repo
}

// ReleasesURL returns the human-facing GitHub Releases page URL.
func ReleasesURL() string {
	return "https://github.com/" + EffectiveRepo() + "/releases"
}
