package cli

import (
	"fmt"
	"io"

	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

// PrintUsageForLocale writes the command-line help to w, selecting the
// language from the console locale: Russian when i18n.IsRussianLocale reports
// true, English otherwise. The parser installs it as flag.FlagSet.Usage, so
// -h and --help automatically print the help in the user's console language.
func PrintUsageForLocale(w io.Writer) {
	if i18n.IsRussianLocale() {
		PrintUsageRU(w)
	} else {
		PrintUsageEN(w)
	}
}

// PrintUsageRU writes the full command-line help in Russian: program purpose,
// all flag groups (core, llama.cpp tuning, speculative decoding, Claude Code,
// config file, llama.cpp update) with defaults, usage examples and a
// networking tip. It is selected by PrintUsageForLocale when the console
// locale is Russian.
func PrintUsageRU(w io.Writer) {
	fmt.Fprintf(w, `llama-runner — лаунчер для llama-server и Claude Code

По умолчанию запускает локальный llama-server и, дождавшись его готовности,
поднимает Claude Code с нужными переменными окружения (ANTHROPIC_BASE_URL и др.).
Когда Claude Code завершается, llama-server автоматически останавливается.

С флагом -server запускается ТОЛЬКО llama-server (прежнее поведение).
С флагом -update обновляется llama.cpp (git pull + сборка + установка), затем выход.

При использовании -webui-mcp-proxy дополнительно запускается
SEARCH_ENABLED=true mcp-search-server --addr :8090.

Использование:
  llama-runner [флаги]

Основные флаги:
  -bin string
        путь к llama-server (по умолчанию "~/.local/bin/llama-server")
  -model string
        путь к GGUF-модели
  -download string
        загрузить модель перед запуском: <директория><URL> одним аргументом,
        например ~/GGUF/https://huggingface.co/org/repo/resolve/main/model.gguf
        (шарды *-00001-of-00004.gguf подтягиваются все); после загрузки
        -model указывает на скачанный файл (первый шард), -model на CLI
        игнорируется; несовместим с -update
  -download-mmproj string
        загрузить проектор мультимодальности (mmproj) перед запуском:
        <директория><URL> одним аргументом, например
        ~/GGUF/https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf;
        после загрузки -mmproj указывает на скачанный файл; несовместим
        с -update
  -host string
        адрес сервера (по умолчанию "127.0.0.1")
  -port string
        порт сервера (по умолчанию "8080")
  -alias string
        алиас модели (--alias для llama-server и ANTHROPIC_DEFAULT_*_MODEL).
        По умолчанию: при -model на CLI — выводится из имени GGUF-файла
        (gpt-oss-20b-Q5_K_M.gguf → gpt-oss-20b-Q5_K_M); иначе — из конфиг-файла
        или профиля; если не задан нигде — "local"
  -v    печатать команду перед запуском
  -version
        показать версию и выйти
  -h, --help
        показать эту справку и выйти

Параметры llama.cpp:
  -c, -b, -ub string   контекст / батч / микро-батч
  -fa string           flash attention (-fa)
  -parallel string     число параллельных слотов
  -tools string        режим инструментов
  -jinja               Jinja-шаблоны
  -ngl string          слоёв на GPU
  -mmproj string       путь к мультимодальному проектору
  -mmproj-url string   URL проектора: llama-server скачает его при загрузке
  -temp, -top-p string сэмплинг
  -cache-type-k/v string типы KV-кэша
  -fit string          режим --fit (on|off)
  -lv string           уровень логов llama.cpp
  -lm-lazy             mmap с ленивым режимом
  -webui-mcp-proxy     CORS-прокси + mcp-search-server
  -reasoning string    режим размышлений: on|off|auto
  -reasoning-budget N  бюджет токенов на размышления: -1/0/N

Спекулятивное декодирование:
  -spec-type string        тип (draft-mtp, draft-dflash)
  -spec-draft-model string путь к драфтеру
  -spec-draft-n-max string макс. число черновых токенов
  -spec-draft-ngl string   слоёв драфтера на GPU

Claude Code:
  -server              только llama-server, без Claude Code
  -claude-bin string   путь к claude (по умолчанию "claude")
  -claude-dir string   рабочая директория claude
  -ready-timeout dur   таймаут готовности /health (по умолчанию 180s)
  -log-file string     файл логов llama-server (по умолчанию "~/.cache/llama-runner/llama-server.log")
  -quiet-server        уводить логи llama-server в файл (по умолчанию true)
  -log-max-mb int      макс. размер лога llama-server в МБ перед ротацией
                       (по умолчанию 50; 0 — не ротировать)
  -log-keep int        сколько архивов лога хранить (по умолчанию 5; 0 — без архивов)
  -max-retries int     повторы провалившегося шага: 0..5 (0 — выключено)
  -mcp-addr string     адрес mcp-search-server (по умолчанию 127.0.0.1:8090)
  -mcp-config string   путь к MCP-конфигу (по умолчанию временный)
  -mcp-strict          передать --strict-mcp-config
  -chat-template str   шаблон чата ("auto" | "" | путь)
  -openai string       URL OpenAI-совместимого API
  -key string          API-ключ внешнего провайдера ("none" или "" — работать без ключа)
  -model-openai str    имя модели у внешнего провайдера
  -openai-path str     путь к chat/completions у внешнего провайдера
                       (по умолчанию "/chat/completions"; "" — без суффикса,
                       для OVH Kepler, VLM.run)
  -openai-vision       внешний OpenAI-провайдер поддерживает изображения
                       (блоки image конвертируются в image_url)
  -statusline          сгенерировать ~/.config/llama-runner/statusline.sh
                       и напечатать snippet для ~/.claude/settings.json
                       (по умолчанию false; несовместим с -server, auto, -update)
  -proxy-addr string   адрес локального прокси (по умолчанию 127.0.0.1:8082)
  -proxy-token string  токен для проверки входящих запросов прокси (пусто — без проверки)
  -proxy-allow-remote  разрешить не-loopback -proxy-addr без предупреждения

Переключение моделей (по умолчанию — горячая замена без перезапуска):
  -restart              переключение через полный перезапуск llama-server
                       (по умолчанию llama-server без -m, маршрутизация по
                       полю model, горячая замена через INI-пресет)
  -models-max string   макс. моделей в памяти (LRU eviction)
  -models-memory-margin string  резерв памяти для загрузки моделей
  -models-autoload     автозагрузка моделей при первом запросе (по умолчанию true)
  -models-dir string   директория INI-пресетов (вместо --models-preset)
  -sleep-idle-seconds string  засыпание через N секунд простоя
  -switch-tool         включить MCP-инструмент switch_model для LLM
                       (только с горячей заменой, несовместим с -restart)

Slack (бот Socket Mode: уведомления и удалённое управление):
  -slack               включить интеграцию со Slack (бот Socket Mode:
                       уведомления и удалённое управление)
  -slack-token string  Slack bot token (xoxb-...); по умолчанию из переменной
                       SLACK_BOT_TOKEN
  -slack-app-token string
                       Slack app-level token (xapp-...) для Socket Mode;
                       по умолчанию из SLACK_APP_TOKEN
  -slack-channel string
                       канал Slack для уведомлений (по умолчанию #llama-runner)
  -slack-allowed-users string
                       список user ID через запятую, которым разрешено управлять
                       ботом; пусто = всем (с предупреждением)

Конфиг:
  -config string       путь к конфиг-файлу (по умолчанию
                       "~/.config/llama-runner/config.json"; "" — не читать)
  -p string            профиль из конфиг-файла (profiles: {имя: {...}});
                       профиль с "mode": "auto" включает автоматический режим
  -doctor              показать разрешённые пути и версию, не запуская процессы
  -task string         задача для планировщика: построить план и исполнить его
                       (профиль с "mode": "auto"); -plan-only — только план
  -plan-only           построить план и выйти, без исполнения
  -repo-map            добавить карту проекта в промпт планировщика (auto-режим)
  -preflight           проверить verify-команды и артефакты плана до исполнения
  -stream-output       печатать живой вывод шагов в терминал (auto-режим)
  -resume              продолжить последний прогон с места остановки (только auto-режим)


Обновление llama.cpp:
  -update
        обновить llama.cpp: git pull --ff-only, cmake configure/build/install,
        затем выйти
  -llama-src string
        путь к исходникам llama.cpp (по умолчанию "~/src/llama.cpp")
  -install-prefix string
        префикс для -DCMAKE_INSTALL_PREFIX (по умолчанию "~/.local")
  -cuda
        собирать с CUDA (по умолчанию true)
  -cuda-arch string
        значение для -DCMAKE_CUDA_ARCHITECTURES (по умолчанию "61")

Примеры:
  # Сервер + Claude Code
  llama-runner

  # Только сервер
  llama-runner -server -port 9090

  # MCP-поиск + Claude Code
  llama-runner -webui-mcp-proxy

  # Автоматический режим: профиль-планировщик с "mode": "auto"
  llama-runner -p auto

  # План без исполнения: JSON в stdout, диагностика в stderr
  llama-runner -p auto -task "отрефакторить пакет config" -plan-only

  # Карта проекта и preflight в сухом прогоне: только план, без исполнения
  llama-runner -p auto -repo-map -preflight -plan-only -task "отрефакторить пакет config"

  # Скачать модель с HuggingFace и запустить с ней
  llama-runner -download ~/GGUF/https://huggingface.co/org/repo/resolve/main/model.gguf

  # Диагностика без запуска процессов
  llama-runner -doctor

  # Горячая замена + MCP-инструмент switch_model для управления от LLM
  llama-runner -switch-tool

  # Slack-бот: уведомления и удалённое управление (токены из окружения)
  llama-runner -slack -slack-channel "#llama-runner"

  # Обновить llama.cpp
  llama-runner -update -cuda-arch 61

Совет:
  Для доступа из локальной сети используйте -host 0.0.0.0.
`)
}

// PrintUsageEN writes the full command-line help in English — the mirror of
// PrintUsageRU: program purpose, every flag group with its defaults, usage
// examples and a networking tip. It is the default help language and is used
// whenever the console locale is not Russian.
func PrintUsageEN(w io.Writer) {
	fmt.Fprintf(w, `llama-runner — launcher for llama-server and Claude Code

By default it starts a local llama-server and, after waiting for it to be ready,
launches Claude Code with the required environment variables (ANTHROPIC_BASE_URL, etc.).
When Claude Code finishes, llama-server stops automatically.

With -server, ONLY llama-server starts (legacy behavior).
With -update, llama.cpp is updated (git pull + build + install), then exits.

With -webui-mcp-proxy, SEARCH_ENABLED=true mcp-search-server --addr :8090 is also started.

Usage:
  llama-runner [flags]

Main flags:
  -bin string
        path to llama-server (default "~/.local/bin/llama-server")
  -model string
        path to GGUF model
  -download string
        download a model before launch: <dir><URL> as one argument, e.g.
        ~/GGUF/https://huggingface.co/org/repo/resolve/main/model.gguf
        (shards *-00001-of-00004.gguf are all fetched); after the download
        -model points at the fetched file (first shard), a CLI -model is
        ignored; not compatible with -update
  -download-mmproj string
        download a multimodal projector (mmproj) before launch: <dir><URL>
        as one argument, e.g.
        ~/GGUF/https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf;
        after the download -mmproj points at the fetched file; not
        compatible with -update
  -host string
        server address (default "127.0.0.1")
  -port string
        server port (default "8080")
  -alias string
        model alias (--alias for llama-server and ANTHROPIC_DEFAULT_*_MODEL).
        Default: derived from the GGUF file name when -model is given on the
        command line (gpt-oss-20b-Q5_K_M.gguf -> gpt-oss-20b-Q5_K_M);
        otherwise the config file/profile alias, otherwise "local"
  -v    print the command before launch
  -version
        show version and exit
  -h, --help
        show this help and exit

llama.cpp parameters:
  -c, -b, -ub string   context / batch / micro-batch
  -fa string           flash attention (-fa)
  -parallel string     number of parallel slots
  -tools string        tool mode
  -jinja               Jinja templates
  -ngl string          layers on GPU
  -mmproj string       path to multimodal projector
  -mmproj-url string   projector URL: llama-server downloads it at load time
  -temp, -top-p string sampling
  -cache-type-k/v string KV-cache types
  -fit string          --fit mode (on|off)
  -lv string           llama.cpp log verbosity
  -lm-lazy             mmap with lazy mode
  -webui-mcp-proxy     CORS-proxy + mcp-search-server
  -reasoning string    reasoning mode: on|off|auto
  -reasoning-budget N  reasoning token budget: -1 (unlimited), 0 (disabled), N (positive)

Speculative decoding:
  -spec-type string        type (draft-mtp, draft-dflash)
  -spec-draft-model string path to draft model
  -spec-draft-n-max string max draft tokens
  -spec-draft-ngl string   draft layers on GPU

Claude Code:
  -server              only llama-server, no Claude Code
  -claude-bin string   path to claude (default "claude")
  -claude-dir string   working directory for claude
  -ready-timeout dur   readiness timeout for /health (default 180s)
  -log-file string     llama-server log file (default "~/.cache/llama-runner/llama-server.log")
  -quiet-server        redirect llama-server logs to file (default true)
  -log-max-mb int      max log size in MB before rotation
                       (default 50; 0 = no rotation)
  -log-keep int        how many log archives to keep (default 5; 0 = no archives)
  -max-retries int     retries for a failed step: 0..5 (0 = disabled)
  -mcp-addr string     mcp-search-server address (default 127.0.0.1:8090)
  -mcp-config string   path to MCP config (default: temp file)
  -mcp-strict          pass --strict-mcp-config
  -chat-template str   chat template ("auto" | "" | path)
  -openai string       OpenAI-compatible API URL
  -key string          external provider API key ("none" or "" = no authentication)
  -model-openai str    model name at external provider
  -openai-path str     path to chat/completions at the external provider
                       (default "/chat/completions"; "" — no suffix,
                       for OVH Kepler, VLM.run)
  -openai-vision       the external OpenAI provider accepts images
                       (image blocks are converted to image_url)
  -statusline          generate ~/.config/llama-runner/statusline.sh and
                       print the snippet for ~/.claude/settings.json
                       (default false; incompatible with -server, auto, -update)
  -proxy-addr string   local proxy address (default 127.0.0.1:8082)
  -proxy-token string  proxy auth token for incoming requests (empty = no check)
  -proxy-allow-remote  allow non-loopback -proxy-addr without warning

Model switching (default: hot swap without restart):
  -restart              switch models by fully restarting llama-server
                       (by default llama-server runs without -m, routes by
                       model field, hot swap via INI preset)
  -models-max string   max models in memory (LRU eviction)
  -models-memory-margin string  memory margin for model loading
  -models-autoload     auto-load models on first request (default true)
  -models-dir string   directory of INI presets (instead of --models-preset)
  -sleep-idle-seconds string  sleep after N seconds idle
  -switch-tool         enable MCP tool switch_model for LLM-driven switching
                       (hot swap only, incompatible with -restart)

Slack (Socket Mode bot: notifications and remote control):
  -slack               enable Slack integration (Socket Mode bot:
                       notifications and remote control)
  -slack-token string  Slack bot token (xoxb-...); defaults to the
                       SLACK_BOT_TOKEN environment variable
  -slack-app-token string
                       Slack app-level token (xapp-...) for Socket Mode;
                       defaults to SLACK_APP_TOKEN
  -slack-channel string
                       Slack channel for notifications (default #llama-runner)
  -slack-allowed-users string
                       comma-separated user IDs allowed to control the bot;
                       empty = everyone (with a warning)

Config:
  -config string       config file path (default
                       "~/.config/llama-runner/config.json"; "" = don't read)
  -p string            profile from config file (profiles: {name: {...}});
                       a profile with "mode": "auto" enables automatic mode
  -doctor              show resolved paths and version without starting processes
  -task string         task for the planner: build the plan and execute it
                       (a profile declaring "mode": "auto"); -plan-only = plan only
  -plan-only           build the plan and exit, without executing it
  -repo-map            add a project map to the planner prompt (auto mode)
  -preflight           check the plan verify commands and artifacts before execution
  -stream-output       print each step's live output to the terminal (auto mode)
  -resume              resume the last run from where it stopped (auto mode only)


llama.cpp update:
  -update
        update llama.cpp: git pull --ff-only, cmake configure/build/install,
        then exit
  -llama-src string
        path to llama.cpp sources (default "~/src/llama.cpp")
  -install-prefix string
        -DCMAKE_INSTALL_PREFIX prefix (default "~/.local")
  -cuda
        build with CUDA (default true)
  -cuda-arch string
        value for -DCMAKE_CUDA_ARCHITECTURES (default "61")

Examples:
  # Server + Claude Code
  llama-runner

  # Server only
  llama-runner -server -port 9090

  # MCP search + Claude Code
  llama-runner -webui-mcp-proxy

  # Automatic mode: a planner profile declaring "mode": "auto"
  llama-runner -p auto

  # Plan without execution: JSON on stdout, diagnostics on stderr
  llama-runner -p auto -task "refactor the config package" -plan-only

  # Download a model from Hugging Face and launch with it
  llama-runner -download ~/GGUF/https://huggingface.co/org/repo/resolve/main/model.gguf

  # Diagnose without starting processes
  llama-runner -doctor

  # Hot swap + MCP switch_model tool for LLM-driven switching
  llama-runner -switch-tool

  # Slack bot: notifications and remote control (tokens from the environment)
  llama-runner -slack -slack-channel "#llama-runner"

  # Update llama.cpp
  llama-runner -update -cuda-arch 61

Tip:
  For local network access, use -host 0.0.0.0.
`)
}
