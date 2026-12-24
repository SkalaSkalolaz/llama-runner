package agent

import "github.com/SkalaSkalolaz/llama-runner/internal/cli"

type claudeAgent struct{}

func (claudeAgent) Kind() Kind { return KindClaude }

func (claudeAgent) Interactive(in InteractiveInput) (Launch, error) {
	return Launch{
		Bin:      binName(in.Cfg, KindClaude),
		Args:     cli.BuildClaudeArgs(in.Cfg, in.MCPConfigPath),
		Env:      cli.BuildClaudeEnv(in.Cfg, in.BaseURL, in.BaseEnv),
		Dir:      in.WorkDir,
		NeedsTTY: true,
	}, nil
}

func (claudeAgent) Step(in StepInput) (Launch, error) {
	return Launch{
		Bin:  binName(in.Cfg, KindClaude),
		Args: []string{"-p", in.Prompt, "--model", in.Alias},
		Env:  cli.BuildClaudeEnv(in.Cfg, in.BaseURL, in.BaseEnv),
		Dir:  in.WorkDir,
	}, nil
}
