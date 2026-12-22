package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/cli"
	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/doctor"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	"github.com/SkalaSkalolaz/llama-runner/internal/mcpswitch"
	"github.com/SkalaSkalolaz/llama-runner/internal/orchestrator"
	"github.com/SkalaSkalolaz/llama-runner/internal/proc"
	"github.com/SkalaSkalolaz/llama-runner/internal/proxy"
	"github.com/SkalaSkalolaz/llama-runner/internal/routerpreset"
	"github.com/SkalaSkalolaz/llama-runner/internal/runner"
	"github.com/SkalaSkalolaz/llama-runner/internal/slack"
	"github.com/SkalaSkalolaz/llama-runner/internal/update"
)

// run is the whole program minus os.Exit: testable end to end with injected
// argument list, output streams and runner.CommandRunner. It returns the process
// exit code (0 success, 1 runtime/launcher failure, 2 bad configuration or
// flags; help and -version return 0).
//
// Flow:
//  1. parse flags (help → 0; -version prints and exits before anything
//     else can start);
//  2. run the -download pre-step when requested: fetch the model (single
//     file or HF shard set) into the target directory and continue with
//     cfg.Model pointing at it; then resolve the effective model alias
//     (cli.ResolveAlias: CLI -alias > name derived from a CLI -model or
//     -download > config file/profile alias > "local") and resolve the
//     OpenAI key only when an external provider was actually requested;
//     handle the other one-shot modes: -doctor and -update exit here;
//  3. validate and resolve all paths, then build and start llama-server in
//     its own process group, with LD_LIBRARY_PATH pointed at the sibling
//     lib/ or lib64/ directory, the chosen working directory, and logs going
//     either to the rotating log file (-quiet-server) or to the inherited
//     streams; optionally start mcp-search-server the same way;
//  4. register everything with the shutdown coordinator and start the
//     escalating signal handler;
//  5. -server mode: wait for the server and exit with its status;
//     default mode: wait for /health, start the local proxy (always: routing
//     llama-server vs OpenAI when an external provider is configured, a
//     verbatim passthrough to llama-server otherwise),
//     wait for the MCP server and write its config, then launch Claude Code
//     with the ANTHROPIC_* environment — reconnecting its stdio to /dev/tty
//     when the parent's streams were redirected. When Claude Code exits,
//     deferred cleanup stops server and MCP, and run returns.
func Run(args []string, stdout, stderr io.Writer, cmdRunner runner.CommandRunner, version string) int {
	cfg, err := cli.ParseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if cfg.VersionFlag {
		fmt.Fprintln(stdout, version)
		return 0
	}
	if cfg.ServerOnly && cfg.OpenAIBaseURL != "" {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnOpenaiIgnored))
	}

	// Slack: токены в конфиг-файле игнорируются by design — скажем об этом,
	// чтобы пользователь не считал, что используются креды из файла.
	if cfg.SlackTokenInFile {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnSlackTokenInFile))
	}
	// Включённый ФАЙЛОМ Slack не должен ломать режимы, где бота обслужить
	// нечем (-server, -plan-only) и одноразовое обслуживание (-update):
	// снимаем интеграцию с предупреждением. Явный CLI -slack сохраняет
	// жёсткую ошибку валидации — это осознанный противоречивый запрос.
	if cfg.SlackEnabled && !cfg.SlackEnabledFromCLI &&
		(cfg.ServerOnly || cfg.PlanOnly || cfg.UpdateFlag) {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnSlackDisabledMode))
		cfg.SlackEnabled = false
	}

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrHomeDirShort, err))
		return 1
	}

	// --- -download one-shot pre-step ---
	// Runs after the home directory is known and before the alias is
	// resolved, so the downloaded file takes the place of a locally
	// chosen -model in every downstream step (alias derivation, path
	// validation, server args). -version above deliberately ignores
	// -download (it never starts anything); -update never uses a model,
	// so the combination is ambiguous and rejected here.
	if cfg.Download != "" {
		if cfg.UpdateFlag {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrDownloadUpdateConflict))
			return 2
		}
		if code := downloadModel(cfg, home, stdout, stderr, version); code != 0 {
			return code
		}
	}

	// --- -download-mmproj one-shot pre-step ---
	// Same shape as -download above, but for the multimodal projector: the
	// fetched file becomes cfg.Mmproj and is validated by ResolvePaths like
	// any locally configured projector. Independent of -download (either,
	// both, or neither may be given).
	if cfg.DownloadMmproj != "" {
		if cfg.UpdateFlag {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrDownloadMmprojConflict))
			return 2
		}
		if code := downloadMmproj(cfg, home, stdout, stderr, version); code != 0 {
			return code
		}
	}

	// The effective model name is decided once, here, so the llama-server
	// --alias (hence its WebUI card) and ANTHROPIC_DEFAULT_*_MODEL (hence
	// Claude Code's /model entry) can never disagree: previously a stale
	// alias from the config file survived a deliberate `-model` override,
	// so the gpt-oss file was loaded while both places still showed the
	// Qwen alias. Server mode is no longer excluded from naming — it must
	// get the same name the Claude Code mode would have shown. It runs
	// after the -download pre-step on purpose: a downloaded model is a
	// CLI-chosen model, and its alias derives from the fetched GGUF.
	cfg.Alias, _ = cli.ResolveAlias(cfg)

	// Ensure the running alias is in the profile catalog so that
	// switch-to:<cfg.Alias> (Custom 1) resolves for the swapper. When
	// -model X.gguf is given and X is not a declared profile, cfg.Alias is
	// derived from the file name and would otherwise be missing from the
	// catalog. The copy is shallow but with Profiles nil'ed to avoid a
	// self-reference.
	if len(cfg.Profiles) > 0 && cfg.Alias != "" {
		if _, ok := cfg.Profiles[cfg.Alias]; !ok {
			cp := *cfg
			cp.Profiles = nil
			cp.ProfileDescriptions = nil
			cp.RouterMode = false
			cp.RestartMode = false
			cp.ClearSlack()
			cfg.Profiles[cfg.Alias] = &cp
		}
	}

	// A CLI -mmproj / -mmproj-url (or a fetched -download-mmproj) must reach
	// the profile the router actually launches: the INI preset is built from
	// cfg.Profiles, not from cfg. Runs before the eager profile validation so
	// a missing projector file prunes the profile with a loud warning.
	applyCLIProjector(cfg)

	// We pick up the external provider's key ONLY if the external provider
	// is actually requested. Otherwise a developer with OPENAI_API_KEY in the environment
	// would get "-openai is required when using -key" on a local
	// launch (including `-update`), even though OpenAI isn't needed at all.
	if cfg.OpenAIBaseURL != "" || cfg.OpenAIModel != "" || cfg.OpenAIKey != "" {
		resolvedKey, keyless, keyErr := cli.ResolveOpenAIKey(
			cfg.OpenAIKey, cfg.OpenAIKeyFromCLI, os.Getenv, home, stderr)
		if keyErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrResolved, keyErr))
			return 2
		}
		cfg.OpenAIKey = resolvedKey
		cfg.OpenAIKeyless = keyless
	}

	if err := cli.ValidateConfig(cfg); err != nil {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrResolved, err))
		return 2
	}
	if cfg.DoctorFlag {
		return doctor.RunDoctor(cfg, home, cmdRunner, version, stdout, stderr)
	}
	if cfg.UpdateFlag {
		srcAbs := config.ExpandHome(cfg.LlamaSrc, home)
		installAbs := config.ExpandHome(cfg.InstallPrefix, home)
		if err := update.UpdateLlamaCPP(cmdRunner, srcAbs, installAbs, cfg.CudaArch,
			cfg.WithCuda, cfg.Verbose, stdout); err != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrUpdate, err))
			return 1
		}
		fmt.Fprint(stdout, i18n.TF(i18n.MsgUpdateSuccess))
		return 0
	}

	// Eagerly validate every catalog profile so a broken one is excluded
	// from the /model menu now instead of failing at swap time.
	for alias, pc := range cfg.Profiles {
		if err := cli.ValidateConfig(pc); err != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnProfileInvalid, alias, err))
			delete(cfg.Profiles, alias)
			delete(cfg.ProfileDescriptions, alias)
			continue
		}
		if _, code := SpecForConfig(pc, home, io.Discard, io.Discard); code != 0 {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnProfileUnlaunchable, alias))
			delete(cfg.Profiles, alias)
			delete(cfg.ProfileDescriptions, alias)
		}
	}

	// --- auto mode: state the mode explicitly ---
	// The mode must never be implicit: the user sees which model is the
	// planner and how large the worker catalog is. With -server there is
	// no Claude Code to orchestrate, so this is a plain planner launch —
	// said out loud rather than silently implied.
	// (The orchestrator itself hooks in below, after the server is ready.)
	if cfg.AutoMode() {
		fmt.Fprint(stdout, i18n.TF(i18n.MsgAutoModeLine, cfg.Alias, len(cfg.Profiles)))
		if cfg.ServerOnly {
			fmt.Fprint(stdout, i18n.TF(i18n.MsgAutoServerOnly))
		}
	}
	// --- Launch plan: resolved paths, server args, working directory ---
	var spec ServerSpec
	var specCode int
	var presetFile string // cleaned up on exit when router-mode

	if cfg.RouterMode {
		// Router mode: generate INI preset from profiles, write to temp file,
		// build args without -m.
		presetData, genErr := routerpreset.Generate(cfg.Profiles, cfg, home)
		if genErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrResolved, genErr))
			return 2
		}
		pf, writeErr := os.CreateTemp("", "llama-runner-preset-*.ini")
		if writeErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrResolved, writeErr))
			return 1
		}
		presetFile = pf.Name()
		if _, wErr := pf.Write(presetData); wErr != nil {
			_ = pf.Close()
			_ = os.Remove(presetFile)
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrResolved, wErr))
			return 1
		}
		_ = pf.Close()
		_ = os.Chmod(presetFile, 0o600)
		defer os.Remove(presetFile)

		// Resolve and verify the server binary (same as ResolvePaths does for
		// single-model, but without checking cfg.Model — router mode has no -m).
		serverBin, err := filepath.Abs(config.ExpandHome(cfg.ServerBin, home))
		if err != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrResolved, i18n.Errorv(i18n.MsgErrBinAbs, err)))
			return 2
		}
		if _, statErr := os.Stat(serverBin); statErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgBinNotFound, serverBin, statErr))
			return 1
		}

		workDir, wdCode := resolveServerWorkDir(cfg, home, stderr)
		if wdCode != 0 {
			return wdCode
		}

		routerArgs := cli.BuildRouterArgs(cfg, presetFile)
		base := ServerBaseURL(cfg)
		spec = ServerSpec{
			Bin:          serverBin,
			Args:         routerArgs,
			WorkDir:      workDir,
			BaseURL:      base,
			HealthURL:    base + "/health",
			Port:         cfg.Port,
			ReadyTimeout: cfg.ReadyTimeout,
			Verbose:      cfg.Verbose,
		}
		specCode = 0
	} else {
		spec, specCode = SpecForConfig(cfg, home, stdout, stderr)
	}
	if specCode != 0 {
		return specCode
	}

	// --- Log file (Claude Code mode) ---
	sink, sinkCode := OpenServerLog(cfg, home, stdout, stderr)
	if sinkCode != 0 {
		return sinkCode
	}
	defer sink.Close()
	spec.Log = sink.Writer // nil → the manager inherits stdout/stderr

	// --- Centralized shutdown ---
	// Built before the first Start so the manager can register the process
	// the moment it exists. Setpgid is set by the manager for the server (and
	// below for mcp) — red zone #1: they don't read the terminal, the group
	// is needed for group kill. For claude — we do NOT set it (see
	// shutdown.SetClaude).
	shut := NewShutdown()
	mgr := NewServerManager(cmdRunner, shut, stdout, stderr)

	var swapper proxy.Swapper
	var swapperImpl *profileSwapper
	if len(cfg.Profiles) > 0 {
		swapperImpl = NewProfileSwapper(mgr, cfg.Profiles, cfg.Alias, home, sink.Writer, stdout, stderr)
		swapper = swapperImpl
	}
	if cfg.Verbose {
		fmt.Fprint(stdout, i18n.TF(i18n.MsgWorkDirLine, spec.WorkDir))
		fmt.Fprint(stdout, i18n.TF(i18n.MsgCommandLine, spec.Bin, strings.Join(spec.Args, " ")), "\n")
		if sink.Name != "" {
			fmt.Fprint(stdout, i18n.TF(i18n.MsgServerLogFile, sink.Name))
		}
	} else {
		fmt.Fprint(stdout, i18n.TF(i18n.MsgStartingServer, cfg.Host, cfg.Port))
		if sink.Name != "" {
			fmt.Fprint(stdout, i18n.TF(i18n.MsgServerLogFile, sink.Name))
		}
	}

	// --- mcp-search-server ---
	var mcpCmd *exec.Cmd
	if cfg.McpProxy {
		mcpCmd = cmdRunner.Command("mcp-search-server", "--addr", cfg.McpAddr)
		mcpCmd.Env = append(os.Environ(), "SEARCH_ENABLED=true")
		// Own process group for mcp — same as for llama-server (red zone #1:
		// mcp terminal doesn't read, group is needed for group kill). On Windows
		// this is a no-op (see sysproc_windows.go).
		setProcAttr(mcpCmd)
		if sink.Writer != nil {
			mcpCmd.Stdout = sink.Writer
			mcpCmd.Stderr = sink.Writer
		} else {
			mcpCmd.Stdout = stdout
			mcpCmd.Stderr = stderr
		}
		if spec.WorkDir != "" {
			mcpCmd.Dir = spec.WorkDir
		}
		if cfg.Verbose {
			fmt.Fprint(stdout, i18n.TF(i18n.MsgMcpCommandLine, cfg.McpAddr), "\n")
		}
		if startErr := mcpCmd.Start(); startErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrMcpStart, startErr))
			// mcpCmd.Process == nil (Start failed), server not yet started,
			// nothing to stop.
			return 1
		}
		defer proc.StopMcp(mcpCmd)
	}

	// --- Launch llama-server ---
	if startErr := mgr.Start(spec); startErr != nil {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrServerStart, startErr))
		if mcpCmd != nil && mcpCmd.Process != nil {
			_ = mcpCmd.Process.Signal(syscall.SIGINT)
			_ = mcpCmd.Wait()
		}
		return 1
	}
	serverProcess := mgr.Current()
	if mcpCmd != nil {
		shut.SetMCP(mcpCmd)
	}

	var claudeProcess *proc.Tracked
	cleanup := func() {
		if swapperImpl != nil {
			swapperImpl.Stop()
		}
		shut.StopAll()
		if claudeProcess != nil {
			<-claudeProcess.Done
		}
		if cur := mgr.Current(); cur != nil {
			_ = cur.Wait()
		}
	}
	defer cleanup()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	sigDone := make(chan struct{})
	defer close(sigDone)
	go HandleSignals(sigCh, sigDone, shut, stdout, 15*time.Second)

	// =================================================================
	// MODE 1: -server — llama-server only
	// =================================================================
	if cfg.ServerOnly {
		waitErr := serverProcess.Wait()
		if waitErr != nil {
			if exitErr, ok := waitErr.(*exec.ExitError); ok {
				proc.StopMcp(mcpCmd)
				return exitErr.ExitCode()
			}
			fmt.Fprint(stderr, i18n.TF(i18n.MsgServerExitErr, waitErr))
			proc.StopMcp(mcpCmd)
			return 1
		}
		fmt.Fprint(stdout, i18n.TF(i18n.MsgServerDone))
		proc.StopMcp(mcpCmd)
		return 0
	}

	// =================================================================
	// MODE 2 (default): llama-server + Claude Code
	// =================================================================
	baseURL := ServerBaseURL(cfg)
	healthURL := baseURL + "/health"

	fmt.Fprint(stdout, i18n.TF(i18n.MsgWaitingReady, healthURL, cfg.ReadyTimeout))
	if waitErr := proc.WaitForServerProcess(healthURL, cfg.ReadyTimeout, serverProcess); waitErr != nil {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrResolved, waitErr))
		return 1
	}
	// The "server ready" banner names Claude Code — that is the wrong
	// promise in headless auto mode and in the interactive loop. Print it
	// only when Claude Code is actually about to start; the auto branches
	// below announce themselves with MsgServerReadyAuto.
	if !cfg.AutoMode() {
		fmt.Fprint(stdout, i18n.TF(i18n.MsgServerReady))
	}
	if cfg.AutoMode() {
		var sw orchestrator.Swapper
		if swapperImpl != nil {
			sw = swapperImpl
		}
		// Slack AUTO integration: one Control and one StatusInfo for the
		// whole process (the interactive loop reuses them across runs;
		// runExecute Resets the Control before each run). The bot is
		// started once and lives until the process exits; a connection
		// failure is a WARNING, never fatal (docs §8).
		var (
			hooks orchestrator.Hooks
			ctrl  *orchestrator.Control
		)
		if cfg.SlackEnabled {
			// The empty-allowlist warning is duplicated to the process
			// stderr here, before the bot starts: this runs synchronously
			// before Claude Code (the TUI) exists, so it cannot corrupt it.
			// The bot itself logs the same warning to slack.log.
			if len(cfg.SlackAllowedUsers) == 0 {
				fmt.Fprint(stderr, i18n.T(i18n.MsgWarnSlackNoUsers))
			}
			ctrl = orchestrator.NewControl()
			status := &slack.StatusInfo{}
			adapter := slack.NewAutoAdapter(ctrl, status)
			// Bot diagnostics go to the slack.log file sink, never to the
			// process stderr (the TUI's). A failure is non-fatal: the bot
			// runs with io.Discard.
			slackLog, slackLogFile := OpenSlackLog(home, stdout, cfg.Verbose)
			if slackLogFile != nil {
				defer slackLogFile.Close()
			}
			bot, botCancel, berr := startSlackBot(context.Background(), cfg, adapter,
				slack.ModeAuto, stderr, slackLog)

			if berr != nil {
				fmt.Fprint(stderr, i18n.TF(i18n.MsgSlackConnectFailed, berr))
				ctrl = nil
			} else {
				defer botCancel()
				hooks = slack.NewEventsHandler(bot, status)
				ctrl.Alive = bot.Alive
			}
		}
		switch {
		case cfg.PlanOnly:
			// Headless dry-run: build the plan, print it, exit. Cleanup
			// above stops the server.
			ctx, cancel := context.WithTimeout(context.Background(), planTimeout)
			defer cancel()
			return runPlanOnly(ctx, cfg, home, ServerBaseURL(cfg), cmdRunner, stdout, stderr)

		case cfg.Task != "":
			// Headless execution: plan + execute, then stop. Ctrl-C
			// cancels the running step AND (via HandleSignals, still
			// active here) stops the server.
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			execSig := make(chan os.Signal, 1)
			signal.Notify(execSig, os.Interrupt, syscall.SIGTERM)
			defer signal.Stop(execSig)
			go func() {
				select {
				case <-execSig:
					cancel()
				case <-ctx.Done():
				}
			}()
			return runExecute(ctx, cfg, home, ServerBaseURL(cfg), sw, cmdRunner, stdout, stderr, hooks, ctrl)

		default:
			// Interactive: this is the only auto entry point where "type a
			// task" makes sense — headless runs already have their task and
			// -plan-only exits before any prompt could appear.
			fmt.Fprint(stdout, i18n.TF(i18n.MsgServerReadyAuto))
			signal.Stop(sigCh)
			return runInteractive(context.Background(), cfg, home,
				ServerBaseURL(cfg), sw, cmdRunner, os.Stdin, stdout, stderr, hooks, ctrl)
		}
	}
	// --- Local proxy: always in front of Claude Code ---
	// Hybrid mode routes by model name between llama-server and the external
	// provider; without a provider the proxy is a verbatim passthrough to
	// llama-server, so Claude Code sees exactly what a direct connection
	// would have served. The proxy is always there because it is the single
	// place that observes which model name Claude Code picked — the hook
	// model switching builds on.
	var proxySrv *http.Server
	{
		llamaTargetURL := ServerBaseURL(cfg)
		proxyAddr := cfg.ProxyAddr
		if proxyAddr == "" {
			proxyAddr = "127.0.0.1:8082"
		}

		if proxy.ShouldWarnProxyExposure(proxyAddr, cfg) {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnProxyExposure, proxyAddr))
		}
		if cfg.OpenAIProviderConfigured() {
			fmt.Fprint(stdout, i18n.TF(i18n.MsgStartingProxy, proxyAddr, llamaTargetURL, cfg.OpenAIBaseURL))
		} else {
			fmt.Fprint(stdout, i18n.TF(i18n.MsgStartingProxyLocal, proxyAddr, llamaTargetURL))
		}

		var proxyLogWriter io.Writer
		if sink.Writer != nil {
			proxyLogWriter = sink.Writer
		} else {
			w, pf := OpenProxyLog(home, stdout, cfg.Verbose)
			if pf != nil {
				proxyLogWriter = w
				defer pf.Close()
			}
		}
		if cfg.Verbose && proxyLogWriter == nil {
			fmt.Fprint(stdout, i18n.TF(i18n.MsgWarnProxyLogDisabled))
		}

		// The local route is a verbatim passthrough: every request reaches
		// llama-server unchanged (hybrid mode routes by model name instead,
		// see proxy.handlers).
		srv, err := proxy.Start(proxy.Options{
			ProxyAddr:      proxyAddr,
			LlamaServerURL: llamaTargetURL,
			Cfg:            cfg,
			LogWriter:      proxyLogWriter,
			Swapper:        swapper,
		})
		if err != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrProxyStart, err))
			return 1
		}
		proxySrv = srv
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = proxySrv.Shutdown(ctx)
		}()

		// Wait for proxy readiness (not sleep, but poll)
		proxyHealthURL := "http://" + proxyAddr + "/v1/models"
		if err := proc.WaitForServer(proxyHealthURL, 5*time.Second); err != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgProxyNotUp, err))
			return 1
		}

		baseURL = "http://" + proxyAddr

		// --- Slack CHAT integration ---
		// The bot answers questions against the local model through the
		// proxy and switches models through the proxy's /internal/switch
		// (hot swap in router mode, not a server restart). Started once
		// the proxy is up; a connection failure is a WARNING, never
		// fatal (docs §8). The cancel stops the bot next to the proxy
		// shutdown above.
		if cfg.SlackEnabled {
			// The empty-allowlist warning is duplicated to the process
			// stderr here, before the bot starts: this runs synchronously
			// before Claude Code (the TUI) exists, so it cannot corrupt it.
			// The bot itself logs the same warning to slack.log.
			if len(cfg.SlackAllowedUsers) == 0 {
				fmt.Fprint(stderr, i18n.T(i18n.MsgWarnSlackNoUsers))
			}
			var catalog []string
			for alias := range cfg.Profiles {
				catalog = append(catalog, alias)
			}
			chatSwapper := newProxySwapper(baseURL, cfg.ProxyToken, catalog)
			adapter := slack.NewChatAdapter(baseURL, cfg.ProxyToken, chatSwapper)
			// Bot diagnostics go to the slack.log file sink, never to the
			// process stderr (the TUI's). A failure is non-fatal: the bot
			// runs with io.Discard.
			slackLog, slackLogFile := OpenSlackLog(home, stdout, cfg.Verbose)
			if slackLogFile != nil {
				defer slackLogFile.Close()
			}
			_, botCancel, berr := startSlackBot(context.Background(), cfg, adapter,
				slack.ModeChat, stderr, slackLog)
			if berr != nil {
				fmt.Fprint(stderr, i18n.TF(i18n.MsgSlackConnectFailed, berr))
			} else {
				defer botCancel()
			}
		}
	}
	// --- MCP config for Claude Code ---
	var mcpConfigFile string
	if cfg.McpProxy {
		mcpHost, mcpPort, splitErr := net.SplitHostPort(cfg.McpAddr)
		if splitErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrMcpAddrInvalid, cfg.McpAddr, splitErr))
			return 2
		}
		mcpURL := "http://" + net.JoinHostPort(strings.Trim(mcpHost, "[]"), mcpPort)
		mcpHealthURL := mcpURL + "/health"
		mcpEndpointURL := mcpURL + "/mcp"

		fmt.Fprint(stdout, i18n.TF(i18n.MsgWaitingMcpReady, mcpHealthURL))
		if mcpWaitErr := proc.WaitForServer(mcpHealthURL, 15*time.Second); mcpWaitErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnMcpNotReady, mcpWaitErr))
		} else {
			requestedConfigPath := config.ExpandHome(cfg.McpConfigOut, home)
			path, werr := proc.WriteMCPConfig(requestedConfigPath, mcpEndpointURL)
			if werr != nil {
				fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnMcpConfigWrite, werr))
			} else {
				mcpConfigFile = path
				if requestedConfigPath == "" {
					defer os.Remove(mcpConfigFile)
				}
				if cfg.Verbose {
					fmt.Fprint(stdout, i18n.TF(i18n.MsgMcpConfigLine, path, mcpEndpointURL))
				}
			}
		}
	}

	// --- MCP switch_model server (router-mode only) ---
	var switchMCPConfigFile string
	if cfg.RouterMode && cfg.SwitchTool {
		// Build catalog from profiles.
		var catalog []string
		for alias := range cfg.Profiles {
			catalog = append(catalog, alias)
		}

		// Find a free port for the MCP switch server.
		switchAddr := "127.0.0.1:0" // OS assigns a free port
		ln, listenErr := net.Listen("tcp", switchAddr)
		if listenErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnMcpConfigWrite, listenErr))
		} else {
			actualAddr := ln.Addr().String()
			switchURL := "http://" + actualAddr

			// Start the MCP server.
			srv := mcpswitch.NewServer(baseURL, cfg.ProxyToken, catalog)
			mcpSrv := &http.Server{Handler: srv.Handler()}
			go func() { _ = mcpSrv.Serve(ln) }()
			defer func() {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()
				_ = mcpSrv.Shutdown(ctx)
			}()

			// Write MCP config with both search (if enabled) and switch servers.
			entries := []proc.MCPServerEntry{}
			if cfg.McpProxy {
				mcpHost, mcpPort, _ := net.SplitHostPort(cfg.McpAddr)
				mcpURL := "http://" + net.JoinHostPort(strings.Trim(mcpHost, "[]"), mcpPort)
				entries = append(entries, proc.MCPServerEntry{
					Name: "search",
					URL:  mcpURL + "/mcp",
				})
			}
			entries = append(entries, proc.MCPServerEntry{
				Name: "switch",
				URL:  switchURL,
			})

			requestedConfigPath := config.ExpandHome(cfg.McpConfigOut, home)
			path, werr := proc.WriteMCPConfigMulti(requestedConfigPath, entries)
			if werr != nil {
				fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnMcpConfigWrite, werr))
			} else {
				switchMCPConfigFile = path
				if requestedConfigPath == "" {
					defer os.Remove(switchMCPConfigFile)
				}
				if cfg.Verbose {
					fmt.Fprint(stdout, i18n.TF(i18n.MsgMcpConfigLine, path, switchURL))
				}
			}
		}
	}

	// Use the switch MCP config if available, otherwise fall back to the search config.
	finalMCPConfig := mcpConfigFile
	if switchMCPConfigFile != "" {
		finalMCPConfig = switchMCPConfigFile
	}

	// --- Status line (-statusline) ---
	// Generate the script and print the settings snippet before Claude Code
	// starts, so the user can wire it up while the session is already up.
	// A write failure is a WARNING, never fatal.
	if cfg.Statusline {
		setupStatusline(home, stdout, stderr)
	}

	// --- Locate claude ---
	claudePath := config.ExpandHome(cfg.ClaudeBin, home)
	if resolved, lookErr := cmdRunner.LookPath(claudePath); lookErr == nil {
		claudePath = resolved
	} else if !filepath.IsAbs(claudePath) {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgClaudeNotFound, cfg.ClaudeBin, lookErr))
		return 1
	}

	// --- Env and args for claude ---
	claudeEnv := cli.BuildClaudeEnv(cfg, baseURL, os.Environ())
	claudeArgs := cli.BuildClaudeArgs(cfg, finalMCPConfig)

	// --- stdio Claude Code: isolate TUI from redirected output ---
	// Claude Code — interactive TUI, needs a TTY. If the parent writes to
	// a pipe/file (e.g. `llama-runner -v 2>&1 | tee log`), claude will go into
	// non-interactive --print and crash without a prompt. In this case we redirect
	// stdio claude to /dev/tty, while keeping diagnostics in the parent's stdout/stderr.
	var ccTTY *os.File
	if shouldRedirectClaudeToTTY(stdout, stderr) {
		if tty := openTTY(); tty != nil {
			ccTTY = tty
			defer func() { _ = ccTTY.Close() }()
			if cfg.Verbose {
				fmt.Fprint(stdout, i18n.TF(i18n.MsgClaudeTtyRedirect))
			}
		} else {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgWarnNoTty))
		}
	}

	cc := cmdRunner.Command(claudePath, claudeArgs...)
	cc.Env = claudeEnv
	if cfg.Verbose && len(claudeArgs) > 0 {
		fmt.Fprint(stdout, i18n.TF(i18n.MsgClaudeArgsLine, claudeArgs))
	}
	if ccTTY != nil {
		cc.Stdin = ccTTY
		cc.Stdout = ccTTY
		cc.Stderr = ccTTY
	} else {
		cc.Stdin = os.Stdin
		cc.Stdout = stdout
		cc.Stderr = stderr
	}

	// --- Claude working directory ---
	if cfg.ClaudeDir != "" {
		absDir, dirErr := filepath.Abs(config.ExpandHome(cfg.ClaudeDir, home))
		if dirErr != nil {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrClaudeDirAbs, dirErr))
			return 1
		}
		if info, statErr := os.Stat(absDir); statErr != nil || !info.IsDir() {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgErrClaudeDirUnavail, absDir, statErr))
			return 1
		}
		cc.Dir = absDir
	} else if wd, wdErr := os.Getwd(); wdErr == nil {
		cc.Dir = wd
	}

	if cfg.Verbose {
		PrintClaudeDiagnostics(stdout, cfg, claudePath, cc.Dir, baseURL, claudeEnv)
	}

	if startErr := cc.Start(); startErr != nil {
		fmt.Fprint(stderr, i18n.TF(i18n.MsgErrClaudeStart, startErr))
		return 1
	}
	shut.SetClaude(cc)
	claudeProcess = proc.Track(cc)

	ccErr := claudeProcess.Wait()
	if ccErr != nil {
		if exitErr, ok := ccErr.(*exec.ExitError); ok {
			fmt.Fprint(stdout, i18n.TF(i18n.MsgClaudeExitCode, exitErr.ExitCode()))
		} else {
			fmt.Fprint(stderr, i18n.TF(i18n.MsgClaudeExitErr, ccErr))
		}
	} else {
		fmt.Fprint(stdout, i18n.TF(i18n.MsgClaudeDone))
	}

	fmt.Fprint(stdout, i18n.TF(i18n.MsgDone))
	return 0

}
