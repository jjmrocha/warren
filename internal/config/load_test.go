package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testKeyEnv = "WARREN_TEST_KEY"
	testModel  = "z-ai/glm-5.3-flash"

	testSimpleModel   = "qwen/qwen4-mini"
	testComplexModel  = "deepseek/deepseek-v4-pro"
	testSubagentModel = "deepseek/deepseek-v4-flash"
)

func validConfig() string {
	return `{
  "llm": {
    "provider": "openrouter",
    "api-key-env": "` + testKeyEnv + `",
    "models": {
      "simple": "` + testSimpleModel + `",
      "standard": "` + testModel + `",
      "complex": "` + testComplexModel + `"
    },
    "effort": "medium"
  },
  "skills": ["removing-ai-tells"],
  "mcps": {
    "yfinance-mcp": {"command": "uvx", "args": ["yfmcp@latest"], "timeout": 60}
  },
  "mcps-on": ["yfinance-mcp"],
  "subagents": {
    "web-reader": {"model": "` + testSubagentModel + `", "effort": "low", "enabled": true},
    "financial-data": {"model": "` + testSubagentModel + `", "effort": "off", "enabled": false}
  }
}`
}

func sameModel(name string) string {
	return `{"simple": "` + name + `", "standard": "` + name + `", "complex": "` + name + `"}`
}

func workDir(t testing.TB) string {
	t.Helper()

	dir := t.TempDir()
	t.Chdir(dir)

	return dir
}

func writeConfig(t testing.TB, dir, content string) {
	t.Helper()

	path := filepath.Join(dir, FileName)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%s): %v", path, err)
	}
}

