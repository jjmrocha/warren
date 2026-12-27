package prompt

import (
	"strings"

	"github.com/jjmrocha/ai-toolkit/mcp"
)

type Request struct {
	Folder            string
	ToolInstructions  []mcp.Instruction
	WithWebReader     bool
	WithFinancialData bool
}

func Build(r Request) string {
	var builder strings.Builder

	builder.WriteString(buildRole())
	builder.WriteString(buildInstructions(r))

	return builder.String()
}
