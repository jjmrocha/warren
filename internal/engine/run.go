package engine

import (
	"context"
	"fmt"
	"os"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-chat/ui"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/packs"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/warren/internal/config"
	"github.com/jjmrocha/warren/internal/guard"
	"github.com/jjmrocha/warren/internal/prompt"
	"github.com/jjmrocha/warren/internal/routing"
	"github.com/jjmrocha/warren/internal/session"
	"github.com/jjmrocha/warren/internal/subagents"
)

func Run(ctx context.Context, cfg *config.Config, sessionID string, debug bool) error {
	// Initialize the LLM
	llmClient, err := llm.New(cfg.LLMConfig())
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}

	classifier, err := decision.New(cfg.ClassifierConfig())
	if err != nil {
		return fmt.Errorf("classifier: %w", err)
	}

	// Initialize the skills collection
	skills, err := newSkillCollection(cfg)
	if err != nil {
		return fmt.Errorf("skills: %w", err)
	}

	// Restore session
	var history []llm.Message

	if sessionID != "" {
		history, err = session.Load(sessionID)
		if err != nil {
			return fmt.Errorf("resume: %w", err)
		}
	}

	folder, err := os.Getwd()
	if err != nil {
		return err
	}

	// Initialize the toolbox
	toolBox := tools.NewToolBox()
	toolBox.SetInterceptor(guardTools(guard.NewInterceptor(classifier, guard.Constraints(folder))))

	// Initialize the MCP manager
	mng := newMCPManager(toolBox, cfg)

	defer mng.Close()

	waiting := ui.StartWaiting(ctx, "Starting warren…")
	defer waiting.Stop()

	levels, err := routing.NewLevels(ctx, llmClient, cfg.LLM.Models)
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}

	// Start the MCP servers the config boots
	startMCPs(ctx, mng, cfg, waiting)

	// Register tools
	var toolPacks packSet

	defer toolPacks.close()

	if err = toolPacks.add(packs.FileTools(toolBox, packs.FileConfig{Path: "."})); err != nil {
		return fmt.Errorf("file tools: %w", err)
	}

	if err = toolPacks.add(packs.DateTools(toolBox)); err != nil {
		return fmt.Errorf("date tools: %w", err)
	}

	model, effort := levels.Default()
	subagentConstraints := guard.SubagentConstraints(folder)

	team, err := subagents.Start(ctx, toolBox, subagents.Config{
		Subagents:   cfg.Subagents,
		LLM:         llmClient,
		Agent:       agent.Config{Model: model, Effort: effort, Interceptor: routing.SubagentInterceptor(classifier, levels)},
		Constraints: subagentConstraints,
		CheckCall:   guard.NewInterceptor(classifier, subagentConstraints),
		Progress:    waiting,
	})
	if err != nil {
		return fmt.Errorf("subagents: %w", err)
	}

	defer team.Close()

	// Initialize the agent
	ag, err := agent.New(ctx, agent.Config{Model: model, Effort: effort, Interceptor: routing.Interceptor(classifier, levels)}, llmClient)
	if err != nil {
		return fmt.Errorf("agent: %w", err)
	}

	defer ag.Close()

	if debug {
		debugger, err := session.Debugger(ag)
		if err != nil {
			return fmt.Errorf("debug: %w", err)
		}

		team.SetDebugger(debugger)
	}

	// Initialize the chat
	options := append(buildCommands(mng, skills, ag),
		team.ChatOption(),
		chat.WithStatusFormatter(statusFormatter(folder, levels)),
		chat.WithTelemetryFormatter(telemetryFormatter),
	)
	chatAgent := chat.New("WARREN", ag, options...)

	// Build prompt
	systemPrompt := prompt.Build(prompt.Request{
		Folder:            folder,
		ToolInstructions:  toolInstructions(toolPacks, mng),
		WithWebReader:     cfg.Subagents.WebReader.Enabled,
		WithFinancialData: cfg.Subagents.FinancialData.Enabled,
	})

	// Set session
	ag.StartSession(agent.SessionConfig{
		Prompt:   systemPrompt,
		Skills:   skills,
		ToolBox:  toolBox,
		Messages: history,
		ID:       sessionID,
	})

	waiting.Stop()

	return ui.Run(ctx, chatAgent)
}
