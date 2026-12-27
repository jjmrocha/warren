package routing

import (
	"context"
	"fmt"
	"slices"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
)

const (
	simpleLevel   = "simple"
	standardLevel = "standard"
	complexLevel  = "complex"
)

var effortOrder = []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}

type level struct {
	id      string
	model   string
	window  int
	efforts []llm.Effort
}

type Levels struct {
	levels []level
}

type ModelLookup interface {
	ModelInfo(ctx context.Context, model string) (llm.ModelInfo, error)
}

func NewLevels(ctx context.Context, lookup ModelLookup, models config.Models) (Levels, error) {
	var result Levels

	for _, definition := range []struct{ id, model string }{
		{id: complexLevel, model: models.Complex},
		{id: standardLevel, model: models.Standard},
		{id: simpleLevel, model: models.Simple},
	} {
		info, err := lookup.ModelInfo(ctx, definition.model)
		if err != nil {
			return Levels{}, err
		}

		result.levels = append(result.levels, newLevel(definition.id, info))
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

func newLevel(id string, info llm.ModelInfo) level {
	return level{
		id:      id,
		model:   info.Name,
		window:  info.ContextSize,
		efforts: info.Capabilities.Efforts,
	}
}

func effortOf(selected string, chosen level) llm.Effort {
	wanted := llm.Effort(selected)
	if !slices.Contains(effortOrder, wanted) {
		wanted = llm.EffortMedium
	}

	return acceptedEffort(wanted, chosen.efforts)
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
