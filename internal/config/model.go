package config

import (
	"maps"
	"os"
	"slices"
	"time"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/mcp"
	"github.com/jjmrocha/go-algo/fn"
	"github.com/jjmrocha/go-algo/sets"
)

const FileName = "warren.json"

const ClassifierMaxInputBytes = 64_000

var Providers = sets.New(
	string(llm.ProviderOpenRouter),
	string(llm.ProviderOllama),
	string(llm.ProviderAnthropic),
	string(llm.ProviderLlamaCpp),
)

var ClassifierProviders = sets.New(
	string(decision.ProviderOpenRouter),
	string(decision.ProviderOllama),
	string(decision.ProviderLlamaCpp),
)

type Config struct {
	LLM        LLM            `json:"llm"`
	Classifier Classifier     `json:"classifier"`
	Skills     []string       `json:"skills"`
	MCPs       map[string]MCP `json:"mcps"`
	MCPsOn     []string       `json:"mcps-on"`
	Subagents  Subagents      `json:"subagents"`
}

type LLM struct {
	Provider  string `json:"provider"`
	BaseURL   string `json:"base-url,omitempty"`
	APIKeyEnv string `json:"api-key-env,omitempty"`
	Models    Models `json:"models"`
}

type Models struct {
	Simple   string `json:"simple"`
	Standard string `json:"standard"`
	Complex  string `json:"complex"`
}

type Classifier struct {
	Provider  string `json:"provider"`
	BaseURL   string `json:"base-url,omitempty"`
	APIKeyEnv string `json:"api-key-env,omitempty"`
	Model     string `json:"model"`
}

type Subagents struct {
	WebReader     Subagent `json:"web-reader"`
	FinancialData Subagent `json:"financial-data"`
}

type Subagent struct {
	Model   string `json:"model"`
	Effort  string `json:"effort"`
	Enabled bool   `json:"enabled"`
}

type MCP struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Env     []string `json:"env,omitempty"`
	Timeout uint     `json:"timeout,omitempty"`
}

func (c *Config) LLMConfig() llm.Config {
	return llm.Config{
		Provider: llm.Provider(c.LLM.Provider),
		BaseURL:  c.LLM.BaseURL,
		APIKey:   os.Getenv(c.LLM.APIKeyEnv),
	}
}

func (c *Config) ClassifierConfig() decision.Config {
	return decision.Config{
		Provider: decision.Provider(c.Classifier.Provider),
		BaseURL:  c.Classifier.BaseURL,
		APIKey:   os.Getenv(c.Classifier.APIKeyEnv),
		Model:    c.Classifier.Model,
	}
}

func (c *Config) MCPClients() []mcp.ClientConfig {
	return clientConfigs(c.MCPs)
}

func clientConfigs(entries map[string]MCP) []mcp.ClientConfig {
	return fn.Map(slices.Sorted(maps.Keys(entries)), func(name string) mcp.ClientConfig {
		entry := entries[name]

		return mcp.ClientConfig{
			Name:            name,
			Command:         entry.Command,
			Args:            entry.Args,
			InheritEnv:      entry.Env,
			ToolCallTimeout: time.Duration(entry.Timeout) * time.Second, //nolint:gosec // timeout is a uint of seconds; no usable value overflows
		}
	})
}