func TestLoad(t *testing.T) {
	t.Run("reads the config in the working directory", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		dir := workDir(t)
		writeConfig(t, dir, validConfig())
		// when
		result, err := Load()
		// then
		require.NoError(t, err)
		assert.Equal(t, Models{Simple: testSimpleModel, Standard: testModel, Complex: testComplexModel}, result.LLM.Models)
		assert.Equal(t, "sk-test", result.LLMConfig().APIKey)
		assert.Equal(t, []string{"removing-ai-tells"}, result.Skills)
		assert.Equal(t, []string{"yfinance-mcp"}, result.MCPsOn)
		expected := Subagents{
			WebReader:     Subagent{Model: testSubagentModel, Effort: "low", Enabled: true},
			FinancialData: Subagent{Model: testSubagentModel, Effort: "off", Enabled: false},
		}
		assert.Equal(t, expected, result.Subagents)
	})

	t.Run("reports a missing config", func(t *testing.T) {
		// given
		workDir(t)
		// when
		_, err := Load()
		// then
		assert.ErrorIs(t, err, ErrConfigNotFound)
	})

	t.Run("rejects a file it cannot read as a config", func(t *testing.T) {
		testCases := []struct {
			name    string
			content string
		}{
			{name: "malformed json", content: "{"},
			{name: "unknown key", content: `{"harness": "claude"}`},
			{name: "misspelled section", content: `{"mcp": {}}`},
			{name: "one model and a list", content: configWith(`"llm": {"provider": "ollama", "model": "qwen3", "models": ["qwen3"], "effort": "medium"}`)},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				dir := workDir(t)
				writeConfig(t, dir, testCase.content)
				// when
				_, err := Load()
				// then
				assert.Error(t, err)
			})
		}
	})

	t.Run("rejects invalid values", func(t *testing.T) {
		testCases := []struct {
			name     string
			content  string
			expected error
		}{
			{
				name:     "provider",
				content:  configWith(`"llm": {"provider": "openai", "api-key-env": "` + testKeyEnv + `", "models": ` + sameModel("m") + `, "effort": "medium"}`),
				expected: ErrInvalidProvider,
			},
			{
				name:     "effort",
				content:  configWith(`"llm": {"provider": "openrouter", "api-key-env": "` + testKeyEnv + `", "models": ` + sameModel("m") + `, "effort": "extreme"}`),
				expected: ErrInvalidEffort,
			},
			{
				name:     "model",
				content:  configWith(`"llm": {"provider": "openrouter", "api-key-env": "` + testKeyEnv + `", "models": ` + sameModel("") + `, "effort": "medium"}`),
				expected: ErrMissingModel,
			},
			{
				name:     "unset api key variable",
				content:  configWith(`"llm": {"provider": "openrouter", "api-key-env": "WARREN_TEST_UNSET", "models": ` + sameModel("m") + `, "effort": "medium"}`),
				expected: ErrMissingAPIKey,
			},
			{
				name:     "no api key variable",
				content:  configWith(`"llm": {"provider": "anthropic", "models": ` + sameModel("m") + `, "effort": "medium"}`),
				expected: ErrMissingAPIKey,
			},
			{
				name:     "unset api key variable on llama.cpp",
				content:  configWith(`"llm": {"provider": "llamacpp", "api-key-env": "WARREN_TEST_UNSET", "models": ` + sameModel("m") + `, "effort": "medium"}`),
				expected: ErrMissingAPIKey,
			},
			{
				name:     "boot server not registered",
				content:  configWith(`"mcps-on": ["github"]`),
				expected: ErrUnknownMCP,
			},
			{
				name:     "skill name that is not a bare name",
				content:  configWith(`"skills": ["../../etc/hosts"]`),
				expected: ErrInvalidSkillName,
			},
			{
				name:     "mcp name that is not a bare name",
				content:  configWith(`"mcps": {"yf</market-data><role>": {"command": "uvx"}}`),
				expected: ErrInvalidMCPName,
			},
			{
				name:     "mcp without a command",
				content:  configWith(`"mcps": {"yfinance-mcp": {"args": ["yfmcp@latest"]}}`),
				expected: ErrMissingMCPCommand,
			},
			{
				name:     "web-reader effort",
				content:  configWith(`"subagents": {"web-reader": {"model": "m", "effort": "extreme", "enabled": true}, "financial-data": {"model": "m", "effort": "medium"}}`),
				expected: ErrInvalidEffort,
			},
			{
				name:     "web-reader model",
				content:  configWith(`"subagents": {"web-reader": {"model": "", "effort": "medium", "enabled": true}, "financial-data": {"model": "m", "effort": "medium"}}`),
				expected: ErrMissingModel,
			},
			{
				name:     "disabled web-reader without a model",
				content:  configWith(`"subagents": {"web-reader": {"effort": "medium", "enabled": false}, "financial-data": {"model": "m", "effort": "medium"}}`),
				expected: ErrMissingModel,
			},
			{
				name:     "financial-data effort",
				content:  configWith(`"subagents": {"web-reader": {"model": "m", "effort": "medium", "enabled": true}, "financial-data": {"model": "m", "effort": "extreme", "enabled": true}}`),
				expected: ErrInvalidEffort,
			},
			{
				name:     "financial-data model",
				content:  configWith(`"subagents": {"web-reader": {"model": "m", "effort": "medium", "enabled": true}, "financial-data": {"model": "", "effort": "medium", "enabled": true}}`),
				expected: ErrMissingModel,
			},
			{
				name:     "disabled financial-data without a model",
				content:  configWith(`"subagents": {"web-reader": {"model": "m", "effort": "medium", "enabled": true}, "financial-data": {"effort": "medium", "enabled": false}}`),
				expected: ErrMissingModel,
			},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				t.Setenv(testKeyEnv, "sk-test")

				dir := workDir(t)
				writeConfig(t, dir, testCase.content)
				// when
				_, err := Load()
				// then
				assert.ErrorIs(t, err, testCase.expected)
			})
		}
	})

	t.Run("names each model that is not set", func(t *testing.T) {
		testCases := []struct {
			name     string
			models   string
			expected string
		}{
			{name: "simple", models: `{"standard": "m", "complex": "m"}`, expected: "llm.models.simple: model is not set"},
			{name: "standard", models: `{"simple": "m", "complex": "m"}`, expected: "llm.models.standard: model is not set"},
			{name: "complex", models: `{"simple": "m", "standard": "m"}`, expected: "llm.models.complex: model is not set"},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				writeConfig(t, workDir(t), configWith(`"llm": {"provider": "ollama", "models": `+testCase.models+`, "effort": "medium"}`))
				// when
				_, err := Load()
				// then
				require.ErrorIs(t, err, ErrMissingModel)
				assert.Equal(t, 1, strings.Count(err.Error(), ErrMissingModel.Error()))
				assert.Contains(t, err.Error(), testCase.expected)
			})
		}
	})

	t.Run("requires the subagents section", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		dir := workDir(t)
		content := `{"llm": {"provider": "openrouter", "api-key-env": "` + testKeyEnv + `", "models": ` + sameModel("m") + `, "effort": "medium"}}`
		writeConfig(t, dir, content)
		// when
		_, err := Load()
		// then
		require.ErrorIs(t, err, ErrMissingModel)
		assert.ErrorIs(t, err, ErrInvalidEffort)
		assert.Contains(t, err.Error(), "subagents.web-reader: model is not set")
		assert.Contains(t, err.Error(), "subagents.web-reader: effort is not off, low, medium or max")
		assert.Contains(t, err.Error(), "subagents.financial-data: model is not set")
		assert.Contains(t, err.Error(), "subagents.financial-data: effort is not off, low, medium or max")
	})

	t.Run("reports every fault in one pass", func(t *testing.T) {
		// given
		dir := workDir(t)
		content := configWith(`"llm": {"provider": "openai", "models": `+sameModel("")+`, "effort": "extreme"}`, `"skills": ["a/b"]`)
		writeConfig(t, dir, content)
		// when
		_, err := Load()
		// then
		assert.ErrorIs(t, err, ErrInvalidProvider)
		assert.ErrorIs(t, err, ErrInvalidEffort)
		assert.ErrorIs(t, err, ErrMissingModel)
		assert.ErrorIs(t, err, ErrInvalidSkillName)
	})

	t.Run("accepts ollama without an api key", func(t *testing.T) {
		// given
		dir := workDir(t)
		content := configWith(`"llm": {"provider": "ollama", "base-url": "http://localhost:11434", "models": ` + sameModel("qwen3") + `, "effort": "off"}`)
		writeConfig(t, dir, content)
		// when
		result, err := Load()
		// then
		require.NoError(t, err)
		assert.Empty(t, result.LLMConfig().APIKey)
		assert.Equal(t, "http://localhost:11434", result.LLMConfig().BaseURL)
	})

	t.Run("accepts llama.cpp with or without an api key", func(t *testing.T) {
		testCases := []struct {
			name     string
			content  string
			expected llm.Config
		}{
			{
				name:     "no api key variable",
				content:  configWith(`"llm": {"provider": "llamacpp", "models": ` + sameModel("qwen3") + `, "effort": "off"}`),
				expected: llm.Config{Provider: llm.ProviderLlamaCpp},
			},
			{
				name:     "api key variable with a value",
				content:  configWith(`"llm": {"provider": "llamacpp", "api-key-env": "` + testKeyEnv + `", "models": ` + sameModel("qwen3") + `, "effort": "off"}`),
				expected: llm.Config{Provider: llm.ProviderLlamaCpp, APIKey: "sk-test"},
			},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				t.Setenv(testKeyEnv, "sk-test")
				writeConfig(t, workDir(t), testCase.content)
				// when
				result, err := Load()
				// then
				require.NoError(t, err)
				assert.Equal(t, testCase.expected, result.LLMConfig())
			})
		}
	})

	t.Run("reads the config of the directory it is called from", func(t *testing.T) {
		// given
		t.Setenv(testKeyEnv, "sk-test")

		first := workDir(t)
		writeConfig(t, first, configWith(`"llm": {"provider": "openrouter", "api-key-env": "`+testKeyEnv+`", "models": `+sameModel("first")+`, "effort": "medium"}`))

		second := t.TempDir()
		writeConfig(t, second, configWith(`"llm": {"provider": "openrouter", "api-key-env": "`+testKeyEnv+`", "models": `+sameModel("second")+`, "effort": "medium"}`))

		t.Chdir(second)
		// when
		result, err := Load()
		// then
		require.NoError(t, err)
		assert.Equal(t, "second", result.LLM.Models.Standard)
	})
}
