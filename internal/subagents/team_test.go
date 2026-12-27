package subagents

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jjmrocha/ai-chat/chat"
	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/subagent"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/warren/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	webReaderName          = "web-reader"
	testWebReaderModel     = "deepseek/deepseek-v4-flash"
	testFinancialDataModel = "z-ai/glm-5.3"
	answerReply            = `{"message":{"content":"the answer"},"done":true,"prompt_eval_count":20,"eval_count":10}`
	modelInfo              = `{"model_info":{"general.architecture":"test","test.context_length":8192}}`
)

func newConfig(webReaderOn, financialDataOn bool) *config.Config {
	return &config.Config{
		LLM: config.LLM{Provider: string(llm.ProviderOllama), Models: config.Models{Standard: "main"}, Effort: string(llm.EffortMedium)},
		Subagents: config.Subagents{
			WebReader:     config.Subagent{Model: testWebReaderModel, Effort: string(llm.EffortLow), Enabled: webReaderOn},
			FinancialData: config.Subagent{Model: testFinancialDataModel, Effort: string(llm.EffortMax), Enabled: financialDataOn},
		},
	}
}

func newModel(t *testing.T, onChat func()) *llm.LLM {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path != "/api/chat" {
			_, _ = io.WriteString(w, modelInfo)
			return
		}

		onChat()

		_, _ = io.WriteString(w, answerReply)
	}))
	t.Cleanup(server.Close)

	model, err := llm.New(llm.Config{Provider: llm.ProviderOllama, BaseURL: server.URL})
	require.NoError(t, err)

	return model
}

func newMainAgent(t *testing.T) *agent.Agent {
	t.Helper()

	mainAgent, err := agent.New(t.Context(), agent.Config{Model: "test"}, newModel(t, func() {}))
	require.NoError(t, err)

	return mainAgent
}

type registration struct {
	client *llm.LLM
	model  string
	effort llm.Effort
}

type fakeSubagent struct {
	registrations []registration
	closed        int
	onChat        func()
}

func (f *fakeSubagent) register(t *testing.T, name, description string, err error) func(context.Context, *subagent.Manager, *llm.LLM, string, llm.Effort) (func(), error) {
	t.Helper()

	return func(_ context.Context, manager *subagent.Manager, client *llm.LLM, model string, effort llm.Effort) (func(), error) {
		f.registrations = append(f.registrations, registration{client: client, model: model, effort: effort})

		if err != nil {
			return nil, err
		}

		fakeConfig := subagent.Config{
			Name:        name,
			Description: description,
			LLM:         newModel(t, func() { f.onChat() }),
			Agent:       agent.Config{Model: "test"},
		}
		require.NoError(t, manager.Register(fakeConfig))

		return func() { f.closed++ }, nil
	}
}

func installFakeWebReader(t *testing.T, err error) *fakeSubagent {
	t.Helper()

	fake := &fakeSubagent{onChat: func() {}}

	previous := registerWebReader
	t.Cleanup(func() { registerWebReader = previous })
	registerWebReader = fake.register(t, webReaderName, "Reads the web", err)

	return fake
}

func installFakeFinancialData(t *testing.T, err error) *fakeSubagent {
	t.Helper()

	fake := &fakeSubagent{onChat: func() {}}

	previous := registerFinancialData
	t.Cleanup(func() { registerFinancialData = previous })
	registerFinancialData = fake.register(t, "financial-data", "Reads Yahoo", err)

	return fake
}

type fakeProgress struct {
	texts []string
}

func (f *fakeProgress) SetText(text string) { f.texts = append(f.texts, text) }

