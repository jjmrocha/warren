package engine

import (
	"context"
	"testing"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
	"github.com/jjmrocha/warren/internal/routing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type contextWindow int

func (w contextWindow) ModelInfo(_ context.Context, model string) (llm.ModelInfo, error) {
	return llm.ModelInfo{Name: model, ContextSize: int(w)}, nil
}

func TestStatusFormatter(t *testing.T) {
	testCases := []struct {
		name     string
		info     chat.StatusInfo
		expected string
	}{
		{name: "shows the folder name and the context use, and not the model", info: chat.StatusInfo{Model: "glm-air", Tokens: 50_000}, expected: "nestle · ctx: 25%"},
		{name: "ends with the running subagents", info: chat.StatusInfo{Tokens: 50_000, Subagents: "sub-agents: 2 (90.12K tokens)"}, expected: "nestle · ctx: 25% · sub-agents: 2 (90.12K tokens)"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// given
			levels, err := routing.NewLevels(t.Context(), contextWindow(200_000), config.Models{})
			require.NoError(t, err)
			// when
			result := statusFormatter("/research/nestle", levels)(testCase.info)
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}
}
