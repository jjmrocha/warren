package engine

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	smallModel   = "qwen3:4b"
	mediumModel  = "qwen3:14b"
	largeModel   = "qwen3:32b"
	missingModel = "missing"
)

func ollamaServer(t *testing.T) *llm.LLM {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Model string `json:"model"`
		}

		_ = json.NewDecoder(r.Body).Decode(&request)

		if request.Model == missingModel {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"model_info":{"general.architecture":"test","test.context_length":8192}}`)
	}))
	t.Cleanup(server.Close)

	client, err := llm.New(llm.Config{Provider: llm.ProviderOllama, BaseURL: server.URL})
	require.NoError(t, err)

	return client
}

func TestCheckModels(t *testing.T) {
	t.Run("accepts models the provider has", func(t *testing.T) {
		// given
		models := config.Models{Simple: smallModel, Standard: mediumModel, Complex: largeModel}
		// when
		err := checkModels(t.Context(), ollamaServer(t), models)
		// then
		assert.NoError(t, err)
	})

	t.Run("reports a model the provider does not have", func(t *testing.T) {
		testCases := []struct {
			name   string
			models config.Models
		}{
			{name: "simple", models: config.Models{Simple: missingModel, Standard: mediumModel, Complex: largeModel}},
			{name: "standard", models: config.Models{Simple: smallModel, Standard: missingModel, Complex: largeModel}},
			{name: "complex", models: config.Models{Simple: smallModel, Standard: mediumModel, Complex: missingModel}},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// when
				err := checkModels(t.Context(), ollamaServer(t), testCase.models)
				// then
				require.ErrorIs(t, err, llm.ErrModelNotFound)
				assert.Contains(t, err.Error(), missingModel)
			})
		}
	})
}
