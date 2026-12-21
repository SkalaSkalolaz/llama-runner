# Дизайн-документ: интеграция со Slack (`-slack`)

Статус: реализовано (шаги 1–10 плана завершены)
Дата: 2026-12-20 (черновик v1, architect) · 2026-12-21 (реализация)
Модель: qwen4-deep (архитектура) · qwen4-coder (реализация)

## 1. Назначение

Флаг `-slack` включает двустороннюю интеграцию с Slack. Бот подключается через
Socket Mode (WebSocket, без публичного URL) и работает в двух режимах:

- **AUTO** — запускается вместе с `-p auto`: бот получает события хода задачи
  от оркестратора и позволяет управлять выполнением удалённо
  (`/llama status|pause|resume|abort|retry|skip`). Команды переключения модели
  нет: в auto-режиме моделью владеет оркестратор (каждый шаг исполняется на
  своей модели из плана), `/llama switch` отклоняется с пояснением.
- **CHAT** — запускается без `-p auto`: бот служит чат-интерфейсом к LLM
  через уже запущенный proxy (`/llama ask|chat|model|clear`).

Бот **не является критичным путём**: ошибка подключения к Slack — WARNING,
llama-runner продолжает работу без него.

Ограничения комбинаций (отклоняются валидацией, код 2):
- `-slack` + `-server` — в этом режиме нет ни прокси, ни оркестратора;
- `-slack` + `-plan-only` — dry-run завершается до подключения бота.

## 2. Архитектура

```
llama-runner -slack [-p auto -task "..."]
        │
        ▼
┌─────────────────────────────────────────────────┐
│ internal/slack/  (новый пакет)                  │
│                                                 │
│  bot.go      Socket Mode: connect/reconnect/    │
│              shutdown, dispatch событий         │
│  chat.go     ChatAdapter: история тредов (FIFO) │
│  commands.go маршрутизация /llama-команд        │
│              по режиму (ModeAuto / ModeChat)    │
│  events.go   подписка на orchestrator.Hooks,    │
│              форматирование уведомлений         │
│  adapter.go  мост к внутренностям (Adapter)     │
│  format.go   mrkdwn/blocks/кнопки, маскирование │
└─────────────────────────────────────────────────┘
        │ Adapter
        ▼
┌────────────────────┐   ┌────────────────────────┐
│ orchestrator       │   │ proxy (уже запущен)    │
│ + Hooks (события)  │   │ + ChatAdapter          │
│ + Control          │   │   (ask/model/switch)   │
│   (pause/resume/   │   └────────────────────────┘
│    abort/retry/    │
│    skip)           │
└────────────────────┘
```

Поток данных:

- AUTO: `orchestrator.Run` → `Hooks.On*` → `events.go` → Slack-канал.
  Команды: Slack → `commands.go` → `Adapter` → `orchestrator.Control`.
- CHAT: Slack → `commands.go` → `Adapter.Ask` → proxy → llama-server → ответ
  в тред Slack.

## 3. Интерфейсы

### 3.1. `orchestrator.Hooks` — события прогона

Добавляется в `internal/orchestrator`. Вызывается последовательно из одного
Run-цикла; реализации не требуются потокобезопасными. `nil` Hooks отключают
уведомления (обратная совместимость: существующие вызовы `Run` не меняются).

```go
// Hooks receives lifecycle events of one run. All methods are called from
// the orchestrator's scheduling goroutine, sequentially. A nil Hooks in
// Options disables notifications entirely.
type Hooks interface {
    // OnRunStarted fires once before the first wave.
    OnRunStarted(task string, plan planner.Plan)
    // OnStepStarted fires before a step is dispatched to its model.
    OnStepStarted(step planner.Step, alias string)
    // OnStepFinished fires after a step completes (OK or not).
    OnStepFinished(result StepResult)
    // OnRunCompleted fires after the last wave, before Run returns.
    OnRunCompleted(result Result)
}
```

