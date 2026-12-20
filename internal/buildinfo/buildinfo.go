// Package buildinfo reports the program version, distinguishing release
// builds from intermediate development builds.
package buildinfo

import (
	"runtime"
	"runtime/debug"
	"strings"
)

// Version is injected at link time for release and CI builds, e.g.
// -ldflags "-X github.com/cwchiu/fhl-bible-go/internal/buildinfo.Version=v0.2.0".
// It stays empty for plain `go build`, in which case Info falls back to the
// VCS information embedded by the Go toolchain.
var Version string

// Info returns the version display string: the injected Version when set,
// otherwise "dev (commit <short>, <date>[, dirty])" from embedded VCS info,
// or "dev (unknown)" when no VCS info is available.
func Info() string {
	settings := map[string]string{}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			settings[s.Key] = s.Value
		}
	}
	return format(Version, settings)
}

func format(version string, settings map[string]string) string {
	if version != "" {
		return version
	}
	rev := settings["vcs.revision"]
	if rev == "" {
		return "dev (unknown)"
	}
	if len(rev) > 7 {
		rev = rev[:7]
	}
	parts := []string{"commit " + rev}
	if t := settings["vcs.time"]; len(t) >= 10 {
		parts = append(parts, t[:10])
	}
	if settings["vcs.modified"] == "true" {
		parts = append(parts, "dirty")
	}
	return "dev (" + strings.Join(parts, ", ") + ")"
}

// MCPVersion returns a compact version for MCP serverInfo: the injected
// Version, "dev-<short commit>" for development builds with VCS info, or
// "dev".
func MCPVersion() string {
	if Version != "" {
		return Version
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" && s.Value != "" {
				rev := s.Value
				if len(rev) > 7 {
					rev = rev[:7]
				}
				return "dev-" + rev
			}
		}
	}
	return "dev"
}

// Line returns the full --version output line, e.g.
// "fhl-bible-go v0.2.0 (go1.27.0, linux/amd64)".
func Line() string {
	return "fhl-bible-go " + Info() + " (" + runtime.Version() + ", " + runtime.GOOS + "/" + runtime.GOARCH + ")"
}
