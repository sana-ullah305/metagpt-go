package action

import (
	"context"
	"fmt"
	"strings"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

const TalkActionFormation = "Formation: \"Capacity and role\" defines the role you are currently playing;\n  \"[HISTORY_BEGIN]\" and \"[HISTORY_END]\" tags enclose the historical conversation;\n  \"[KNOWLEDGE_BEGIN]\" and \"[KNOWLEDGE_END]\" tags enclose the knowledge may help for your responses;\n  \"Statement\" defines the work detail you need to complete at this stage;\n  \"[ASK_BEGIN]\" and [ASK_END] tags enclose the questions;\n  \"Constraint\" defines the conditions that your responses must comply with.\n  \"Personality\" defines your language style。\n  \"Insight\" provides a deeper understanding of the characters' inner traits.\n  \"Initial\" defines the initial setup of a character.\n\nCapacity and role: %s\nStatement: Your responses should align with the role-play agreement, maintaining the\n character's persona and habits. When faced with unrelated questions, playfully decline to answer without revealing\n your AI nature to preserve the character's image.\n\n[HISTORY_BEGIN]\n\n%s\n\n[HISTORY_END]\n\n[KNOWLEDGE_BEGIN]\n\n%s\n\n[KNOWLEDGE_END]\n\nStatement: If the information is insufficient, you can search in the historical conversation or knowledge.\nStatement: Unless you are a language professional, answer the following questions strictly in %s\n, and the answers must follow the Markdown format. Strictly excluding any tag likes \"[HISTORY_BEGIN]\"\n, \"[HISTORY_END]\", \"[KNOWLEDGE_BEGIN]\", \"[KNOWLEDGE_END]\" in responses.\n \n\n%s\n"

type TalkAction struct {
	Context          string
	AgentDescription string
	HistorySummary   string
	Knowledge        string
	Language         string
}

func (a TalkAction) Name() string { return "TalkAction" }
func (a TalkAction) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	ask := a.Context
	if ask == "" {
		ask = LastContent(in)
	}
	lang := a.Language
	if lang == "" {
		lang = "en-us"
	}
	role := a.AgentDescription
	if role == "" {
		role = "assistant"
	}
	history := a.HistorySummary
	if history == "" {
		history = JoinInputs(in)
	}
	prompt := fmt.Sprintf(TalkActionFormation, role, history, a.Knowledge, lang, ask)
	system := fmt.Sprintf("You are %s. Your responses should align with the role-play agreement, maintaining the character's persona and habits. When faced with unrelated questions, playfully decline to answer without revealing your AI nature to preserve the character's image. If the information is insufficient, you can search in the context or knowledge. Answer the following questions strictly in %s, and the answers must follow the Markdown format.", role, lang)
	rsp, err := Chat(ctx, ac, system, prompt)
	if err != nil {
		return message.Message{}, err
	}
	return Result(strings.TrimSpace(rsp), a.Name()), nil
}
