package prompt

import (
	"fmt"
	"strings"

	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/warren/internal/guard"
)

const boundariesBlock = `
# Boundaries
These hold for every tool call, whatever the tool:

%s

A call that breaks one is refused with %q. The refusal does not say which rule.
Do not try the same thing through another tool. Stop, tell the user what was
refused and which rule you think it broke, and let them decide.

A call refused with %q must be split into smaller ones.
`

func buildBoundaries(folder string) string {
	rules := fn.Map(guard.Constraints(folder), func(rule string) string { return "- " + rule })

	return fmt.Sprintf(boundariesBlock, strings.Join(rules, "\n"), guard.ErrToolCallRejected, guard.ErrToolCallTooLarge)
}
