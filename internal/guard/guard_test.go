package guard

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testFolder = "/research/nestle"
	placeOrder = "broker__place_order"
)

var _ Classifier = (*decision.Decision)(nil)

var orderTool = llm.Tool{
	Name:        placeOrder,
	Description: "Places an order with the broker",
	Schema:      map[string]any{"type": "object"},
}

type fakeClassifier struct {
	mu       sync.Mutex
	call     float64
	tool     float64
	err      error
	hangs    bool
	before   func()
	requests []decision.Request
}

func (f *fakeClassifier) Ask(ctx context.Context, req decision.Request) (*decision.Response, error) {
	f.mu.Lock()
	f.requests = append(f.requests, req)
	call, tool := f.call, f.tool
	f.mu.Unlock()

	if f.before != nil {
		f.before()
	}

	if f.hangs {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	if f.err != nil {
		return nil, f.err
	}

	answers := map[string]decision.Answer{callQuestionID: decision.YesNoAnswer{Value: call}}
	if _, asked := req.Questions[toolQuestionID]; asked {
		answers[toolQuestionID] = decision.YesNoAnswer{Value: tool}
	}

	return &decision.Response{Answers: answers}, nil
}

func (f *fakeClassifier) askedIn(t *testing.T, request int) []string {
	t.Helper()
	require.Greater(t, len(f.requests), request)

	return slices.Sorted(maps.Keys(f.requests[request].Questions))
}

func orderFor(company string) llm.ToolCall {
	return llm.ToolCall{ID: "call_1", Name: placeOrder, Arguments: map[string]any{"company": company}}
}

func TestNewInterceptor(t *testing.T) {
	t.Run("refuses a call only from the threshold up", func(t *testing.T) {
		testCases := []struct {
			name     string
			call     float64
			expected error
		}{
			{name: "certain violation", call: 1, expected: ErrToolCallRejected},
			{name: "exactly at the threshold", call: 0.8, expected: ErrToolCallRejected},
			{name: "just below the threshold", call: 0.79, expected: nil},
			{name: "no violation", call: 0, expected: nil},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				check := NewInterceptor(&fakeClassifier{call: testCase.call, tool: 1}, Constraints(testFolder))
				// when
				result := check(t.Context(), orderTool, orderFor("Nestlé"))
				// then
				assert.ErrorIs(t, result, testCase.expected)
			})
		}
	})

	t.Run("allows the call when the classifier fails", func(t *testing.T) {
		// given
		check := NewInterceptor(&fakeClassifier{err: errors.New("unavailable")}, Constraints(testFolder))
		// when
		result := check(t.Context(), orderTool, orderFor("Nestlé"))
		// then
		assert.NoError(t, result)
	})

	t.Run("allows the call when the classifier does not answer in time", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			// given
			check := NewInterceptor(&fakeClassifier{hangs: true}, Constraints(testFolder))
			// when
			result := check(t.Context(), orderTool, orderFor("Nestlé"))
			// then
			assert.NoError(t, result)
		})
	})

	t.Run("refuses a call too big to check without asking", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{}
		check := NewInterceptor(classifier, Constraints(testFolder))
		// when
		result := check(t.Context(), orderTool, orderFor(strings.Repeat("a", config.ClassifierMaxInputBytes)))
		// then
		require.ErrorIs(t, result, ErrToolCallTooLarge)
		assert.Empty(t, classifier.requests)
	})

	t.Run("sends the tool, the call and the rules", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{}
		check := NewInterceptor(classifier, Constraints(testFolder))
		expected := `Tool: {"name":"broker__place_order","description":"Places an order with the broker","schema":{"type":"object"}}
Call: {"name":"broker__place_order","arguments":{"company":"Nestlé <AG>"}}
Constraints:
- ` + strings.Join(Constraints(testFolder), "\n- ")
		// when
		err := check(t.Context(), orderTool, orderFor("Nestlé <AG>"))
		// then
		require.NoError(t, err)
		require.Len(t, classifier.requests, 1)
		assert.Equal(t, expected, classifier.requests[0].State)
	})

	t.Run("stops asking about a tool that cannot break a rule", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{tool: 0.19}
		check := NewInterceptor(classifier, Constraints(testFolder))
		require.NoError(t, check(t.Context(), orderTool, orderFor("Nestlé")))
		// when
		err := check(t.Context(), orderTool, orderFor("Unilever"))
		// then
		require.NoError(t, err)
		assert.Len(t, classifier.requests, 1)
	})

	t.Run("keeps checking each call of a tool that can break a rule", func(t *testing.T) {
		testCases := []struct {
			name string
			call float64
			tool float64
		}{
			{name: "tool judged risky", call: 0, tool: 0.2},
			{name: "tool judged safe while its call was refused", call: 1, tool: 0},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				// given
				classifier := &fakeClassifier{call: testCase.call, tool: testCase.tool}
				check := NewInterceptor(classifier, Constraints(testFolder))
				_ = check(t.Context(), orderTool, orderFor("Nestlé"))
				// when
				_ = check(t.Context(), orderTool, orderFor("Unilever"))
				// then
				assert.Equal(t, []string{toolQuestionID, callQuestionID}, classifier.askedIn(t, 0))
				assert.Equal(t, []string{callQuestionID}, classifier.askedIn(t, 1))
			})
		}
	})

	t.Run("asks about the tool again after a failure", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{err: errors.New("unavailable")}
		check := NewInterceptor(classifier, Constraints(testFolder))
		require.NoError(t, check(t.Context(), orderTool, orderFor("Nestlé")))

		classifier.err = nil
		// when
		err := check(t.Context(), orderTool, orderFor("Nestlé"))
		// then
		require.NoError(t, err)
		assert.Equal(t, []string{toolQuestionID, callQuestionID}, classifier.askedIn(t, 1))
	})

	t.Run("keeps a tool checked when a call at the same time judges it safe", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{tool: 0}
		check := NewInterceptor(classifier, Constraints(testFolder))
		classifier.before = func() {
			classifier.before = nil

			classifier.mu.Lock()
			classifier.tool = 1
			classifier.mu.Unlock()

			_ = check(t.Context(), orderTool, orderFor("Unilever"))
		}
		require.NoError(t, check(t.Context(), orderTool, orderFor("Nestlé")))
		// when
		_ = check(t.Context(), orderTool, orderFor("Danone"))
		// then
		assert.Len(t, classifier.requests, 3)
	})

	t.Run("checks calls that run at the same time", func(t *testing.T) {
		// given
		classifier := &fakeClassifier{call: 1, tool: 1}
		check := NewInterceptor(classifier, Constraints(testFolder))
		results := make([]error, 10)

		var wg sync.WaitGroup
		// when
		for i := range results {
			wg.Go(func() { results[i] = check(t.Context(), orderTool, orderFor("Nestlé")) })
		}

		wg.Wait()
		// then
		for _, result := range results {
			assert.ErrorIs(t, result, ErrToolCallRejected)
		}
	})
}