func TestStart(t *testing.T) {
	t.Run("adds no subagent tool when no subagent is enabled", func(t *testing.T) {
		// given
		installFakeFinancialData(t, nil)
		fake := installFakeWebReader(t, nil)
		toolBox := tools.NewToolBox()
		line := &fakeProgress{}
		// when
		team, err := Start(context.Background(), toolBox, newConfig(false, false), nil, line)
		// then
		require.NoError(t, err)
		require.NotNil(t, team)
		_, found := toolBox.Tool("subagent")
		assert.False(t, found)
		assert.Empty(t, fake.registrations)
		assert.Empty(t, line.texts)
	})

	t.Run("names the web-reader before it starts", func(t *testing.T) {
		// given
		installFakeWebReader(t, nil)
		line := &fakeProgress{}
		expected := []string{"Starting subagent web-reader…"}
		// when
		team, err := Start(context.Background(), tools.NewToolBox(), newConfig(true, false), nil, line)
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)
		assert.Equal(t, expected, line.texts)
	})

	t.Run("adds the subagent tool listing the web-reader when it is enabled", func(t *testing.T) {
		// given
		installFakeWebReader(t, nil)
		toolBox := tools.NewToolBox()
		// when
		team, err := Start(context.Background(), toolBox, newConfig(true, false), nil, &fakeProgress{})
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)

		result, found := toolBox.Tool("subagent")
		require.True(t, found)
		assert.Contains(t, result.Description, "- web-reader: Reads the web")
	})

	t.Run("gives the web-reader the shared client with its own model and effort", func(t *testing.T) {
		// given
		fake := installFakeWebReader(t, nil)
		cfg := newConfig(true, false)
		client := newModel(t, func() {})
		expected := []registration{{client: client, model: cfg.Subagents.WebReader.Model, effort: llm.Effort(cfg.Subagents.WebReader.Effort)}}
		// when
		team, err := Start(context.Background(), tools.NewToolBox(), cfg, client, &fakeProgress{})
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)
		assert.Equal(t, expected, fake.registrations)
		assert.Same(t, client, fake.registrations[0].client)
	})

	t.Run("names the web-reader when it cannot be built", func(t *testing.T) {
		// given
		failure := errors.New("no npx")
		installFakeWebReader(t, failure)
		toolBox := tools.NewToolBox()
		// when
		_, err := Start(context.Background(), toolBox, newConfig(true, false), nil, &fakeProgress{})
		// then
		require.ErrorIs(t, err, failure)
		assert.Contains(t, err.Error(), "web-reader: ")
		_, found := toolBox.Tool("subagent")
		assert.False(t, found)
	})
	t.Run("adds the subagent tool listing only the financial-data agent when it alone is enabled", func(t *testing.T) {
		// given
		webReader := installFakeWebReader(t, nil)
		installFakeFinancialData(t, nil)
		toolBox := tools.NewToolBox()
		// when
		team, err := Start(context.Background(), toolBox, newConfig(false, true), nil, &fakeProgress{})
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)

		result, found := toolBox.Tool("subagent")
		require.True(t, found)
		assert.Contains(t, result.Description, "- financial-data: Reads Yahoo")
		assert.NotContains(t, result.Description, "- web-reader:")
		assert.Empty(t, webReader.registrations)
	})

	t.Run("lists both subagents when both are enabled", func(t *testing.T) {
		// given
		installFakeWebReader(t, nil)
		installFakeFinancialData(t, nil)
		toolBox := tools.NewToolBox()
		// when
		team, err := Start(context.Background(), toolBox, newConfig(true, true), nil, &fakeProgress{})
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)

		result, found := toolBox.Tool("subagent")
		require.True(t, found)
		assert.Contains(t, result.Description, "- web-reader: Reads the web")
		assert.Contains(t, result.Description, "- financial-data: Reads Yahoo")
	})

	t.Run("names each subagent before it starts", func(t *testing.T) {
		// given
		installFakeWebReader(t, nil)
		installFakeFinancialData(t, nil)
		line := &fakeProgress{}
		expected := []string{"Starting subagent web-reader…", "Starting subagent financial-data…"}
		// when
		team, err := Start(context.Background(), tools.NewToolBox(), newConfig(true, true), nil, line)
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)
		assert.Equal(t, expected, line.texts)
	})

	t.Run("gives the financial-data agent the shared client with its own model and effort", func(t *testing.T) {
		// given
		installFakeWebReader(t, nil)
		fake := installFakeFinancialData(t, nil)
		cfg := newConfig(true, true)
		client := newModel(t, func() {})
		expected := []registration{{client: client, model: cfg.Subagents.FinancialData.Model, effort: llm.Effort(cfg.Subagents.FinancialData.Effort)}}
		// when
		team, err := Start(context.Background(), tools.NewToolBox(), cfg, client, &fakeProgress{})
		// then
		require.NoError(t, err)
		t.Cleanup(team.Close)
		assert.Equal(t, expected, fake.registrations)
		assert.Same(t, client, fake.registrations[0].client)
	})

	t.Run("closes the web-reader and names the financial-data agent when it cannot be built", func(t *testing.T) {
		// given
		webReader := installFakeWebReader(t, nil)
		failure := errors.New("no uvx")
		installFakeFinancialData(t, failure)
		toolBox := tools.NewToolBox()
		// when
		_, err := Start(context.Background(), toolBox, newConfig(true, true), nil, &fakeProgress{})
		// then
		require.ErrorIs(t, err, failure)
		assert.Contains(t, err.Error(), "financial-data: ")
		assert.Equal(t, 1, webReader.closed)
		_, found := toolBox.Tool("subagent")
		assert.False(t, found)
	})
}

