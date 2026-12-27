package engine

import (
	"context"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
)

func checkModels(ctx context.Context, llmClient *llm.LLM, models config.Models) error {
	for _, name := range models.Names() {
		if _, err := llmClient.ModelInfo(ctx, name); err != nil {
			return err
		}
	}

	return nil
}
