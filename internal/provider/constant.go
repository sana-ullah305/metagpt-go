package provider

// MultiModalModels lists models that support image/multimodal input (MetaGPT
// MULTI_MODAL_MODELS equivalent).
var MultiModalModels = []string{
	"gpt-4o", "gpt-4o-mini", "openai/gpt-4o",
	"gemini-2.0-flash-exp", "gemini-2.0-pro-exp-02-05",
	"claude-3-5-sonnet-v2",
	"google/gemini-2.0-flash-exp:free", "google/gemini-2.0-pro-exp-02-05:free",
	"anthropic/claude-3.5-sonnet", "anthropic/claude-3.7-sonnet",
}

func SupportsImageInput(model string) bool {
	for _, m := range MultiModalModels {
		if model == m {
			return true
		}
	}
	return false
}
