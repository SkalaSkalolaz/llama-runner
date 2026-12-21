package config

// Этот модуль отвечает за одно: Slack — интеграция уровня ПРОЦЕССА, а не
// модели. Бот стартует один раз из run-конфига (internal/app); профиль
// каталога — описание запуска одной модели и не должен ни стартовать бота,
// ни наследовать требования корня к токенам.

// ClearSlack removes every Slack setting from cfg.
//
// Зачем: cli.ParseFlagsWithHome собирает каждый профиль каталога как
// DefaultConfig + КОРЕНЬ файла + секция профиля, поэтому корневая секция
// "slack": {"enabled": true} попадает на каждого воркера. Токены же
// резолвятся только на run-конфиге (флаги/env), и ValidateConfig отклонил
// бы каждый профиль за отсутствующий bot token — run() вычистил бы весь
// каталог, оставив роутер с пустым пресетом.
//
// Nil-safe: вызывающему не нужна проверка.
func (c *Config) ClearSlack() {
	if c == nil {
		return
	}
	c.SlackEnabled = false
	c.SlackToken = ""
	c.SlackAppToken = ""
	c.SlackChannel = ""
	c.SlackAllowedUsers = nil
	c.SlackAllowedUsersRaw = ""
	c.SlackTokenInFile = false
}
