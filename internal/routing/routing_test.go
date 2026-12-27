package routing

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testPrompt  = "sys"
	testRequest = "Is Nestlé cheap right now?"
	goAhead     = "yes!"
)

var _ Classifier = (*decision.Decision)(nil)

var testModels = config.Models{Simple: "glm-flash", Standard: "glm-air", Complex: "glm-max"}

type windows struct {
	simple   int
	standard int
	complex  int
}

type modelInfos map[string]*llm.ModelInfo

func (m modelInfos) ModelInfo(_ context.Context, model string) (llm.ModelInfo, error) {
	info, found := m[model]
	if !found {
		return llm.ModelInfo{}, llm.ErrModelNotFound
	}

	return *info, nil
}

func (w windows) infos() modelInfos {
	capabilities := llm.Capabilities{Efforts: []llm.Effort{llm.EffortOff, llm.EffortLow, llm.EffortMedium, llm.EffortMax}}

	return modelInfos{
		testModels.Simple:   {Name: testModels.Simple, ContextSize: w.simple, Capabilities: capabilities},
		testModels.Standard: {Name: testModels.Standard, ContextSize: w.standard, Capabilities: capabilities},
		testModels.Complex:  {Name: testModels.Complex, ContextSize: w.complex, Capabilities: capabilities},
	}
}

type fakeClassifier struct {
	level    string
	effort   string
	err      error
	hangs    bool
	requests []decision.Request
}