func TestTeamChatOption(t *testing.T) {
	t.Run("counts the web-reader in the status line while it runs", func(t *testing.T) {
		// given
		fake := installFakeWebReader(t, nil)
		toolBox := tools.NewToolBox()

		team, err := Start(context.Background(), toolBox, newConfig(true, false), nil, &fakeProgress{})
		require.NoError(t, err)
		t.Cleanup(team.Close)

		mainAgent := newMainAgent(t)
		chatCore := chat.New("WARREN", mainAgent, team.ChatOption())

		var seen []string

		fake.onChat = func() { seen = append(seen, chatCore.StatusText()) }
		call := llm.ToolCall{ID: "1", Name: "subagent", Arguments: map[string]any{"agent": webReaderName, "prompt": "Ferrari FY2025 revenue"}}
		// when
		_, err = toolBox.Execute(context.Background(), call)
		// then
		require.NoError(t, err)
		require.Len(t, seen, 1)
		assert.Contains(t, seen[0], "sub-agents: 1")
		assert.Contains(t, chatCore.StatusText(), "sub-agents: 0")
	})

	t.Run("leaves subagents out of the status line when none is enabled", func(t *testing.T) {
		// given
		installFakeWebReader(t, nil)

		team, err := Start(context.Background(), tools.NewToolBox(), newConfig(false, false), nil, &fakeProgress{})
		require.NoError(t, err)
		// when
		mainAgent := newMainAgent(t)
		chatCore := chat.New("WARREN", mainAgent, team.ChatOption())
		// then
		assert.NotContains(t, chatCore.StatusText(), "sub-agents")
	})
}

func TestTeamSetDebugger(t *testing.T) {
	t.Run("hands each finished run to the debugger", func(t *testing.T) {
		// given
		installFakeWebReader(t, nil)
		toolBox := tools.NewToolBox()

		team, err := Start(t.Context(), toolBox, newConfig(true, false), nil, &fakeProgress{})
		require.NoError(t, err)
		t.Cleanup(team.Close)

		var result []string

		team.SetDebugger(func(name string, _ []llm.Message, _ error) { result = append(result, name) })

		call := llm.ToolCall{ID: "1", Name: "subagent", Arguments: map[string]any{"agent": webReaderName, "prompt": "Ferrari FY2025 revenue"}}
		// when
		_, err = toolBox.Execute(t.Context(), call)
		// then
		require.NoError(t, err)
		assert.Equal(t, []string{webReaderName}, result)
	})

	t.Run("does nothing when no subagent is enabled", func(t *testing.T) {
		// given
		team, err := Start(t.Context(), tools.NewToolBox(), newConfig(false, false), nil, &fakeProgress{})
		require.NoError(t, err)
		// when
		set := func() { team.SetDebugger(func(string, []llm.Message, error) {}) }
		// then
		assert.NotPanics(t, set)
	})
}

func TestTeamClose(t *testing.T) {
	t.Run("removes the subagent tool and closes the web-reader", func(t *testing.T) {
		// given
		fake := installFakeWebReader(t, nil)
		toolBox := tools.NewToolBox()

		team, err := Start(context.Background(), toolBox, newConfig(true, false), nil, &fakeProgress{})
		require.NoError(t, err)
		// when
		team.Close()
		// then
		_, found := toolBox.Tool("subagent")
		assert.False(t, found)
		assert.Equal(t, 1, fake.closed)
	})

	t.Run("does nothing when called again", func(t *testing.T) {
		// given
		fake := installFakeWebReader(t, nil)

		team, err := Start(context.Background(), tools.NewToolBox(), newConfig(true, false), nil, &fakeProgress{})
		require.NoError(t, err)

		team.Close()
		// when
		team.Close()
		// then
		assert.Equal(t, 1, fake.closed)
	})
}
