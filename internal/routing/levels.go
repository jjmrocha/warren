package routing

import (
	"context"
	"fmt"
	"slices"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
)

const (
	simpleLevel   = "simple"
	standardLevel = "standard"
	complexLevel  = "complex"
)

const (
	simpleDescription   = "One fact or one explanation — a figure from a filing, a term or a mechanism explained, a follow-up on something already found."
	standardDescription = "Everyday analysis — a research report on a company, a comparison of companies or periods, one topic followed across several documents."
	complexDescription  = "Work where a wrong judgement is expensive — a valuation, accounts that may not be reliable, how durable a business is, sources that conflict."

	continuedWork = `
The state holds the agent's last reply in <last-reply>, when there is one,
and then the new message in <message>. When the message continues the work
in the last reply, such as "yes" or "go ahead", judge that work.
`

	levelInstructions = `Pick the model level for the user's new message to a financial analyst agent.
Judge the work the message asks for, not its length.
` + continuedWork + `
When two levels fit, pick the higher one.
`

	effortInstructions = `Pick how much the agent should reason before it acts on the user's new
message. Judge how hard the thinking is, not how much text it produces.
` + continuedWork
)

var effortOrder = []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}

var effortDescriptions = map[string]string{
	string(llm.EffortOff):    "Nothing to work out — the message already states the exact action",
	string(llm.EffortLow):    "One or two things to check — one figure, a direct question",
	string(llm.EffortMedium): "Several sources or steps to weigh — a company researched, periods or companies compared",
	string(llm.EffortMax):    "Hard reasoning — a valuation, sources that conflict, a judgement about management or the accounts",
}

type level struct {
	id          string
	description string
	model       string
	window      int
	efforts     []llm.Effort
}

type Levels struct {
	levels []level
}

type ModelLookup interface {
	ModelInfo(ctx context.Context, model string) (llm.ModelInfo, error)
}

func NewLevels(ctx context.Context, lookup ModelLookup, models config.Models) (Levels, error) {
	var result Levels

	for _, definition := range []struct{ id, description, model string }{
		{id: complexLevel, description: complexDescription, model: models.Complex},
		{id: standardLevel, description: standardDescription, model: models.Standard},
		{id: simpleLevel, description: simpleDescription, model: models.Simple},
	} {
		info, err := lookup.ModelInfo(ctx, definition.model)
		if err != nil {
			return Levels{}, err
		}

		result.levels = append(result.levels, newLevel(definition.id, definition.description, info))
	}

	return result, nil
}

func (l Levels) Default() (model string, effort llm.Effort) {
	standard := pickLevel(standardLevel, l.levels)

	return standard.model, acceptedEffort(llm.EffortMedium, standard.efforts)
}

func (l Levels) ContextUse(tokens int) string {
	percent := float64(tokens) * 100 / float64(largestWindow(l.levels).window)

	return fmt.Sprintf("ctx: %.0f%%", percent)
}

func newLevel(id, description string, info llm.ModelInfo) level {
	return level{
		id:          id,
		description: description,
		model:       info.Name,
		window:      info.ContextSize,
		efforts:     info.Capabilities.Efforts,
	}
}

func levelQuestion(levels []level) decision.Choice {
	options := make(map[string]string, len(levels))
	for _, l := range levels {
		options[l.id] = l.description
	}

	return decision.Choice{Instructions: levelInstructions, Options: options}
}

func effortQuestion() decision.Choice {
	return decision.Choice{Instructions: effortInstructions, Options: effortDescriptions}
}

func effortOf(selected string, chosen level) llm.Effort {
	if _, known := effortDescriptions[selected]; !known {
		selected = string(llm.EffortMedium)
	}

	return acceptedEffort(llm.Effort(selected), chosen.efforts)
}

func acceptedEffort(wanted llm.Effort, efforts []llm.Effort) llm.Effort {
	wantedAt := slices.Index(effortOrder, wanted)
	for _, effort := range effortOrder[wantedAt:] {
		if slices.Contains(efforts, effort) {
			return effort
		}
	}

	return efforts[len(efforts)-1]
}