Точка внедрения: новое поле `Hooks Hooks` в `Options`. Вызовы — в существующих
точках цикла `Run` (перед/после волны, после каждого `StepResult`).

### 3.2. `orchestrator.Control` — внешнее управление прогоном

Run-цикл уже проверяет `ctx.Err()` между волнами — abort реализуется через
отмену context. Pause/retry/skip требуют опроса канала команд между волнами.

```go
// Control allows external (e.g. Slack) control of a running orchestrator.
// It is safe for concurrent use: commands are sent from the Slack goroutine
// and polled by the scheduling goroutine between waves.
type Control struct {
    pause  atomic.Bool
    abort  atomic.Bool
    resume chan struct{}   // закрывается при Resume/Abort
    cmds   chan controlCmd // retry/skip
}

type controlCmd struct {
    kind   string // "retry" | "skip"
    stepID string
}

func NewControl() *Control
func (c *Control) Pause()
func (c *Control) Resume()          // будит Run-цикл
func (c *Control) Abort()           // = cancel(ctx) + будит Run-цикл
func (c *Control) Retry(stepID string) error
func (c *Control) Skip(stepID string) error
func (c *Control) Paused() bool
```

Семантика в Run-цикле (между волнами):

1. `Paused() == true` → ждать на `resume` до Resume/Abort/отмены ctx.
2. Команды из `cmds`: `retry` — удалить шаг из `byID` (повторить),
   `skip` — пометить шаг выполненным с `OK=false, kind=skipped`.
3. `abort` → существующий путь `ctx.Err() != nil` → `failed = true`.

Новое поле в `Options`: `Control *Control` (nil = управление отключено).

### 3.3. `slack.Adapter` — мост к llama-runner

Единственный интерфейс, который видит бот. Реализация (`adapter.go`)
делегрует оркестратору и proxy.

```go
// Adapter is the bridge between the Slack bot and llama-runner internals.
// ModeAuto uses the orchestration methods; ModeChat uses the chat methods.
type Adapter interface {
    // --- AUTO mode ---
    Status() (Status, error)
    Pause() error
    Resume() error
    Abort() error
    Retry(stepID string) error
    Skip(stepID string) error

    // --- CHAT mode ---
    Ask(ctx context.Context, prompt string) (string, error)
    Models() []string
    CurrentModel() string
    SwitchModel(ctx context.Context, alias string) error
}

// Status — неизменяемый снимок прогона для форматтера.
type Status struct {
    Task        string
    Running     bool
    Paused      bool
    StepDone    int
    StepTotal   int
    CurrentStep string
    CurrentAlia string
    Duration    time.Duration
}
```

`StatusInfo` (адаптерный снимок с мьютексом) — внутренняя структура,
общая между event-мостом (пишет `orchestrator.Hooks`) и адаптером (читает
`/llama status`).

Реализация CHAT-методов идёт через proxy (он всегда запущен и знает
активную модель в router-режиме): `Ask` — POST на Anthropic-эндпоинт proxy
с моделью `llama-server`; `SwitchModel` — POST на `/internal/switch`
(горячая замена, не перезапуск сервера); `CurrentModel` — GET
`/internal/model` (источник истины об активной модели). Прямой вызов
llama-server не используется, чтобы не дублировать маршрутизацию.

### 3.4. `slack.Bot` — жизненный цикл

```go
type Mode int

const (
    ModeAuto Mode = iota // запущен с -p auto
    ModeChat             // запущен без -p auto
)

type Bot struct {
    api     *slack.Client
    socket  *socketmode.Client
    adapter Adapter
    mode    Mode
    channel string
    users   map[string]bool // allowlist; пустая = разрешено всем
}

func NewBot(cfg BotConfig, adapter Adapter, mode Mode) (*Bot, error)
func (b *Bot) Run(ctx context.Context) error // блокирует до отмены ctx
```

