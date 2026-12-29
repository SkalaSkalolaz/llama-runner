# Changelog

All notable changes to this project are documented here. Format loosely
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
versioning follows [SemVer](https://semver.org/).

## v1.15.2

### Added
- **`-switch-tool` is now auto-enabled with `-claude`/`-agent claude`.** When
  launching a Claude Code session in router mode (hot swap with a profiles
  catalog), the MCP `switch_model` tool is registered automatically — no need
  to remember the flag. The tool lets the active LLM switch models in-session
  via `mcp__switch__switch_model`.
- **New `-no-switch-tool` flag** to explicitly forbid the MCP `switch_model`
  tool. This overrides the auto-enable for `-claude`/`-agent claude` and also
  disables the tool for opencode sessions. Passing both `-switch-tool` and
  `-no-switch-tool` is a conflict (error).

### Changed
- The `-switch-tool` flag description in help text now mentions the auto-enable
  behavior with `-claude`/`-agent claude`.

## v1.15.1

### Fixed
- **`-models-dir` now works in router mode.** Previously the router branch always
  generated an INI preset and passed `--models-preset`, so a user-supplied
  `-models-dir` was silently ignored. Now `-models-dir` takes precedence: the
  directory is validated (must exist and be a directory, otherwise a localized
  error and exit 2), no preset is generated, and the server is launched with
  `--models-dir`. Without `-models-dir` the preset path is used as before.
- **Router mode now forwards `--webui-mcp-proxy` and lazy mmap.** These server-level
  switches were silently dropped in router mode (`BuildRouterArgs` did not emit them).
  The router runs the same common argument parser as the single-model server, so both
  are now passed globally, exactly as in single-model mode (`-lm-lazy` → `-lm mmap
  --lazy-mode on`, `-webui-mcp-proxy` → `--webui-mcp-proxy`).
- **Per-model CLI tuning flags in router mode are no longer silently ignored.** The
  router builds each model's parameters from the config file's `profiles` sections, so
  a CLI flag like `-c`, `-ngl`, `-temp`, `--spec-*`, `-mmproj*` has no effect there.
  llama-runner now prints a single warning listing the names it dropped, pointing at the
  `profiles` section instead.
- **`-doctor` now shows the real router command.** In router mode (a profiles catalog)
  the "llama-server command" section printed the single-model `BuildServerArgs` line
  (with `-m`), which is never what actually runs. It now prints the `BuildRouterArgs`
  command — no `-m`, with `--models-preset` (generated to a temp file whose path is
  shown and then removed, so doctor stays process-free) or `--models-dir` when that is
  set. Single-model mode is unchanged.
- **`-server` mode exits 0 on a graceful signal shutdown.** When the server was
  stopped by a signal llama-runner itself sent (Ctrl-C / SIGTERM → SIGINT to the
  server), the process now exits 0 instead of leaking `ExitCode() == -1` through
  `os.Exit(-1)` → 255, which made a routine shutdown look like a crash. An
  unexpected signal death (no signal from us) still exits 1; a real exit code
  passes through unchanged.
- **Preflight syntax check no longer executes the verify command.** `sh -n -c`
  is ignored by some shells (busybox ash, old dash), which then EXECUTE the
  script during the "check". The verify script is now fed to `sh -n` through
  stdin, which parses without running on every POSIX shell.

### Changed
- **`-plan-only` stdout is now pure plan JSON.** The human-readable plan header
  (`Plan (N steps):`) moved from stdout to stderr, so `-plan-only > plan.json`
  produces output that `jq` parses directly — no `sed` pre-pass needed. All other
  diagnostics were already on stderr. (`execute.go` keeps its header on stdout:
  that path is the human-facing run, not the JSON artifact.)
- **Documentation clarified for `-server` (mode 1), the router model source, and
  the Slack audit.** The `-h` help and both READMEs now state that `-server`
  starts no proxy, does not await `/health` (`-ready-timeout` ineffective), and
  inherits stdout/stderr for logs (`-log-file`/`-quiet-server` ignored), exiting
  0 on a graceful signal. `-models-memory-margin` is documented as expecting a
  MiB number. A router-mode note clarifies that `/props` describes the router
  while the proxy's `/internal/model` is the source of truth for the active
  model. `-doctor` exit codes are documented (0 ok / 1 missing path or agent /
  2 invalid config). The Slack audit-log location is corrected from "stderr" to
  `~/.cache/llama-runner/slack.log`. CLI examples use `qwen3.8-*` aliases.

## v1.15.0

### Added
- **OpenCode as the default coding agent.** New package `internal/agent` with two
  implementations: `opencode` (default) and `claude`. The OpenCode adapter generates
  an `opencode.json` under `~/.cache/llama-runner/opencode/<hash>/` with an
  openai-compatible provider pointing at the launcher's proxy, one model per profile
  alias (per-slot `limit.context`), the background model pinned to the launch alias,
  MCP servers registered in the config, and permissions allowing headless edits.
- **OpenAI frontend in the proxy.** `POST /v1/chat/completions` is now served alongside
  the Anthropic `/v1/messages`: verbatim passthrough in local mode, OpenAI→OpenAI
  forwarding in hybrid mode (no dialect conversion), router-mode model rewriting with
  exactly one upstream request, and OpenAI-shaped error bodies.
- **`-task` accepts a file path or `-` (stdin).** A value naming an existing regular file
  is read as the task text (1 MiB cap, binary and empty input rejected); `-task-file`
  is the explicit form. Literal text keeps working unchanged.
- New flags: `-agent opencode|claude`, `-claude` (shorthand), `-agent-bin`, `-agent-dir`,
  `-task-file`.
- **OpenCode config delivery.** The generated `opencode.json` is passed through
  `OPENCODE_CONFIG_DIR` and `OPENCODE_CONFIG` together; per-profile models are
  exposed as `llama/<alias>` with per-slot `limit.context`, and `small_model`
  is pinned to the launch alias so background traffic never triggers a swap.
- **Agent binary resolution** (`agent.ResolveBinary`): `~`-expansion, absolute
  paths, `PATH`, then well-known install directories (`~/.opencode/bin`,
  `~/.local/bin`, `~/.bun/bin`, `~/.npm-global/bin`).
- New flags: `-agent-config-project`, `-agent-config-keep`.
- New config fields: `opencodeSchema`, `opencodeConfigName`,
  `opencodeStepArgs`, `opencodeInteractiveArgs`, `agentConfigProject`,
  `agentConfigKeep`.

### Changed
- **Server-side built-in tools are off for OpenCode.** `--tools` is omitted from the
  llama-server command line unless explicitly requested: OpenCode sends its own tools
  in the request body and executes them itself, while llama-server's built-in tools
  intercept those calls and break the protocol. The Claude Code path keeps `tools: "all"`.
- In the OpenAI frontend a bare catalog alias different from the active model is an
  explicit switch request (selecting a model in the agent's list is a user action).
  The Anthropic frontend keeps its anti-thrashing invariant: only `switch-to:` switches.
- Headless agent steps run in their own process group so a step timeout also takes
  down the children they spawned (`proc.SetProcessGroup`); the interactive TUI is
  still signalled by PID to avoid SIGTTIN.
- `-statusline` is rejected with `-agent opencode` (it generates a Claude Code
  `settings.json` snippet and has no OpenCode equivalent).
- Help text, README.md and README_RU.md are agent-neutral; the flag section is now
  "Agent" instead of "Claude Code".
- Default agent argv templates: interactive is `--standalone`; a headless step
  is `--standalone run --auto --archived --model {model} {prompt}`. Both are
  overridable via `opencodeInteractiveArgs` / `opencodeStepArgs`; `{model}` and
  `{prompt}` are substituted as whole arguments.

### Deprecated
- `-claude-bin` / `-claude-dir` and the config fields `claudeBin` / `claudeDir` remain
  as aliases for `-agent-bin` / `-agent-dir` (`agentBin` / `agentDir`).

### Fixed
- `-server`, `-plan-only`, `-update`, `-version` and `-h` no longer require the agent
  binary to be present.

## v1.14.2

### Added
- **`/llama tool` — tool-use agent loop for Slack CHAT mode.** A new
  subcommand runs a bounded agent loop: the model receives tool
  definitions, executes `tool_use` blocks, and loops until a final text
  response. Tool harness (`internal/slack/tooluse.go`) provides
  `read_file`, `write_file`, `list_dir` and `run_command`. Security: file
  operations are confined to the working directory, commands run with a
  5-minute timeout and a 64 KB output cap, an allowlist gates commands,
  and every tool call is written to the audit log.
- **`-statusline` flag.** Generates `~/.config/llama-runner/statusline.sh`
  and prints the `settings.json` snippet so the Claude Code status line
  shows the active model. The script fetches the active model from the
  proxy's `/internal/model` endpoint and falls back to the launch-time
  `display_name` when the proxy is unreachable. The proxy endpoint now
  also reports per-slot context and `parallel` for the active model.
  Rejected with `-server`, auto mode and `-update`.

### Fixed
- **Slack bot audit no longer writes over the Claude Code TUI.** Audit lines
  and WARNING lines went to the process stderr, which in interactive mode
  belongs to the Claude Code TUI. The bot now writes its diagnostics to a
  file sink — `~/.cache/llama-runner/slack.log` (mode 0600, non-fatal: on
  failure the bot runs with `io.Discard`); the empty-allowlist warning is
  still duplicated to stderr synchronously before the bot starts (the TUI
  does not exist yet).

### Changed
- **`/llama ask|chat` keep a per-user conversation context.** The answer
  opens a thread bound to the user's conversation key (`user:<id>`), so a
  follow-up message in that thread continues the dialogue; `/llama clear`
  resets it. Adapters without context fall back to the stateless one-shot
  Ask.
- **`/llama tool` loop limit raised to 16 iterations** (from 8), and on
  exhaustion the loop no longer fails with an error: it appends a final
  message instructing the model to stop calling tools and briefly report
  what was done and what remains, then returns that text.
- **`tool_result` is sent as a map** rather than a raw string, with a test
  covering the on-wire content.

## v1.14.1

### Fixed
- **CLI `-model` no longer leaks settings bound to the previous model.**
  When `-model` (or `-download`) is given on the command line, the config
  file / profile describes the OLD model, and its settings must not carry
  over to the new one:
  - `mmproj` / `mmprojUrl` — a foreign projector crashes llama-server at
    load ("exited before ready");
  - `overrideKV` — previous model metadata (`tokenizer.ggml.pre` etc.)
    silently breaks tokenization of the new model; there is no CLI flag for
    it, so it is always reset;
  - `spec-*` — the draft model is paired with the previous model;
  - explicit `chatTemplate` — template of the previous model; `"auto"` is
    re-resolved for the selected GGUF.
  An explicit CLI flag still wins over the reset — the same idiom as the
  existing `-parallel` rule.
- **Implicit profile from a CLI `-model` no longer inherits router/Slack
  state.** `app.Run` now clears `ProfileDescriptions`, `RouterMode`,
  `RestartMode` and Slack settings on the synthesized profile, so it does
  not pick up router or Slack configuration from the root config.

### Added
- `app.ResolvePaths` warns (soft, non-fatal) when a projector is configured
  but the model architecture is not a known vision family — mirrors the
  `-doctor` check.
- Regression tests: `internal/cli/model_reset_test.go` (reset semantics,
  explicit-flag precedence, no-reset without `-model`), plus cases in
  `internal/app/paths_test.go` and `internal/app/run_test.go`.

### Changed
- Version bumped to `1.14.1` in `cmd/llama-runner/main.go`.

## v1.14.0

### Added
- **Slack integration (`-slack`)** — two-way Socket Mode bot (outbound
  WebSocket, no inbound ports):
  - New CLI flags: `-slack`, `-slack-token` (`SLACK_BOT_TOKEN`),
    `-slack-app-token` (`SLACK_APP_TOKEN`), `-slack-channel` (default
    `#llama-runner`), `-slack-allowed-users`.
  - New config section `slack` (`enabled`, `channel`, `allowedUsers`);
    tokens are deliberately absent from the config file — secrets live only
    in flags or the environment.
  - New package `internal/slack/` — Socket Mode bot with two modes:
    - **AUTO** (with `-p auto`): orchestrator run notifications (step
      started/finished, run completed) and remote control
      (`/llama status|pause|resume|abort|retry|skip`); no `switch` command —
      the orchestrator owns the model.
    - **CHAT** (without `-p auto`): chat interface to the local model through
      the proxy (`/llama ask|chat|model|clear`) with per-thread conversation
      context (FIFO, 20 messages).
  - New `orchestrator.Hooks` (run lifecycle events) and `orchestrator.Control`
    (thread-safe pause/resume/abort/retry/skip, `Reset` between runs) wired
    into `runExecute`/`runInteractive`.
  - New proxy endpoint `GET /internal/model` — the active model alias
    (read-side companion of `/internal/switch`).
  - New `internal/app/proxyswapper.go` — CHAT-mode model switching through
    the proxy's `/internal/switch` (hot swap, not a server restart).
  - Audit logging: every command is logged (user, command, args, time) to
    stderr before the allowlist check.
  - Validation: `-slack` is rejected with `-server` and `-plan-only` (the bot
    would have nothing to serve).

### Changed
- `internal/cli/usage.go` — help text updated with the Slack flag group (RU + EN).
- `internal/i18n/messages.go` — new message keys for the Slack integration.
- `internal/app/run.go` — starts the Slack bot in both AUTO and CHAT branches.
- `internal/app/execute.go`, `internal/app/interactive.go` — accept
  `orchestrator.Hooks` and `*orchestrator.Control` and pass them to the
  orchestrator.
- `internal/proxy/proxy.go` — registered `GET /internal/model`.
- `internal/proxy/router.go` — added `handleInternalModel`.
- `go.mod` / `go.sum` — added `github.com/slack-go/slack v0.36.0` (confirmed
  by the user).
- **Documentation updates** — README.md and README_RU.md updated with the
  "Slack Integration" section, flag table, and examples; CHANGELOG entry.

## v1.13.0

### Added
- **Multimodality (Vision) support** — full vision-model support through
  multimodal projectors (mmproj):
  - New CLI flag `-mmproj-url` — projector URL that llama-server downloads at
    load time (passed as `--mmproj-url` to llama-server).
  - New CLI flag `-download-mmproj` — download a projector before launch using
    the same `<dir><URL>` syntax as `-download` (e.g.
    `~/GGUF/https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf`).
    After download, `-mmproj` points at the fetched file.
  - New CLI flag `-openai-vision` — declares that an external OpenAI-compatible
    provider accepts image blocks; image blocks are converted to OpenAI
    `image_url` parts instead of being dropped.
  - New config fields: `mmprojURL`, `downloadMmproj`, `openaiVision`.
  - New package `internal/gguf/vision.go` — reads `general.architecture` from
    GGUF metadata and checks against a conservative list of known vision
    families (Qwen2-VL, Qwen3-VL, Llama 4, Gemma 3, etc.).
  - New package `internal/proxy/vision.go` — runtime vision check for local
    routes: warns under `-v` when a request carries image blocks but the model
    has no projector configured.
  - New package `internal/app/projector.go` — propagates CLI projector settings
    (`-mmproj` / `-mmproj-url`) into the profile catalog so the router's INI
    preset includes them.
- **Vision diagnostics in `-doctor`** — checks model architecture and warns when:
  - A known vision model lacks a projector (images will be dropped).
  - A projector is set for a non-vision architecture (possible mismatch).
  Both warnings are soft (never fail the launch) and account for models that
  reuse generic text architectures (LLaVA, InternVL, SmolVLM, Moondream).
- **Vision-aware proxy conversion** — image blocks are now converted to OpenAI
  `image_url` parts when any of: local `-mmproj`, `-mmproj-url`, or
  `-openai-vision` is set. Previously only `-mmproj` triggered conversion.

### Changed
- `internal/config/config.go` — added `MmprojURL`, `DownloadMmproj`, and
  `OpenAIVision` fields.
- `internal/cli/parse.go` — registered new flags `-mmproj-url`,
  `-download-mmproj`, `-openai-vision`.
- `internal/cli/usage.go` — help text updated with new flags (RU + EN).
- `internal/i18n/messages.go` — new message keys for vision warnings and flag
  descriptions.
- `internal/app/run.go` — calls `downloadMmproj` pre-step and
  `applyCLIProjector` to propagate projector settings into profiles.
- `internal/proxy/proxy.go` — vision-aware conversion: `ImagesToOpenAI` option
  now checks `Mmproj`, `MmprojURL`, or `OpenAIVision`.
- `internal/proxy/router.go` — calls `warnIfImagesWithoutVision` on local
  routes to surface missing-projector diagnostics under `-v`.
- `internal/doctor/doctor.go` — vision compatibility checks using
  `gguf.Architecture` and `gguf.IsVisionArchitecture`.
- **Documentation updates** — README.md and README_RU.md updated with new
  "Multimodality (Vision)" section, flag tables, and examples.

## v1.12.0

### Added
- **Hot-swap model switching (default)** — llama-server runs without `-m` and
  routes requests by the `model` field in the request body. Model switching
  happens via INI preset reload, no process restart.
  - New package `internal/routerpreset` generates INI presets from the
    `profiles` config section.
  - New package `internal/mcpswitch` implements a minimal MCP HTTP server
    exposing the `switch_model` tool for automatic model switching by the LLM.
  - Proxy tracks active model and rewrites the `model` field on every request.
  - New endpoint `POST /internal/switch` for MCP tool integration.
  - New CLI flags: `-restart` (opt into full server restart on model change),
    `-models-max`, `-models-memory-margin`, `-models-autoload`, `-models-dir`,
    `-sleep-idle-seconds`, `-switch-tool`.
  - New config fields: `modelsMax`, `modelsMemoryMargin`, `modelsAutoload`,
    `modelsDir`, `sleepIdleSeconds`, `switchTool`.
- **WriteMCPConfigMulti** (`internal/proc/mcp.go`) — supports registering
  multiple MCP servers (search + switch) in the Claude Code config.
- **Validation: `-switch-tool` + `-restart` conflict** — the MCP `switch_model`
  tool requires hot-swap mode, so combining it with `-restart` is rejected with
  a clear error message.

### Changed
- **BREAKING: `-router` flag removed** — hot-swap is now the default behaviour
  when a `profiles` section exists in the config file. The `-router` flag is no
  longer needed and has been removed completely. Use `-restart` to opt into the
  legacy full-server-restart behaviour.
- **RouterMode derivation is now conditional** — hot-swap (RouterMode) is
  enabled by default only when a `profiles` catalog exists. Without profiles,
  the launcher falls back to the single-model path (legacy behaviour) instead
  of failing.
- `internal/app/run.go` — the default launch path generates an INI preset,
  resolves server binary path, and optionally starts the MCP switch server;
  `-restart` selects the legacy single-model path.
- `internal/proxy/proxy.go` — router-state initialization and
  `/internal/switch` route.
- `internal/proxy/handlers.go` — router-mode request handling with model
  field rewriting.
- **Documentation updates** — README files and `examples/config.example.json`
  updated to reflect hot-swap as the default, removed stale `routerMode` field
  from config examples, corrected `modelsMax` default to `1` (one model in
  memory at a time), removed confusing `-v` flag from launch examples.

### Fixed
- Hot-swap now correctly resolves the server binary path (tilde expansion
  and absolute path) before launching llama-server.
- Hot-swap: `modelsAutoload` now defaults to `true` (matching llama.cpp's
  own default and the documented behavior), so models are loaded on demand
  instead of every request failing with `400 model is not loaded`. When
  autoload is explicitly disabled, the proxy adds `autoload=true` to the
  upstream request so switching still loads the target model.

## v1.11.5

### Added
- **OverrideKV config field** — new `OverrideKV` field in the config file
  (`internal/config/config.go`) allowing runtime KV overrides for llama-server.
- **GGUF parser** (`internal/gguf`) — a standalone GGUF metadata reader
  (`internal/gguf/gguf.go`) with full test coverage (`gguf_test.go`),
  supporting the new OverrideKV mechanism.
- **CLI compat helpers** (`internal/cli/compat.go`) — new compatibility
  layer (`compat_test.go`) bridging old and new config formats.

### Changed
- Version bumped to `v1.11.5` in `cmd/llama-runner/main.go`, `README.md`,
  `README_RU.md`.

## v1.11.4

### Fixed
- The `/model` menu silently dropped profiles beyond the fourth: Claude Code
  reads only five positions and ignores the numbered
  `ANTHROPIC_CUSTOM_MODEL_OPTION_2` family. Planner profiles (`"mode": "auto"`)
  no longer occupy a menu slot — they execute nothing themselves and stay
  reachable via `-p <name>` and `/model switch-to:<alias>`.

### Added
- Custom `/model` entries show the profile's `description` from config.json
  (single line, capped) instead of `Profile: <alias>`.
- `-v` prints every suffixed `ANTHROPIC_CUSTOM_MODEL_OPTION_*` variable.

## v1.11.3

### Fixed
- **Hot-swap via `/model` in Claude Code mode no longer breaks the session with
  endless `502 … dial tcp 127.0.0.1:8080: connect: connection refused` retries.**
  `ServerManager.StopAndStart` relaunches llama-server on a fresh free port on
  every swap, but `profileSwapper.CurrentURL()` kept deriving the URL from the
  profile's static config (`port` in config.json). The proxy treats the swapper
  as the source of truth (`currentServerURL`), so after the first switch every
  request — including Claude Code's background traffic — went to the old, dead
  port, and the correct URL saved by `setServerURL(newURL)` was never consulted.
  `profileSwapper` now stores the actual base URL returned by
  `ServerManager.SwapTo` and serves it from `CurrentURL()`:
  - updated on every successful swap **and on the rollback path** (restoring
    the previous profile also reallocates the port);
  - the same-alias no-op returns the live URL instead of the config one;
  - cleared in `Stop()`;
  - before the first swap the config-derived URL is still used (the initial
    server really listens on the configured port), so single-model launches
    and existing tests are unchanged.
  Auto mode (`-p auto`) was never affected: the orchestrator uses the URL
  returned by `SwapTo` directly and runs without the proxy.

### Added
- Regression test `TestProfileSwapper_CurrentURL_PrefersLiveURL`
  (`internal/app/swapper_test.go`): `CurrentURL()` and the same-alias `SwapTo`
  must return the live URL, not the config port.

### Changed
- The comment on `profileSwapper.CurrentURL()` now describes the real behaviour
  (it previously claimed the config-derived URL included the swapped port).
- Version fallback in `cmd/llama-runner/main.go` bumped to `1.11.3`.

## v1.11.2
### Removed

- **BREAKING:** The `-git-guard` and `-git-guard-allow-dirty` flags have 
been removed along with the `internal/vcs` package. The guard no longer creates 
a `llama-runner/*` branch, performs a checkpoint commit to the wave, 
or reverts changes on failure. Auto-mode (`-p auto`) no longer affects 
the git state of the working tree.
- The `gitGuard` and `gitGuardAllowDirty` configuration keys have been removed 
from `config.json` (they are silently ignored when reading - backward compat 
for old configs).
- The `-resume` × `-git-guard` incompatibility check (`MsgErrResumeGitGuard`) 
has been removed: the combination no longer exists, and `-resume` works independently.
- Removed strings and examples with `-git-guard` / `-git-guard-allow-dirty` 
(RU + EN) from the help text (`internal/cli/usage.go`).
- Removed keys `MsgFlagGitGuard`, `MsgFlagGitGuardAllowDirty`, `MsgErrGitGuard`, 
`MsgGitGuard*`, `MsgErrGitGuard*`, `MsgErrResumeGitGuard`, `MsgVcs*` from the i18n catalog.

### Changed

- Пример в help-тексте, ссылавшийся на `internal/vcs`, заменён на
  `internal/planner`.

## v1.11.1
### Added
- **Git guard** (`-git-guard`) — branch creation, per-wave checkpoints, rollback on failure
- **Step retries** (`-max-retries`) — retries with error context injection into the prompt
- **Project map** (`-repo-map`) — working directory context in the planner prompt
- **Plan preflight** (`-preflight`) — verify command validation before execution
- **Prior-context propagation** — artifact embedding between dependent steps
- **Human-readable plan listing** — per-line timestamps and step summaries
- **Per-step and total execution timing** — `formatDuration` with millisecond/second/minute/hour formatting
- **Resume support** (`-resume`) — continue last run from journal at `~/.cache/llama-runner/last-run.json`
- **Live step streaming** (`-stream-output`) — step output to terminal with `[step-id]` prefix


## v1.11.0
### Added
- **Git guard:** a new optional `-git-guard` flag for auto mode: a dedicated
  `llama-runner/run-<timestamp>` branch, a checkpoint commit after each
  successful wave, and `git reset --hard` rollback to the last checkpoint on
  a failed wave. Untracked files are never deleted; `-git-guard-allow-dirty`
  permits starting on a dirty tree. New package `internal/vcs`. Off by default.
- **Step retries:** `-max-retries N` (0..5) and the per-profile `maxRetries`
  field retry a failed step on the same model with the previous error and
  output injected into the prompt. Failure kinds are classified
  (`failExec`/`failArtifact`/`failVerify` are retried; setup failures,
  timeouts and cancellation are not). `StepResult.Attempts` records the
  attempt count; the step duration covers all attempts. Off by default.
- **Project map:** `-repo-map` (config `repoMap`) scans the agent's working
  directory before planning — stack markers, language mix, a shallow tree,
  suggested verify commands — and adds a deterministic "Project context"
  block to the planner's system prompt (`planner.Options.Project`). New
  package `internal/repomap`. Off by default.
- **Plan preflight:** `-preflight` (config `preflight`) checks every plan
  before execution: verify syntax via `sh -n`, command availability on PATH,
  artifact paths inside the working directory, dangerous-pattern warnings.
  Errors feed the planner's existing repair round via
  `planner.Options.ExtraCheck`; warnings are printed to stderr. Works in
  `-plan-only`. New package `internal/preflight`. Off by default.
### Fixed
- The retry prompt block is now actually injected into the `claude -p`
  invocation (`internal/orchestrator/step.go` previously accepted the retry
  text but never used it).
- Restored the auto-mode feature bullet in both READMEs, damaged by the
  git-guard documentation edit; added the missing flag-table rows for
  `-git-guard`, `-git-guard-allow-dirty`, `-max-retries`, `-repo-map` and
  `-preflight`.
- CLI help and README examples now cover `-git-guard`, `-git-guard-allow-dirty`,
  `-max-retries`, `-repo-map` and `-preflight`.

## v1.10.1
### Added
- Per-step and total execution timing. `StepResult.Duration` records how
  long each step took (including verification, on every exit path), and
  `Result.Duration` records the whole run. `formatDuration` renders
  `< 1s` as milliseconds (`"250ms"`), `1s–1min` as seconds with one
  decimal (`"3.4s"`, truncated, never rounded up), `1min–1h` as
  `"Xm Ys"`, and `≥ 1h` as `"Xh Ym Zs"`; negative durations clamp to
  zero.
- Prior-context propagation between steps. Each step's prompt now
  includes the results of every step it transitively depends on (via
  `depends_on`), in plan order (oldest first), deduplicated, and capped
  at `priorContextCap = 8` entries (the oldest are dropped). Every prior
  entry carries the step ID, role, model alias, status, goal, artifact,
  and either the step's summary or its error text. Steps without
  dependencies get a prompt byte-identical to the previous version. The
  context lives in `Run`'s in-memory `byID` map and survives every model
  swap — swapping replaces the server, not the orchestrator's state.
- Artifact content embedding. A prior step's artifact whose name reads
  like a path is embedded into the next step's prompt between
  `--- begin artifact <path> ---` and `--- end artifact <path> ---`
  markers, capped at `artifactContentCap = 4096` bytes with a `…`
  suffix. Binary artifacts (a zero byte in the leading
  `artifactSampleSize = 512` bytes), missing files and directories are
  skipped silently — the step is never failed because an artifact could
  not be read.
- Prose artifacts are explicitly marked in the prior block as
  `artifact (description, NOT a file path): …`, so the next step does
  not try to read a file whose name contains spaces. This covers the
  case where the planner put `"findings report"` into the artifact
  field instead of a real path.
- Human-readable plan listing in `-task` and interactive `-p auto`
  modes. Before execution the plan is printed as a header
  (`Plan (N steps):`), an optional summary line, a per-model aggregate
  sorted by alias, and one block per step: sequence number, `[id]`,
  role, alias joined by ` · `, then the `goal:`, `artifact:`,
  `verify:` and `depends_on:` fields (label padded to 10 characters
  including the colon; optional fields printed only when set; one blank
  line between step blocks). JSON output is now emitted only by
  `-plan-only`, where it remains byte-identical for downstream `jq`.
- Per-line wall-clock timestamps on the orchestrator output. Every line
  produced by `orchestrator.Run` — model swaps, waves, step starts,
  step results, the final summary — is prefixed with `HH:MM:SS `
  (24-hour local time). The planning phase, the plan listing, and the
  `-plan-only` JSON are deliberately prefix-free so machine processing
  and `sed -n '/^{/,$p' | jq` keep working. Partial lines without a
  trailing newline are flushed with their own prefix when the run
  returns.
- Planner prompt rule for review steps. When a later step must fix
  problems found by a review step, the review step writes its findings
  to a report file and its `verify` only checks that the report exists
  (e.g. `test -s review-report.md`); the fix step depends on the review
  step and reads the report file. This stops review steps from failing
  `verify` on failing tests and lets the fixing step run.

### Fixed
- Step summaries no longer lose useful information when the model ends
  its output with a short sign-off. The summary now takes the LAST
  CONTENTFUL paragraph of stdout — one with at least
  `summaryMinRunes = 40` runes after whitespace collapsing — falling
  back to the last paragraph when no paragraph qualifies, then to
  stderr when stdout carries no usable text at all. Internal newlines
  collapse to single spaces; long paragraphs are truncated to
  `summaryCap = 300` runes with an ellipsis. Previously a model that
  ended with `"Done."` produced the summary `"Done."` and hid the
  actual result.

### Changed
- `verify` now runs with its own full `StepTimeout` budget derived from
  the parent (run) context, independently of how long the step itself
  took. A step that spent 29 of its 30 minutes inside the model no
  longer leaves `go test` with one minute of budget; `Ctrl-C` still
  cancels both because the parent context is the run's context.
- The i18n message templates `MsgExecStepOK`, `MsgExecStepFail` and
  `MsgExecDone` now carry the measured duration in their arguments, so
  the terminal shows `step N done in 3.4s`,
  `step N failed in 1.2s: <reason>` and
  `Execution finished in 9.7s: 3 of 3 steps done (3 in plan)`. New
  keys (`MsgPlanSummary`, `MsgPlanModels`, `MsgPlanStepLine`,
  `MsgPlanGoal`, `MsgPlanArtifact`, `MsgPlanVerify`, `MsgPlanDepends`,
  `MsgPlanModelCount`) back the plan listing; their ru and en variants
  use identical format specifier sequences, enforced by the existing
  catalog test.

## v1.10.0

### Added
- Auto mode orchestration: a profile with `"mode": "auto"` declares the
  planner; the planner decomposes a task into steps, assigns each step to
  a catalog profile, and `internal/orchestrator` executes the plan,
  hot-swapping llama-server between models. Two entry points:
  `-task "..."` (headless) and interactive (`-p auto` without `-task`).
- `-plan-only` prints the plan JSON to stdout with all diagnostics on
  stderr, so `-plan-only > plan.json` produces parseable output.
- `proxy.Swapper.CurrentURL()` — the proxy now asks the swapper for the
  live URL instead of caching it, so an executor-driven swap is visible
  to the proxy immediately.

### Fixed
- `MsgServerReady` no longer prints "starting Claude Code" in headless
  auto mode where Claude Code is not started; `MsgServerReadyAuto` is
  printed instead.
- `buildPlan` progress (`MsgPlanBuilding`, `MsgPlanRepaired`) moved from
  stdout to stderr.

### Changed
- `examples/config.example.json` and the `install.sh` heredoc now include
  a reference `auto` profile (`Qwen3.5-9B-Agentic-Coder-Q5_K_M.gguf`).
- `AGENTS.md` and `workflow-policy.md` updated to describe auto mode and
  the hot-swap behaviour (the "model fixed at launch" rule now applies to
  non-auto mode only).

## v1.9.0

### Added
- Keyless external provider: `-key none`, `-key ""`, and `"openaiKey": "none"` in the config file make requests to the provider carry **no** `Authorization` header (field `OpenAIKeyless`). `-doctor` reports `not required (no key sent)` for this mode.

### Changed
- `/model` menu is dynamic when the config file declares profiles: profile switching uses `switch-to:<alias>` in the model value, with the startup profile on Opus and other profiles on Sonnet/Fable/Custom. **Known cosmetic issue:** the `switch-to:` prefix is visible in standard slots; a cleaner layout is planned for 1.9.1.
- Per-profile `parallel` and `temp` are honoured; a CLI `-model` resets an inherited `parallel` to `"1"` unless `-parallel` is given explicitly.
- `fit`, `temp`, `reasoning`, `reasoningBudget`, `cacheTypeK`, `cacheTypeV`, `logVerbosity`, `specType`, `specDraftModel`, `specDraftNMax`, `specDraftNGL` are passed through to llama-server and are all reflected in the flags tables and Config file field lists.
- `config.example.json` and the `install.sh` heredoc JSON now include `"temp": "0.2"`, `"fit": "on"`, `"reasoning": "on"`, `"reasoningBudget": "2048"` in every profile.
- Version bump to `1.9.0`.

### Fixed
- Documentation drift: `-temp`, `-top-p`, `-cache-type-k/v`, `-fit`, `-lv`, `-reasoning`, `-reasoning-budget`, `-spec-*` were missing from the flags tables; `temp`, `topP`, `cacheTypeK/V`, `fit`, `logVerbosity`, `reasoning`, `reasoningBudget`, `spec*` were missing from the Config fields lists. Restored in both READMEs.
- `install.sh` example header used `--version v1.8.0`; now generic `vX.Y.Z`.

## v1.8.0

The state of the project before this changelog was introduced. See git
history and GitHub releases for details.