# README_RU.md

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8.svg)](https://go.dev/)
[![Tests](https://img.shields.io/badge/tests-135%2B-brightgreen.svg)](#разработка)
[![Race](https://img.shields.io/badge/race-clean-brightgreen.svg)](#разработка)
[![License](https://img.shields.io/badge/License-BSD_3--Clause-blue.svg)](LICENSE)
[![CI](https://github.com/SkalaSkalolaz/llama-runner/actions/workflows/ci.yml/badge.svg)](https://github.com/SkalaSkalolaz/llama-runner/actions/workflows/ci.yml)

**Русский** · [English](README.md)

Локальный лаунчер: запускает `llama-server` с GGUF-моделью и автоматически открывает
кодинг-агент — по умолчанию **OpenCode**, либо **Claude Code** через `-claude` —
привязанный к этому серверу. При закрытии агента сервер останавливается.

## Установка

Одной командой (Go не требуется):
```sh
curl -fsSL https://raw.githubusercontent.com/SkalaSkalolaz/llama-runner/master/install.sh | sh
```

С параметрами:
```sh
curl -fsSL .../install.sh | sh -s -- --version v1.15.0 --with-agents --with-default-model
```

Installer помещает бинарь в `~/.local/bin/`, создаёт конфиг-директории,
проверяет SHA-256, опционально устанавливает агентские файлы и скачивает
маленькую модель Qwen (~400 МБ). Никогда не запускает sudo и не трогает
пути за пределами `$HOME`.

**Примечание:** `mcp-search-server` (для `-webui-mcp-proxy`) — отдельный проект:
https://github.com/SkalaSkalolaz/mcp-search-server

## Быстрый старт

```bash
git clone https://github.com/SkalaSkalolaz/llama-runner.git
cd llama-runner
go build -o llama-runner ./cmd/llama-runner
./llama-runner                  # llama-server + OpenCode (агент по умолчанию)
./llama-runner -claude          # llama-server + Claude Code
./llama-runner -server          # только llama-server
./llama-runner -webui-mcp-proxy # + поисковый MCP-сервер
```

## Возможности

- **Двойной агент:** по умолчанию OpenCode, `-claude` включает Claude Code — один
  лаунчер, два фронтенда, тот же хот-свап и авто-оркестрация
- **Автоматический режим:** профиль с `"mode": "auto"` — планировщик: разбивает задачу
  на шаги, выбирает модели из `profiles`, оркестратор исполняет с hot-swap
- **Повторы шагов:** `-max-retries N` (0..5) повторяет провалившиеся шаги с контекстом ошибки
- **Карта проекта:** `-repo-map` добавляет контекст рабочей директории в промпт планировщика
- **Preflight плана:** `-preflight` проверяет verify-команды и артефакты до исполнения
- **Гибридный режим:** прокси маршрутизирует между локальным llama-server (нативный Anthropic API)
  и внешним OpenAI-совместимым API
- **Автозагрузка:** `-download` скачивает GGUF-модели (single или sharded) перед запуском
- **MCP-прокси:** `-webui-mcp-proxy` запускает поисковый сервер с CORS-прокси
- **Спекулятивное декодирование:** `-spec-type`, `-spec-draft-model` и др.
- **Мультимодальность:** `-mmproj` для vision-проектора, `-mmproj-url` для удалённого
  проектора, `-download-mmproj` для загрузки проектора перед запуском, `-openai-vision`
  для внешних vision-провайдеров
- **Диагностика vision:** `-doctor` предупреждает, когда vision-модель не имеет проектора
  или когда проектор установлен для не-vision архитектуры
- **Интеграция со Slack:** `-slack` — бот Socket Mode: уведомления о ходе выполнения
  и удалённое управление в auto-режиме, чат-интерфейс к локальной модели иначе
- **Алиас модели:** `-alias` устанавливает `--alias` llama-server и имя модели в списке агента
- **Чат-шаблон:** `-chat-template "auto"` или явный путь
- **Управление размышлениями:** `-reasoning` и `-reasoning-budget`
- **Логи с ротацией:** ротация по размеру в `~/.cache/llama-runner/`
- **Конфиг-файл:** `~/.config/llama-runner/config.json` с профилями
- **Per-model parallel:** задаётся per-profile, CLI `-model` сбрасывает в `"1"`
- **`-doctor`:** диагностика без запуска процессов (код выхода 0, если все проверки
  пройдены; 1, если путь отсутствует или бинарь агента не найден; 2 при невалидном конфиге)
- **Корректная остановка:** Ctrl-C/SIGTERM с эскалацией SIGTERM → SIGKILL

## Агенты (OpenCode и Claude Code)

llama-runner поднимает кодинг-агент поверх llama-server. По умолчанию это
**OpenCode**; ключ `-claude` (или `-agent claude`) включает Claude Code.

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-agent` | `opencode` | Агент: `opencode` или `claude` |
| `-claude` | | Синоним `-agent claude` |
| `-agent-bin` | `opencode` / `claude` | Бинарь агента; ищется в `PATH`, затем в `~/.opencode/bin` и др. |
| `-agent-dir` | текущий каталог | Рабочая директория агента |
| `-agent-config-project` | `false` | Писать `opencode.json` в рабочий каталог агента |
| `-agent-config-keep` | `false` | Не удалять сгенерированный конфиг при выходе |
| `-claude-bin` / `-claude-dir` | | Устаревшие алиасы `-agent-bin` / `-agent-dir` |

### Конфиг для OpenCode

Руннер генерирует `opencode.json` в
`~/.cache/llama-runner/opencode/<hash>/` и передаёт его через
`OPENCODE_CONFIG_DIR` и `OPENCODE_CONFIG`. На каждый алиас из `profiles`
создаётся модель `llama/<алиас>`; `limit.context` равен контексту на слот;
`small_model` прибита к алиасу запуска, чтобы фоновый трафик не вызывал
переключений. MCP-серверы (`search`, `switch_model`) регистрируются в конфиге.

| Поле конфига | По умолчанию | Описание |
|--------------|--------------|----------|
| `opencodeSchema` | `provider` | Схема: `provider`+`npm` или `providers`+`package` |
| `opencodeConfigName` | `opencode.json` | Имя файла конфига |
| `opencodeInteractiveArgs` | `--standalone` | Шаблон argv для TUI |
| `opencodeStepArgs` | `--standalone run --auto --archived --model {model} {prompt}` | Шаблон argv для шага |

`{model}` и `{prompt}` подставляются целиком: промпт с пробелами не
разбивается на несколько аргументов. `--standalone` обязателен: без него
OpenCode подключается к фоновому сервису, который не видит сгенерированный
конфиг.

### Задача планировщика

`-task` принимает литерал, путь к файлу с заданием или `-` (чтение из
stdin); `-task-file` — явная форма. Для файла: лимит 1 MiB, бинарное и
пустое содержимое отклоняется.

### Почему `--tools` выключен для OpenCode

OpenCode передаёт свои инструменты в теле запроса и исполняет их сам;
встроенные инструменты llama-server перехватили бы эти вызовы. Для
OpenCode флаг не передаётся, если не задан явно. Для Claude Code поведение
прежнее.

### Статус-лайн

`-statusline` работает только с `-agent claude`: он генерирует сниппет для
`~/.claude/settings.json`, у OpenCode аналога нет.

## Флаги

### Сервер и llama.cpp
| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-model` | `~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf` | Путь к GGUF |
| `-bin` | `~/.local/bin/llama-server` | Путь к llama-server |
| `-host` / `-port` | `127.0.0.1` / `8080` | Адрес сервера |
| `-dir` | текущая директория | Рабочая директория llama-server |
| `-alias` | из `-model` или конфига | Алиас модели |
| `-c` / `-b` / `-ub` | `65536` / `2048` / `1024` | Контекст / батч / микро-батч |
| `-parallel` | `1` | Параллельные слоты (per-profile) |
| `-ngl` | — | Слои на GPU |
| `-mmproj` | — | Мультимодальный проектор (локальный путь) |
| `-mmproj-url` | — | URL проектора (llama-server скачает при загрузке) |
| `-download-mmproj` | | Скачать проектор: `<директория><URL>` |
| `-reasoning` / `-reasoning-budget` | — | Режим / бюджет размышлений |
| `-spec-*` | — | Спекулятивное декодирование |
| `-chat-template` | `auto` | Шаблон чата (`auto` / путь / `""`) |
| `-fa` / `-fit` / `-lv` | — | Flash attention / fit-режим / уровень логов |

### Агент (OpenCode / Claude Code)
| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-server` | | Только llama-server (режим 1: без прокси, `/health` не ожидается, логи в stdout/stderr; `-log-file`/`-quiet-server`/`-ready-timeout` игнорируются; код выхода 0 при штатном сигнале) |
| `-agent-dir` | текущая директория | Рабочая директория агента |
| `-claude-bin` / `-claude-dir` | | Устаревшие алиасы `-agent-bin` / `-agent-dir` |
| `-ready-timeout` | `180s` | Таймаут `/health` |
| `-log-file` | `~/.cache/llama-runner/llama-server.log` | Файл логов |
| `-log-max-mb` / `-log-keep` | `50` / `5` | Ротация логов |
| `-max-retries` | `0` | Повторы шагов (0..5) |
| `-stream-output` | `false` | Живой вывод шагов в терминал |
| `-resume` | `false` | Продолжить последний прогон из журнала |

### Внешний провайдер (гибридный режим)
| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-openai` | | URL OpenAI-совместимого API |
| `-key` | | API-ключ (`none` или `""` = без авторизации) |
| `-model-openai` | | Имя внешней модели |
| `-openai-path` | `/chat/completions` | Суффикс пути (`""` для OVH/VLM.run) |
| `-openai-vision` | `false` | Внешний провайдер принимает изображения (конвертирует в `image_url`) |
| `-proxy-addr` | `127.0.0.1:8082` | Адрес локального прокси |
| `-proxy-token` | | Токен авторизации прокси |

### Конфиг и диагностика
| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-config` | `~/.config/llama-runner/config.json` | Конфиг-файл (`""` = не читать) |
| `-download` | | Скачать модель: `<директория><URL>` |
| `-p` | | Имя профиля |
| `-task` | | Задача для планировщика (auto-режим) |
| `-plan-only` | | Только построить план, без исполнения |
| `-repo-map` | `false` | Карта проекта в промпт планировщика |
| `-preflight` | `false` | Проверка плана до исполнения |
| `-doctor` | | Только диагностика |
| `-update` | | Обновить llama.cpp и выйти |
| `-restart` | `false` | Переключение моделей через полный перезапуск llama-server (по умолчанию — горячая замена) |
| `-models-max` | `1` | Макс. моделей в памяти (LRU) |
| `-models-memory-margin` | | Резерв памяти для моделей (МБ) |
| `-models-autoload` | `true` | Автозагрузка моделей при первом запросе |
| `-models-dir` | | Директория INI-пресетов (вместо `--models-preset`) |
| `-sleep-idle-seconds` | | Засыпание через N секунд простоя |
| `-switch-tool` | `false` | MCP-инструмент `switch_model` для LLM |

### Slack
| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-slack` | `false` | Включить интеграцию со Slack (бот Socket Mode) |
| `-slack-token` | `$SLACK_BOT_TOKEN` | Bot token (`xoxb-`) |
| `-slack-app-token` | `$SLACK_APP_TOKEN` | App-level token (`xapp-`, Socket Mode) |
| `-slack-channel` | `#llama-runner` | Канал для уведомлений |
| `-slack-allowed-users` | | Список user ID через запятую, которым разрешено управлять ботом |

## Гибридный режим

Маршрутизирует запросы агента между локальным llama-server и внешним
OpenAI-совместимым API:
- Алиас локальной модели или `llama-server` → локальный llama-server (нативный Anthropic API, verbatim)
- Всё остальное → внешний провайдер

```bash
./llama-runner \
  -openai https://api.orcarouter.ai/v1 \
  -key $ORCAROUTER_API_KEY \
  -model-openai deepseek/deepseek-v4-flash-free
```

## Ключ провайдера

Приоритет: флаг `-key` → `LLAMA_RUNNER_OPENAI_KEY` → `OPENAI_API_KEY` →
файл `~/.config/llama-runner/credentials`.

**Режим без ключа:** `-key none` или `-key ""` не отправляет заголовок
`Authorization` (для провайдеров типа OVH Kepler).

## Конфиг-файл

`~/.config/llama-runner/config.json` с приоритетом: CLI > конфиг > дефолты.

```json
{
  "host": "127.0.0.1",
  "port": "8080",
  "model": "~/GGUF/Qwen2.5-0.5B-Instruct-Q4_K_M.gguf",
  "alias": "qwen2.5-0.5b",
  "modelsMax": "1",
  "slack": {
    "enabled": false,
    "channel": "C....",
    "allowedUsers": ["U..."]
  },
  "modelsAutoload": true,
  "switchTool": false,
  "profiles": {
    "auto": {
      "mode": "auto",
      "model": "~/GGUF/Qwen3.5-9B-Agentic-Coder-Q5_K_M.gguf",
      "alias": "auto",
      "parallel": "1",
      "description": "Planner: task decomposition"
    },
    "small": {
      "model": "~/GGUF/Qwen2.5-0.5B-Instruct-Q4_K_M.gguf",
      "alias": "qwen2.5-0.5b",
      "parallel": "1"
    }
  }
}
```

Поля конфига, связанные с агентом:

- `agent` — вид агента: `"opencode"` (по умолчанию) или `"claude"`
- `agentBin`, `agentDir` — бинарь агента и рабочая директория
- `opencodeSchema`, `opencodeConfigName`, `opencodeInteractiveArgs`,
  `opencodeStepArgs`, `agentConfigProject`, `agentConfigKeep` — доставка
  OpenCode и шаблоны argv (см. "Агенты")

### Профили

| Профиль | Алиас | Модель | Контекст | Parallel | Назначение |
|---------|-------|--------|----------|----------|------------|
| `auto` | `auto` | Qwen3.5-9B-Agentic-Coder | 32768 | 1 | Планировщик |
| `small` | `qwen2.5-0.5b` | Qwen2.5-0.5B-Instruct | 32768 | 1 | Лёгкие задачи |
| `a3b` | `qwen3.8-a3b` | Qwen3.8-35B-A3B | 262144 | 1 | Сложные задачи |

### Меню `/model`

> Меню ниже относится к пути Claude Code. В OpenCode модели берутся из
> сгенерированного конфига и видны как `llama/<алиас>`.

При наличии секции `profiles` меню динамическое:
- **Opus** (Default): `switch-to:<стартовый-алиас>`
- **Sonnet / Fable**: `switch-to:<другой-профиль>`
- **Haiku**: голое имя primary-модели (никогда не триггерит переключение)
- **Custom 1**: `switch-to:<третий-профиль>`

При горячей замене (по умолчанию, когда есть `profiles`) записи с `switch-to:`
переключают модели без перезапуска llama-server. Полный перезапуск сервера
происходит только при ключе `-restart`.

## Автоматический режим (Auto Orchestration)

Профиль с `"mode": "auto"` становится планировщиком. Оркестратор исполняет
план с hot-swap между моделями.

**Headless:** `llama-runner -p auto -task docs/tasks/spec.md`

**Stdin:** `cat docs/tasks/spec.md | llama-runner -p auto -task -`

**Dry-run:** `llama-runner -p auto -task "..." -plan-only > plan.json` — stdout содержит только чистый JSON плана (заголовок и вся диагностика — в stderr), поэтому `jq . plan.json` работает напрямую.

**Интерактивный:** `llama-runner -p auto` (цикл задача → план → исполнение)

**Страховки:**
- `-max-retries N` — повторы провалившихся шагов с контекстом ошибки
- `-repo-map` — контекст проекта в промпт планировщика
- `-preflight` — проверка verify-команд и артефактов до исполнения
- `-stream-output` — живой вывод шагов в терминал
- `-resume` — продолжение последнего прогона из журнала

## Переключение моделей (по умолчанию — горячая замена)

По умолчанию llama-server запускается без `-m` и маршрутизирует запросы по
полю `model` в теле. Переключение моделей происходит через перезагрузку
INI-пресета, без остановки процесса. Ключ `-restart` включает прежнее
поведение: смена модели полностью перезапускает llama-server.

**Требования:**
- llama-server с поддержкой `--models-preset` (llama.cpp 1.1.0-dev+)
- Секция `profiles` в конфиг-файле

**Запуск:**
```bash
./llama-runner
```

**Как это работает:**
1. llama-runner генерирует INI-пресет из секции `profiles`
2. llama-server запускается с `--models-preset <файл>` без `-m`
3. Прокси отслеживает активную модель и переписывает поле `model` в запросах
4. Переключение через `/model` меню (`switch-to:<alias>`) или MCP-инструмент
   `switch_model` (при `-switch-tool`)

**Ограничения:**
- Первая загрузка модели занимает 5-10 секунд (autoload)
- Все модели из пресета доступны, но в памяти только активная (+ LRU кэш)
- Пер-модельные параметры (`-c`, `-b`, `-ngl`, `-temp`, `-top-p`, `-fa`, `--cache-type-*`,
  `--reasoning*`, `--spec-*`, `-mmproj*`, `-parallel`, …) задаются в секциях `profiles`
  конфиг-файла, а не в CLI. В router-режиме CLI-флаг тюнинга игнорируется — llama-runner
  печатает одно предупреждение с перечнем отброшенных имён, чтобы настройка не терялась
  молча. Серверные переключатели (`--webui-mcp-proxy`, lazy mmap через `-lm-lazy`,
  `--fit`, `--tools`, `--jinja`) передаются роутеру глобально.
- `-models-dir` (каталог GGUF-файлов) — альтернатива генерируемому пресету; если задан,
  имеет приоритет и пресет-файл не создаётся.

**Проверка активной модели:** в router-режиме `/props` llama-server описывает
*роутер* (конфигурацию уровня сервера, `model_alias = llama-server`), а не модель,
на которую сейчас идёт маршрутизация. Источник истины об активной модели — эндпоинт
прокси `GET /internal/model` (он возвращает `{"active": "<alias>", ...}`); statusline
и MCP-инструмент `switch_model` читают активную модель оттуда.

**MCP-инструмент `switch_model`:**
```bash
./llama-runner -switch-tool
```
Позволяет LLM переключать модели автоматически через MCP tool call.
Несовместим с `-restart` (отклоняется валидацией).

## Интеграция со Slack

`-slack` запускает бота в Socket Mode (исходящий WebSocket — без входящих
портов, безопасно за NAT/firewall). Бот работает в двух режимах:

- **AUTO** (с `-p auto`): уведомления о ходе выполнения (шаг начат/завершён,
  прогон завершён) и удалённое управление — `/llama status|pause|resume|abort|retry|skip`.
  Команды `switch` нет: моделью владеет оркестратор, каждый шаг исполняется
  на своей модели из плана.
- **CHAT** (без `-p auto`): чат-интерфейс к локальной модели через прокси —
  `/llama ask|chat|model|clear`. CHAT: ask/chat ведут контекстный диалог на
  пользователя (FIFO 20); ответ можно продолжить сообщением в его треде;
  `/llama clear` сбрасывает; лог бота — `~/.cache/llama-runner/slack.log`,
  терминал Claude Code не засоряется.

**Настройка (Slack App Manager):**
1. Создайте приложение, включите **Socket Mode**, сгенерируйте app-level
   токен (`xapp-`) со scope `connections:write`.
2. Добавьте бот-скилл `chat:write` и пригласите бота в канал.
3. Экспортируйте токены и запустите:

```bash
export SLACK_BOT_TOKEN=xoxb-...
export SLACK_APP_TOKEN=xapp-...
./llama-runner -slack -slack-channel "#llama-runner"
```

**Безопасность:** токены только из флагов или окружения, никогда из
конфиг-файла (поле token в файле игнорируется с предупреждением). Allowlist
(`-slack-allowed-users` / `slack.allowedUsers`) ограничивает все команды;
пустой список разрешает всем с предупреждением при старте. Каждая команда
аудитируется (пользователь, команда, аргументы, время) в
`~/.cache/llama-runner/slack.log`, а не в stderr процесса. Сообщения
маскируются на всё, похожее на токен (`xoxb-`, `xapp-`, `sk-`).

**Ограничения:** `-slack` несовместим с `-server` и `-plan-only` (отклоняется
валидацией). Ошибка подключения — WARNING, llama-runner продолжает работу
без бота.

## Автозагрузка моделей

```bash
./llama-runner -download ~/GGUF/https://huggingface.co/org/repo/resolve/main/model.gguf
```

Шардированные модели (`*-00001-of-00004.gguf`) скачивают весь набор.
Докачка через `.partial` файлы. Gated-репозитории: установите `HF_TOKEN`
или `HUGGING_FACE_HUB_TOKEN`.

## Мультимодальность (Vision)

llama-runner поддерживает vision-модели через мультимодальные проекторы (mmproj).
Проектор — это отдельный GGUF-файл, который включает поддержку изображений для
моделей, которые её поддерживают.

**Локальный проектор:**
```bash
./llama-runner -mmproj ~/GGUF/mmproj-model-f16.gguf
```

**Удалённый проектор (скачивается при загрузке):**
```bash
./llama-runner -mmproj-url https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf
```

**Скачать проектор перед запуском:**
```bash
./llama-runner -download-mmproj ~/GGUF/https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf
```

**Внешний vision-провайдер:**
```bash
./llama-runner -openai https://api.example.com/v1 -key $API_KEY \
  -model-openai gpt-4-vision -openai-vision
```

**Диагностика vision:**
`-doctor` проверяет архитектуру модели и предупреждает, когда:
- Известная vision-модель (Qwen2-VL, Qwen3-VL, Llama 4, Gemma 3 и др.) не имеет проектора
- Проектор установлен для не-vision архитектуры (возможное несоответствие)

**Поддерживаемые vision-архитектуры:**
Qwen2-VL, Qwen3-VL, Qwen3-VL-MoE, Hunyuan-VL, CogVLM, Llama 4, Chameleon, DOTS,
Gemma 3, Gemma 3n, Gemma 4.

**Примечание:** Некоторые vision-модели (LLaVA, InternVL, SmolVLM, Moondream) используют
генерические текстовые архитектуры и требуют соответствующего проектора; архитектура
сама по себе не может определить возможность работы с изображениями.

## Примеры

```bash
# Сервер + OpenCode в вашем проекте (агент по умолчанию)
./llama-runner -alias qwen3.8-a3b -agent-dir ~/my-project

# Сервер + Claude Code
./llama-runner -claude -alias qwen3.8-a3b -claude-dir ~/my-project

# Гибридный режим с токеном прокси
./llama-runner -openai https://api.orcarouter.ai/v1 \
  -key $ORCAROUTER_API_KEY -model-openai deepseek/deepseek-v4-flash-free \
  -proxy-token $(openssl rand -hex 16)

# Auto-режим со всеми страховками
./llama-runner -p auto -max-retries 2 -repo-map -preflight \
  -task docs/tasks/spec.md

# Скачать модель и запустить
./llama-runner -download ~/GGUF/https://huggingface.co/org/repo/resolve/main/model.gguf

# Slack-бот: уведомления и удалённое управление (токены из окружения)
./llama-runner -slack -slack-channel "#llama-runner"

# Диагностика
./llama-runner -doctor
```

## Переменные окружения

**OpenCode (по умолчанию):** конфигурация передаётся сгенерированным
`opencode.json` (в `~/.cache/llama-runner/opencode/<hash>/`) через
`OPENCODE_CONFIG_DIR` и `OPENCODE_CONFIG`; переменные окружения для самого
провайдера не используются.

**Claude Code (`-claude`):**
- `ANTHROPIC_BASE_URL` — адрес сервера/прокси
- `ANTHROPIC_AUTH_TOKEN` / `ANTHROPIC_API_KEY` — токен прокси или `local-llama`
- `ANTHROPIC_DEFAULT_{OPUS,SONNET,HAIKU,FABLE}_MODEL` — меню `/model`
- `ANTHROPIC_CUSTOM_MODEL_OPTION*` — кастомные записи меню
- `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`
- `CLAUDE_CODE_MAX_CONTEXT_TOKENS` — контекст на слот

Алиас разрешается один раз за запуск (`cli.ResolveAlias`), поэтому `--alias`
llama-server, карточка WebUI и имя модели в списке агента всегда совпадают.

## Структура репозитория

| Путь | Содержание |
|------|------------|
| `cmd/llama-runner/` | Точка входа исполняемого файла |
| `internal/` | Пакеты реализации |
| `templates/` | Файлы, устанавливаемые `install.sh` |
| `templates/agents/` | `AGENTS.md`, `workflow-policy.md` (EN/RU) |
| `examples/` | `config.example.json` |
| `install.sh` | One-shot installer |

## Разработка

```bash
go build ./...
go vet ./...
gofmt -l .
go test -race -cover ./...
```

CI: gofmt → build → vet → `go test -race -cover`. Версия бинаря внедряется через `-ldflags`.

---

[BSD 3-Clause License](LICENSE) · Copyright © 2026 Skala Skalaz