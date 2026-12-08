package session

import (
	"fmt"
	"slices"
	"time"

	"github.com/jjmrocha/ai-chat/command"
	"github.com/jjmrocha/ai-toolkit/llm"
)

type Source interface {
	Messages() []llm.Message
	SessionID() string
}

type exportCmd struct {
	src   Source
	model *llm.LLM
	now   func() time.Time
}

func ExportCommand(src Source, model *llm.LLM) command.Command {
	return exportCmd{src: src, model: model, now: time.Now}
}

func (exportCmd) Name() string {
	return "export"
}

func (exportCmd) Help() string {
	return "Export session"
}

func (c exportCmd) Run(ctx command.Context, _ string) {
	msgs := c.src.Messages()
	if !slices.ContainsFunc(msgs, isTurn) {
		ctx.Info("No session to export.")
		return
	}

	if err := export(c.src, c.model, msgs, c.now()); err != nil {
		ctx.Error(fmt.Sprintf("export: %v", err))
		return
	}

	ctx.Info(fmt.Sprintf("Session %s exported", c.src.SessionID()))
}

func isTurn(m llm.Message) bool {
	return m.Role() != llm.SystemRole
}
