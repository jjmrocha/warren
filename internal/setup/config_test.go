package setup

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testModel           = "z-ai/glm-5.3-flash"
	testOpenRouter      = "openrouter"
	testAnthropic       = "anthropic"
	testOllama          = "ollama"
	testOllamaModel     = "qwen3"
	testLlamaCpp        = "llamacpp"
	testClassifierModel = "typesafe/jev-1.13"
)

func testModels() config.Models {
	return config.Models{Simple: "deepseek/deepseek-v4-flash", Standard: testModel, Complex: "deepseek/deepseek-v4-pro"}
}

func sameModels(name string) config.Models {
	return config.Models{Simple: name, Standard: name, Complex: name}
}

func modelAnswers(models config.Models) string {
	return models.Simple + "\n" + models.Standard + "\n" + models.Complex + "\n"
}

func setupAnswers(provider string, models config.Models) string {
	return provider + "\n" + modelAnswers(models) + testOpenRouter + "\n" + testClassifierModel + "\n"
}

func givenAnswers(provider string, models config.Models) answers {
	return answers{provider: provider, models: models, classifierProvider: testOpenRouter, classifierModel: testClassifierModel}
}

func TestAskConfig(t *testing.T) {
	t.Run("collects every answer", func(t *testing.T) {
		// given
		in := bufio.NewReader(strings.NewReader(setupAnswers(testOpenRouter, testModels())))
		// when
		result, err := askConfig(in, &strings.Builder{})
		// then
		require.NoError(t, err)
		assert.Equal(t, givenAnswers(testOpenRouter, testModels()), result)
	})

	t.Run("opens with what setup is about to do", func(t *testing.T) {
		// given
		workDir(t)
		t.Setenv("HOME", t.TempDir())

		var out strings.Builder

		in := bufio.NewReader(strings.NewReader(setupAnswers(testOllama, sameModels(testOllamaModel))))
		// when
		_, err := askConfig(in, &out)
		// then
		require.NoError(t, err)

		dir, err := os.Getwd()
		require.NoError(t, err)
		assert.Contains(t, out.String(), filepath.Join(dir, config.FileName))
		assert.Contains(t, out.String(), filepath.Join(os.Getenv("HOME"), ".claude", "skills"))
		assert.Contains(t, out.String(), "buffett-valuation")
		assert.Contains(t, out.String(), "company-research")
	})

	t.Run("lists the options it accepts", func(t *testing.T) {
		// given
		var out strings.Builder

		in := bufio.NewReader(strings.NewReader(setupAnswers(testOllama, sameModels(testOllamaModel))))
		// when
		_, err := askConfig(in, &out)
		// then
		require.NoError(t, err)
		assert.Contains(t, out.String(), "Provider [anthropic, llamacpp, ollama, openrouter]")
		assert.Contains(t, out.String(), "Classifier provider [llamacpp, ollama, openrouter]")
	})

	t.Run("asks again after an answer it cannot use", func(t *testing.T) {
		// given
		var out strings.Builder

		in := bufio.NewReader(strings.NewReader("openai\nanthropic\nbad name\nclaude-haiku-5-5\nclaude-sonnet-5-6\nclaude-opus-5\nanthropic\nopenrouter\n" + testClassifierModel + "\n"))
		// when
		result, err := askConfig(in, &out)
		// then
		require.NoError(t, err)
		assert.Equal(t, givenAnswers(testAnthropic, config.Models{Simple: "claude-haiku-5-5", Standard: "claude-sonnet-5-6", Complex: "claude-opus-5"}), result)
		assert.Contains(t, out.String(), `"openai" is not one of`)
		assert.Contains(t, out.String(), `"anthropic" is not one of: llamacpp, ollama, openrouter`)
		assert.Contains(t, out.String(), `"bad name" is not a valid answer`)
	})

	t.Run("reports answers it cannot read", func(t *testing.T) {
		// given
		in := bufio.NewReader(strings.NewReader("openrouter\n"))
		// when
		_, err := askConfig(in, &strings.Builder{})
		// then
		assert.ErrorIs(t, err, ErrNoAnswer)
	})

	t.Run("reports a read failure as itself", func(t *testing.T) {
		// given
		expected := errors.New("is a directory")
		in := bufio.NewReader(iotest.ErrReader(expected))
		// when
		_, err := askConfig(in, &strings.Builder{})
		// then
		assert.ErrorIs(t, err, expected)
		assert.NotErrorIs(t, err, ErrNoAnswer)
	})
}

func TestRenderConfig(t *testing.T) {
	t.Run("writes the config the answers describe", func(t *testing.T) {
		// given
		given := givenAnswers(testOpenRouter, testModels())
		// when
		content, err := renderConfig(given)
		// then
		require.NoError(t, err)

		var result config.Config

		require.NoError(t, json.Unmarshal(content, &result))
		assert.Equal(t, "openrouter", result.LLM.Provider)
		assert.Equal(t, "OPEN_ROUTER_KEY", result.LLM.APIKeyEnv)
		assert.Equal(t, testModels(), result.LLM.Models)
		assert.Equal(t, config.Classifier{Provider: testOpenRouter, APIKeyEnv: "OPEN_ROUTER_KEY", Model: testClassifierModel}, result.Classifier)
		assert.Empty(t, result.Skills)
		assert.Empty(t, result.MCPsOn)
		assert.Empty(t, result.MCPClients())
		expected := config.Subagent{Model: testModel, Effort: string(llm.EffortMedium), Enabled: true}
		assert.Equal(t, expected, result.Subagents.WebReader)
		assert.Equal(t, expected, result.Subagents.FinancialData)
	})

	t.Run("leaves out what the provider does not need", func(t *testing.T) {
		// given
		given := answers{provider: testOllama, models: sameModels(testOllamaModel), classifierProvider: testOllama, classifierModel: "nimble"}
		// when
		content, err := renderConfig(given)
		// then
		require.NoError(t, err)
		assert.NotContains(t, string(content), "api-key-env")
		assert.NotContains(t, string(content), "base-url")
	})

	t.Run("names the variable the provider reads", func(t *testing.T) {
		testCases := []struct {
			name     string
			provider string
			expected string
		}{
			{name: testOpenRouter, provider: testOpenRouter, expected: "OPEN_ROUTER_KEY"},
			{name: testAnthropic, provider: testAnthropic, expected: "ANTHROPIC_API_KEY"},
			{name: testOllama, provider: testOllama, expected: ""},
			{name: testLlamaCpp, provider: testLlamaCpp, expected: ""},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				given := givenAnswers(testCase.provider, testModels())
				// when
				content, err := renderConfig(given)
				// then
				require.NoError(t, err)

				var result config.Config

				require.NoError(t, json.Unmarshal(content, &result))
				assert.Equal(t, testCase.expected, result.LLM.APIKeyEnv)
			})
		}
	})
}
