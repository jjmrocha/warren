package config

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func configWith(overrides ...string) string {
	fields := map[string]string{
		"llm":       `{"provider": "openrouter", "api-key-env": "` + testKeyEnv + `", "models": ` + sameModel(testModel) + `, "effort": "medium"}`,
		"skills":    `[]`,
		"mcps":      `{}`,
		"mcps-on":   `[]`,
		"subagents": `{"web-reader": {"model": "` + testSubagentModel + `", "effort": "medium", "enabled": true}, "financial-data": {"model": "` + testSubagentModel + `", "effort": "medium", "enabled": true}}`,
	}

	for _, override := range overrides {
		key, value, _ := strings.Cut(override, ":")
		fields[strings.Trim(strings.TrimSpace(key), `"`)] = strings.TrimSpace(value)
	}

	parts := make([]string, 0, len(fields))
	for key, value := range fields {
		parts = append(parts, `"`+key+`": `+value)
	}

	return "{" + strings.Join(parts, ",") + "}"
}

func mustLoad(t *testing.T, content string) *Config {
	t.Helper()
	t.Setenv(testKeyEnv, "sk-test")

	dir := workDir(t)
	writeConfig(t, dir, content)

	config, err := Load()
	require.NoError(t, err)

	return config
}

func TestProviders(t *testing.T) {
	t.Run("holds every provider warren accepts", func(t *testing.T) {
		// given
		expected := []string{"anthropic", "llamacpp", "ollama", "openrouter"}
		// when
		result := slices.Sorted(Providers.Values())
		// then
		assert.Equal(t, expected, result)
	})
}

func TestModelsNames(t *testing.T) {
	const (
		small  = "qwen3:4b"
		medium = "qwen3:14b"
		large  = "qwen3:32b"
	)

	testCases := []struct {
		name     string
		models   Models
		expected []string
	}{
		{name: "from simple to complex", models: Models{Simple: small, Standard: medium, Complex: large}, expected: []string{small, medium, large}},
		{name: "one model for every level", models: Models{Simple: medium, Standard: medium, Complex: medium}, expected: []string{medium}},
		{name: "the same simple and complex model", models: Models{Simple: small, Standard: medium, Complex: small}, expected: []string{small, medium}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			// when
			result := testCase.models.Names()
			// then
			assert.Equal(t, testCase.expected, result)
		})
	}
}

func TestLLMConfig(t *testing.T) {
	t.Run("carries the provider settings and no model", func(t *testing.T) {
		// given
		config := mustLoad(t, validConfig())
		expected := llm.Config{Provider: llm.ProviderOpenRouter, APIKey: "sk-test"}
		// when
		result := config.LLMConfig()
		// then
		assert.Equal(t, expected, result)
	})
}

func TestMCPClients(t *testing.T) {
	t.Run("converts every entry into a client config", func(t *testing.T) {
		// given
		content := configWith(`"mcps": {"yfinance-mcp": {"command": "uvx", "args": ["yfmcp@latest"], "env": ["HOME"], "timeout": 90}}`)
		config := mustLoad(t, content)
		// when
		result := config.MCPClients()
		// then
		require.Len(t, result, 1)
		assert.Equal(t, "yfinance-mcp", result[0].Name)
		assert.Equal(t, "uvx", result[0].Command)
		assert.Equal(t, []string{"yfmcp@latest"}, result[0].Args)
		assert.Equal(t, []string{"HOME"}, result[0].InheritEnv)
		assert.Equal(t, 90*time.Second, result[0].ToolCallTimeout)
	})

	t.Run("leaves the timeout zero when none is set", func(t *testing.T) {
		// given
		content := configWith(`"mcps": {"yfinance-mcp": {"command": "uvx", "args": ["yfmcp@latest"]}}`)
		config := mustLoad(t, content)
		// when
		result := config.MCPClients()
		// then
		require.Len(t, result, 1)
		assert.Zero(t, result[0].ToolCallTimeout)
	})

	t.Run("returns nothing when the section is empty", func(t *testing.T) {
		// given
		config := mustLoad(t, configWith())
		// when
		result := config.MCPClients()
		// then
		assert.Empty(t, result)
	})
}