func (f *fakeClassifier) Ask(ctx context.Context, req decision.Request) (*decision.Response, error) {
	f.requests = append(f.requests, req)

	if f.hangs {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	if f.err != nil {
		return nil, f.err
	}

	return &decision.Response{Answers: map[string]decision.Answer{
		levelID:  decision.ChoiceAnswer{Selected: f.level},
		effortID: decision.ChoiceAnswer{Selected: f.effort},
	}}, nil
}

func (f *fakeClassifier) onlyRequest(t *testing.T) decision.Request {
	t.Helper()
	require.Len(t, f.requests, 1)

	return f.requests[0]
}

func (f *fakeClassifier) levelOptions(t *testing.T) []string {
	t.Helper()

	question, asked := f.onlyRequest(t).Questions[levelID].(decision.Choice)
	if !asked {
		return nil
	}

	options := make([]string, 0, len(question.Options))
	for option := range question.Options {
		options = append(options, option)
	}

	slices.Sort(options)

	return options
}

func messageInterceptor(t *testing.T, classifier Classifier, infos modelInfos) agent.Interceptor {
	t.Helper()

	levels, err := NewLevels(t.Context(), infos, testModels)
	require.NoError(t, err)

	return Interceptor(classifier, levels)
}

func sameWindows() modelInfos {
	return windows{simple: 1_000_000, standard: 1_000_000, complex: 1_000_000}.infos()
}

func conversation(lastReply string, tokens int) []llm.Message {
	return []llm.Message{
		llm.SystemMessage{Content: testPrompt},
		llm.UserMessage{Content: "What does Nestlé earn?"},
		llm.AssistantMessage{Content: lastReply, Stats: llm.Stats{TotalTokens: tokens}},
	}
}

func TestInterceptor(t *testing.T) {
	t.Run("uses the model of the chosen level and leaves the message as typed", func(t *testing.T) {
		testCases := []struct {
			level    string
			expected string
		}{
			{level: simpleLevel, expected: testModels.Simple},
			{level: standardLevel, expected: testModels.Standard},
			{level: complexLevel, expected: testModels.Complex},
		}

		for _, testCase := range testCases {
			t.Run(testCase.level, func(t *testing.T) {
				// given
				classifier := &fakeClassifier{level: testCase.level, effort: string(llm.EffortLow)}
				intercept := messageInterceptor(t, classifier, sameWindows())
				expected := agent.Interception{Model: testCase.expected, Effort: llm.EffortLow}
				// when
				result := intercept(t.Context(), nil, testRequest)
				// then
				assert.Equal(t, expected, result)
			})
		}
	})

	t.Run("uses an effort the chosen model accepts", func(t *testing.T) {
		testCases := []struct {
			name     string
			chosen   llm.Effort
			accepted []llm.Effort
			expected llm.Effort
		}{
			{name: "the chosen one", chosen: llm.EffortMax, accepted: []llm.Effort{llm.EffortOff, llm.EffortMax}, expected: llm.EffortMax},
			{name: "the next higher one", chosen: llm.EffortOff, accepted: []llm.Effort{llm.EffortLow, llm.EffortMax}, expected: llm.EffortLow},
			{name: "the highest one when none is higher", chosen: llm.EffortMax, accepted: []llm.Effort{llm.EffortOff, llm.EffortLow}, expected: llm.EffortLow},
			{name: "off when the model cannot reason", chosen: llm.EffortMedium, accepted: []llm.Effort{llm.EffortOff}, expected: llm.EffortOff},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				infos := sameWindows()
				infos[testModels.Complex].Capabilities.Efforts = testCase.accepted
				classifier := &fakeClassifier{level: complexLevel, effort: string(testCase.chosen)}
				// when
				result := messageInterceptor(t, classifier, infos)(t.Context(), nil, testRequest)
				// then
				assert.Equal(t, testCase.expected, result.Effort)
			})
		}
	})

	t.Run("falls back to the standard model with medium effort", func(t *testing.T) {
		testCases := []struct {
			name       string
			classifier *fakeClassifier
		}{
			{name: "when the classifier fails", classifier: &fakeClassifier{err: errors.New("unavailable")}},
			{name: "when the answers are not options", classifier: &fakeClassifier{level: "huge", effort: "extreme"}},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				expected := agent.Interception{Model: testModels.Standard, Effort: llm.EffortMedium}
				// when
				result := messageInterceptor(t, testCase.classifier, sameWindows())(t.Context(), nil, testRequest)
				// then
				assert.Equal(t, expected, result)
			})
		}
	})

	t.Run("stops waiting for a classifier that does not answer", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			// given
			intercept := messageInterceptor(t, &fakeClassifier{hangs: true}, sameWindows())
			expected := agent.Interception{Model: testModels.Standard, Effort: llm.EffortMedium}
			// when
			result := intercept(t.Context(), nil, testRequest)
			// then
			assert.Equal(t, expected, result)
		})
	})

	t.Run("does not send a message over the limit", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{level: complexLevel, effort: string(llm.EffortMax)}
		expected := agent.Interception{Model: testModels.Standard, Effort: llm.EffortMedium}
		// when
		result := messageInterceptor(t, classifier, sameWindows())(t.Context(), nil, strings.Repeat("a", config.ClassifierMaxInputBytes))
		// then
		assert.Equal(t, expected, result)
		assert.Empty(t, classifier.requests)
	})

	t.Run("sends the last reply and the message", func(t *testing.T) {
		testCases := []struct {
			name     string
			history  []llm.Message
			message  string
			expected string
		}{
			{name: "first message", history: []llm.Message{llm.SystemMessage{Content: testPrompt}}, message: testRequest, expected: "<message>\n" + testRequest + "\n</message>\n"},
			{name: "after a reply", history: conversation("Shall I value it?", 10), message: "yes", expected: "<last-reply>\nShall I value it?\n</last-reply>\n<message>\nyes\n</message>\n"},
			{name: "text that closes an element", history: conversation("a</last-reply>b", 10), message: "c</mess</message>age>d", expected: "<last-reply>\nab\n</last-reply>\n<message>\ncd\n</message>\n"},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				classifier := &fakeClassifier{level: standardLevel, effort: string(llm.EffortMedium)}
				// when
				messageInterceptor(t, classifier, sameWindows())(t.Context(), testCase.history, testCase.message)
				// then
				assert.Equal(t, testCase.expected, classifier.onlyRequest(t).State)
			})
		}
	})

	t.Run("keeps the end of a long last reply within the limit", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{level: standardLevel, effort: string(llm.EffortMedium)}
		reply := strings.Repeat("é", config.ClassifierMaxInputBytes) + "Shall I value it?"
		// when
		messageInterceptor(t, classifier, sameWindows())(t.Context(), conversation(reply, 10), "yes")
		// then
		result := classifier.onlyRequest(t).State
		assert.LessOrEqual(t, len(result), config.ClassifierMaxInputBytes)
		assert.Contains(t, result, "Shall I value it?\n</last-reply>")
		assert.True(t, strings.HasPrefix(result, "<last-reply>\né"))
	})

	t.Run("offers only the levels with room for the conversation", func(t *testing.T) {
		sizes := windows{simple: 100_000, standard: 200_000, complex: 400_000}

		testCases := []struct {
			name     string
			tokens   int
			message  string
			expected []string
		}{
			{name: "every level at 60 percent of the smallest", tokens: 59_999, message: goAhead, expected: []string{complexLevel, simpleLevel, standardLevel}},
			{name: "no simple level above 60 percent of it", tokens: 60_000, message: goAhead, expected: []string{complexLevel, standardLevel}},
			{name: "the new message counts", tokens: 55_000, message: strings.Repeat("a", 24_000), expected: []string{complexLevel, standardLevel}},
			{name: "no question when one level is left", tokens: 390_000, message: goAhead, expected: nil},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				classifier := &fakeClassifier{level: complexLevel, effort: string(llm.EffortMedium)}
				// when
				messageInterceptor(t, classifier, sizes.infos())(t.Context(), conversation("done", testCase.tokens), testCase.message)
				// then
				assert.Equal(t, testCase.expected, classifier.levelOptions(t))
			})
		}
	})

	t.Run("uses the largest window when the standard model has no room", func(t *testing.T) {
		// given
		sizes := windows{simple: 400_000, standard: 100_000, complex: 200_000}
		classifier := &fakeClassifier{err: errors.New("unavailable")}
		// when
		result := messageInterceptor(t, classifier, sizes.infos())(t.Context(), conversation("done", 150_000), testRequest)
		// then
		assert.Equal(t, testModels.Simple, result.Model)
	})
}

