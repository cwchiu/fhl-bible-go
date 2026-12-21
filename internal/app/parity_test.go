package app

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/cwchiu/fhl-bible-go/internal/mcp"
)

// TestCLIAndMCPCommandParity guards the invariant that every CLI subcommand
// has a matching MCP tool and vice versa (name layer only; parameters are
// intentionally not compared). CLI hyphens normalize to MCP underscores
// (commentary-search <-> commentary_search). The only allowlisted asymmetry
// is the "mcp" subcommand, which starts the server itself; --version is a
// flag, not a subcommand, so it never enters the commands list.
func TestCLIAndMCPCommandParity(t *testing.T) {
	allowlist := map[string]bool{"mcp": true}

	cli := map[string]string{} // normalized tool name -> CLI command
	for _, cmd := range commands {
		if allowlist[cmd] {
			continue
		}
		normalized := strings.ReplaceAll(cmd, "-", "_")
		if prev, dup := cli[normalized]; dup {
			t.Errorf("CLI commands %q and %q both normalize to MCP tool name %q", prev, cmd, normalized)
		}
		cli[normalized] = cmd
	}

	tools := map[string]bool{}
	for _, name := range mcp.ToolNames() {
		if tools[name] {
			t.Errorf("duplicate MCP tool name %q", name)
		}
		tools[name] = true
	}

	for normalized, cmd := range cli {
		if !tools[normalized] {
			t.Errorf("CLI command %q has no matching MCP tool %q: add the tool or remove the command", cmd, normalized)
		}
	}
	for name := range tools {
		if _, ok := cli[name]; !ok {
			t.Errorf("MCP tool %q has no matching CLI command %q: add the command or remove the tool", name, strings.ReplaceAll(name, "_", "-"))
		}
	}
}

// TestCommandsDispatchAndUsage keeps the commands list honest: every listed
// command must actually dispatch in Run (not fall through to unknown
// command) and must appear in the root usage text.
func TestCommandsDispatchAndUsage(t *testing.T) {
	var usage bytes.Buffer
	printRootUsage(&usage)
	for _, cmd := range commands {
		if !strings.Contains(usage.String(), cmd) {
			t.Errorf("root usage does not mention command %q", cmd)
		}

		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{cmd, "--help"}, &stdout, &stderr, Dependencies{})
		if strings.Contains(stderr.String(), "unknown command") {
			t.Errorf("command %q listed in commands but Run reports unknown command", cmd)
		}
		if code != 0 {
			t.Errorf("command %q --help exit code = %d, want 0 (stderr: %s)", cmd, code, stderr.String())
		}
	}
}
