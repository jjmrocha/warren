package engine

import (
	"path/filepath"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/warren/internal/routing"
)

func statusFormatter(folder string, levels routing.Levels) chat.StatusFormatter {
	name := filepath.Base(folder)

	return func(info chat.StatusInfo) string {
		line := name + " · " + levels.ContextUse(info.Tokens)
		if info.Subagents != "" {
			line += " · " + info.Subagents
		}

		return line
	}
}
