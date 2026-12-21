package config

import "testing"

func TestClearSlack(t *testing.T) {
	c := DefaultConfig()
	c.SlackEnabled, c.SlackToken, c.SlackAppToken = true, "xoxb-x", "xapp-x"
	c.SlackAllowedUsers, c.SlackAllowedUsersRaw = []string{"U1"}, "U1"
	c.SlackTokenInFile = true
	c.ClearSlack()
	if c.SlackEnabled || c.SlackToken != "" || c.SlackAppToken != "" ||
		c.SlackChannel != "" || c.SlackAllowedUsers != nil ||
		c.SlackAllowedUsersRaw != "" || c.SlackTokenInFile {
		t.Errorf("ClearSlack left state: %+v", c)
	}
	var nilCfg *Config
	nilCfg.ClearSlack() // не должно паниковать
}

func TestApplyFileConfig_Slack(t *testing.T) {
	c := DefaultConfig()
	users := []string{"U1", "U2"}
	fc := FileConfig{Slack: &FileSlackConfig{
		Enabled: boolPtr(true), Channel: str("C123"), AllowedUsers: &users,
	}}
	if err := ApplyFileConfig(c, fc); err != nil {
		t.Fatal(err)
	}
	if !c.SlackEnabled || c.SlackChannel != "C123" || len(c.SlackAllowedUsers) != 2 {
		t.Fatalf("overlay lost: %+v", c)
	}
	if c.SlackTokenInFile {
		t.Error("no tokens in file — flag must stay false")
	}
	// nil-поля не должны затирать значения.
	if err := ApplyFileConfig(c, FileConfig{Slack: &FileSlackConfig{}}); err != nil {
		t.Fatal(err)
	}
	if !c.SlackEnabled || c.SlackChannel != "C123" {
		t.Error("nil fields clobbered previous values")
	}
}

func TestApplyFileConfig_SlackTokensIgnoredButRecorded(t *testing.T) {
	c := DefaultConfig()
	fc := FileConfig{Slack: &FileSlackConfig{
		Enabled: boolPtr(true), Token: str("xoxb-file"), AppToken: str("xapp-file"),
	}}
	if err := ApplyFileConfig(c, fc); err != nil {
		t.Fatal(err)
	}
	if c.SlackToken != "" || c.SlackAppToken != "" {
		t.Error("tokens from the file must never reach Config")
	}
	if !c.SlackTokenInFile {
		t.Error("SlackTokenInFile must record the ignored fields")
	}
}