`Run` подключается в Socket Mode, рассылает приветственное сообщение в канал,
затем в цикле читает `socket.Events`: `SlashCommand` → `commands.go`,
`Interactive` (кнопки) → действия, `EventsAPI` (сообщения) → тред-контекст
CHAT-режима. Reconnect — экспоненциальная задержка (1s, 2s, 4s … max 30s).
Ошибка первого подключения — WARNING в stderr, `Run` возвращает nil (бот не
фатален).

## 4. Флаги и конфигурация

### 4.1. CLI-флаги (`internal/cli/parse.go`)

| Флаг | Тип | Env | По умолчанию | Описание |
|------|-----|-----|--------------|----------|
| `-slack` | bool | — | false | включить интеграцию |
| `-slack-token` | string | `SLACK_BOT_TOKEN` | — | bot token (`xoxb-`) |
| `-slack-app-token` | string | `SLACK_APP_TOKEN` | — | app-level token (`xapp-`, Socket Mode) |
| `-slack-channel` | string | — | `#llama-runner` | канал уведомлений |
| `-slack-allowed-users` | string | — | — | список user ID через запятую; пусто = всем (WARNING) |

Валидация (`cli.ValidateConfig`): при `-slack` обязательны token И app-token
(из флагов или env); иначе — ошибка (код 2), как у других обязательных
параметров. Токены в config-файле игнорируются с предупреждением (см. 4.2).
Комбинации `-slack` + `-server` и `-slack` + `-plan-only` отклоняются
(код 2): в первом режиме нет ни прокси, ни оркестратора, второй завершается
до подключения бота.

### 4.2. Секция `slack` в config-файле (`internal/config/config_file.go`)

```json
{
  "slack": {
    "enabled": true,
    "channel": "#llama-runner",
    "allowedUsers": ["U0123ABC", "U0456DEF"]
  }
}
```

```go
// FileConfig
Slack *FileSlackConfig `json:"slack,omitempty"`

type FileSlackConfig struct {
    Enabled      *bool    `json:"enabled,omitempty"`
    Channel      *string  `json:"channel,omitempty"`
    AllowedUsers *[]string `json:"allowedUsers,omitempty"`
    // Token/AppToken намеренно отсутствуют: секреты только из env/флагов.
    // Если пользователь положил их в файл — ApplyFileConfig выдаёт WARNING.
}
```

Precedence: CLI > config-файл > defaults (существующая цепочка не меняется).

### 4.3. Поля `Config` (`internal/config/config.go`)

```go
// Slack integration
SlackEnabled      bool
SlackToken        string   // из -slack-token или SLACK_BOT_TOKEN
SlackAppToken     string   // из -slack-app-token или SLACK_APP_TOKEN
SlackChannel      string
SlackAllowedUsers []string
```

## 5. Протокол команд

### 5.1. AUTO-режим

| Команда | Действие | Ответ бота |
|---------|----------|------------|
| `/llama status` | `Adapter.Status()` | прогресс, текущий шаг, модель, длительность |
| `/llama pause` | `Adapter.Pause()` | подтверждение; следующая волна не стартует |
| `/llama resume` | `Adapter.Resume()` | подтверждение; цикл продолжается |
| `/llama abort` | `Adapter.Abort()` | подтверждение; отмена ctx, прогон останавливается |
| `/llama retry <step-id>` | `Adapter.Retry(id)` | шаг повторится в следующей волне |
| `/llama skip <step-id>` | `Adapter.Skip(id)` | шаг помечен пропущенным |
| `/llama help` | — | список команд |

Команды `switch` в AUTO-режиме нет: моделью владеет оркестратор, ручное
переключение отклоняется сообщением «в auto-режиме моделью владеет
оркестратор…» (`MsgErrSlackSwitchAuto`).

Кнопки в сообщении об ошибке шага: `[🔄 Retry] [⏭️ Skip] [🛑 Abort]` —
`Interactive`-колбэк вызывает те же методы Adapter.

### 5.2. CHAT-режим

