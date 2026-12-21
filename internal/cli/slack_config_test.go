package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

const slackFileJSON = `{
  "slack": {"enabled": true, "channel": "C123", "allowedUsers": ["U1","U2"]},
  "profiles": {
    "auto":  {"mode":"auto","alias":"auto","model":"~/GGUF/a.gguf"},
    "coder": {"alias":"coder","model":"~/GGUF/c.gguf"}
  }
}`

func slackCfgFile(t *testing.T) (home, path string) {
	t.Helper()
	home = t.TempDir()
	path = filepath.Join(home, "config.json")
	if err := os.WriteFile(path, []byte(slackFileJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	return home, path
}

func TestParseFlags_SlackFromFile(t *testing.T) {
	t.Setenv("SLACK_BOT_TOKEN", "xoxb-env")
	t.Setenv("SLACK_APP_TOKEN", "xapp-env")
	home, path := slackCfgFile(t)
	var buf bytes.Buffer
	cfg, err := ParseFlagsWithHome([]string{"-config", path}, &buf, home)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.SlackEnabled || cfg.SlackChannel != "C123" || len(cfg.SlackAllowedUsers) != 2 {
		t.Fatalf("file settings lost: %+v", cfg)
	}
	if cfg.SlackToken != "xoxb-env" || cfg.SlackAppToken != "xapp-env" {
		t.Error("tokens must come from the environment")
	}
	if cfg.SlackEnabledFromCLI {
		t.Error("file enablement must not look like a CLI flag")
	}
}

// Regression guard: корневая секция slack не должна попадать в каталог,
// иначе ValidateConfig(pc) отбросит все профили и роутер останется без пресета.
func TestParseFlags_SlackNotInheritedByProfiles(t *testing.T) {
	t.Setenv("SLACK_BOT_TOKEN", "xoxb-env")
	t.Setenv("SLACK_APP_TOKEN", "xapp-env")
	home, path := slackCfgFile(t)
	var buf bytes.Buffer
	cfg, err := ParseFlagsWithHome([]string{"-config", path}, &buf, home)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Profiles) == 0 {
		t.Fatal("catalog is empty")
	}
	for alias, pc := range cfg.Profiles {
		if pc.SlackEnabled || pc.SlackToken != "" || pc.SlackChannel != "" {
			t.Errorf("catalog[%s] carries Slack settings: %+v", alias, pc)
		}
		if err := ValidateConfig(pc); err != nil {
			t.Errorf("catalog[%s] must validate without Slack tokens: %v", alias, err)
		}
	}
}

func TestParseFlags_SlackCLIOverridesFile(t *testing.T) {
	home, path := slackCfgFile(t)
	var buf bytes.Buffer
	cfg, err := ParseFlagsWithHome([]string{"-config", path,
		"-slack=false", "-slack-channel", "C999", "-slack-allowed-users", ""}, &buf, home)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SlackEnabled {
		t.Error("-slack=false must disable a file-enabled integration")
	}
	if cfg.SlackChannel != "C999" {
		t.Errorf("channel = %q, want the CLI value", cfg.SlackChannel)
	}
	if len(cfg.SlackAllowedUsers) != 0 {
		t.Error("an explicit empty CLI list must clear the file list")
	}
	if !cfg.SlackEnabledFromCLI || !cfg.SlackAllowedUsersFromCLI {
		t.Error("CLI origin flags not recorded")
	}
}
