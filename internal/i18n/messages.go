package i18n

// Message keys are declared as constants and used as catalog keys at the
// declaration site of messages below, so a missing translation is impossible
// by construction: each constant appears in exactly one catalog entry.

const (
	// --- General / process helpers (main.go) ---
	MsgStatus             = "status"
	MsgFinishedBeforeRdy  = "finished_before_ready"
	MsgTimeout            = "timeout"
	MsgNotReadyInTime     = "not_ready_in_time"
	MsgLabelServer        = "label_server"
	MsgMcpExitErr         = "mcp_exit_error"
	MsgMcpKill            = "mcp_kill"
	MsgMcpWaitErr         = "mcp_wait_error"
	MsgMcpKillUnconfirmed = "mcp_kill_unconfirmed"

	// --- Config resolution and validation (parse.go, config_file.go) ---
	MsgErrHomeDir              = "err_home_dir"
	MsgErrConfigFileNotFound   = "err_config_file_not_found"
	MsgErrProfileNoConfig      = "err_profile_no_config"
	MsgErrProfileNotFound      = "err_profile_not_found"
	MsgErrAutoFlagConflict     = "err_auto_flag_conflict"
	MsgErrModeBad              = "err_mode_bad"
	MsgErrTaskNeedsAuto        = "err_task_needs_auto"
	MsgErrPlanOnlyNoTask       = "err_plan_only_no_task"
	MsgErrPlanOnlyServer       = "err_plan_only_server"
	MsgErrPlanOnlyUpdate       = "err_plan_only_update"
	MsgErrStatuslineMode       = "err_statusline_mode"
	MsgErrReadyTimeoutPositive = "err_ready_timeout_positive"
	MsgErrHostEmpty            = "err_host_empty"
	MsgErrPortBad              = "err_port_bad"
	MsgErrMcpAddrEmpty         = "err_mcp_addr_empty"
	MsgErrMcpAddrHostPort      = "err_mcp_addr_hostport"
	MsgErrReasoning            = "err_reasoning"
	MsgErrReasoningBudget      = "err_reasoning_budget"
	MsgErrOpenaiRequired       = "err_openai_required"
	MsgErrKeyRequired          = "err_key_required"
	MsgErrModelOpenaiRequired  = "err_model_openai_required"
	MsgErrOpenaiURLBad         = "err_openai_url_bad"
	MsgErrProxyAddrBad         = "err_proxy_addr_bad"
	MsgErrTemplateAbs          = "err_template_abs"
	MsgErrTemplateMissing      = "err_template_missing"
	MsgWarnCredCheck           = "warn_cred_check"
	MsgWarnCredPerms           = "warn_cred_perms"
	MsgWarnCredRead            = "warn_cred_read"
	MsgErrReadyTimeoutBad      = "err_ready_timeout_bad"
	MsgErrConfigRead           = "err_config_read"
	MsgErrConfigJSON           = "err_config_json"

	// --- Flag help descriptions (parse.go) ---
	MsgFlagDir             = "flag_dir"
	MsgFlagHost            = "flag_host"
	MsgFlagPort            = "flag_port"
	MsgFlagModel           = "flag_model"
	MsgFlagBin             = "flag_bin"
	MsgFlagC               = "flag_c"
	MsgFlagB               = "flag_b"
	MsgFlagUb              = "flag_ub"
	MsgFlagFa              = "flag_fa"
	MsgFlagParallel        = "flag_parallel"
	MsgFlagTools           = "flag_tools"
	MsgFlagJinja           = "flag_jinja"
	MsgFlagMcpProxy        = "flag_webui_mcp_proxy"
	MsgFlagLazyMmap        = "flag_lm_lazy"
	MsgFlagVerbose         = "flag_v"
	MsgFlagNgl             = "flag_ngl"
	MsgFlagMmproj          = "flag_mmproj"
	MsgFlagMmprojUrl       = "flag_mmproj_url"
	MsgFlagTemp            = "flag_temp"
	MsgFlagTopP            = "flag_top_p"
	MsgFlagCacheK          = "flag_cache_type_k"
	MsgFlagCacheV          = "flag_cache_type_v"
	MsgFlagFit             = "flag_fit"
	MsgFlagLv              = "flag_lv"
	MsgFlagReasoning       = "flag_reasoning"
	MsgFlagReasoningBudget = "flag_reasoning_budget"
	MsgFlagSpecType        = "flag_spec_type"
	MsgFlagSpecDraftModel  = "flag_spec_draft_model"
	MsgFlagSpecDraftNMax   = "flag_spec_draft_n_max"
	MsgFlagSpecDraftNGL    = "flag_spec_draft_ngl"
	MsgFlagDownload        = "flag_download"
	MsgFlagDownloadMmproj  = "flag_download_mmproj"
	MsgFlagUpdate          = "flag_update"
	MsgFlagLlamaSrc        = "flag_llama_src"
	MsgFlagInstallPrefix   = "flag_install_prefix"
	MsgFlagCuda            = "flag_cuda"
	MsgFlagCudaArch        = "flag_cuda_arch"
	MsgFlagServer          = "flag_server"
	MsgFlagClaudeBin       = "flag_claude_bin"
	MsgFlagAgent           = "flag_agent"
	MsgFlagClaude          = "flag_claude"
	MsgFlagAgentBin        = "flag_agent_bin"
	MsgFlagAgentDir        = "flag_agent_dir"
	MsgFlagTaskFile        = "flag_task_file"
	MsgErrAgentBad         = "err_agent_bad"
	MsgErrAgentConflict    = "err_agent_conflict"
	MsgErrStatuslineAgent  = "err_statusline_agent"
	MsgErrTaskFileRead     = "err_task_file_read"
	MsgErrTaskFileBig      = "err_task_file_big"
	MsgErrTaskFileEmpty    = "err_task_file_empty"
	MsgTaskFromFile        = "task_from_file"
	MsgLblAgent            = "lbl_agent"
	MsgAgentRunLine        = "agent_run_line"
	MsgAgentConfigLine     = "agent_config_line"
	MsgWarnAgentConfig     = "warn_agent_config"
	MsgFlagClaudeDir       = "flag_claude_dir"
	MsgFlagAlias           = "flag_alias"
	MsgFlagReadyTimeout    = "flag_ready_timeout"
	MsgFlagChatTemplate    = "flag_chat_template"
	MsgFlagLogFile         = "flag_log_file"
	MsgFlagQuietServer     = "flag_quiet_server"
	MsgFlagLogMaxMB        = "flag_log_max_mb"
	MsgFlagLogKeep         = "flag_log_keep"
	MsgFlagMcpAddr         = "flag_mcp_addr"
	MsgFlagMcpConfig       = "flag_mcp_config"
	MsgFlagMcpStrict       = "flag_mcp_strict"
	MsgFlagStatusline      = "flag_statusline"
	MsgFlagVersion         = "flag_version"
	MsgFlagOpenai          = "flag_openai"
	MsgFlagOpenaiVision    = "flag_openai_vision"
	MsgFlagKey             = "flag_key"
	MsgFlagModelOpenai     = "flag_model_openai"
	MsgFlagOpenaiPath      = "flag_openai_path"
	MsgFlagProxyAddr       = "flag_proxy_addr"
	MsgFlagProxyToken      = "flag_proxy_token"
	MsgFlagProxyAllowRem   = "flag_proxy_allow_remote"
	MsgFlagConfig          = "flag_config"
	MsgFlagP               = "flag_p"
	MsgFlagDoctor          = "flag_doctor"
	MsgFlagTask            = "flag_task"
	MsgFlagPlanOnly        = "flag_plan_only"
	MsgFlagMaxRetries      = "flag_max_retries"

	// --- Launch flow (run.go) ---
	MsgWarnOpenaiIgnored       = "warn_openai_ignored"
	MsgWarnRouterTuningIgnored = "warn_router_tuning_ignored"
	MsgErrBinAbs               = "err_bin_abs"
	MsgErrModelAbs             = "err_model_abs"
	MsgErrMmprojAbs            = "err_mmproj_abs"
	MsgErrDraftAbs             = "err_draft_abs"
	MsgBinNotFound             = "bin_not_found"
	MsgModelNotFound           = "model_not_found"
	MsgMmprojNotFound          = "mmproj_not_found"
	MsgWarnVisionNoMmproj      = "warn_vision_no_mmproj"
	MsgWarnMmprojArchMismatch  = "warn_mmproj_arch_mismatch"
	MsgDraftNotFound           = "draft_not_found"
	MsgTemplateAutoDetected    = "template_auto_detected"
	MsgErrHomeDirShort         = "err_home_dir_short"
	MsgErrResolved             = "err_resolved"
	MsgWarnTemplateAuto        = "warn_template_auto"
	MsgLdLibPathAlready        = "ld_lib_path_already"
	MsgLdLibPath               = "ld_lib_path"
	MsgErrWorkDirAbs           = "err_work_dir_abs"
	MsgErrWorkDirUnavail       = "err_work_dir_unavail"
	MsgErrModelsDir            = "err_models_dir"
	MsgErrLogDirCreate         = "err_log_dir_create"
	MsgErrLogOpenRotating      = "err_log_open_rotating"
	MsgErrLogOpen              = "err_log_open"
	MsgErrLogChmod             = "err_log_chmod"
	MsgWorkDirLine             = "work_dir_line"
	MsgCommandLine             = "command_line"
	MsgServerLogFile           = "server_log_file"
	MsgStartingServer          = "starting_server"
	MsgMcpCommandLine          = "mcp_command_line"
	MsgErrMcpStart             = "err_mcp_start"
	MsgErrServerStart          = "err_server_start"
	MsgServerExitErr           = "server_exit_error"
	MsgServerDone              = "server_done"
	MsgWaitingReady            = "waiting_ready"
	MsgServerReady             = "server_ready"
	MsgWarnProxyExposure       = "warn_proxy_exposure"
	MsgStartingProxy           = "starting_proxy"
	MsgStartingProxyLocal      = "starting_proxy_local"
	MsgProxyLogFile            = "proxy_log_file"
	MsgSlackLogFile            = "slack_log_file"
	MsgWarnProxyLogDisabled    = "warn_proxy_log_disabled"
	MsgErrProxyStart           = "err_proxy_start"
	MsgProxyNotUp              = "proxy_not_up"
	MsgWaitingMcpReady         = "waiting_mcp_ready"
	MsgWarnMcpNotReady         = "warn_mcp_not_ready"
	MsgWarnMcpConfigWrite      = "warn_mcp_config_write"
	MsgMcpConfigLine           = "mcp_config_line"
	MsgErrMcpAddrInvalid       = "err_mcp_addr_invalid"
	MsgClaudeNotFound          = "claude_not_found"
	MsgClaudeTtyRedirect       = "claude_tty_redirect"
	MsgWarnNoTty               = "warn_no_tty"
	MsgClaudeArgsLine          = "claude_args_line"
	MsgClaudeRunLine           = "claude_run_line"
	MsgErrClaudeDirAbs         = "err_claude_dir_abs"
	MsgErrClaudeDirUnavail     = "err_claude_dir_unavail"
	MsgAnthropicBaseURL        = "anthropic_base_url"
	MsgAnthropicTokenHidden    = "anthropic_token_hidden"
	MsgErrClaudeStart          = "err_claude_start"
	MsgClaudeExitCode          = "claude_exit_code"
	MsgClaudeExitErr           = "claude_exit_error"
	MsgClaudeDone              = "claude_done"
	MsgDone                    = "done"
	MsgSignalReceived          = "signal_received"
	MsgSignalRepeatEscalate    = "signal_repeat_escalate"
	MsgEscalation              = "escalation"
	MsgWarnProfileInvalid      = "warn_profile_invalid"
	MsgWarnProfileUnlaunchable = "warn_profile_unlaunchable"
	MsgWarnProfileDupAlias     = "warn_profile_dup_alias"
	MsgSwapFailed              = "proxy_swap_failed"
	MsgAutoModeLine            = "auto_mode_line"
	MsgAutoServerOnly          = "auto_server_only"
	MsgPlanBuilding            = "plan_building"
	MsgPlanRepaired            = "plan_repaired"
	MsgPlanFallback            = "plan_fallback"
	MsgPlanHeader              = "plan_header"
	MsgPlanSummary             = "plan_summary"
	MsgPlanModels              = "plan_models"
	MsgPlanStepLine            = "plan_step_line"
	MsgPlanGoal                = "plan_goal"
	MsgPlanArtifact            = "plan_artifact"
	MsgPlanVerify              = "plan_verify"
	MsgPlanDepends             = "plan_depends"
	MsgPlanModelCount          = "plan_model_count"
	MsgErrPlanBuild            = "err_plan_build"
	// --- Update mode (run.go, update.go) ---
	MsgUpdateSuccess       = "update_success"
	MsgErrUpdate           = "err_update"
	MsgErrSrcAbs           = "err_src_abs"
	MsgErrSrcNotFound      = "err_src_not_found"
	MsgErrSrcNotDir        = "err_src_not_dir"
	MsgNoUpstreamSkipPull  = "no_upstream_skip_pull"
	MsgGitCmd              = "git_cmd"
	MsgErrGitPull          = "err_git_pull"
	MsgErrInstallPrefixAbs = "err_install_prefix_abs"
	MsgCMakeCmd            = "cmake_cmd"
	MsgErrCMakeConfigure   = "err_cmake_configure"
	MsgBuilding            = "building"
	MsgErrCMakeBuild       = "err_cmake_build"
	MsgInstalling          = "installing"
	MsgErrCMakeInstall     = "err_cmake_install"

	// --- Auto-download (-download, internal/download) ---
	MsgErrDownloadSpec           = "err_download_spec"
	MsgErrDownloadNoURL          = "err_download_no_url"
	MsgErrDownloadNoDir          = "err_download_no_dir"
	MsgErrDownloadUpdateConflict = "err_download_update_conflict"
	MsgErrDownloadMmprojConflict = "err_download_mmproj_conflict"
	MsgWarnDownloadOverrides     = "warn_download_overrides"
	MsgWarnDownloadShardNotFirst = "warn_download_shard_not_first"
	MsgDownloadStarting          = "download_starting"
	MsgDownloadShards            = "download_shards"
	MsgDownloadProgress          = "download_progress"
	MsgDownloadFromCache         = "download_from_cache"
	MsgDownloadDone              = "download_done"
	MsgDownloadFailed            = "download_failed"
	MsgDownloadHTTPError         = "download_http_error"
	MsgDownloadGated             = "download_gated"
	MsgDownloadNotFound          = "download_not_found"
	MsgDownloadRetry             = "download_retry"
	MsgDownloadSizeMismatch      = "download_size_mismatch"
	MsgDownloadURLPath           = "download_url_path"
	MsgErrDownloadFailed         = "err_download_failed"
	MsgErrDownloadDisk           = "err_download_disk"
	MsgErrDownloadResumeFailed   = "err_download_resume_failed"

	// --- Doctor report (doctor.go) ---
	MsgDoctorVersion      = "doctor_version"
	MsgDoctorConfig       = "doctor_config"
	MsgDoctorConfigMiss   = "doctor_config_missing"
	MsgDoctorProfile      = "doctor_profile"
	MsgDoctorModeAuto     = "doctor_mode_auto"
	MsgDoctorAutoCtx      = "doctor_auto_ctx"
	MsgErrDoctorConfig    = "doctor_err_config"
	MsgLblModel           = "lbl_model"
	MsgLblServerBin       = "lbl_server_bin"
	MsgLblMmproj          = "lbl_mmproj"
	MsgLblSpecDraft       = "lbl_spec_draft"
	MsgLblChatTemplate    = "lbl_chat_template"
	MsgLblClaude          = "lbl_claude"
	MsgLblOpenaiKey       = "lbl_openai_key_fmt"
	MsgOpenaiKeyLine      = "openai_key_line"
	MsgNotSet             = "not_set"
	MsgDoctorNotSet       = "doctor_not_set"
	MsgDoctorPathErr      = "doctor_path_err"
	MsgDoctorNotFound     = "doctor_not_found"
	MsgDoctorIsDir        = "doctor_is_dir"
	MsgDoctorOk           = "doctor_ok"
	MsgDoctorClaudeNoPath = "doctor_claude_no_path"
	MsgKeySrcEnvRunner    = "key_src_env_runner"
	MsgKeySrcEnvOpenai    = "key_src_env_openai"
	MsgKeySrcSet          = "key_src_set"
	MsgKeySrcNone         = "key_src_none"
	MsgDoctorServerCmd    = "doctor_server_cmd"
	MsgDoctorAlias        = "doctor_alias"
	MsgAliasSrcCLI        = "alias_src_cli"
	MsgAliasSrcDerived    = "alias_src_derived"
	MsgAliasSrcProfile    = "alias_src_profile"
	MsgAliasSrcFile       = "alias_src_file"
	MsgAliasSrcDefault    = "alias_src_default"

	// --- Proxy (proxy.go, convert.go) ---
	MsgBodyTooLarge      = "proxy_body_too_large"
	MsgInvalidJSON       = "proxy_invalid_json"
	MsgConvertErr        = "proxy_convert_error"
	MsgOpenaiUpstream    = "proxy_openai_upstream"
	MsgUpstreamErr       = "proxy_upstream_connect_error"
	MsgUpstreamOpenai    = "proxy_upstream_openai_error"
	MsgStreamingUnsupp   = "proxy_streaming_unsupported"
	MsgStreamNoDone      = "proxy_stream_no_done"
	MsgStreamInterrupte  = "proxy_stream_interrupted"
	MsgProxyAuthReject   = "proxy_auth_reject"
	MsgProxyUpstream     = "proxy_upstream_line"
	MsgProxyUsage        = "proxy_usage_line"
	MsgProxyDropped      = "proxy_dropped_blocks"
	MsgProxyVisionNoProj = "proxy_vision_no_projector"
	MsgSummaryUnknown    = "summary_unknown"
	MsgSummaryMessages   = "summary_messages"
	MsgErrUnknownProfile = "err_unknown_profile"
	MsgSwapVerbose       = "swap_verbose"
	MsgAutoSwitchIgnored = "auto_switch_ignored"

	// --- Auto mode, interactive loop (internal/app/interactive.go) ---
	MsgServerReadyAuto       = "server_ready_auto"
	MsgInteractivePrompt     = "interactive_prompt"
	MsgInteractiveBye        = "interactive_bye"
	MsgInteractiveTaskFailed = "interactive_task_failed"

	// --- Status line (-statusline, internal/app/statusline.go) ---
	MsgStatuslineSnippet   = "statusline_snippet"
	MsgWarnStatuslineWrite = "warn_statusline_write"

	// --- Planner (internal/planner) ---
	MsgErrPlanNoJSON    = "err_plan_no_json"
	MsgErrPlanJSON      = "err_plan_json"
	MsgErrPlanEmpty     = "err_plan_empty"
	MsgErrPlanTooMany   = "err_plan_too_many"
	MsgErrPlanStepID    = "err_plan_step_id"
	MsgErrPlanDupID     = "err_plan_dup_id"
	MsgErrPlanStepField = "err_plan_step_field"
	MsgErrPlanAlias     = "err_plan_alias"
	MsgErrPlanDep       = "err_plan_dep"
	MsgErrPlanSelfDep   = "err_plan_self_dep"
	MsgErrPlanCycle     = "err_plan_cycle"
	MsgErrPlannerHTTP   = "err_planner_http"
	MsgErrPlannerEmpty  = "err_planner_empty"
	// --- Auto executor (internal/orchestrator, app/execute.go) ---
	MsgExecStepStart      = "exec_step_start"
	MsgExecSwap           = "exec_swap"
	MsgExecWave           = "exec_wave"
	MsgErrExecSwap        = "err_exec_swap"
	MsgExecStepOK         = "exec_step_ok"
	MsgExecStepFail       = "exec_step_fail"
	MsgErrExecStepTimeout = "err_exec_step_timeout"
	MsgErrExecArtifact    = "err_exec_artifact"
	MsgErrExecVerify      = "err_exec_verify"
	MsgErrExecPlan        = "err_exec_plan"
	MsgExecDone           = "exec_done"
	MsgExecStepRetry      = "exec_step_retry"
	MsgErrMaxRetries      = "err_max_retries"

	// --- Repo map & plan preflight (internal/repomap, internal/preflight, app/planonly.go) ---
	MsgFlagRepoMap        = "flag_repo_map"
	MsgFlagPreflight      = "flag_preflight"
	MsgFlagStreamOutput   = "flag_stream_output"
	MsgFlagResume         = "flag_resume"
	MsgResumeLoaded       = "resume_loaded"
	MsgErrResumeNoJournal = "err_resume_no_journal"
	MsgErrResumeMismatch  = "err_resume_mismatch"
	MsgErrResumeJSON      = "err_resume_json"
	MsgErrResumePlanOnly  = "err_resume_plan_only"
	MsgErrResumeNeedsAuto = "err_resume_needs_auto"
	MsgWarnJournalSave    = "warn_journal_save"
	MsgRepoMapLine        = "repo_map_line"
	MsgWarnRepoMap        = "warn_repo_map"
	MsgPreflightFinding   = "preflight_finding"
	MsgPreflightSyntax    = "preflight_syntax"
	MsgPreflightNoCmd     = "preflight_no_cmd"
	MsgPreflightOutside   = "preflight_outside"
	MsgPreflightDangerous = "preflight_dangerous"
	MsgPreflightFailed    = "preflight_failed"

	// --- Model switching (internal/cli, internal/proxy, internal/routerpreset) ---
	MsgFlagRestart           = "flag_restart"
	MsgFlagModelsMax         = "flag_models_max"
	MsgFlagModelsMemMargin   = "flag_models_mem_margin"
	MsgFlagModelsAutoload    = "flag_models_autoload"
	MsgFlagModelsDir         = "flag_models_dir"
	MsgFlagSleepIdle         = "flag_sleep_idle"
	MsgFlagSwitchTool        = "flag_switch_tool"
	MsgFlagNoSwitchTool      = "flag_no_switch_tool"
	MsgErrRouterNoProfiles   = "err_router_no_profiles"
	MsgErrSwitchToolRestart  = "err_switch_tool_restart"
	MsgErrSwitchToolConflict = "err_switch_tool_conflict"

	MsgWarnOpenaiForcesRestart = "warn_openai_forces_restart"

	// --- Slack integration (internal/slack, internal/cli, internal/config) ---
	MsgFlagSlack             = "flag_slack"
	MsgFlagSlackToken        = "flag_slack_token"
	MsgFlagSlackAppToken     = "flag_slack_app_token"
	MsgFlagSlackChannel      = "flag_slack_channel"
	MsgFlagSlackAllowedUsers = "flag_slack_allowed_users"
	MsgErrSlackTokenRequired = "err_slack_token_required"
	MsgErrSlackTokenFormat   = "err_slack_token_format"
	MsgWarnExtraArgs         = "warn_extra_args"
	MsgSlackAppTokenRejected = "slack_app_token_rejected"
	MsgErrSlackAppTokenReq   = "err_slack_app_token_required"
	MsgErrSlackServerOnly    = "err_slack_server_only"
	MsgErrSlackPlanOnly      = "err_slack_plan_only"
	MsgErrSlackSwitchAuto    = "err_slack_switch_auto"
	MsgWarnSlackNoUsers      = "warn_slack_no_users"
	MsgWarnSlackTokenInFile  = "warn_slack_token_in_file"
	MsgWarnSlackDisabledMode = "warn_slack_disabled_mode"
	MsgSlackStarting         = "slack_starting"
	MsgSlackConnected        = "slack_connected"
	MsgSlackConnectFailed    = "slack_connect_failed"
	MsgSlackReconnecting     = "slack_reconnecting"
	MsgSlackUnauthorized     = "slack_unauthorized"
	MsgSlackHelpAuto         = "slack_help_auto"
	MsgSlackHelpChat         = "slack_help_chat"
	MsgSlackWelcomeAuto      = "slack_welcome_auto"
	MsgSlackWelcomeChat      = "slack_welcome_chat"
	MsgSlackRunStarted       = "slack_run_started"
	MsgSlackStepStarted      = "slack_step_started"
	MsgSlackStepOK           = "slack_step_ok"
	MsgSlackStepFailed       = "slack_step_failed"
	MsgSlackRunCompleted     = "slack_run_completed"
	MsgSlackStatus           = "slack_status"
	MsgSlackStatusNone       = "slack_status_none"
	MsgSlackPaused           = "slack_paused"
	MsgSlackResumed          = "slack_resumed"
	MsgSlackAborted          = "slack_aborted"
	MsgSlackRetryQueued      = "slack_retry_queued"
	MsgSlackSkipQueued       = "slack_skip_queued"
	MsgSlackModelSwitched    = "slack_model_switched"
	MsgSlackThinking         = "slack_thinking"
	MsgSlackAskError         = "slack_ask_error"
	MsgSlackModelsList       = "slack_models_list"
	MsgSlackCleared          = "slack_cleared"
	MsgSlackUnknownCommand   = "slack_unknown_command"
	MsgSlackMissingArg       = "slack_missing_arg"
	MsgSlackNoTask           = "slack_no_task"
	MsgSlackAudit            = "slack_audit"

	MsgAgentNotFound          = "agent_not_found"
	MsgErrAgentBinEmpty       = "err_agent_bin_empty"
	MsgFlagAgentConfigProject = "flag_agent_config_project"
	MsgFlagAgentConfigKeep    = "flag_agent_config_keep"
	MsgErrAgentConfigExists   = "err_agent_config_exists"
	MsgErrAgentWorkDirUnknown = "err_agent_workdir_unknown"
)

