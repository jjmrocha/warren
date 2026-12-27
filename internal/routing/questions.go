package routing

import (
	"github.com/jjmrocha/ai-toolkit/decision"
	"github.com/jjmrocha/ai-toolkit/llm"
)

const higherLevel = `
When two levels fit, pick the higher one.
`

const continuedWork = `
The state holds the agent's last reply in <last-reply>, when there is one,
and then the new message in <message>. When the message continues the work
in the last reply, such as "yes" or "go ahead", judge that work.
`

const taskState = `
The state holds the task in <message>. The agent finds and copies figures and
text for an analyst, and judges nothing. The purpose the task names is not its
work: fetching the figures for a valuation is fetching, not valuing.
`

type questionSet struct {
	level   decision.Choice
	efforts decision.Choice
}

var messageQuestions = questionSet{
	level: decision.Choice{
		Instructions: `Pick the model level for the user's new message to a financial analyst agent.
Judge the work the message asks for, not its length.
` + continuedWork + higherLevel,
		Options: map[string]string{
			simpleLevel:   "One fact or one explanation — a figure from a filing, a term or a mechanism explained, a follow-up on something already found.",
			standardLevel: "Everyday analysis — a research report on a company, a comparison of companies or periods, one topic followed across several documents.",
			complexLevel:  "Work where a wrong judgement is expensive — a valuation, accounts that may not be reliable, how durable a business is, sources that conflict.",
		},
	},
	efforts: decision.Choice{
		Instructions: `Pick how much the agent should reason before it acts on the user's new
message. Judge how hard the thinking is, not how much text it produces.
` + continuedWork,
		Options: map[string]string{
			string(llm.EffortOff):    "Nothing to work out — the message already states the exact action",
			string(llm.EffortLow):    "One or two things to check — one figure, a direct question",
			string(llm.EffortMedium): "Several sources or steps to weigh — a company researched, periods or companies compared",
			string(llm.EffortMax):    "Hard reasoning — a valuation, sources that conflict, a judgement about management or the accounts",
		},
	},
}

var taskQuestions = questionSet{
	level: decision.Choice{
		Instructions: `Pick the model level for a task given to an agent that reads documents and
market data. Judge the reading the task asks for, not its length.
` + taskState + higherLevel,
		Options: map[string]string{
			simpleLevel:   "One thing to find — a figure, a quote, a page, or one table to fetch.",
			standardLevel: "Several documents or periods to read, or what a section says about a question to summarize.",
			complexLevel:  "Text where a detail is easy to get wrong — footnotes, accounting changes, legal cases, sources that conflict.",
		},
	},
	efforts: decision.Choice{
		Instructions: `Pick how much the agent should reason before it acts on the task. Judge how
hard the reading is, not how much text it returns.
` + taskState,
		Options: map[string]string{
			string(llm.EffortOff):    "Nothing to work out — the task names the exact page or table to fetch",
			string(llm.EffortLow):    "One or two things to find",
			string(llm.EffortMedium): "Several documents, periods or sources to go through",
			string(llm.EffortMax):    "Conflicting sources, or dense text where the meaning is hard to settle",
		},
	},
}

func (q questionSet) forLevels(fitting []level) map[string]decision.Question {
	questions := map[string]decision.Question{effortID: q.efforts}
	if len(fitting) < 2 {
		return questions
	}

	options := make(map[string]string, len(fitting))
	for _, l := range fitting {
		options[l.id] = q.level.Options[l.id]
	}

	questions[levelID] = decision.Choice{Instructions: q.level.Instructions, Options: options}

	return questions
}
