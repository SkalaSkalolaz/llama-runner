# README.md

[![Go](https://img.shields.io/badge/Go-1.26-00ADD8.svg)](https://go.dev/)
[![Tests](https://img.shields.io/badge/tests-135%2B-brightgreen.svg)](#development)
[![Race](https://img.shields.io/badge/race-clean-brightgreen.svg)](#development)
[![License](https://img.shields.io/badge/License-BSD_3--Clause-blue.svg)](LICENSE)
[![CI](https://github.com/SkalaSkalolaz/llama-runner/actions/workflows/ci.yml/badge.svg)](https://github.com/SkalaSkalolaz/llama-runner/actions/workflows/ci.yml)

**English** · [Русский](README_RU.md)

A local launcher: starts `llama-server` with your GGUF model and automatically opens
a coding agent — **OpenCode** by default, or **Claude Code** via `-claude` — wired to
that server. When the agent exits, the server shuts down.

## Install

One-liner (no Go required):
```sh
curl -fsSL https://raw.githubusercontent.com/SkalaSkalolaz/llama-runner/master/install.sh | sh
```

With options:
```sh
curl -fsSL .../install.sh | sh -s -- --version v1.15.0 --with-agents --with-default-model
```

The installer places the binary in `~/.local/bin/`, creates config directories,
verifies SHA-256, optionally installs agent files and downloads a small default
Qwen model (~400 MB). It never runs sudo or touches paths outside `$HOME`.

**Note:** `mcp-search-server` (for `-webui-mcp-proxy`) is separate — https://github.com/SkalaSkalolaz/mcp-search-server

## Quick Start

```bash
git clone https://github.com/SkalaSkalolaz/llama-runner.git
cd llama-runner
go build -o llama-runner ./cmd/llama-runner
./llama-runner                  # llama-server + OpenCode (default agent)
./llama-runner -claude          # llama-server + Claude Code
./llama-runner -server          # llama-server only
./llama-runner -webui-mcp-proxy # + search MCP server
```

## Features

- **Dual agent:** OpenCode by default, Claude Code via `-claude` — one
  launcher, two frontends, same hot-swap and auto orchestration
- **Auto mode:** a profile with `"mode": "auto"` becomes the planner — it decomposes
  tasks, picks models from `profiles`, and the orchestrator executes with hot-swapping
- **Step retries:** `-max-retries N` (0..5) retries failed steps with error context
- **Project map:** `-repo-map` adds working directory context to the planner prompt
- **Plan preflight:** `-preflight` checks verify commands and artifacts before execution
- **Hybrid mode:** proxy routes between local llama-server (native Anthropic API) and
  external OpenAI-compatible API
- **Auto-download:** `-download` fetches GGUF models (single or sharded) before launch
- **MCP proxy:** `-webui-mcp-proxy` starts search server with CORS proxy
- **Speculative decoding:** `-spec-type`, `-spec-draft-model`, etc.
- **Multimodality:** `-mmproj` for vision projector, `-mmproj-url` for remote projector,
  `-download-mmproj` to fetch projector before launch, `-openai-vision` for external
  vision-capable providers
- **Vision diagnostics:** `-doctor` warns when a vision model lacks a projector or when
  a projector is set for a non-vision architecture
- **Slack integration:** `-slack` — Socket Mode bot: run notifications and remote
  control in auto mode, chat interface to the local model otherwise
- **Model alias:** `-alias` sets llama-server `--alias` and the model name in the agent's model list
- **Chat template:** `-chat-template "auto"` or explicit path
- **Reasoning control:** `-reasoning` and `-reasoning-budget`
- **Logs with rotation:** size-based rotation in `~/.cache/llama-runner/`
- **Config file:** `~/.config/llama-runner/config.json` with profiles
- **Per-model parallel:** set per-profile, CLI `-model` resets to `"1"`
- **`-doctor`:** diagnostics without spawning processes (exit 0 when all checks
  pass, 1 when a path is missing or the agent binary is not found, 2 on invalid config)
- **Clean shutdown:** Ctrl-C/SIGTERM with SIGTERM → SIGKILL escalation

## Agents (OpenCode and Claude Code)

llama-runner drives a coding agent on top of llama-server. **OpenCode** is the
default; pass `-claude` (or `-agent claude`) for Claude Code.

| Flag | Default | Description |
|------|---------|-------------|
| `-agent` | `opencode` | Agent: `opencode` or `claude` |
| `-claude` | | Shorthand for `-agent claude` |
| `-agent-bin` | `opencode` / `claude` | Agent binary; resolved via `PATH`, then `~/.opencode/bin` and friends |
| `-agent-dir` | current dir | Agent working directory |
| `-agent-config-project` | `false` | Write `opencode.json` into the agent working directory |
| `-agent-config-keep` | `false` | Keep the generated agent config on exit |
| `-claude-bin` / `-claude-dir` | | Deprecated aliases for `-agent-bin` / `-agent-dir` |

### OpenCode config

The launcher generates `opencode.json` under
`~/.cache/llama-runner/opencode/<hash>/` and passes it via
`OPENCODE_CONFIG_DIR` and `OPENCODE_CONFIG`. One model entry is created per
profile alias (`llama/<alias>`); the per-slot context becomes `limit.context`;
`small_model` is pinned to the launch alias so background traffic never
triggers a hot swap. MCP servers (`search`, `switch_model`) are registered in
the config.

| Config field | Default | Description |
|--------------|---------|-------------|
| `opencodeSchema` | `provider` | Config layout: `provider`+`npm` or `providers`+`package` |
| `opencodeConfigName` | `opencode.json` | Config file name |
| `opencodeInteractiveArgs` | `--standalone` | Interactive argv template |
| `opencodeStepArgs` | `--standalone run --auto --archived --model {model} {prompt}` | Headless step argv template |

`{model}` and `{prompt}` are substituted as whole arguments, so a prompt with
spaces stays one argv element. `--standalone` is required: without it OpenCode
talks to its background service, which never sees the generated config.

### Task input

`-task` accepts a literal, a path to a task file, or `-` (stdin); `-task-file`
is the explicit form. File input: 1 MiB cap, binary and empty content are
rejected.

### Why `--tools` is off for OpenCode

OpenCode sends its own tools in the request body and executes them itself;
llama-server built-in tools would intercept those calls. The flag is omitted
for OpenCode unless explicitly configured. The Claude Code path is unchanged.

### Status line

`-statusline` works only with `-agent claude`: it emits a snippet for
`~/.claude/settings.json`, which has no OpenCode equivalent.

## Flags

### Server and llama.cpp
| Flag | Default | Description |
|------|---------|-------------|
| `-model` | `~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf` | GGUF path |
| `-bin` | `~/.local/bin/llama-server` | llama-server path |
| `-host` / `-port` | `127.0.0.1` / `8080` | Server address |
| `-dir` | current dir | llama-server working directory |
| `-alias` | derived from `-model` or config | Model alias |
| `-c` / `-b` / `-ub` | `65536` / `2048` / `1024` | Context / batch / micro-batch |
| `-parallel` | `1` | Parallel slots (per-profile) |
| `-ngl` | — | GPU layers |
| `-mmproj` | — | Multimodal projector (local path) |
| `-mmproj-url` | — | Projector URL (llama-server downloads at load time) |
| `-download-mmproj` | | Download projector: `<dir><URL>` |
| `-reasoning` / `-reasoning-budget` | — | Reasoning mode / budget |
| `-spec-*` | — | Speculative decoding |
| `-chat-template` | `auto` | Chat template (`auto` / path / `""`) |
| `-fa` / `-fit` / `-lv` | — | Flash attention / fit mode / log verbosity |

### Agent (OpenCode / Claude Code)
| Flag | Default | Description |
|------|---------|-------------|
| `-server` | | llama-server only (mode 1: no proxy, `/health` not awaited, logs to stdout/stderr; `-log-file`/`-quiet-server`/`-ready-timeout` ignored; exit 0 on graceful signal) |
| `-agent-dir` | current dir | Agent working directory |
| `-claude-bin` / `-claude-dir` | | Deprecated aliases for `-agent-bin` / `-agent-dir` |
| `-ready-timeout` | `180s` | `/health` timeout |
| `-log-file` | `~/.cache/llama-runner/llama-server.log` | Log file |
| `-log-max-mb` / `-log-keep` | `50` / `5` | Log rotation |
| `-max-retries` | `0` | Step retries (0..5) |
| `-stream-output` | `false` | Live step output to terminal |
| `-resume` | `false` | Resume last run from journal |

### External Provider (Hybrid)
| Flag | Default | Description |
|------|---------|-------------|
| `-openai` | | OpenAI-compatible API URL |
| `-key` | | API key (`none` or `""` = no auth) |
| `-model-openai` | | External model name |
| `-openai-path` | `/chat/completions` | Path suffix (`""` for OVH/VLM.run) |
| `-openai-vision` | `false` | External provider accepts images (converts to `image_url`) |
| `-proxy-addr` | `127.0.0.1:8082` | Local proxy address |
| `-proxy-token` | | Proxy auth token |

### Config and Diagnostics
| Flag | Default | Description |
|------|---------|-------------|
| `-config` | `~/.config/llama-runner/config.json` | Config file (`""` = don't read) |
| `-download` | | Download model: `<dir><URL>` |
| `-p` | | Profile name |
| `-task` | | Task for planner (auto mode) |
| `-plan-only` | | Build plan only, no execution |
| `-repo-map` | `false` | Project map in planner prompt |
| `-preflight` | `false` | Check plan before execution |
| `-doctor` | | Diagnostics only |
| `-update` | | Update llama.cpp and exit |
| `-restart` | `false` | Switch models by fully restarting llama-server (default: hot swap) |
| `-models-max` | `1` | Max models in memory (LRU) |
| `-models-memory-margin` | | Memory margin for models (MiB) |
| `-models-autoload` | `true` | Auto-load models on first request |
| `-models-dir` | | Directory of INI presets (instead of `--models-preset`) |
| `-sleep-idle-seconds` | | Sleep after N seconds idle |
| `-switch-tool` | `false` | MCP tool `switch_model` for LLM (auto-enabled with `-claude`/`-agent claude`) |
| `-no-switch-tool` | `false` | Forbid the MCP `switch_model` tool (overrides auto-enable) |

### Slack
| Flag | Default | Description |
|------|---------|-------------|
| `-slack` | `false` | Enable Slack integration (Socket Mode bot) |
| `-slack-token` | `$SLACK_BOT_TOKEN` | Bot token (`xoxb-`) |
| `-slack-app-token` | `$SLACK_APP_TOKEN` | App-level token (`xapp-`, Socket Mode) |
| `-slack-channel` | `#llama-runner` | Channel for notifications |
| `-slack-allowed-users` | | Comma-separated user IDs allowed to control the bot |

## Hybrid Mode

Routes agent requests between local llama-server and external OpenAI-compatible API:
- Local model alias or `llama-server` → local llama-server (native Anthropic API, verbatim)
- Everything else → external provider

```bash
./llama-runner \
  -openai https://api.orcarouter.ai/v1 \
  -key $ORCAROUTER_API_KEY \
  -model-openai deepseek/deepseek-v4-flash-free
```

## Provider Key

Priority: `-key` flag → `LLAMA_RUNNER_OPENAI_KEY` → `OPENAI_API_KEY` →
`~/.config/llama-runner/credentials` file.

**Keyless mode:** `-key none` or `-key ""` sends no `Authorization` header
(for providers like OVH Kepler).

## Config File

`~/.config/llama-runner/config.json` with priority: CLI > config > defaults.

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

Agent-related config fields:

- `agent` — agent kind: `"opencode"` (default) or `"claude"`
- `agentBin`, `agentDir` — agent binary and working directory
- `opencodeSchema`, `opencodeConfigName`, `opencodeInteractiveArgs`,
  `opencodeStepArgs`, `agentConfigProject`, `agentConfigKeep` — OpenCode
  delivery and argv templates (see "Agents")

### Profiles

| Profile | Alias | Model | Context | Parallel | Purpose |
|---------|-------|-------|---------|----------|---------|
| `auto` | `auto` | Qwen3.5-9B-Agentic-Coder | 32768 | 1 | Planner |
| `small` | `qwen2.5-0.5b` | Qwen2.5-0.5B-Instruct | 32768 | 1 | Lightweight tasks |
| `a3b` | `qwen3.8-a3b` | Qwen3.8-35B-A3B | 262144 | 1 | Complex tasks |

### The `/model` Menu

> The environment-variable menu below belongs to the Claude Code path.
> With OpenCode the models come from the generated config and appear as
> `llama/<alias>` entries.

With `profiles` section, the menu is dynamic:
- **Opus** (Default): `switch-to:<startup-alias>`
- **Sonnet / Fable**: `switch-to:<other-profile>`
- **Haiku**: bare primary model (never triggers swap)
- **Custom 1**: `switch-to:<third-profile>`

With hot swap (the default when `profiles` exists), `switch-to:` entries switch
models without restarting llama-server. Only with `-restart` does a model change
fully restart the server.

## Auto Orchestration

A profile with `"mode": "auto"` becomes the planner. The orchestrator executes
the plan with hot-swapping between models.

**Headless:** `llama-runner -p auto -task docs/tasks/spec.md`

**Stdin:** `cat docs/tasks/spec.md | llama-runner -p auto -task -`

**Dry-run:** `llama-runner -p auto -task "..." -plan-only > plan.json` — stdout is pure plan JSON (the header and all diagnostics go to stderr), so `jq . plan.json` works directly.

**Interactive:** `llama-runner -p auto` (task → plan → execute loop)

**Safety nets:**
- `-max-retries N` — retry failed steps with error context
- `-repo-map` — project context in planner prompt
- `-preflight` — verify commands and artifacts before execution
- `-stream-output` — live step output to terminal
- `-resume` — continue last run from journal

## Model Switching (Hot Swap by Default)

By default llama-server runs without `-m` and routes requests by the
`model` field in the request body. Model switching happens via INI preset
reload, no process restart. Use `-restart` to opt into the legacy behaviour
where a model change fully restarts llama-server.

**Requirements:**
- llama-server with `--models-preset` support (llama.cpp 1.1.0-dev+)
- `profiles` section in config file

**Launch:**
```bash
./llama-runner
```

**How it works:**
1. llama-runner generates an INI preset from the `profiles` section
2. llama-server starts with `--models-preset <file>` without `-m`
3. Proxy tracks the active model and rewrites the `model` field in requests
4. Switching via `/model` menu (`switch-to:<alias>`) or MCP tool
   `switch_model` (with `-switch-tool`)

**Limitations:**
- First model load takes 5-10 seconds (autoload)
- All models from the preset are available, but only the active one is in memory (+ LRU cache)
- Per-model parameters (`-c`, `-b`, `-ngl`, `-temp`, `-top-p`, `-fa`, `--cache-type-*`,
  `--reasoning*`, `--spec-*`, `-mmproj*`, `-parallel`, …) are set in the config file's
  `profiles` sections, not on the CLI. In router mode a CLI tuning flag is ignored —
  llama-runner prints a single warning listing the names it dropped, so the setting is
  not lost silently. Server-level switches (`--webui-mcp-proxy`, lazy mmap via
  `-lm-lazy`, `--fit`, `--tools`, `--jinja`) *are* forwarded to the router globally.
- `-models-dir` (a directory of GGUF files) is an alternative to the generated preset;
  when set it takes precedence and no preset file is created.

**Checking the active model:** in router mode llama-server's `/props` describes the
*router* (the server-level config, `model_alias = llama-server`), not the model
currently being routed to. The source of truth for the active model is the proxy's
`GET /internal/model` endpoint (it returns `{"active": "<alias>", ...}`); the
statusline and the MCP `switch_model` tool read the active model from there.

**MCP tool `switch_model`:**
```bash
./llama-runner -switch-tool
```
Allows the LLM to switch models automatically via MCP tool call.
Incompatible with `-restart` (rejected by validation).

## Slack Integration

`-slack` starts a Socket Mode bot (outbound WebSocket — no inbound ports,
safe behind NAT/firewall). The bot works in two modes:

- **AUTO** (with `-p auto`): run notifications (step started/finished, run
  completed) and remote control — `/llama status|pause|resume|abort|retry|skip`.
  There is no `switch` command: the orchestrator owns the model, each step
  runs on its planned model.
- **CHAT** (without `-p auto`): chat interface to the local model through the
  proxy — `/llama ask|chat|model|clear`. CHAT: ask/chat lead a contextual
  dialogue per user (FIFO 20); the answer can be continued by a message in
  its thread; `/llama clear` resets it; the bot log is
  `~/.cache/llama-runner/slack.log`, the Claude Code terminal stays clean.

**Setup (Slack App Manager):**
1. Create an app, enable **Socket Mode**, generate an app-level token
   (`xapp-`) with the `connections:write` scope.
2. Add the `chat:write` bot scope and invite the bot to your channel.
3. Export the tokens and launch:

```bash
export SLACK_BOT_TOKEN=xoxb-...
export SLACK_APP_TOKEN=xapp-...
./llama-runner -slack -slack-channel "#llama-runner"
```

**Security:** tokens come only from flags or the environment, never from the
config file (a token field in the file is ignored with a warning). The
allowlist (`-slack-allowed-users` / `slack.allowedUsers`) gates every command;
an empty list allows everyone with a startup warning. Every command is
audit-logged (user, command, args, time) to `~/.cache/llama-runner/slack.log`,
never the process stderr. Messages are masked for
anything that looks like a token (`xoxb-`, `xapp-`, `sk-`).

**Limitations:** `-slack` is incompatible with `-server` and `-plan-only`
(rejected by validation). A connection failure is a WARNING — llama-runner
keeps running without the bot.

## Auto-Download Models

```bash
./llama-runner -download ~/GGUF/https://huggingface.co/org/repo/resolve/main/model.gguf
```

Sharded models (`*-00001-of-00004.gguf`) download the entire set. Resumable via
`.partial` files. Gated repos: set `HF_TOKEN` or `HUGGING_FACE_HUB_TOKEN`.

## Multimodality (Vision)

llama-runner supports vision models through multimodal projectors (mmproj). A projector
is a separate GGUF file that enables image input for models that support it.

**Local projector:**
```bash
./llama-runner -mmproj ~/GGUF/mmproj-model-f16.gguf
```

**Remote projector (downloaded at load time):**
```bash
./llama-runner -mmproj-url https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf
```

**Download projector before launch:**
```bash
./llama-runner -download-mmproj ~/GGUF/https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf
```

**External vision-capable provider:**
```bash
./llama-runner -openai https://api.example.com/v1 -key $API_KEY \
  -model-openai gpt-4-vision -openai-vision
```

**Vision diagnostics:**
`-doctor` checks model architecture and warns when:
- A known vision model (Qwen2-VL, Qwen3-VL, Llama 4, Gemma 3, etc.) lacks a projector
- A projector is set for a non-vision architecture (possible mismatch)

**Supported vision architectures:**
Qwen2-VL, Qwen3-VL, Qwen3-VL-MoE, Hunyuan-VL, CogVLM, Llama 4, Chameleon, DOTS,
Gemma 3, Gemma 3n, Gemma 4.

**Note:** Some vision models (LLaVA, InternVL, SmolVLM, Moondream) use generic text
architectures and require a matching projector; the architecture alone cannot determine
vision capability.

## Examples

```bash
# Server + OpenCode in your project (default agent)
./llama-runner -alias qwen3.8-a3b -agent-dir ~/my-project

# Server + Claude Code
./llama-runner -claude -alias qwen3.8-a3b -claude-dir ~/my-project

# Auto-mode with all insurance policies
./llama-runner -p auto -max-retries 2 -repo-map -preflight \
  -task docs/tasks/spec.md

# Hybrid mode with proxy token
./llama-runner -openai https://api.orcarouter.ai/v1 \
  -key $ORCAROUTER_API_KEY -model-openai deepseek/deepseek-v4-flash-free \
  -proxy-token $(openssl rand -hex 16)

# Download model and launch
./llama-runner -download ~/GGUF/https://huggingface.co/org/repo/resolve/main/model.gguf

# Slack bot: notifications and remote control (tokens from the environment)
./llama-runner -slack -slack-channel "#llama-runner"

# Diagnostics
./llama-runner -doctor
```

## Environment Variables

**OpenCode (default):** configuration is delivered as a generated
`opencode.json` (under `~/.cache/llama-runner/opencode/<hash>/`) via
`OPENCODE_CONFIG_DIR` and `OPENCODE_CONFIG`; no environment variables are
used for the provider itself.

**Claude Code (`-claude`):**
- `ANTHROPIC_BASE_URL` — server/proxy address
- `ANTHROPIC_AUTH_TOKEN` / `ANTHROPIC_API_KEY` — proxy token or `local-llama`
- `ANTHROPIC_DEFAULT_{OPUS,SONNET,HAIKU,FABLE}_MODEL` — `/model` menu
- `ANTHROPIC_CUSTOM_MODEL_OPTION*` — custom menu entries
- `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1`
- `CLAUDE_CODE_MAX_CONTEXT_TOKENS` — per-slot context

The alias is resolved once per run (`cli.ResolveAlias`), so llama-server
`--alias`, WebUI card, and the model name in the agent's list always match.

## Repository Layout

| Path | Contents |
|------|----------|
| `cmd/llama-runner/` | Executable entry point |
| `internal/` | Implementation packages |
| `templates/` | Files installed by `install.sh` |
| `templates/agents/` | `AGENTS.md`, `workflow-policy.md` (EN/RU) |
| `examples/` | `config.example.json` |
| `install.sh` | One-shot installer |

## Development

```bash
go build ./...
go vet ./...
gofmt -l .
go test -race -cover ./...
```

CI: gofmt → build → vet → `go test -race -cover`. Binary version injected via `-ldflags`.

---

[BSD 3-Clause License](LICENSE) · Copyright © 2026 Skala Skalaz