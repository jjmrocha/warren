package setup

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/go-algo/sets"
	"github.com/jjmrocha/warren/internal/config"
)

var modelPattern = regexp.MustCompile(`^[a-zA-Z0-9._:/-]+$`)

var keyEnvs = map[string]string{
	string(llm.ProviderOpenRouter): "OPEN_ROUTER_KEY",
	string(llm.ProviderAnthropic):  "ANTHROPIC_API_KEY",
}

type answers struct {
	provider           string
	models             config.Models
	classifierProvider string
	classifierModel    string
}

func askConfig(in *bufio.Reader, out io.Writer) (answers, error) {
	if err := intro(out); err != nil {
		return answers{}, err
	}

	provider, err := askProvider(in, out, "Provider", config.Providers)
	if err != nil {
		return answers{}, err
	}

	simple, err := askModel(in, out, "Simple model: ")
	if err != nil {
		return answers{}, err
	}

	standard, err := askModel(in, out, "Standard model: ")
	if err != nil {
		return answers{}, err
	}

	complexModel, err := askModel(in, out, "Complex model: ")
	if err != nil {
		return answers{}, err
	}

	models := config.Models{Simple: simple, Standard: standard, Complex: complexModel}

	classifierProvider, err := askProvider(in, out, "Classifier provider", config.ClassifierProviders)
	if err != nil {
		return answers{}, err
	}

	classifierModel, err := askModel(in, out, "Classifier model: ")
	if err != nil {
		return answers{}, err
	}

	return answers{
		provider:           provider,
		models:             models,
		classifierProvider: classifierProvider,
		classifierModel:    classifierModel,
	}, nil
}

func askProvider(in *bufio.Reader, out io.Writer, question string, accepted sets.Set[string]) (string, error) {
	choices := strings.Join(slices.Sorted(accepted.Values()), ", ")

	return ask(in, out, question+" ["+choices+"]: ", accepted.Contains, "is not one of: "+choices)
}

func askModel(in *bufio.Reader, out io.Writer, prompt string) (string, error) {
	return ask(in, out, prompt, modelPattern.MatchString, "is not a valid answer")
}

func renderConfig(given answers) ([]byte, error) {
	cfg := config.Config{
		LLM: config.LLM{
			Provider:  given.provider,
			APIKeyEnv: keyEnvs[given.provider],
			Models:    given.models,
		},
		Classifier: config.Classifier{
			Provider:  given.classifierProvider,
			APIKeyEnv: keyEnvs[given.classifierProvider],
			Model:     given.classifierModel,
		},
		Skills: []string{},
		MCPs:   map[string]config.MCP{},
		MCPsOn: []string{},
		Subagents: config.Subagents{
			WebReader: config.Subagent{
				Model:   given.models.Standard,
				Effort:  string(llm.EffortMedium),
				Enabled: true,
			},
			FinancialData: config.Subagent{
				Model:   given.models.Standard,
				Effort:  string(llm.EffortMedium),
				Enabled: true,
			},
		},
	}

	return json.MarshalIndent(cfg, "", "  ")
}

func ask(in *bufio.Reader, out io.Writer, prompt string, valid func(string) bool, complaint string) (string, error) {
	for {
		answer, err := read(in, out, prompt)
		if err != nil {
			return "", err
		}

		if valid(answer) {
			return answer, nil
		}

		_, _ = fmt.Fprintf(out, "%q %s\n", answer, complaint)
	}
}

func read(in *bufio.Reader, out io.Writer, prompt string) (string, error) {
	_, _ = fmt.Fprint(out, prompt)

	line, err := in.ReadString('\n')
	if errors.Is(err, io.EOF) && line == "" {
		return "", ErrNoAnswer
	}

	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

func intro(out io.Writer) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(out, `warren — The AI Financial Analyst.

First run in this folder: six questions, saved to

  %s

which you can edit later. warren also loads buffett-valuation and company-research from

  %s

and will not start without them — github.com/jjmrocha/investing-skills

`, filepath.Join(dir, config.FileName), filepath.Join(home, ".claude", "skills"))

	return err
}
