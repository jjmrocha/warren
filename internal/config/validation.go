package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/sets"
)

var bareNamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var efforts = sets.New(
	string(llm.EffortOff),
	string(llm.EffortLow),
	string(llm.EffortMedium),
	string(llm.EffortMax),
)

func validName(name string) bool {
	return bareNamePattern.MatchString(name)
}

func validate(cfg *Config) error {
	var problems []error

	problems = append(problems, validateLLM(cfg.LLM)...)
	problems = append(problems, validateClassifier(cfg.Classifier)...)

	for _, skillName := range cfg.Skills {
		if !validName(skillName) {
			problems = append(problems, fmt.Errorf("%w: %s", ErrInvalidSkillName, skillName))
		}
	}

	for _, name := range slices.Sorted(maps.Keys(cfg.MCPs)) {
		if !validName(name) {
			problems = append(problems, fmt.Errorf("%w: %s", ErrInvalidMCPName, name))
		}

		if cfg.MCPs[name].Command == "" {
			problems = append(problems, fmt.Errorf("%w: %s", ErrMissingMCPCommand, name))
		}
	}

	for _, name := range cfg.MCPsOn {
		if _, ok := cfg.MCPs[name]; !ok {
			problems = append(problems, fmt.Errorf("%w: %s", ErrUnknownMCP, name))
		}
	}

	problems = append(problems, validateSubagent("web-reader", cfg.Subagents.WebReader)...)
	problems = append(problems, validateSubagent("financial-data", cfg.Subagents.FinancialData)...)

	return errors.Join(problems...)
}

func validateLLM(l LLM) []error {
	var problems []error

	if !Providers.Contains(l.Provider) {
		problems = append(problems, fmt.Errorf("%w: %s", ErrInvalidProvider, l.Provider))
	}

	problems = append(problems, validateModels(l.Models)...)

	if apiKeyMissing(l.Provider, l.APIKeyEnv) {
		problems = append(problems, fmt.Errorf("%w: %s", ErrMissingAPIKey, l.APIKeyEnv))
	}

	return problems
}

func validateModels(models Models) []error {
	var problems []error

	levels := []struct {
		name  string
		model string
	}{
		{"simple", models.Simple},
		{"standard", models.Standard},
		{"complex", models.Complex},
	}

	for _, level := range levels {
		if level.model == "" {
			problems = append(problems, fmt.Errorf("llm.models.%s: %w", level.name, ErrMissingModel))
		}
	}

	return problems
}

func validateClassifier(c Classifier) []error {
	var problems []error

	if !ClassifierProviders.Contains(c.Provider) {
		problems = append(problems, fmt.Errorf("%w: %s", ErrInvalidClassifierProvider, c.Provider))
	}

	if c.Model == "" {
		problems = append(problems, fmt.Errorf("classifier: %w", ErrMissingModel))
	}

	if apiKeyMissing(c.Provider, c.APIKeyEnv) {
		problems = append(problems, fmt.Errorf("classifier: %w: %s", ErrMissingAPIKey, c.APIKeyEnv))
	}

	return problems
}

func apiKeyMissing(provider, envName string) bool {
	if provider == string(llm.ProviderOllama) {
		return false
	}

	if envName == "" {
		return provider != string(llm.ProviderLlamaCpp)
	}

	return os.Getenv(envName) == ""
}

func validateSubagent(name string, s Subagent) []error {
	var problems []error

	if !efforts.Contains(s.Effort) {
		problems = append(problems, fmt.Errorf("subagents.%s: %w: %s", name, ErrInvalidEffort, s.Effort))
	}

	if s.Model == "" {
		problems = append(problems, fmt.Errorf("subagents.%s: %w", name, ErrMissingModel))
	}

	return problems
}
