package engine

import (
	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/warren/internal/routing"
)

func statusFormatter(levels routing.Levels) chat.StatusFormatter {
	return func(info chat.StatusInfo) string {
		line := levels.ContextUse(info.Tokens)
		if info.Subagents != "" {
			line += " · " + info.Subagents
		}

		return line
	}
}
