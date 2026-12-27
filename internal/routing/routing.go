package routing

import (
	"context"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
)

const (
	levelID    = "level"
	effortID   = "effort"
	askTimeout = 5 * time.Second
)

type Classifier interface {
	Ask(ctx context.Context, req decision.Request) (*decision.Response, error)
}

func Interceptor(classifier Classifier, levels Levels) agent.Interceptor {
	return func(ctx context.Context, history []llm.Message, userInput string) agent.Interception {
		tokens := conversationTokens(history) + estimatedTokens(userInput)
		fitting := fittingLevels(levels.levels, tokens)

		state, fits := buildState(history, userInput)
		if !fits {
			return interceptionFor(nil, fitting)
		}

		return interceptionFor(ask(ctx, classifier, state, questionsFor(fitting)), fitting)
	}
}

func questionsFor(fitting []level) map[string]decision.Question {
	questions := map[string]decision.Question{effortID: effortQuestion()}
	if len(fitting) > 1 {
		questions[levelID] = levelQuestion(fitting)
	}

	return questions
}

func ask(ctx context.Context, classifier Classifier, state string, questions map[string]decision.Question) map[string]decision.Answer {
	askCtx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()

	resp, err := classifier.Ask(askCtx, decision.Request{State: state, Questions: questions})
	if err != nil {
		return nil
	}

	return resp.Answers
}

func interceptionFor(answers map[string]decision.Answer, fitting []level) agent.Interception {
	chosen := pickLevel(selected(answers, levelID), fitting)

	return agent.Interception{
		Model:  chosen.model,
		Effort: effortOf(selected(answers, effortID), chosen),
	}
}

func selected(answers map[string]decision.Answer, id string) string {
	answer, answered := answers[id].(decision.ChoiceAnswer)
	if !answered {
		return ""
	}

	return answer.Selected
}
