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
	ModelInfo() *llm.ModelInfo
	Effort() llm.Effort
}

type exportCmd struct {
	src Source
	now func() time.Time
}

func ExportCommand(src Source) command.Command {
	return exportCmd{src: src, now: time.Now}
}

func (exportCmd) Name() string {
	return "export"
}

func (exportCmd) Help() string {
	return "Export session"
}

func (c exportCmd) Run(ctx command.Context, _ string) error {
	msgs := c.src.Messages()
	if !slices.ContainsFunc(msgs, isTurn) {
		ctx.Info("No session to export.")
		return nil
	}

	if err := export(c.src, msgs, c.now()); err != nil {
		return fmt.Errorf("export: %w", err)
	}

	ctx.Info(fmt.Sprintf("Session %s exported", c.src.SessionID()))
	return nil
}

func isTurn(m llm.Message) bool {
	return m.Role() != llm.SystemRole
}
