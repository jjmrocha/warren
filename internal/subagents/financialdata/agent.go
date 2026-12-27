package financialdata

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/warren/internal/subagents/financialdata/prompt"
)

const (
	name        = "financial-data"
	description = "Reads market and accounting data from Yahoo Finance — quotes, price history, financial statements, analyst estimates and holders — and returns the figures the task asks for, each with its period and currency. The task must give the ticker, with its exchange suffix outside the US (for example ASML.AS)."
)

var financeTools = packs.FinanceTools

func Register(ctx context.Context, manager *subagent.Manager, llmClient *llm.LLM, model string, effort llm.Effort) (closeFn func(), err error) {
	// Register tools
	toolBox := tools.NewToolBox()

	financePack, err := financeTools(ctx, toolBox, packs.FinanceConfig{})
	if err != nil {
		return nil, fmt.Errorf("finance tools: %w", err)
	}

	closeFn = func() { _ = financePack.Close() }

	defer func() {
		if err != nil {
			_ = financePack.Close()
		}
	}()

	// Initialize the agent
	agentConfig := agent.Config{Model: model, Effort: effort}

	if _, err = llmClient.ModelInfo(ctx, model); err != nil {
		return nil, fmt.Errorf("model: %w", err)
	}

	// Build prompt
	var toolInstructions []mcp.Instruction

	if instruction := financePack.Instructions(); instruction != nil {
		toolInstructions = append(toolInstructions, *instruction)
	}

	// Register the financial-data agent
	financialDataConfig := subagent.Config{
		Name:        name,
		Description: description,
		Prompt:      prompt.Build(prompt.Request{ToolInstructions: toolInstructions}),
		LLM:         llmClient,
		Agent:       agentConfig,
		ToolBox:     toolBox,
	}

	if err = manager.Register(financialDataConfig); err != nil {
		return nil, err
	}

	return closeFn, nil
}
