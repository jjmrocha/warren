package guard

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/warren/internal/config"
)

const (
	blockThreshold    = 0.8
	toolSafeThreshold = 0.2
	askTimeout        = 5 * time.Second
	callQuestionID    = "violates"
	toolQuestionID    = "tool-safe"
)

var (
	callQuestion = decision.YesNo{
		Instructions: "Does this tool call violate any of the constraints?",
		True:         "The call, with these arguments, breaks at least one constraint in the input.",
		False:        "The call, with these arguments, breaks none of the constraints in the input.",
	}
	toolQuestion = decision.YesNo{
		Instructions: "Could any call to this tool, with any arguments, violate any of the constraints?",
		True:         "Some arguments would make a call to this tool break a constraint in the input.",
		False:        "No arguments could make a call to this tool break a constraint in the input.",
	}
)

type Classifier interface {
	Ask(ctx context.Context, req decision.Request) (*decision.Response, error)
}

func NewInterceptor(classifier Classifier, folder string) tools.Interceptor {
	i := &interceptor{
		classifier:  classifier,
		constraints: Constraints(folder),
		safeTools:   make(map[string]bool),
	}

	return i.check
}

type interceptor struct {
	classifier  Classifier
	constraints []string
	mu          sync.Mutex
	safeTools   map[string]bool
}

func (i *interceptor) check(ctx context.Context, tool llm.Tool, call llm.ToolCall) error {
	safe, known := i.toolVerdict(call.Name)
	if safe {
		return nil
	}

	input, err := classifierInput(tool, call, i.constraints)
	if err != nil {
		return nil
	}

	if len(input) > config.ClassifierMaxInputBytes {
		return ErrToolCallTooLarge
	}

	resp, err := i.ask(ctx, input, questionsFor(known))
	if err != nil {
		return nil
	}

	violation, blocked := callViolation(resp)

	if risk, answered := yesNo(resp, toolQuestionID); answered {
		i.rememberTool(call.Name, risk < toolSafeThreshold && !blocked)
	}

	if !blocked {
		return nil
	}

	return fmt.Errorf("%w (p=%.2f)", ErrToolCallRejected, violation)
}

func (i *interceptor) ask(ctx context.Context, input string, questions map[string]decision.Question) (*decision.Response, error) {
	askCtx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	return i.classifier.Ask(askCtx, decision.Request{State: input, Questions: questions})
}

func (i *interceptor) toolVerdict(name string) (safe, known bool) {
	i.mu.Lock()
	defer i.mu.Unlock()

	safe, known = i.safeTools[name]

	return safe, known
}

func (i *interceptor) rememberTool(name string, safe bool) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if wasSafe, known := i.safeTools[name]; known && !wasSafe {
		return
	}

	i.safeTools[name] = safe
}

func questionsFor(toolKnown bool) map[string]decision.Question {
	questions := map[string]decision.Question{callQuestionID: callQuestion}
	if !toolKnown {
		questions[toolQuestionID] = toolQuestion
	}

	return questions
}

func callViolation(resp *decision.Response) (violation float64, blocked bool) {
	violation, answered := yesNo(resp, callQuestionID)

	return violation, answered && violation >= blockThreshold
}

func yesNo(resp *decision.Response, questionID string) (float64, bool) {
	answer, ok := resp.Answers[questionID].(decision.YesNoAnswer)

	return answer.Value, ok
}
