package prompts

import "embed"

var (
	//go:embed *
	prompts               embed.FS
	Set                   = MustNewPromptSet(prompts, ".")
	AgentCoreSystemPrompt = "agent_core_system"
)

func GetAgentCoreSystemPrompt() TemplateSet {
	return TemplateSet{
		SystemTmpl: Set.GetTemplate(AgentCoreSystemPrompt),
	}
}