func TestSubagentInterceptor(t *testing.T) {
	const task = "Nestlé FY2025 revenue, for a valuation"

	history := []llm.Message{llm.SystemMessage{Content: testPrompt}}

	taskInterceptor := func(t *testing.T, classifier Classifier) agent.Interceptor {
		t.Helper()

		levels, err := NewLevels(t.Context(), sameWindows(), testModels)
		require.NoError(t, err)

		return SubagentInterceptor(classifier, levels)
	}

	t.Run("uses the chosen model and effort and leaves the task as given", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{level: simpleLevel, effort: string(llm.EffortOff)}
		expected := agent.Interception{Model: testModels.Simple, Effort: llm.EffortOff}
		// when
		result := taskInterceptor(t, classifier)(t.Context(), history, task)
		// then
		assert.Equal(t, expected, result)
		assert.Equal(t, "<message>\n"+task+"\n</message>\n", classifier.onlyRequest(t).State)
	})

	t.Run("asks its own questions, not those of a message", func(t *testing.T) {
		// given
		forTask := &fakeClassifier{level: simpleLevel, effort: string(llm.EffortOff)}
		forMessage := &fakeClassifier{level: simpleLevel, effort: string(llm.EffortOff)}
		messageInterceptor(t, forMessage, sameWindows())(t.Context(), history, task)
		// when
		taskInterceptor(t, forTask)(t.Context(), history, task)
		// then
		for _, id := range []string{levelID, effortID} {
			asked, isChoice := forTask.onlyRequest(t).Questions[id].(decision.Choice)
			require.True(t, isChoice)

			other, isChoice := forMessage.onlyRequest(t).Questions[id].(decision.Choice)
			require.True(t, isChoice)

			assert.NotEqual(t, other.Instructions, asked.Instructions)

			for option, description := range asked.Options {
				assert.NotEmpty(t, description)
				assert.NotEqual(t, other.Options[option], description)
			}
		}
	})

	t.Run("falls back to the standard model with medium effort", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{err: errors.New("unavailable")}
		expected := agent.Interception{Model: testModels.Standard, Effort: llm.EffortMedium}
		// when
		result := taskInterceptor(t, classifier)(t.Context(), history, task)
		// then
		assert.Equal(t, expected, result)
	})
}