// messages is the complete translation catalog: one entry per key with the
// Russian and English variants side by side.
var messages = map[string]i18nMessage{
	// --- General / process helpers ---
	MsgStatus:             {"статус %d", "status %d"},
	MsgFinishedBeforeRdy:  {"%s завершился до готовности", "%s finished before becoming ready"},
	MsgTimeout:            {"таймаут", "timeout"},
	MsgNotReadyInTime:     {"%s не стал готов за %v: %v", "%s didn't become ready in %v: %v"},
	MsgLabelServer:        {"сервер", "server"},
	MsgMcpExitErr:         {"mcp-search-server завершился с ошибкой: %v", "mcp-search-server exited with an error: %v"},
	MsgMcpKill:            {"mcp-search-server не завершился за 3 секунды — убиваем", "mcp-search-server did not exit within 3 seconds — killing it"},
	MsgMcpWaitErr:         {"ошибка ожидания mcp-search-server: %v", "error waiting for mcp-search-server: %v"},
	MsgMcpKillUnconfirmed: {"предупреждение: процесс mcp-search-server не подтвердил завершение после Kill", "warning: mcp-search-server did not confirm termination after Kill"},

	// --- Config resolution and validation ---
	MsgErrHomeDir:            {"не удалось получить домашний каталог", "failed to get home directory"},
	MsgErrConfigFileNotFound: {"конфиг-файл %q не найден", "config file %q not found"},
	MsgErrProfileNoConfig:    {"профиль %q не найден: конфиг-файл отсутствует", "profile %q not found: config file is missing"},
	MsgErrProfileNotFound:    {"профиль %q не найден в конфиге", "profile %q not found in config"},
	MsgErrAutoFlagConflict: {
		"режим auto: флаги %s запрещены — профиль планировщика самодостаточен; уберите флаги или измените профиль в конфиге",
		"auto mode: flags %s are not allowed — the planner profile is self-contained; drop the flags or edit the profile in the config file",
	},
	MsgErrModeBad: {
		"некорректный mode %q: ожидается \"auto\" или пустое значение",
		"invalid mode %q: expected \"auto\" or an empty value",
	},
	MsgErrTaskNeedsAuto: {
		"-task и -plan-only доступны только в профиле с \"mode\": \"auto\"",
		"-task and -plan-only are available only in a profile declaring \"mode\": \"auto\"",
	},
	MsgErrPlanOnlyNoTask: {
		"-plan-only требует -task: нечего планировать",
		"-plan-only requires -task: there is nothing to plan",
	},
	MsgErrPlanOnlyServer: {
		"-plan-only несовместим с -server: планировщику нужен режим Claude Code",
		"-plan-only is not compatible with -server: the planner needs the Claude Code mode",
	},
	MsgErrPlanOnlyUpdate: {
		"-plan-only несовместим с -update",
		"-plan-only is not compatible with -update",
	},
	MsgErrStatuslineMode: {
		"-statusline несовместим с -server, auto-режимом и -update: статус-лайн нужен интерактивной сессии Claude Code",
		"-statusline is not compatible with -server, auto mode or -update: the status line belongs to the interactive Claude Code session",
	},
	MsgErrReadyTimeoutPositive: {"-ready-timeout должен быть больше нуля", "-ready-timeout must be greater than zero"},
	MsgErrHostEmpty:            {"-host не может быть пустым", "-host cannot be empty"},
	MsgErrPortBad:              {"некорректный -port %q: ожидается число от 1 до 65535", "invalid -port %q: expected a number from 1 to 65535"},
	MsgErrMcpAddrEmpty:         {"-mcp-addr не может быть пустым", "-mcp-addr cannot be empty"},
	MsgErrMcpAddrHostPort:      {"некорректный -mcp-addr %q: используйте host:port", "invalid -mcp-addr %q: use host:port"},
	MsgErrReasoning:            {"некорректный -reasoning %q: ожидается on, off или auto", "invalid -reasoning %q: expected on, off or auto"},
	MsgErrReasoningBudget:      {"некорректный -reasoning-budget %q: ожидается -1, 0 или положительное число", "invalid -reasoning-budget %q: expected -1, 0 or a positive number"},
	MsgErrOpenaiRequired:       {"-openai обязателен при использовании -key или -model-openai", "-openai is required when using -key or -model-openai"},
	MsgErrKeyRequired:          {"-key обязателен при использовании -openai", "-key is required when using -openai"},
	MsgErrModelOpenaiRequired:  {"-model-openai обязателен при использовании -openai", "-model-openai is required when using -openai"},
	MsgErrOpenaiURLBad:         {"некорректный -openai URL %q: %v", "invalid -openai URL %q: %v"},
	MsgErrProxyAddrBad:         {"некорректный -proxy-addr %q: используйте host:port", "invalid -proxy-addr %q: use host:port"},
	MsgErrTemplateAbs:          {"не удалось определить абсолютный путь chat-template", "failed to determine absolute chat-template path"},
	MsgErrTemplateMissing:      {"указанный -chat-template недоступен или не является обычным файлом: %q (%v)", "the specified -chat-template is unavailable or not a regular file: %q (%v)"},
	MsgWarnCredCheck:           {"предупреждение: не удалось проверить %q: %v", "warning: failed to check %q: %v"},
	MsgWarnCredPerms:           {"предупреждение: %q имеет права %o, рекомендуется 0600", "warning: %q has permissions %o, 0600 is recommended"},
	MsgWarnCredRead:            {"предупреждение: не удалось прочитать %q: %v", "warning: failed to read %q: %v"},
	MsgErrReadyTimeoutBad:      {"некорректный readyTimeout %q", "invalid readyTimeout %q"},
	MsgErrConfigRead:           {"не удалось прочитать конфиг %q", "failed to read config %q"},
	MsgErrConfigJSON:           {"некорректный JSON в конфиге %q", "invalid JSON in config %q"},

	MsgWarnProfileInvalid:      {"предупреждение: профиль %q отброшен: %v", "warning: profile %q excluded: %v"},
	MsgWarnProfileUnlaunchable: {"предупреждение: профиль %q не запускается; исключён из меню /model", "warning: profile %q cannot launch; excluded from /model menu"},
	MsgWarnProfileDupAlias:     {"предупреждение: профиль %q пропущен — алиас %q уже занят", "warning: profile %q skipped — alias %q already taken"},
	MsgSwapFailed:              {"переключение на %q не удалось: %v", "swap to %q failed: %v"},
	MsgAutoModeLine: {
		"Режим: auto — планировщик %s, профилей в каталоге: %d",
		"Mode: auto — planner %s, profiles in catalog: %d",
	},
	MsgAutoServerOnly: {
		"режим auto: -server — запускается только планировщик, без оркестрации",
		"auto mode: -server — starting the planner only, no orchestration",
	},
	MsgPlanBuilding: {"Планировщик %s строит план ...", "Planner %s is building a plan ..."},
	MsgPlanRepaired: {"план принят после исправления", "plan accepted after a repair round"},
	MsgPlanFallback: {
		"предупреждение: валидный план не получен (%v) — показан одношаговый запасной план",
		"warning: no valid plan was produced (%v) — showing a single-step fallback plan",
	},
	MsgPlanHeader:     {"План (%d шагов):", "Plan (%d steps):"},
	MsgPlanSummary:    {"сводка:", "summary:"},
	MsgPlanModels:     {"модели:", "models:"},
	MsgPlanStepLine:   {"%d/%d [%s] %s · %s", "%d/%d [%s] %s · %s"},
	MsgPlanGoal:       {"цель:", "goal:"},
	MsgPlanArtifact:   {"артефакт:", "artifact:"},
	MsgPlanVerify:     {"проверка:", "verify:"},
	MsgPlanDepends:    {"зависит:", "depends:"},
	MsgPlanModelCount: {"%s × %d", "%s × %d"},
	MsgErrPlanBuild:   {"не удалось построить план: %v", "failed to build the plan: %v"},

	// --- Flag help descriptions ---
	MsgFlagDir:             {"рабочая директория...", "working directory..."},
	MsgFlagHost:            {"адрес...", "server address..."},
	MsgFlagPort:            {"порт...", "server port..."},
	MsgFlagModel:           {"путь к GGUF...", "path to GGUF model..."},
	MsgFlagBin:             {"путь к llama-server...", "path to llama-server..."},
	MsgFlagC:               {"размер контекста (-c)", "context size (-c)"},
	MsgFlagB:               {"размер батча (-b)", "batch size (-b)"},
	MsgFlagUb:              {"размер микро-батча (-ub)", "micro-batch size (-ub)"},
	MsgFlagFa:              {"flash attention (-fa)", "flash attention (-fa)"},
	MsgFlagParallel:        {"число параллельных слотов", "number of parallel slots"},
	MsgFlagTools:           {"режим инструментов", "tool mode"},
	MsgFlagJinja:           {"включить Jinja-шаблоны", "enable Jinja templates"},
	MsgFlagMcpProxy:        {"включить CORS-прокси", "enable CORS proxy"},
	MsgFlagLazyMmap:        {"mmap с ленивым режимом", "mmap with lazy mode"},
	MsgFlagVerbose:         {"печатать команду", "print the command before launch"},
	MsgFlagNgl:             {"число слоёв на GPU", "number of layers on GPU"},
	MsgFlagMmproj:          {"путь к mmproj", "path to mmproj"},
	MsgFlagMmprojUrl:       {"URL проектора (mmproj): llama-server скачает его при загрузке (--mmproj-url)", "projector (mmproj) URL: llama-server downloads it at load time (--mmproj-url)"},
	MsgFlagTemp:            {"температура", "temperature"},
	MsgFlagTopP:            {"top-p", "top-p"},
	MsgFlagCacheK:          {"тип K-кэша", "K-cache type"},
	MsgFlagCacheV:          {"тип V-кэша", "V-cache type"},
	MsgFlagFit:             {"режим --fit", "--fit mode"},
	MsgFlagAgent:           {"агент: opencode (по умолчанию) или claude", "agent: opencode (default) or claude"},
	MsgFlagClaude:          {"синоним -agent claude", "shorthand for -agent claude"},
	MsgFlagAgentBin:        {"путь к бинарю агента", "path to the agent binary"},
	MsgFlagAgentDir:        {"рабочая директория агента", "agent working directory"},
	MsgFlagTaskFile:        {"файл с текстом задачи для планировщика", "file with the planner task text"},
	MsgErrAgentBad:         {"некорректный -agent %q: ожидается opencode или claude", "invalid -agent %q: expected opencode or claude"},
	MsgErrAgentConflict:    {"-agent и -claude противоречат друг другу", "-agent and -claude contradict each other"},
	MsgErrStatuslineAgent:  {"-statusline поддерживается только с -agent claude", "-statusline is supported only with -agent claude"},
	MsgErrTaskFileRead:     {"не удалось прочитать файл задачи %q: %v", "failed to read task file %q: %v"},
	MsgErrTaskFileBig:      {"файл задачи больше 1 MiB: %q", "task file exceeds 1 MiB: %q"},
	MsgErrTaskFileEmpty:    {"файл задачи пуст: %q", "task file is empty: %q"},
	MsgTaskFromFile:        {"задача из файла: %s (%d байт)", "task from file: %s (%d bytes)"},
	MsgLblAgent:            {"агент:", "agent:"},
	MsgAgentRunLine:        {"Агент: %s (cwd=%s)", "Agent: %s (cwd=%s)"},
	MsgAgentConfigLine:     {"Конфиг агента: %s", "Agent config: %s"},
	MsgWarnAgentConfig:     {"предупреждение: не удалось записать конфиг агента: %v", "warning: failed to write the agent config: %v"},
	MsgFlagLv:              {"уровень логов (-lv)", "log verbosity (-lv)"},
	MsgFlagReasoning:       {"режим размышлений: on|off|auto (пусто — значение llama-server по умолчанию)", "reasoning mode: on|off|auto (empty = llama-server default)"},
	MsgFlagReasoningBudget: {"бюджет токенов на размышления: -1 (без лимита), 0 (отключить), N (положительное число)", "reasoning token budget: -1 (unlimited), 0 (disabled), N (positive number)"},
	MsgFlagSpecType:        {"тип spec-декодирования", "speculative decoding type"},
	MsgFlagSpecDraftModel:  {"путь к драфтеру", "path to draft model"},
	MsgFlagSpecDraftNMax:   {"n-max драфтера", "draft n-max"},
	MsgFlagSpecDraftNGL:    {"ngl драфтера", "draft ngl"},
	MsgFlagDownload:        {"загрузить модель: <директория><URL> (например ~/GGUF/https://huggingface.co/…)", "download a model: <dir><URL> (e.g. ~/GGUF/https://huggingface.co/…)"},
	MsgFlagDownloadMmproj:  {"загрузить проектор (mmproj): <директория><URL> (например ~/GGUF/https://huggingface.co/…/mmproj-model-f16.gguf)", "download a multimodal projector (mmproj): <dir><URL> (e.g. ~/GGUF/https://huggingface.co/…/mmproj-model-f16.gguf)"},
	MsgFlagUpdate:          {"обновить llama.cpp", "update llama.cpp"},
	MsgFlagLlamaSrc:        {"путь к исходникам", "path to llama.cpp sources"},
	MsgFlagInstallPrefix:   {"префикс установки", "install prefix"},
	MsgFlagCuda:            {"собирать с CUDA", "build with CUDA"},
	MsgFlagCudaArch:        {"архитектура CUDA", "CUDA architecture"},
	MsgFlagServer:          {"только llama-server", "llama-server only"},
	MsgFlagClaudeBin:       {"путь к claude", "path to claude"},
	MsgFlagClaudeDir:       {"рабочая директория claude", "working directory for claude"},
	MsgFlagAlias:           {"алиас модели", "model alias"},
	MsgFlagReadyTimeout:    {"таймаут готовности", "readiness timeout"},
	MsgFlagChatTemplate:    {"шаблон чата", "chat template"},
	MsgFlagLogFile:         {"лог-файл", "log file"},
	MsgFlagQuietServer:     {"уводить логи в файл", "redirect server logs to file"},
	MsgFlagLogMaxMB:        {"макс. размер лога llama-server в МБ перед ротацией (0 — не ротировать)", "max llama-server log size in MB before rotation (0 = no rotation)"},
	MsgFlagLogKeep:         {"сколько архивов лога хранить (0 — без архивов)", "number of log archives to keep (0 = no archives)"},
	MsgFlagMcpAddr:         {"адрес mcp-search-server", "mcp-search-server address"},
	MsgFlagMcpConfig:       {"куда записать MCP-конфиг", "where to write the MCP config"},
	MsgFlagMcpStrict:       {"strict-mcp-config", "strict-mcp-config"},
	MsgFlagStatusline:      {"сгенерировать statusline.sh и напечатать snippet для Claude Code", "generate statusline.sh and print the Claude Code settings snippet"},
	MsgFlagVersion:         {"показать версию", "show version"},
	MsgFlagOpenai:          {"URL OpenAI-совместимого API", "OpenAI-compatible API URL"},
	MsgFlagOpenaiVision:    {"внешний OpenAI-провайдер поддерживает изображения (блоки image конвертируются в image_url)", "the external OpenAI provider accepts images (image blocks are converted to image_url)"},
	MsgFlagKey:             {"API-ключ для внешнего провайдера (\"none\" или \"\" — работать без ключа)", "API key for the external provider (\"none\" or \"\" = no authentication)"},
	MsgFlagModelOpenai:     {"Название модели у внешнего провайдера", "model name at the external provider"},
	MsgFlagOpenaiPath:      {"путь к chat/completions у внешнего провайдера (\"\" — без суффикса, для OVH Kepler / VLM.run)", "path to chat/completions at the external provider (\"\" — no suffix, for OVH Kepler / VLM.run)"},
	MsgFlagProxyAddr:       {"адрес локального прокси (гибридный режим)", "local proxy address (hybrid mode)"},
	MsgFlagProxyToken:      {"токен для аутентификации входящих запросов прокси (пусто — без проверки)", "token for incoming proxy requests (empty = no check)"},
	MsgFlagProxyAllowRem:   {"разрешить не-loopback -proxy-addr без предупреждения", "allow non-loopback -proxy-addr without warning"},
	MsgFlagConfig:          {"путь к конфиг-файлу (\"\" — не читать)", "config file path (\"\" = don't read)"},
	MsgFlagP:               {"профиль из конфиг-файла", "profile from config file"},
	MsgFlagDoctor:          {"показать разрешённые пути и версию, не запуская процессы", "show resolved paths and version without starting processes"},
	MsgFlagTask:            {"задача для планировщика (профиль с \"mode\": \"auto\")", "task for the planner (a profile declaring \"mode\": \"auto\")"},
	MsgFlagPlanOnly:        {"построить план и выйти, без исполнения", "build the plan and exit, without executing it"},
	MsgFlagMaxRetries:      {"повторы провалившегося шага: 0..5 (0 — выключено)", "retries for a failed step: 0..5 (0 — disabled)"},

	// --- Launch flow ---
	MsgWarnOpenaiIgnored:      {"предупреждение: -openai/-key/-model-openai игнорируются в режиме -server", "warning: -openai/-key/-model-openai are ignored in -server mode"},
	MsgErrBinAbs:              {"не удалось определить абсолютный путь llama-server: %v", "failed to determine absolute llama-server path: %v"},
	MsgErrModelAbs:            {"не удалось определить абсолютный путь модели: %v", "failed to determine absolute model path: %v"},
	MsgErrMmprojAbs:           {"не удалось определить абсолютный путь mmproj: %v", "failed to determine absolute mmproj path: %v"},
	MsgErrDraftAbs:            {"не удалось определить абсолютный путь spec-draft-model: %v", "failed to determine absolute spec-draft-model path: %v"},
	MsgBinNotFound:            {"llama-server не найден по пути %q: %v", "llama-server not found at %q: %v"},
	MsgModelNotFound:          {"модель не найдена по пути %q: %v", "model not found at %q: %v"},
	MsgMmprojNotFound:         {"mmproj не найден по пути %q: %v", "mmproj not found at %q: %v"},
	MsgWarnVisionNoMmproj:     {"предупреждение: архитектура модели %q — vision, но mmproj не задан; блоки изображений будут отброшены. Укажите проектор: -mmproj <projector.gguf>", "warning: model architecture %q is vision, but no mmproj is set; image blocks will be dropped. Provide a projector: -mmproj <projector.gguf>"},
	MsgWarnMmprojArchMismatch: {"предупреждение: mmproj задан, но архитектура модели %q не относится к известным vision-семействам; проверьте, что проектор соответствует модели (некоторые vision-модели используют обычные текстовые архитектуры)", "warning: mmproj is set, but the model architecture %q is not a known vision family; verify the projector matches the model (some vision models use generic text architectures)"},
	MsgDraftNotFound:          {"spec-draft-model не найден по пути %q: %v", "spec-draft-model not found at %q: %v"},
	MsgTemplateAutoDetected:   {"Автоопределение шаблона: qwen → %s", "Auto-detected template: qwen → %s"},
	MsgErrHomeDirShort:        {"не удалось получить домашний каталог: %v", "failed to get home directory: %v"},
	MsgErrResolved:            {"ошибка: %v", "error: %v"},
	MsgWarnTemplateAuto:       {"предупреждение: автоматически выбранный шаблон %q недоступен; использую шаблон из GGUF", "warning: automatically selected template %q is unavailable; using the template embedded in the GGUF"},
	MsgLdLibPathAlready:       {"LD_LIBRARY_PATH для llama-server: %s (уже содержит %s)", "LD_LIBRARY_PATH for llama-server: %s (already contains %s)"},
	MsgLdLibPath:              {"LD_LIBRARY_PATH для llama-server: %s", "LD_LIBRARY_PATH for llama-server: %s"},
	MsgErrWorkDirAbs:          {"не удалось определить абсолютный путь рабочей директории: %v", "failed to determine absolute working directory path: %v"},
	MsgErrWorkDirUnavail:      {"рабочая директория %q недоступна: %v", "working directory %q is unavailable: %v"},
	MsgErrModelsDir:           {"каталог моделей %q недоступен или не является каталогом: %v", "models directory %q is unavailable or not a directory: %v"},
	MsgErrLogDirCreate:        {"не удалось создать каталог для логов %q: %v", "failed to create log directory %q: %v"},
	MsgErrLogOpenRotating:     {"не удалось открыть ротируемый лог-файл %q: %v", "failed to open rotating log file %q: %v"},
	MsgErrLogOpen:             {"не удалось открыть лог-файл %q: %v", "failed to open log file %q: %v"},
	MsgErrLogChmod:            {"не удалось установить права доступа к лог-файлу %q: %v", "failed to set log file permissions %q: %v"},
	MsgWorkDirLine:            {"Рабочая директория: %s", "Working directory: %s"},
	MsgCommandLine:            {"Команда: %s %s", "Command: %s %s"},
	MsgServerLogFile:          {"Логи llama-server: %s", "llama-server logs: %s"},
	MsgStartingServer:         {"Запуск llama-server на %s:%s ...", "Starting llama-server on %s:%s ..."},
	MsgMcpCommandLine:         {"MCP-сервер: SEARCH_ENABLED=true mcp-search-server --addr %s", "MCP server: SEARCH_ENABLED=true mcp-search-server --addr %s"},
	MsgErrMcpStart:            {"ошибка запуска mcp-search-server: %v", "failed to start mcp-search-server: %v"},
	MsgErrServerStart:         {"ошибка запуска сервера: %v", "failed to start the server: %v"},
	MsgServerExitErr:          {"сервер завершился с ошибкой: %v", "the server exited with an error: %v"},
	MsgServerDone:             {"llama-server завершён.", "llama-server has finished."},
	MsgWaitingReady:           {"Ожидание готовности сервера (%s), таймаут %v ...", "Waiting for the server to become ready (%s), timeout %v ..."},
	MsgServerReady:            {"llama-server готов. Запуск агента...", "llama-server is ready. Starting the agent..."},
	MsgWarnProxyExposure:      {"предупреждение: прокси слушает не-loopback адрес %s без аутентификации — любой в сети может использовать ваш платный ключ. Задайте -proxy-token (и тот же токен в Claude Code) или явный -proxy-allow-remote.", "warning: the proxy listens on the non-loopback address %s without authentication — anyone on the network can use your paid key. Set -proxy-token (and the same token in Claude Code) or an explicit -proxy-allow-remote."},
	MsgStartingProxy:          {"Запуск прокси на %s (llama → %s, openai → %s)", "Starting the proxy on %s (llama → %s, openai → %s)"},
	MsgStartingProxyLocal:     {"Запуск прокси на %s (все запросы → %s)", "Starting the proxy on %s (all requests → %s)"},
	MsgProxyLogFile:           {"Логи прокси: %s", "Proxy logs: %s"},
	MsgSlackLogFile:           {"Лог Slack: %s", "Slack log: %s"},
	MsgWarnProxyLogDisabled:   {"предупреждение: не удалось открыть лог-файл для [proxy] — логи прокси отключены, чтобы не портить TUI Claude Code", "warning: could not open the [proxy] log file — proxy logging is disabled to avoid corrupting the Claude Code TUI"},
	MsgErrProxyStart:          {"ошибка запуска прокси: %v", "failed to start the proxy: %v"},
	MsgProxyNotUp:             {"прокси не поднялся: %v", "the proxy did not come up: %v"},
	MsgWaitingMcpReady:        {"Ожидание готовности MCP-сервера (%s) ...", "Waiting for the MCP server to become ready (%s) ..."},
	MsgWarnMcpNotReady:        {"предупреждение: mcp-search-server не готов: %v\nClaude Code будет запущен без web_search.", "warning: mcp-search-server is not ready: %v\nClaude Code will start without web_search."},
	MsgWarnMcpConfigWrite:     {"предупреждение: не удалось создать MCP-конфиг: %v", "warning: failed to create the MCP config: %v"},
	MsgMcpConfigLine:          {"MCP-конфиг: %s (url=%s, type=http)", "MCP config: %s (url=%s, type=http)"},
	MsgErrMcpAddrInvalid:      {"некорректный -mcp-addr %q: %v", "invalid -mcp-addr %q: %v"},
	MsgClaudeNotFound:         {"Claude Code не найден (%q): %v", "Claude Code not found (%q): %v"},
	MsgClaudeTtyRedirect:      {"Claude Code: stdio перенаправлен в /dev/tty (родительские stdout/stderr — не TTY)", "Claude Code: stdio redirected to /dev/tty (parent stdout/stderr are not a TTY)"},
	MsgWarnNoTty:              {"предупреждение: stdout/stderr не TTY, /dev/tty недоступен — Claude Code может не запуститься интерактивно", "warning: stdout/stderr are not a TTY and /dev/tty is unavailable — Claude Code may fail to start interactively"},
	MsgClaudeArgsLine:         {"Claude Code args: %v", "Claude Code args: %v"},
	MsgClaudeRunLine:          {"Claude Code: %s (cwd=%s)", "Claude Code: %s (cwd=%s)"},
	MsgErrClaudeDirAbs:        {"не удалось определить абсолютный путь claude-dir: %v", "failed to determine absolute claude-dir path: %v"},
	MsgErrClaudeDirUnavail:    {"claude-dir %q недоступна: %v", "claude-dir %q is unavailable: %v"},
	MsgAnthropicBaseURL:       {"ANTHROPIC_BASE_URL=%s", "ANTHROPIC_BASE_URL=%s"},
	MsgAnthropicTokenHidden:   {"ANTHROPIC_AUTH_TOKEN=<configured via -proxy-token, hidden>", "ANTHROPIC_AUTH_TOKEN=<configured via -proxy-token, hidden>"},
	MsgErrClaudeStart:         {"ошибка запуска Claude Code: %v", "failed to start Claude Code: %v"},
	MsgClaudeExitCode:         {"Claude Code завершён с кодом %d. Останавливаем llama-server...", "Claude Code exited with code %d. Stopping llama-server..."},
	MsgClaudeExitErr:          {"Claude Code завершился с ошибкой: %v", "Claude Code exited with an error: %v"},
	MsgClaudeDone:             {"Claude Code завершён. Останавливаем llama-server...", "Claude Code has finished. Stopping llama-server..."},
	MsgDone:                   {"Готово.", "Done."},
	MsgSignalReceived:         {"\nПолучен сигнал %v — останавливаем дочерние процессы...", "\nReceived signal %v — stopping child processes..."},
	MsgSignalRepeatEscalate:   {"\nПовторный сигнал %v — эскалация без ожидания", "\nRepeated signal %v — escalating without waiting"},
	MsgEscalation:             {"\nЭскалация: %s", "\nEscalation: %s"},

	// --- Update mode ---
	MsgUpdateSuccess:       {"llama.cpp успешно обновлён и установлен.", "llama.cpp has been updated and installed successfully."},
	MsgErrUpdate:           {"ошибка обновления llama.cpp: %v", "llama.cpp update failed: %v"},
	MsgErrSrcAbs:           {"не удалось определить абсолютный путь исходников", "failed to determine absolute sources path"},
	MsgErrSrcNotFound:      {"исходники llama.cpp не найдены по пути %q", "llama.cpp sources not found at %q"},
	MsgErrSrcNotDir:        {"путь %q не является каталогом", "path %q is not a directory"},
	MsgNoUpstreamSkipPull:  {"  (у текущей ветки нет upstream — git pull пропущен, используем текущий код)", "  (current branch has no upstream — git pull skipped, building the current checkout)"},
	MsgGitCmd:              {"  git %s", "  git %s"},
	MsgErrGitPull:          {"git pull", "git pull"},
	MsgErrInstallPrefixAbs: {"не удалось определить абсолютный install-prefix", "failed to determine absolute install-prefix"},
	MsgCMakeCmd:            {"  cmake %s", "  cmake %s"},
	MsgErrCMakeConfigure:   {"cmake configure", "cmake configure"},
	MsgBuilding:            {"Сборка (%d потоков)...", "Building (%d threads)..."},
	MsgErrCMakeBuild:       {"cmake build", "cmake build"},
	MsgInstalling:          {"Установка в %s...", "Installing into %s..."},
	MsgErrCMakeInstall:     {"cmake install", "cmake install"},

	// --- Auto-download (-download) ---
	MsgErrDownloadSpec: {
		"некорректный -download %q: ожидается <dir><url>",
		"invalid -download %q: expected <dir><url>",
	},
	MsgErrDownloadNoURL:          {"в -download не найден http(s)-URL", "no http(s) URL found in -download"},
	MsgErrDownloadNoDir:          {"в -download не указана целевая директория (префикс до URL)", "no target directory in -download (the prefix before the URL)"},
	MsgErrDownloadUpdateConflict: {"-download несовместим с -update", "-download is not compatible with -update"},
	MsgErrDownloadMmprojConflict: {"-download-mmproj несовместим с -update", "-download-mmproj is not compatible with -update"},
	MsgWarnDownloadOverrides:     {"предупреждение: -model игнорируется, потому что задан -download", "warning: -model is ignored because -download is set"},
	MsgWarnDownloadShardNotFirst: {
		"  передан шард %d — точка входа будет шард 1",
		"  shard %d was given — the entry point will be shard 1",
	},
	MsgDownloadProgress: {
		"  %s: %d%% %s %s / %s  %s/s  ETA %s",
		"  %s: %d%% %s %s / %s  %s/s  ETA %s",
	},
	MsgDownloadStarting: {"Загрузка %s → %s", "Downloading %s → %s"},
	MsgDownloadShards:   {"  это шардированная модель: %d файлов", "  this is a sharded model: %d files"},
	MsgDownloadFromCache: {
		"  уже скачано: %s",
		"  already downloaded: %s",
	},
	MsgDownloadDone:      {"  ✓ %s (%s)", "  ✓ %s (%s)"},
	MsgDownloadFailed:    {"  не удалось скачать %s: %v", "  failed to download %s: %v"},
	MsgDownloadHTTPError: {"  HTTP %d на %s", "  HTTP %d on %s"},
	MsgDownloadGated:     {"  модель требует токена (HF_TOKEN / HUGGING_FACE_HUB_TOKEN): %s", "  the model requires a token (HF_TOKEN / HUGGING_FACE_HUB_TOKEN): %s"},
	MsgDownloadNotFound:  {"  файл не найден на HuggingFace: %s", "  file not found on HuggingFace: %s"},
	MsgDownloadRetry:     {"  повтор через %v (%d/%d): %v", "  retrying in %v (%d/%d): %v"},
	MsgDownloadSizeMismatch: {
		"  размер не совпадает (локально %d, удалённо %d) — перекачиваю",
		"  size mismatch (local %d, remote %d) — re-downloading",
	},
	MsgDownloadURLPath: {"  URL: %s\n  путь: %s", "  URL: %s\n  path: %s"},
	MsgErrDownloadFailed: {
		"не удалось скачать %s",
		"failed to download %s",
	},
	MsgErrDownloadDisk: {
		"не удалось создать директорию %q",
		"failed to create directory %q",
	},
	MsgErrDownloadResumeFailed: {
		"повторите команду — докачка продолжится с .partial-файла",
		"run the command again — the download will resume from the .partial file",
	},

	// --- Doctor report ---
	MsgDoctorVersion:    {"  версия:         %s", "  version:        %s"},
	MsgDoctorConfig:     {"  конфиг:         %s", "  config:         %s"},
	MsgDoctorConfigMiss: {"  конфиг:         %s (не найден — встроенные дефолты)", "  config:         %s (not found — built-in defaults)"},
	MsgDoctorProfile:    {"  профиль:        %s", "  profile:        %s"},
	MsgDoctorModeAuto:   {"  режим:          auto (планировщик)", "  mode:           auto (planner)"},
	MsgDoctorAutoCtx: {
		"  контекст auto:  %d (максимум по профилям с parallel=1)",
		"  auto context:   %d (max over profiles with parallel=1)",
	},
	MsgErrDoctorConfig:    {"  ошибка конфига: %v", "  config error: %v"},
	MsgLblModel:           {"модель:", "model:"},
	MsgLblServerBin:       {"llama-server:", "llama-server:"},
	MsgLblMmproj:          {"mmproj:", "mmproj:"},
	MsgLblSpecDraft:       {"spec-draft:", "spec-draft:"},
	MsgLblChatTemplate:    {"chat-template:", "chat-template:"},
	MsgLblClaude:          {"claude:", "claude:"},
	MsgLblOpenaiKey:       {"OpenAI-ключ:", "OpenAI key:"},
	MsgOpenaiKeyLine:      {"  %-15s %s", "  %-15s %s"},
	MsgNotSet:             {"(не задан)", "(not set)"},
	MsgDoctorNotSet:       {"  %-15s (не задан)", "  %-15s (not set)"},
	MsgDoctorPathErr:      {"  %-15s %s (ошибка пути: %v)", "  %-15s %s (path error: %v)"},
	MsgDoctorNotFound:     {"  %-15s %s (НЕ найден: %v)", "  %-15s %s (NOT FOUND: %v)"},
	MsgDoctorIsDir:        {"  %-15s %s (ЭТО КАТАЛОГ)", "  %-15s %s (IS A DIRECTORY)"},
	MsgDoctorOk:           {"  %-15s %s (OK)", "  %-15s %s (OK)"},
	MsgDoctorClaudeNoPath: {"  %-15s %s (НЕ найден в PATH)", "  %-15s %s (NOT found in PATH)"},
	MsgKeySrcEnvRunner:    {"задан (env LLAMA_RUNNER_OPENAI_KEY)", "set (env LLAMA_RUNNER_OPENAI_KEY)"},
	MsgKeySrcEnvOpenai:    {"задан (env OPENAI_API_KEY)", "set (env OPENAI_API_KEY)"},
	MsgKeySrcSet:          {"задан", "set"},
	MsgKeySrcNone:         {"не требуется (ключ не передаётся)", "not required (no key sent)"},
	MsgDoctorServerCmd:    {"\nКоманда llama-server:\n  %s %s", "\nllama-server command:\n  %s %s"},
	MsgDoctorAlias:        {"  эффективный алиас:  %s (%s)", "  effective alias:  %s (%s)"},
	MsgAliasSrcCLI:        {"CLI", "CLI"},
	MsgAliasSrcDerived:    {"выведен из модели", "derived from model"},
	MsgAliasSrcProfile:    {"профиль", "profile"},
	MsgAliasSrcFile:       {"конфиг-файл", "config file"},
	MsgAliasSrcDefault:    {"по умолчанию", "default"},

	// --- Proxy ---
	MsgBodyTooLarge:      {"тело запроса больше %d байт", "request body larger than %d bytes"},
	MsgInvalidJSON:       {"некорректный JSON: %v", "invalid JSON: %v"},
	MsgConvertErr:        {"ошибка конвертации: %v", "convert: %v"},
	MsgOpenaiUpstream:    {"ответ openai: %s", "openai upstream: %s"},
	MsgStreamingUnsupp:   {"стриминг не поддерживается", "streaming unsupported"},
	MsgStreamNoDone:      {"поток апстрима завершился без [DONE]", "upstream stream ended before [DONE]"},
	MsgStreamInterrupte:  {"поток апстрима прерван: %v", "upstream stream interrupted: %v"},
	MsgProxyAuthReject:   {"аутентификация отклонена: %s %s (токен не совпадает или отсутствует)", "auth rejected: %s %s (token mismatch or missing)"},
	MsgProxyUsage:        {"← использование: input_tokens=%d, output_tokens=%d", "← usage: input_tokens=%d, output_tokens=%d"},
	MsgUpstreamErr:       {"llama-server: %v", "llama-server: %v"},
	MsgUpstreamOpenai:    {"openai: %v", "openai: %v"},
	MsgProxyUpstream:     {"→ апстрим: %s", "→ upstream: %s"},
	MsgProxyDropped:      {"отброшено блоков: %s (thinking не имеет аналога в OpenAI, image требует -mmproj)", "dropped blocks: %s (thinking has no OpenAI equivalent, image requires -mmproj)"},
	MsgProxyVisionNoProj: {"запрос содержит изображения, но у активной модели %q нет проектора (mmproj) — изображение не будет обработано", "request contains images, but the active model %q has no projector (mmproj) — the image will not be processed"},
	MsgSummaryUnknown:    {"%d неизвестных", "%d unknown"},
	MsgSummaryMessages:   {"%d сообщений: system=%v, assistant с tool_calls=%d, tool-ответов=%d, схем инструментов=%d", "%d messages: system=%v, assistant with tool_calls=%d, tool replies=%d, tool schemas=%d"},
	MsgErrUnknownProfile: {
		"профиль %q отсутствует в каталоге",
		"profile %q is not in the catalog",
	},
	MsgSwapVerbose: {
		"переключение профиля: %s → %s",
		"switching profile: %s → %s",
	},
	MsgServerReadyAuto: {
		"llama-server готов. Режим auto — введите задачу.",
		"llama-server is ready. Auto mode — type a task.",
	},
	MsgInteractivePrompt: {
		"Задача (или 'exit' для выхода): ",
		"Task (or 'exit' to quit): ",
	},
	MsgInteractiveBye: {
		"Выход.",
		"Bye.",
	},
	MsgInteractiveTaskFailed: {
		"Задача завершилась с кодом %d. Введите новую задачу или 'exit'.",
		"Task exited with code %d. Enter a new task or 'exit'.",
	},
	MsgStatuslineSnippet: {
		"Добавьте в ~/.claude/settings.json: %s",
		"Add to ~/.claude/settings.json: %s",
	},
	MsgWarnStatuslineWrite: {
		"предупреждение: не удалось записать statusline.sh: %v — статус-лайн не будет сгенерирован",
		"warning: could not write statusline.sh: %v — the status line will not be generated",
	},
	MsgAutoSwitchIgnored: {
		"auto: ручное переключение на %q проигнорировано — моделью владеет оркестратор",
		"auto: manual switch to %q ignored — the orchestrator owns the model",
	},
	// --- Planner ---
	MsgErrPlanNoJSON:    {"в ответе модели нет JSON", "no JSON found in the model reply"},
	MsgErrPlanJSON:      {"не удалось разобрать JSON плана", "failed to parse the plan JSON"},
	MsgErrPlanEmpty:     {"план не содержит шагов", "the plan contains no steps"},
	MsgErrPlanTooMany:   {"шагов %d больше лимита %d", "%d steps exceed the limit of %d"},
	MsgErrPlanStepID:    {"шаг %d: пустой id", "step %d: empty id"},
	MsgErrPlanDupID:     {"повторяющийся id шага %q", "duplicate step id %q"},
	MsgErrPlanStepField: {"шаг %q: не заполнено поле %s", "step %q: field %s is empty"},
	MsgErrPlanAlias:     {"шаг %q: алиас %q отсутствует в каталоге", "step %q: alias %q is not in the catalog"},
	MsgErrPlanDep:       {"шаг %q: зависимость %q не найдена в плане", "step %q: dependency %q is not in the plan"},
	MsgErrPlanSelfDep:   {"шаг %q зависит сам от себя", "step %q depends on itself"},
	MsgErrPlanCycle:     {"зависимости плана образуют цикл", "the plan dependencies form a cycle"},
	MsgErrPlannerHTTP:   {"planner: HTTP %d: %s", "planner: HTTP %d: %s"},
	MsgErrPlannerEmpty:  {"planner: модель вернула пустой ответ", "planner: the model returned an empty reply"},
	// --- Auto executor ---
	MsgExecStepStart:      {"Шаг %d/%d: %s (%s) — модель %s", "Step %d/%d: %s (%s) — model %s"},
	MsgExecSwap:           {"переключение модели: %s → %s", "switching model: %s → %s"},
	MsgExecWave:           {"волна на модели %s: шагов %d, слотов %d", "wave on model %s: %d steps, %d slots"},
	MsgErrExecSwap:        {"переключение на %q не удалось: %v", "swap to %q failed: %v"},
	MsgExecStepOK:         {"шаг %s выполнен за %s", "step %s done in %s"},
	MsgExecStepFail:       {"шаг %s не выполнен за %s: %v", "step %s failed in %s: %v"},
	MsgErrExecStepTimeout: {"шаг %s не завершился за %v", "step %s did not finish within %v"},
	MsgErrExecArtifact:    {"артефакт %q не найден: %v", "artifact %q not found: %v"},
	MsgErrExecVerify:      {"проверка %q не прошла: %s", "verification %q failed: %s"},
	MsgErrExecPlan:        {"не удалось упорядочить план: %v", "failed to order the plan: %v"},
	MsgExecDone:           {"Исполнение завершено за %s: выполнено %d из %d шагов (в плане %d)", "Execution finished in %s: %d of %d steps done (%d in plan)"},
	MsgExecStepRetry:      {"[повтор %d/%d] повтор шага %s: %v", "[retry %d/%d] retrying step %s: %v"},
	MsgErrMaxRetries:      {"некорректный -max-retries %d: ожидается число от 0 до 5", "invalid -max-retries %d: expected a number from 0 to 5"},

	// --- Repo map & plan preflight ---
	MsgFlagRepoMap:        {"добавить карту проекта в промпт планировщика", "add a project map to the planner prompt"},
	MsgFlagPreflight:      {"проверить verify-команды и артефакты плана до исполнения", "check the plan verify commands and artifacts before execution"},
	MsgFlagStreamOutput:   {"печатать живой вывод шагов в терминал (auto-режим)", "print each step's live output to the terminal (auto mode)"},
	MsgFlagResume:         {"продолжить последний прогон с места остановки (журнал в ~/.cache/llama-runner/last-run.json)", "resume the last run from where it stopped (journal in ~/.cache/llama-runner/last-run.json)"},
	MsgResumeLoaded:       {"продолжение прогона: %d из %d шагов уже выполнено", "resuming run: %d of %d steps already done"},
	MsgErrResumeNoJournal: {"журнал прогона не найден (%s): сначала запустите задачу", "no run journal found (%s): run a task first"},
	MsgErrResumeMismatch:  {"журнал не соответствует текущей задаче или директории — -resume невозможен", "the journal does not match the current task or directory — cannot -resume"},
	MsgErrResumeJSON:      {"журнал прогона повреждён: %v", "the run journal is corrupt: %v"},
	MsgErrResumePlanOnly:  {"-resume несовместим с -plan-only", "-resume is not compatible with -plan-only"},
	MsgErrResumeNeedsAuto: {"-resume доступен только в профиле с \"mode\": \"auto\"", "-resume is available only in a profile declaring \"mode\": \"auto\""},
	MsgWarnJournalSave:    {"предупреждение: не удалось сохранить журнал прогона: %v", "warning: failed to save the run journal: %v"},
	MsgRepoMapLine:        {"карта проекта: %s (стек: %s)", "project map: %s (stack: %s)"},
	MsgWarnRepoMap:        {"предупреждение: карта проекта недоступна: %v", "warning: project map unavailable: %v"},
	MsgPreflightFinding:   {"[preflight] шаг %s: %s", "[preflight] step %s: %s"},
	MsgPreflightSyntax:    {"проверка %q: синтаксическая ошибка: %s", "verify %q: syntax error: %s"},
	MsgPreflightNoCmd:     {"проверка %q: команда %q не найдена в PATH", "verify %q: command %q not found in PATH"},
	MsgPreflightOutside:   {"артефакт %q вне рабочей директории", "artifact %q is outside the working directory"},
	MsgPreflightDangerous: {"проверка %q содержит опасную команду (%s)", "verify %q contains a dangerous command (%s)"},
	MsgPreflightFailed:    {"план не прошёл preflight: %s", "the plan failed preflight: %s"},

	// --- Model switching ---
	MsgFlagRestart:           {"переключение моделей через полный перезапуск llama-server (по умолчанию — горячая замена без перезапуска)", "switch models by fully restarting llama-server (default is hot swap without restart)"},
	MsgFlagModelsMax:         {"максимум одновременно загруженных моделей при горячей замене", "maximum number of simultaneously loaded models with hot swap"},
	MsgFlagModelsMemMargin:   {"MiB памяти, которые роутер оставляет свободными при загрузке модели", "MiB of memory the router keeps free when loading a model"},
	MsgFlagModelsAutoload:    {"автоматически загружать модель при первом запросе (по умолчанию true)", "automatically load a model on first request (default true)"},
	MsgFlagModelsDir:         {"каталог GGUF-файлов для горячей замены (альтернатива --models-preset; в router-режиме приоритетнее его)", "directory of GGUF files for hot swap (alternative to --models-preset; takes precedence in router mode)"},
	MsgFlagSleepIdle:         {"секунды простоя перед выгрузкой весов модели", "seconds of idleness before unloading model weights"},
	MsgFlagSwitchTool:        {"открыть MCP-инструмент switch_model для переключения модели из сессии", "expose the MCP switch_model tool for in-session model switching"},
	MsgFlagNoSwitchTool:      {"запретить MCP-инструмент switch_model (отменяет авто-включение для -claude/-agent claude)", "forbid the MCP switch_model tool (overrides the auto-enable for -claude/-agent claude)"},
	MsgErrRouterNoProfiles:   {"переключение моделей требует секцию profiles в конфиг-файле (нечего переключать)", "model switching requires a profiles section in the config file (nothing to switch between)"},
	MsgErrSwitchToolRestart:  {"-switch-tool несовместим с -restart: MCP-инструмент switch_model работает только с горячей заменой (уберите -restart или -switch-tool)", "-switch-tool is incompatible with -restart: the switch_model MCP tool works only with hot swap (drop -restart or -switch-tool)"},
	MsgErrSwitchToolConflict: {"-switch-tool и -no-switch-tool взаимоисключающие (уберите один из них)", "-switch-tool and -no-switch-tool are mutually exclusive (drop one of them)"},

	// --- Streaming & resume (internal/orchestrator, app/execute.go) ---

	MsgWarnOpenaiForcesRestart: {
		"предупреждение: -openai автоматически включает -restart (горячая замена не поддерживает внешний провайдер)",
		"warning: -openai automatically enables -restart (hot swap does not support external providers)",
	},

	// --- Slack integration ---
	MsgFlagSlack:             {"включить интеграцию со Slack (бот Socket Mode: уведомления и удалённое управление)", "enable Slack integration (Socket Mode bot: notifications and remote control)"},
	MsgFlagSlackToken:        {"Slack bot token (xoxb-...); по умолчанию из переменной SLACK_BOT_TOKEN", "Slack bot token (xoxb-...); defaults to the SLACK_BOT_TOKEN environment variable"},
	MsgFlagSlackAppToken:     {"Slack app-level token (xapp-...) для Socket Mode; по умолчанию из SLACK_APP_TOKEN", "Slack app-level token (xapp-...) for Socket Mode; defaults to SLACK_APP_TOKEN"},
	MsgFlagSlackChannel:      {"канал Slack для уведомлений (по умолчанию #llama-runner)", "Slack channel for notifications (default #llama-runner)"},
	MsgFlagSlackAllowedUsers: {"список user ID через запятую, которым разрешено управлять ботом; пусто = всем (с предупреждением)", "comma-separated user IDs allowed to control the bot; empty = everyone (with a warning)"},
	MsgErrSlackTokenRequired: {"-slack требует bot token: укажите -slack-token или экспортируйте SLACK_BOT_TOKEN", "-slack requires a bot token: pass -slack-token or export SLACK_BOT_TOKEN"},
	MsgErrSlackTokenFormat: {
		"%s: ожидается токен с префиксом %q — проверьте значение флага или переменной окружения; лишнее слово в командной строке сдвигает аргументы",
		"%s: expected a token with the %q prefix — check the flag or environment value; a stray word on the command line shifts arguments",
	},
	MsgWarnExtraArgs: {
		"предупреждение: проигнорировано лишних аргументов: %d — проверьте командную строку: лишнее слово перед значением флага сдвигает аргументы (значения не печатаются)",
		"warning: ignored %d extra argument(s) — check the command line: a stray word before a flag value shifts arguments (values are not printed)",
	},
	MsgWarnRouterTuningIgnored: {
		"предупреждение: флаги поштучного тюнинга %s игнорируются в router-режиме — задавайте их в профиле конфиг-файла (секция profiles), а не в командной строке",
		"warning: per-model tuning flags %s are ignored in router mode — set them in the config file's profile section, not on the command line",
	},
	MsgSlackAppTokenRejected: {
		"предупреждение: app-level токен отклонён Slack (%s) — проверьте -slack-app-token / SLACK_APP_TOKEN (ожидается xapp-... со scope connections:write)",
		"warning: the app-level token was rejected by Slack (%s) — check -slack-app-token / SLACK_APP_TOKEN (expected xapp-... with the connections:write scope)",
	},
	MsgErrSlackAppTokenReq:  {"-slack требует app-level token для Socket Mode: укажите -slack-app-token или экспортируйте SLACK_APP_TOKEN", "-slack requires an app-level token for Socket Mode: pass -slack-app-token or export SLACK_APP_TOKEN"},
	MsgErrSlackServerOnly:   {"-slack несовместим с -server: в этом режиме нет прокси и оркестратора, боту нечего обслуживать", "-slack is incompatible with -server: this mode has no proxy and no orchestrator, the bot would have nothing to serve"},
	MsgErrSlackPlanOnly:     {"-slack несовместим с -plan-only: dry-run завершается до подключения бота", "-slack is incompatible with -plan-only: the dry-run finishes before the bot could connect"},
	MsgErrSlackSwitchAuto:   {"в auto-режиме моделью владеет оркестратор: ручное переключение недоступно, каждый шаг выполняется на своей модели из плана", "in auto mode the orchestrator owns the model: manual switching is unavailable, each step runs on its planned model"},
	MsgWarnSlackNoUsers:     {"предупреждение: -slack-allowed-users пуст — бот принимает команды от всех участников workspace", "warning: -slack-allowed-users is empty — the bot accepts commands from every workspace member"},
	MsgWarnSlackTokenInFile: {"предупреждение: поля token/appToken в секции slack конфиг-файла игнорируются — передавайте токены только флагами или переменными окружения", "warning: token/appToken fields in the config file's slack section are ignored — pass tokens only via flags or environment variables"},
	MsgWarnSlackDisabledMode: {
		"предупреждение: Slack включён в конфиг-файле, но этот режим не может обслуживать бота (-server/-plan-only/-update) — интеграция отключена; для явного запроса используйте -slack",
		"warning: Slack is enabled in the config file, but this mode cannot serve a bot (-server/-plan-only/-update) — the integration is disabled; pass -slack to request it explicitly",
	},
	MsgSlackStarting:  {"запуск Slack-бота (Socket Mode)...", "starting Slack bot (Socket Mode)..."},
	MsgSlackConnected: {"Slack-бот подключён, канал: %s", "Slack bot connected, channel: %s"},
	MsgSlackConnectFailed: {
		"предупреждение: Slack-бот не подключён: %v — входящие команды недоступны, уведомления продолжают отправляться; прогон продолжается без удалённого управления",
		"warning: the Slack bot is not connected: %v — incoming commands are unavailable, notifications are still delivered; the run continues without remote control",
	},
	MsgSlackReconnecting:      {"переподключение к Slack через %v (попытка %d)...", "reconnecting to Slack in %v (attempt %d)..."},
	MsgSlackUnauthorized:      {"команда отклонена: у вас нет прав управлять этим ботом", "command rejected: you are not allowed to control this bot"},
	MsgSlackHelpAuto:          {"Команды: /llama status | pause | resume | abort | retry <шаг> | skip <шаг> | help", "Commands: /llama status | pause | resume | abort | retry <step> | skip <step> | help"},
	MsgSlackHelpChat:          {"Команды: /llama ask <вопрос> | chat <сообщение> | tool <действие> | model [алиас] | clear | help. ask/chat помнят контекст диалога на пользователя; tool выполняет действия (чтение/запись файлов, команды); продолжайте сообщением в треде ответа; /llama clear сбрасывает контекст.", "Commands: /llama ask <question> | chat <message> | tool <action> | model [alias] | clear | help. ask/chat remember the per-user conversation context; tool executes actions (read/write files, commands); continue by replying in the answer's thread; /llama clear resets the context."},
	MsgSlackWelcomeAuto:       {"🦙 llama-runner: авто-режим. Задача: %s. Шагов: %d. Отчёты о ходе выполнения — в этом канале.", "🦙 llama-runner: auto mode. Task: %s. Steps: %d. Progress reports arrive in this channel."},
	MsgSlackWelcomeChat:       {"🦙 llama-runner: чат-режим. Модель: %s. Спросите что угодно: /llama ask <вопрос>", "🦙 llama-runner: chat mode. Model: %s. Ask anything: /llama ask <question>"},
	MsgSlackRunStarted:        {"🚀 Запуск задачи: %s\nПлан: %d шагов", "🚀 Task started: %s\nPlan: %d steps"},
	MsgSlackStepStarted:       {"▶️ Шаг %d/%d: %s (%s)", "▶️ Step %d/%d: %s (%s)"},
	MsgSlackStepOK:            {"✅ Шаг %d/%d завершён: %s (%s, %v)", "✅ Step %d/%d completed: %s (%s, %v)"},
	MsgSlackStepFailed:        {"❌ Шаг %d/%d провален: %s (%s)\nОшибка: %s", "❌ Step %d/%d failed: %s (%s)\nError: %s"},
	MsgSlackRunCompleted:      {"🎉 Прогон завершён: %d/%d шагов успешно, длительность %v", "🎉 Run completed: %d/%d steps successful, duration %v"},
	MsgSlackStatus:            {"📊 Статус: %s\nЗадача: %s\nШаги: %d/%d\nТекущий шаг: %s (%s)\nДлительность: %v", "📊 Status: %s\nTask: %s\nSteps: %d/%d\nCurrent step: %s (%s)\nDuration: %v"},
	MsgSlackStatusNone:        {"📊 Активных прогонов нет", "📊 No active runs"},
	MsgSlackPaused:            {"⏸️ Прогон приостановлен — следующая волна не стартует до /llama resume", "⏸️ Run paused — the next wave will not start until /llama resume"},
	MsgSlackResumed:           {"▶️ Прогон возобновлён", "▶️ Run resumed"},
	MsgSlackAborted:           {"🛑 Прогон прерван", "🛑 Run aborted"},
	MsgSlackRetryQueued:       {"🔄 Шаг %s будет повторён в следующей волне", "🔄 Step %s will be retried in the next wave"},
	MsgSlackSkipQueued:        {"⏭️ Шаг %s помечен пропущенным", "⏭️ Step %s marked as skipped"},
	MsgSlackModelSwitched:     {"🔄 Модель переключена на %s", "🔄 Model switched to %s"},
	MsgSlackThinking:          {"🤔 Думаю...", "🤔 Thinking..."},
	MsgSlackAskError:          {"❌ Ошибка запроса к модели: %v", "❌ Model request error: %v"},
	MsgSlackModelsList:        {"📋 Модели: %s\nАктивная: %s", "📋 Models: %s\nActive: %s"},
	MsgSlackCleared:           {"🧹 Контекст диалога очищен", "🧹 Conversation context cleared"},
	MsgSlackUnknownCommand:    {"Неизвестная команда: %s\n%s", "Unknown command: %s\n%s"},
	MsgSlackMissingArg:        {"Не хватает аргумента. %s", "Missing argument. %s"},
	MsgSlackNoTask:            {"Нет активной задачи для управления", "No active task to control"},
	MsgSlackAudit:             {"[slack] пользователь=%s команда=%q аргументы=%q время=%s", "[slack] user=%s command=%q args=%q time=%s"},
	MsgAgentNotFound:          {"агент %q не найден: нет в PATH и нет в %s. Укажите -agent-bin <путь> или добавьте каталог в PATH.", "agent %q not found: not in PATH and not in %s. Pass -agent-bin <path> or add the directory to PATH."},
	MsgErrAgentBinEmpty:       {"не задан бинарь агента", "the agent binary is not set"},
	MsgFlagAgentConfigProject: {"писать opencode.json в рабочий каталог агента", "write opencode.json into the agent working directory"},
	MsgFlagAgentConfigKeep:    {"не удалять сгенерированный конфиг агента при выходе", "keep the generated agent config on exit"},
	MsgErrAgentConfigExists:   {"%s уже содержит конфиг агента — не перезаписываю", "%s already contains an agent config — refusing to overwrite"},
	MsgErrAgentWorkDirUnknown: {"рабочий каталог агента не определён", "the agent working directory is unknown"},
}
