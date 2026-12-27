package prompt

import (
	"fmt"
	"strings"

	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/warren/internal/guard"
)

const boundariesBlock = `
<boundaries>
These hold for every tool call:

%s

A call that breaks one is refused with %q. Do not try the same thing in
another way. Carry on with the rest of the task, and say in your answer what
was refused.
</boundaries>
`

func buildBoundaries(constraints []string) string {
	rules := fn.Map(constraints, func(rule string) string { return "- " + rule })

	return fmt.Sprintf(boundariesBlock, strings.Join(rules, "\n"), guard.ErrToolCallRejected)
}
