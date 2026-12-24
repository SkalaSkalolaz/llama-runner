package config

import "time"

// Config is the fully resolved runtime configuration for a single
// llama-runner invocation. It is assembled in layers — built-in defaults
// (see DefaultConfig), then the JSON config file, then a named profile from
// that file, and finally command-line flags — so that precedence is
// CLI > profile > file > defaults (see ParseFlagsWithHome).
//
// Path-valued fields may still contain a leading "~"; expansion happens
// later, at the point of use (ExpandHome plus filepath.Abs). String-typed
// numeric fields (CtxSize, Port, NGL, …) are kept verbatim and passed through
// to llama-server untouched; only fields llama-runner itself interprets are
// parsed. The boolean *Set fields record whether a value was provided
// explicitly (by flag or by file), which changes validation and defaulting
// behaviour in run.
type Config struct {
	// Base
	WorkDir    string
	Host       string
	Port       string
	Model      string
	ServerBin  string
	CtxSize    string
	BatchSize  string
	UbatchSize string
	FlashAttn  string
	Parallel   string
	Tools      string
	Jinja      bool
	McpProxy   bool
	LazyMmap   bool
	Verbose    bool

	// Extra llama.cpp
	NGL    string
	Mmproj string
	// MmprojURL is passed to llama-server as --mmproj-url: a URL the server
	// fetches the multimodal projector from at load time. Unlike Mmproj it is
	// not a local path, so ResolvePaths does not stat it; it is forwarded
	// verbatim. Empty = not set.
	MmprojURL    string
	Temp         string
	TopP         string
	CacheTypeK   string
	CacheTypeV   string
	FitMode      string
	LogVerbosity string

	// OverrideKV carries raw llama.cpp --override-kv entries
	// ("key=type:value"), emitted verbatim at the end of the server args.
	// An entry for tokenizer.ggml.pre suppresses the automatic Qwen4
	// compatibility fallback (see cli.BuildServerArgs / compat.go).
	OverrideKV []string
	// Reasoning depth control for llama-server
	Reasoning       string
	ReasoningBudget string

	// Speculative
	SpecType       string
	SpecDraftModel string
	SpecDraftNMax  string
	SpecDraftNGL   string

	// Update
	UpdateFlag    bool
	LlamaSrc      string
	InstallPrefix string
	WithCuda      bool
	CudaArch      string

	// Auto-download
	// Download holds the composite -download value "<local-dir><url>"; it
	// is consumed by run() before launch (the downloaded file becomes
	// Model) and reset to "" afterwards, so a re-parse cannot trigger a
	// second download.
	Download string

	// DownloadMmproj holds the composite -download-mmproj value
	// "<local-dir><url>" for the multimodal projector; consumed by run()
	// before launch (the downloaded file becomes Mmproj) and reset to ""
	// afterwards, mirroring Download.
	DownloadMmproj string

	// Claude Code
	ServerOnly   bool
	ClaudeBin    string
	ClaudeDir    string
	Alias        string
	ReadyTimeout time.Duration
	ChatTemplate string
	LogFile      string
	QuietServer  bool
	McpAddr      string
	McpConfigOut string
	McpStrict    bool

	// Agent selects the coding frontend: "opencode" (default) or "claude".
	// ClaudeBin/ClaudeDir keep their historical names but describe ANY agent:
	// the binary and the working directory of the selected frontend.
	Agent          string
	AgentBinSet    bool   // bin given explicitly (file or CLI) — beats the kind default
	OpenCodeSchema string // "provider" (default) | "providers" — opencode.json layout

	// OpenCodeConfigName is the config file name inside the delivery directory.
	// Desktop and CLI builds disagree on it; keep it configurable.
	OpenCodeConfigName string
	// OpenCodeStepArgs / OpenCodeInteractiveArgs are argv templates. {model} and
	// {prompt} are substituted as WHOLE arguments, so a prompt containing spaces
	// stays a single argv element.
	OpenCodeStepArgs        string
	OpenCodeInteractiveArgs string
	// AgentConfigProject delivers the config into the agent working directory
	// instead of the cache dir. Opt-in; never overwrites an existing file.
	AgentConfigProject bool
	// AgentConfigKeep skips cleanup so the generated config can be inspected.
	AgentConfigKeep bool
	// TaskFile is the explicit -task-file path; Task holds the resolved text.
	TaskFile string

	// Statusline (-statusline) generates ~/.config/llama-runner/statusline.sh
	// and prints the settings.json snippet for the Claude Code status line.
	// The snippet is printed, never written to ~/.claude automatically.
	// Incompatible with -server, auto mode and -update (see ValidateConfig).
	Statusline bool

	// External OpenAI-compatible provider
	OpenAIBaseURL string
	OpenAIKey     string
	OpenAIModel   string
	// OpenAIPath is the path suffix appended to OpenAIBaseURL when the proxy
	// forwards a request to the external provider. Empty means "no suffix"
	// (used by providers such as OVH Kepler and VLM.run, which serve the
	// endpoint at the base URL itself). The default /chat/completions matches
	// the OpenAI chat/completions path and keeps standard providers
	// (OpenAI, OpenRouter, DeepSeek) working unchanged.
	OpenAIPath string
	// OpenAIKeyless records that the provider was asked to run WITHOUT
	// authentication (-key none, -key "", or "openaiKey": "none" in the
	// config file), as decided by cli.ResolveOpenAIKey. OpenAIKey stays empty
	// in that case: the distinction between "no key on purpose" and "no key
	// found" is what keeps the proxy from inventing an Authorization header,
	// and keeping it a flag rather than a magic string means no code path can
	// accidentally send the literal "none" as a bearer token.
	OpenAIKeyless bool
	// OpenAIVision declares that the external OpenAI-compatible provider
	// accepts image blocks (-openai-vision / "openaiVision": true). Hybrid
	// mode has no local mmproj to inspect, so the user states the provider's
	// vision capability explicitly; when set, image blocks are converted to
	// OpenAI image_url parts instead of being dropped.
	OpenAIVision bool

	VersionFlag      bool
	ProxyAddr        string
	ProxyToken       string
	ProxyAllowRemote bool

	ConfigPath string
	Profile    string
	// Mode is the profile's declared operating mode ("mode" in the config
	// file): "" — the ordinary single-model launch, ModeAuto — the
	// autonomous orchestrator. It is not inherited by profiles from the
	// root section; see AutoMode and cli.ParseFlagsWithHome.
	Mode string
	// Task is the user task handed to the planner (-task). PlanOnly asks
	// for the plan without executing it (-plan-only). Both are per-run CLI
	// intent, not persisted settings, so neither has a FileConfig field.
	Task string
	// Resume continues the last interrupted run from its journal
	// instead of re-planning (-resume). Per-run CLI intent; no
	// config-file field on purpose.
	Resume   bool
	PlanOnly bool
	// RepoMap adds a deterministic project map to the planner prompt
	// (auto mode). Per-run user intent.
	RepoMap bool
	// Preflight checks the plan's verify commands and artifacts before
	// execution (auto mode). Per-run user intent.
	Preflight bool
	// StreamOutput prints each step's live output to the terminal,
	// prefixed with the step ID (auto mode). Per-run user intent.
	StreamOutput         bool
	DoctorFlag           bool
	ChatTemplateFallback string

	LogMaxMB int
	LogKeep  int
	// MaxRetries is the per-run limit of retries for a single step (0 = disabled).
	MaxRetries int

	// Model-switching mode. Two mechanisms exist:
	//   - hot swap (RouterMode, the DEFAULT): llama-server runs without -m
	//     and routes requests by the model field; switching rewrites the
	//     field, no process restart. These tune the built-in model manager.
	//   - restart (-restart): llama-server runs with -m and a model change
	//     fully restarts the process (the legacy behaviour).
	// RestartMode is the user's explicit opt-in (-restart); RouterMode is
	// derived as !RestartMode after parse and is what the rest of the code
	// reads. Both require a non-empty Profiles catalog (there must be models
	// to switch between). All string fields are passed verbatim to llama-server.
	RestartMode     bool
	RouterMode      bool
	ModelsMax       string
	ModelsMemMargin string
	ModelsAutoload  bool
	ModelsDir       string
	SleepIdle       string
	// SwitchTool exposes the MCP switch_model tool so the active LLM can
	// switch models without the /model menu. It drives the hot-swap path, so
	// it is incompatible with -restart (rejected in ValidateConfig).
	SwitchTool bool

	// Slack integration (-slack). The bot connects via Socket Mode (no
	// inbound port) and works in two modes: AUTO (with -p auto: run events
	// + remote control) and CHAT (without: /llama ask against the local
	// model). Tokens come ONLY from flags or the environment
	// (SLACK_BOT_TOKEN / SLACK_APP_TOKEN); the config file carries no
	// secrets (see FileSlackConfig). The bot is never on the critical path:
	// a connection failure is a WARNING, the launch continues without it.
	SlackEnabled      bool
	SlackToken        string
	SlackAppToken     string
	SlackChannel      string
	SlackAllowedUsers []string
	// SlackAllowedUsersRaw is the comma-separated -slack-allowed-users flag
	// value. It is resolved into SlackAllowedUsers after parse (CLI outranks
	// the config file's slack.allowedUsers list); empty means "not given on
	// the CLI", so the file value survives.
	SlackAllowedUsersRaw string

	// Derived — not settable by the user; filled in after parse/validate.
	// ChatTemplateSet reports whether -chat-template (or the file field
	// chatTemplate) was provided explicitly, as opposed to coming from the
	// "auto" default. Explicit templates that are missing are an error;
	// auto-detected ones degrade to the template embedded in the GGUF.
	ChatTemplateSet bool
	// AliasSet reports whether -alias (or the file/profile field alias) was
	// provided explicitly. It is what keeps a file-provided alias from being
	// replaced by the derived/default naming (see cli.ResolveAlias rule 3).
	AliasSet bool
	// AliasFromCLI reports whether -alias was given on the command line. It
	// outranks every other naming source, including a CLI -model override
	// (see cli.ResolveAlias rule 1).
	AliasFromCLI bool
	// AliasFromProfile reports whether the selected -p profile supplied the
	// alias itself. Only the origin label changes: without it a root-file
	// alias would be reported as "profile" in -doctor when a profile that
	// sets no alias is active.
	AliasFromProfile bool
	// OpenAIKeyFromCLI reports whether the -key flag itself was given, which
	// is the only way to tell "-key with an empty value" (no authentication,
	// see OpenAIKeyless) from "no -key at all" (search the environment and the
	// credentials file). Set by flag.Visit in ParseFlagsWithHome, like the
	// other origin flags above.
	OpenAIKeyFromCLI bool
	// SlackEnabledFromCLI reports that -slack was given on the command line
	// (including -slack=false). Отделяет явный выбор CLI от дефолта файла:
	// CLI -slack в режиме без бота остаётся жёсткой ошибкой, файловое
	// включение снимается с предупреждением (см. run()).
	SlackEnabledFromCLI bool

	// SlackAllowedUsersFromCLI reports that -slack-allowed-users was given,
	// so an explicit empty value clears the file's list instead of being
	// ignored (та же идиома, что у -key "").
	SlackAllowedUsersFromCLI bool

	// SlackTokenInFile reports that the config file's slack section carried
	// token/appToken. Значения в Config не попадают: run() только предупреждает
	// об игнорированных полях (MsgWarnSlackTokenInFile).
	SlackTokenInFile bool
	// ModelSet reports whether -model was given on the command line. A
	// command-line model choice invalidates a stale alias coming from the
	// config file, so the visible model name is derived from the chosen
	// GGUF instead (see cli.ResolveAlias rule 2). A profile's model does
	// NOT set this flag: a profile is self-contained and brings its own alias.
	ModelSet bool
	// DownloadOverridesModel reports that BOTH -download and -model were
	// given on the command line: the fetched model wins and the explicit
	// -model is ignored (run() warns about it in -v mode). Like the other
	// origin flags it cannot be derived from the values themselves, because
	// cfg.Model always has at least the built-in default.
	DownloadOverridesModel bool
	// ParallelSet reports whether -parallel was given on the command line.
	// Like AliasFromCLI, it outranks every value inherited from the config
	// file or a profile. When -model is given too, an inherited parallel
	// describes a DIFFERENT model and is reset to "1" unless -parallel was
	// explicit (see ParseFlagsWithHome). Set by flag.Visit, like the other
	// origin flags above.
	ParallelSet bool
	// Profiles holds the fully merged, launch-ready config of every named
	// profile declared in the config file (root config overlaid with the
	// profile's FileConfig, with the profile's alias resolved independently).
	// Empty when the config file has no "profiles" section: that is the
	// signal that the launcher serves a single model, exactly as before.
	// When non-empty, the /model menu advertises every profile and the
	// proxy hot-swaps llama-server on a change of the requested model.
	Profiles map[string]*Config
	// ProfileDescriptions maps a profile's resolved alias to the optional
	// human description from the config file ("description": "..."). Only
	// used to annotate custom /model entries. May be nil.
	ProfileDescriptions map[string]string
}

// OpenAIProviderConfigured reports whether an external OpenAI-compatible
// provider is fully configured and should be used: a base URL, a model name
// there, and either an API key or the explicit decision to go without one.
//
// This is the single answer to "is hybrid mode on?". It used to be spelled
// three ways in three places — validation triggered on ANY of the three
// settings, the proxy started on ALL of them including the key, and the Claude
// Code menu branch keyed on URL+model alone. Those agreed only because a key
// was mandatory; with keyless providers they would disagree, so run() and the
// menu now ask this method. Validation keeps its own, deliberately broader
// test: it must still report a half-configured provider as an error rather
// than quietly falling back to local mode.
func (c *Config) OpenAIProviderConfigured() bool {
	return c.OpenAIBaseURL != "" && c.OpenAIModel != "" &&
		(c.OpenAIKey != "" || c.OpenAIKeyless)
}