| Команда | Действие | Ответ бота |
|---------|----------|------------|
| `/llama ask <вопрос>` | `Adapter.Ask(ctx, prompt)` | ответ модели в тред (стриминг не используется — один ответ) |
| `/llama chat <сообщение>` | то же, контекст — тред Slack | ответ в тред |
| `/llama model` | `Adapter.Models()` | список моделей + активная |
| `/llama model <alias>` | `Adapter.SwitchModel(alias)` | подтверждение |
| `/llama clear` | сброс контекста треда | подтверждение |
| `/llama help` | — | список команд |

Контекст диалога: каждое сообщение `/llama chat` привязано к `thread_ts`;
adapter хранит историю треда в памяти (ограничение: N=20 сообщений, FIFO,
реализовано в `ChatAdapter.Chat`). `/llama ask` всегда без контекста
(одноразовый вопрос). `/llama clear` сбрасывает историю всех тредов
(`ContextClearer`).

Техническая деталь: slash-команда Slack не несёт `thread_ts` — контекст
треда берётся из `message`-событий (`EventTypeEventsAPI`): реплика в треде
от разрешённого пользователя в канале бота обрабатывается как ход диалога,
ответ публикуется в том же треде (`SendInThread`).

## 6. Протокол событий (AUTO → Slack)

| Событие Hooks | Сообщение |
|---------------|-----------|
| `OnRunStarted` | «🚀 Запуск: <task>», число шагов, план (кратко) |
| `OnStepStarted` | «▶️ Шаг <i>/<n>: <goal> (<alias>)» |
| `OnStepFinished` OK | «✅ Шаг <i>/<n> завершён (<alias>, <duration>)», output-саммари |
| `OnStepFinished` !OK | «❌ Шаг <i>/<n> провален», ошибка, кнопки Retry/Skip/Abort |
| `OnRunCompleted` | «🎉 Прогон завершён»: успех/провал, длительность, модели |

Формат: Slack mrkdwn; длинные output обрезаются до 2000 символов (лимит
Slack-сообщения) с ссылкой на лог-файл. Все строки — через `internal/i18n`
(EN/RU), как в остальном проекте.

## 7. Безопасность

1. **Токены** — только env (`SLACK_BOT_TOKEN`, `SLACK_APP_TOKEN`) или флаги.
   В config-файле не хранятся; при обнаружении полей token/appToken в файле —
   WARNING и игнор.
2. **Allowlist** — `-slack-allowed-users` / `slack.allowedUsers`; пустой
   список = разрешено всем, но бот пишет WARNING при старте. Команды от
   неразрешённых пользователей отклоняются с ответом «нет прав».
3. **Аудит** — каждая команда логируется (user, команда, аргументы, время)
   в stderr (`MsgSlackAudit`, формат `[slack] пользователь=… команда=…
   аргументы=… время=…`); пишется до проверки allowlist, поэтому отклонённые
   команды тоже оставляют след. Отдельный writer задаётся `BotConfig.Audit`.
4. **Маскирование** — format.go не пропускает в сообщения строки, похожие на
   токены (`xoxb-`, `xapp-`, `sk-`), и содержимое credentials-файла.
5. **Socket Mode** — нет входящих портов; соединение исходящее (WebSocket
   client), что безопасно за NAT/firewall.

## 8. Обработка ошибок и деградация

- Ошибка подключения к Slack при старте → WARNING в stderr, llama-runner
  работает как обычно (бот опционален).
- Обрыв соединения в рантайме → reconnect с экспоненциальной задержкой;
  пропущенные за время обрыва события не доставляются (journal — источник
  истины, `/llama status` покажет актуальное состояние).
- Ошибка Adapter-метода → бот отвечает текстом ошибки, прогон не прерывается.
- Graceful shutdown: SIGTERM/SIGTERM→SIGKILL (существующий координатор)
  отменяет ctx бота; Socket Mode закрывается корректно.

## 9. Стратегия тестирования

- **Юнит** (`internal/slack/*_test.go`): парсинг команд, allowlist,
  форматирование (обрезка, mrkdwn, маскирование), маршрутизация по режимам,
  аудит-логирование, история тредов (FIFO, clear), предикат тред-хода
  (`chatTurn`).
