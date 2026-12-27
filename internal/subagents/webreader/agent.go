package webreader

import (
	"context"
	"fmt"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/warren/internal/subagents/webreader/prompt"
)

const (
	name        = "web-reader"
	description = "Searches the web and reads filings, reports, transcripts and other pages, and returns what the task asks for: figures and quotes with their document, period and URL, or a summary focused on the question."
)

var webTools = packs.WebTools

func Register(ctx context.Context, manager *subagent.Manager, llmClient *llm.LLM, model string, effort llm.Effort) (closeFn func(), err error) {
	// Register tools
	toolBox := tools.NewToolBox()

	webPack, err := webTools(ctx, toolBox, packs.WebConfig{})
	if err != nil {
		return nil, fmt.Errorf("web tools: %w", err)
	}

	closeFn = func() { _ = webPack.Close() }

	defer func() {
		if err != nil {
			_ = webPack.Close()
		}
	}()

	// Initialize the agent
	agentConfig := agent.Config{Model: model, Effort: effort}

	if _, err = llmClient.ModelInfo(ctx, model); err != nil {
		return nil, fmt.Errorf("model: %w", err)
	}

	// Build prompt
	var toolInstructions []mcp.Instruction

	if instruction := webPack.Instructions(); instruction != nil {
		toolInstructions = append(toolInstructions, *instruction)
	}

	// Register the web-reader
	webReaderConfig := subagent.Config{
		Name:        name,
		Description: description,
		Prompt:      prompt.Build(prompt.Request{ToolInstructions: toolInstructions}),
		LLM:         llmClient,
		Agent:       agentConfig,
		ToolBox:     toolBox,
	}

	if err = manager.Register(webReaderConfig); err != nil {
		return nil, err
	}

	return closeFn, nil
}
