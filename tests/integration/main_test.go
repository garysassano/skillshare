package integration

import (
	"os"
	"testing"
)

// hostHomeVars move an Agent's, Git's or skillshare's files away from HOME. The sandbox
// replaces HOME but passes the rest of the environment through, so a developer shell with
// CLAUDE_CONFIG_DIR or XDG_CONFIG_HOME set would point tests at that developer's real
// files. Tests that need one set it themselves, from Sandbox.MachineEnv or RunCLIEnv.
var hostHomeVars = []string{
	"CLAUDE_CONFIG_DIR", "CODEX_HOME", "COPILOT_HOME", "GROK_HOME", "HERMES_HOME",
	"OPENCODE_CONFIG", "OPENCODE_CONFIG_CONTENT", "OPENCODE_CONFIG_DIR",
	"PI_CODING_AGENT_DIR", "PI_CONFIG_DIR", "PI_CONFIG_FILES", "PI_PROFILE",
	"OMP_PROFILE", "OMO_CODING_AGENT_DIR", "SENPI_CODING_AGENT_DIR",
	"OPENCLAW_CONFIG_PATH", "OPENCLAW_HOME", "OPENCLAW_PROFILE", "OPENCLAW_STATE_DIR",
	"CLINE_DIR", "CLINE_DATA_DIR", "CLINE_MCP_SETTINGS_PATH",
	"GLAB_CONFIG_DIR", "DSH_HOME", "HERDR_APP_HOME",
	"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME",
	"GIT_CONFIG_GLOBAL", "SKILLSHARE_CONFIG",
}

func TestMain(m *testing.M) {
	for _, name := range hostHomeVars {
		os.Unsetenv(name)
	}
	os.Exit(m.Run())
}