- **Оркестратор**: тесты Control — pause/resume/abort/retry/skip между
  волнами, `Reset` между прогонами, под `-race` (команды шлются из другого
  горутинного контекста).
- **Интеграционные**: mock Slack API через `httptest` (Socket Mode
  абстрагирован интерфейсом в bot.go), mock Adapter; проверка полного цикла
  «событие → сообщение» и «команда → действие»; тесты прокси-эндпоинтов
  `/internal/switch` и `/internal/model`.
- **Существующие тесты не ломаются**: Hooks/Control в Options опциональны
  (nil = no-op), сигнатуры `Run` не меняются.

## 10. Открытые вопросы (решены до реализации)

1. **Зависимость `github.com/slack-go/slack`** — подтверждена пользователем:
   `v0.36.0` в `go.mod`/`go.sum`. Альтернатива без зависимостей (только
   исходящие webhook'и) не покрывает команды и отклонена.
2. **App-level token** — пользователь создаёт его в Slack App Manager
   (scope `connections:write`); без него Socket Mode не подключится.
   Задокументировано в README (раздел Slack).
3. **История треда в CHAT-режиме** — хранится в памяти (FIFO, N=20),
   реализовано в `ChatAdapter.Chat`/`ClearThread`/`ClearContext`.
4. **`/llama switch` в AUTO-режиме** — убран из help и отклоняется
   конкретным сообщением (`MsgErrSlackSwitchAuto`): моделью владеет
   оркестратор, каждый шаг исполняется на своей модели из плана.
5. **`-slack` + `-server` / `-plan-only`** — запрещены валидацией
   (`MsgErrSlackServerOnly`, `MsgErrSlackPlanOnly`): в этих режимах боту
   нечего обслуживать.

## 11. Критерии готовности шага 1

- [x] Интерфейсы `Hooks`, `Control`, `Adapter`, `Bot` определены (§3).
- [x] Схема флагов и конфига согласована с существующей цепочкой precedence (§4).
- [x] Протоколы команд и событий описаны для обоих режимов (§5–6).
- [x] Безопасность и деградация описаны (§7–8).
- [x] Стратегия тестирования определена (§9).
- [x] Открытые вопросы вынесены (§10).

## 12. Реализация (шаги 2–10)

Реализовано на `qwen4-coder` (горячая замена, параллельно по шагам):

- **Шаг 2 — wiring**: `internal/app/slackbot.go` (seam `newSlackBot`),
  `runExecute`/`runInteractive` принимают `orchestrator.Hooks` +
  `*orchestrator.Control`; AUTO-ветка `run.go` создаёт Control/StatusInfo/
  AutoAdapter и стартует бота, CHAT-ветка — ChatAdapter + proxySwapper.
- **Шаг 3 — proxy**: `GET /internal/model` (активная модель),
  `internal/app/proxyswapper.go` (ChatSwapper → `/internal/switch`).
- **Шаг 4 — треды**: `ChatAdapter.Chat`/`ClearThread`/`ClearContext`
  (FIFO N=20), `SendInThread`, обработка `EventTypeEventsAPI` + предикат
  `chatTurn`.
- **Шаг 5 — switch AUTO**: `AutoAdapter.SwitchModel` → `MsgErrSlackSwitchAuto`,
  команда убрана из help.
- **Шаг 6 — мелочи**: аудит-лог (`MsgSlackAudit`), `Control.Reset`,
  `SetFinished` сбрасывает paused, NoTask-сообщение при nil Control,
  уведомления о подключении, устранён двойной clip.
- **Шаги 7–8 — справка и конфиг**: флаги Slack в `usage.go` (RU/EN),
  секция `slack` в `examples/config.example.json` и heredoc `install.sh`.
- **Шаг 9 — документация**: README.md / README_RU.md (раздел Slack),
  CHANGELOG.md, этот документ.
- **Шаг 10 — проверки**: `gofmt -l .` пусто, `go build ./...`,
  `go vet ./...`, `go test -race -cover ./...` — все зелёные.
