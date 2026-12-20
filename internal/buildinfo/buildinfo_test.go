package buildinfo

import "testing"

func TestFormat(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		settings map[string]string
		want     string
	}{
		{"injected release", "v0.2.0", nil, "v0.2.0"},
		{"injected pr build", "pr-19-abc1234", map[string]string{"vcs.revision": "deadbeefcafe"}, "pr-19-abc1234"},
		{"dev with vcs", "", map[string]string{
			"vcs.revision": "abc1234def5678",
			"vcs.time":     "2026-12-20T11:00:00Z",
			"vcs.modified": "false",
		}, "dev (commit abc1234, 2026-12-20)"},
		{"dev dirty", "", map[string]string{
			"vcs.revision": "abc1234def5678",
			"vcs.time":     "2026-12-20T11:00:00Z",
			"vcs.modified": "true",
		}, "dev (commit abc1234, 2026-12-20, dirty)"},
		{"dev no vcs", "", map[string]string{}, "dev (unknown)"},
		{"dev nil settings", "", nil, "dev (unknown)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := format(tt.version, tt.settings); got != tt.want {
				t.Errorf("format(%q, %v) = %q, want %q", tt.version, tt.settings, got, tt.want)
			}
		})
	}
}

func TestMCPVersionInjected(t *testing.T) {
	old := Version
	Version = "v0.2.0"
	defer func() { Version = old }()
	if got := MCPVersion(); got != "v0.2.0" {
		t.Errorf("MCPVersion() = %q, want v0.2.0", got)
	}
	if got := Info(); got != "v0.2.0" {
		t.Errorf("Info() = %q, want v0.2.0", got)
	}
}
