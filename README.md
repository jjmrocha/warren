# warren

**The AI Financial Analyst**

[![CI](https://github.com/jjmrocha/warren/actions/workflows/ci.yml/badge.svg)](https://github.com/jjmrocha/warren/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/go-1.27.5%2B-00ADD8)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

warren is a financial analyst that runs in your terminal. Name a company and it reads the
filings, the results calls, the ownership disclosures and the reviews, then hands you the
evidence: what the business does, how it makes money, who owns it, what could hurt it. Ask
what the business is worth and it values it the way an owner would, and shows every number
it used.

It never tells you to buy or sell. You get the evidence and the arithmetic; the view is
yours.

Named after [Warren Buffett](https://en.wikipedia.org/wiki/Warren_Buffett).

## What you can ask it

```
What am I missing about Rolls-Royce?
Due diligence on Greggs before I present it
Is Nestlé cheap right now?
Run a DCF on ASML
What was Ferrari's FY2025 revenue?
What does a 20-F cover that a 10-K doesn't?
```

warren works out which of four kinds of request you made and answers in the matching way.

| You want... | warren... | You get |
|---|---|---|
| **To understand a company**: what it does, how it earns, what you're missing, due diligence | runs *company-research* | A full research report |
| **To know what a business is worth**: value it, is it cheap, run a DCF, does it have a moat, can you trust management | runs *buffett-valuation*, doing the research first if it hasn't already | Four numbers, each with its reasoning |
| **One figure or one fact** | looks it up | The figure, with the document and period it came from |
| **A term or a mechanism explained** | answers | The explanation |

You can also start either job directly with `/company-research <company>` or
`/buffett-valuation <company>`.

## Research: the whole picture, sourced

Ask warren to research a company and it produces one complete report, whether or not you
already know the company. Every report covers the same ground on purpose, so for a company
you know well, the sections that surprise you are the ones you were missing.

**What it reads, every time:**

- the latest annual report, footnotes included (10-K, 20-F, or the local equivalent)
- the latest interim report
- the last two results calls, prepared remarks and Q&A
- ownership disclosures
- a year of material events and news
- employee reviews (Glassdoor and similar)
- customer and product reviews

The footnotes matter most. The narrative sections are written by investor relations; the
footnotes are written by lawyers and accountants. That is where you find that three
distributors are half of revenue, that a litigation reserve moved and why, or that an
accounting change makes this year incomparable with last.

**What the report covers:** a factual TL;DR, then what the company does, products and
services, customers and their concentration, geography, history, ownership, recent
developments, how revenue is actually earned, evidence bearing on durability, strategy versus
where the capital actually went, risks, and what employees and customers say.

The report ends with *What I could not establish*. A line warren could not source never
appears in the body, as a blank or as an estimate. It moves to this closing list, along with
every source warren could not reach. A long list is itself a finding: that company discloses
little.

## Valuation: four numbers you can check

Ask what a business is worth and warren returns exactly this:

| Part | What it holds |
|---|---|
| **Header** | Enterprise value (market cap + debt − cash), its as-of date, and where the price came from |
| **1. Intrinsic value** | One number for the whole company, from ten years of discounted owner earnings plus a terminal value. Shows the bridge from reported net income, how maintenance capex was derived, the growth rates and their source, the discount rate, and the terminal multiple |
| **2. Intrinsic value × 70%** | The same number with a margin of safety applied |
| **3. Moat tier** | Inevitable, Formidable, Strong or None. Names the mechanism behind it and what would break it |
| **4. Management** | Green flags met and red flags present, each tied to a disclosure |

You compare enterprise value with intrinsic value yourself. warren puts the two numbers side
by side and stops.

**The rules are conservative, and they are fixed:**

- Growth is capped at 15% for years 1–5 and 10% for years 6–10, whatever the company has
  done recently.
- The discount rate never falls below 10%, so cheap money cannot inflate the result.
- Stock-based compensation counts as a cost, not as a non-cash charge to add back.
- Maintenance capex is derived from the filings rather than assumed equal to total capex.
- The terminal value is an exit multiple set by moat tier, from 15× down to 9×.

The arithmetic runs in a script that ships with the skill, not in the model's head, so these
rules cannot be argued away by a persuasive growth story. Every business gets a number: where
an input is weak, warren says so on the line that uses it, rather than refusing or giving you
a range.

## How warren works

- It finds the company's filing home first: EDGAR for a US filer, otherwise the investor
  relations site, the national regulator or the company registry. It prefers the filing to
  the press release, and the press release to the news.
- No figure comes from the model's memory. Each one carries its document and period, such
  as "FY2025 20-F, Legal Proceedings", but no page number, because page numbers are the
  easiest part to get wrong.
- It reads today's date from the clock, dates every figure by the period its source covers,
  and tells you how recent its newest document is.
- A figure it could not find is named as missing. It is never estimated or borrowed from a
  similar company.
- A name or ticker that fits more than one company gets a question back instead of a guess.
- Every answer says which sources it reached and which it could not.

Answers arrive in the chat. warren writes a file only when you ask for one, or when a skill
needs a working file for its script. Files are Markdown, named for the company and their
contents, and saved in the folder you started warren in.

## Getting started

### 1. What you need

| What | Why |
|---|---|
| An API key for [OpenRouter](https://openrouter.ai) or [Anthropic](https://console.anthropic.com), or your own [Ollama](https://ollama.com) or [llama.cpp](https://github.com/ggml-org/llama.cpp) server | The model warren thinks with |
| `npx`, from [Node.js](https://nodejs.org), on your `PATH` | Starts [donsetch](https://github.com/dondai44423/donsetch), the web-reader's search, page reading and crawling. No key or account needed. **warren will not start without it** while the web-reader is on |
| [`uv`](https://github.com/astral-sh/uv) on your `PATH` | Runs the valuation script, and the financial-data agent's Yahoo Finance server. **warren will not start without it** while the financial-data agent is on |
| [Go 1.27.5 or newer](https://go.dev/dl/) | To build warren |

### 2. Install the two skills

warren's research and valuation methods live in
[investing-skills](https://github.com/jjmrocha/investing-skills), as plain files you can read
and edit. warren loads them from `~/.claude/skills` and refuses to start without them. Clone
them once and link them in, so that a `git pull` updates what warren uses:

```bash
git clone https://github.com/jjmrocha/investing-skills.git ~/SOURCES/investing-skills
mkdir -p ~/.claude/skills
ln -sfn ~/SOURCES/investing-skills/buffett-valuation ~/.claude/skills/
ln -sfn ~/SOURCES/investing-skills/company-research  ~/.claude/skills/
```

### 3. Build warren

```bash
git clone https://github.com/jjmrocha/warren.git && cd warren
make build                      # writes ./bin/warren
```

Copy `./bin/warren` to a folder on your `PATH`. You run warren from your research folders,
not from its source checkout.

### 4. Export your key

```bash
export OPEN_ROUTER_KEY=sk-...   # or ANTHROPIC_API_KEY for Anthropic
```

Add it to your shell profile so it is there in every new terminal. warren never stores the
key. Its configuration holds only the *name* of the variable.

### 5. First run

Make a folder for the work and start warren in it:

```bash
mkdir ~/research/acme && cd ~/research/acme
warren
```

The first time, warren asks six questions:

```
warren — The AI Financial Analyst.

First run in this folder: six questions, saved to

  /Users/you/research/acme/warren.json

which you can edit later. warren also loads buffett-valuation and company-research from

  /Users/you/.claude/skills

and will not start without them — github.com/jjmrocha/investing-skills

Provider [anthropic, llamacpp, ollama, openrouter]: openrouter
Simple model: deepseek/deepseek-v4-flash
Standard model: z-ai/glm-5.3-flash
Complex model: deepseek/deepseek-v4-pro
Classifier provider [llamacpp, ollama, openrouter]: openrouter
Classifier model: typesafe/jev-1.13
```

Name three models, from the least expensive to the most capable. You can give the same model
more than once. The classifier is a small decision model that
[picks one of them for each message](#which-model-answers).

It saves your answers to `warren.json` in that folder and opens the chat. Any other folder
asks the same six questions once and keeps its own answers.

## Using warren

Give each piece of work its own folder: one per company, per portfolio or per question.
Each folder keeps its own configuration, its own write-ups and its own saved sessions, and
warren's file tools can only reach the folder you started it in.

### Commands

| Command | What it does |
|---|---|
| `/company-research [request]` | Research a company before forming a view |
| `/buffett-valuation [request]` | Value a business as a whole |
| `/mcp [on\|off] [name]` | Show the data servers, or start and stop one |
| `/skills` | List the skills warren loaded |
| `/export` | Save the conversation so you can resume it later |
| `/compact` | Shrink the conversation now, so a long session keeps going |
| `/clear` | Start a fresh conversation |
| `/help` | List the commands |
| `/exit` | Quit |

After `/clear` or `/compact`, warren loads its skill again before it continues.

### The status line

The line below the input shows where you are and how full the conversation is, for example:

```
nestle · ctx: 12% · sub-agents: 2 (90.12K tokens)
```

| Part | What it means |
|---|---|
| `nestle` | The folder you started warren in |
| `ctx: 12%` | How much of the context window the conversation fills, measured against the largest window of your three models |
| `sub-agents: 2 (90.12K tokens)` | The helper agents running now, and their tokens. Absent when both are turned off |

### Which model answers

Before each message, the classifier picks a model and how much that model reasons. It answers
fixed questions with a probability and writes no text.

| Model | Used for |
|---|---|
| `simple` | One figure, a term explained, or a follow-up on something already found |
| `standard` | Everyday analysis: a company research report, or a comparison of companies or periods |
| `complex` | Work where a wrong judgement is expensive: a valuation, doubtful accounts, or sources that conflict |

The line below each reply starts with the model and the effort that wrote it, for example
`z-ai/glm-5.3-flash · medium`. The effort is `off`, `low`, `medium` or `max`. If the model does
not accept the chosen effort, warren uses the next higher one, or the highest that it accepts.

- warren uses the standard model with medium effort if the classifier fails, takes more than
  five seconds, or the message is over 64,000 bytes.
- warren skips a model when the conversation would fill more than 60% of its context window. It
  never skips the model with the largest window.
- A change of model loses the provider's prompt cache for that message, so it costs more.
- Your message, the end of the last reply and each helper agent task are sent to the classifier's
  provider.

### Saving and resuming a session

`/export` saves the conversation to `sessions/<id>.json` in the current folder and prints
the id. Exporting again overwrites the same file. `/clear` starts a new session, so its next
export goes to a new file. Only you can read the files, but they hold the whole conversation,
so keep that in mind before you share the folder.

To pick a session up again, start warren in the same folder with its id:

```sh
warren -resume <id>
```

The conversation is replayed on screen and the model continues from it.

### Saving what the helper agents did

warren shows only the final answer of each helper agent. To keep every step, start warren with
`-debug`, alone or together with `-resume`:

```sh
warren -debug
```

Each run of a helper agent is saved to its own file in `sessions/debug/`, also when the run
fails. The name holds the session id, a number and the agent, for example
`<id>-003-web-reader.json`. The number shows the order in which the runs finished. The file
holds the task, every search and page, the answer and any error.

Only you can read the files, and warren never deletes them. They hold the text of the web
pages that were read, and warren's own file search can find that text.

### The web-reader

warren does not read the web itself. It hands each piece of reading to a helper agent, the
web-reader: which company, which documents and periods, and what to bring back. The
web-reader searches, reads the filings and pages, and returns only what was asked for, with
every figure copied as printed and given its document, period and URL. The pages it read
never enter warren's conversation, so long research sessions stay focused. warren can
give it several tasks at the same time, and the status line shows how many helper agents are
running.

The classifier picks a model and an effort for each task, from the same three models as
[your messages](#which-model-answers). It looks only at the reading that the task asks for:

| Model | Used for |
|---|---|
| `simple` | One figure, quote or page to find, or one table to fetch |
| `standard` | Several documents or periods to read, or a section to summarize |
| `complex` | Text where a detail is easy to get wrong: footnotes, accounting changes, legal cases, or sources that conflict |

Set `subagents.web-reader.enabled` to `false` and warren has no web access at all: it works only
from the documents in the folder, the financial-data agent and any data server you start, and
asks you to save a document it needs but does not have.

### The financial-data agent

A second helper agent, the financial-data agent, reads market and accounting data from Yahoo
Finance: quotes, price history, financial statements, analyst estimates and holders. warren
asks it for the figures it needs by ticker, and gets each one back with its period and
currency, without Yahoo's long tables entering the conversation. warren treats these figures
as secondary: when one disagrees with the company's filing, the filing wins and you are told
both.

It runs [yfmcp](https://pypi.org/project/yfmcp/) 0.14.1 through `uv`. The first start on a
machine downloads Python 3.12 and yfmcp, which takes about half a minute; later starts take
about a second. Every ticker warren asks about is sent to Yahoo.

The classifier picks its model for each task, as for the web-reader. Set
`subagents.financial-data.enabled` to `false` and warren has no Yahoo Finance data at all. warren
works fully without it while the web-reader is on: filings, results calls and disclosures are all
on the web, and that is where the research goes anyway.

### Your own skills

List more skills from `~/.claude/skills` under `skills` in `warren.json`, for example
`"skills": ["removing-ai-tells"]`. warren uses one whenever its description fits your request
better than research or valuation. `/skills` shows what is loaded.

## Configure

Each folder's `warren.json` is the whole configuration. There is no merging and no hidden
default. Delete it and the next run asks the six questions again.

```json
{
  "llm": {
    "provider": "openrouter",
    "api-key-env": "OPEN_ROUTER_KEY",
    "models": {
      "simple": "deepseek/deepseek-v4-flash",
      "standard": "z-ai/glm-5.3-flash",
      "complex": "deepseek/deepseek-v4-pro"
    }
  },
  "classifier": {
    "provider": "openrouter",
    "api-key-env": "OPEN_ROUTER_KEY",
    "model": "typesafe/jev-1.13"
  },
  "skills": ["removing-ai-tells"],
  "mcps": {},
  "mcps-on": [],
  "subagents": {
    "web-reader": { "enabled": true },
    "financial-data": { "enabled": true }
  }
}
```

| Key | What it does |
|---|---|
| `llm.provider` | `openrouter`, `ollama`, `anthropic` or `llamacpp` |
| `llm.base-url` | Overrides the provider's endpoint. Leave it out to use the standard one. For a llama.cpp server, that is `http://localhost:9931` |
| `llm.api-key-env` | The **name** of the variable holding your key, never the key itself. Required with OpenRouter and Anthropic. With llama.cpp, set it only if your server asks for a key |
| `llm.models` | The `simple`, `standard` and `complex` models. All three are required, but they can be the same. The classifier picks one for each message and each helper agent task. At startup, warren checks that the provider has them |
| `classifier.provider` | `openrouter`, `ollama` or `llamacpp`. Ollama must be version 0.35 or newer |
| `classifier.base-url` | Overrides the provider's endpoint, as for `llm.base-url` |
| `classifier.api-key-env` | The **name** of the variable holding the key. Required with OpenRouter |
| `classifier.model` | The decision model, for example `typesafe/jev-1.13` on OpenRouter. An ordinary chat model does not work here |
| `skills` | Extra skills by name, loaded from `~/.claude/skills` |
| `mcps` | Data servers warren can start: `command` (required), `args`, `env` (variables passed through from your shell), and `timeout`. `timeout` is how many seconds one tool call can run without reporting progress. `0` or absent means 60 seconds. Names use letters, digits, `_` and `-` |
| `mcps-on` | The servers started at launch. Empty by default: the rest wait for `/mcp on <name>` |
| `subagents.web-reader.enabled` | `true` to give warren the web through the web-reader; `false` for no web access at all. Absent means `false` |
| `subagents.financial-data.enabled` | `true` to give warren Yahoo Finance data through the financial-data agent; `false` for none. Absent means `false` |

warren checks the file before it opens a session. A misspelled key is an error, not
something silently ignored, and a bad value stops warren with every faulty value listed at
once.

A `warren.json` from an older warren stops with an error, because the format changed. Compare it
with the example above: `llm` has three `models` and no `effort`, `classifier` is new, and a
`subagents` entry has only `enabled`. A file without `subagents` turns both helper agents off.
Older files can also list a `yfinance-mcp` server, which the financial-data agent replaces; you can
delete that entry. Setup never rewrites a file that is already there.

### Safety

The entries under `mcps` are commands that warren runs. Before you run warren in a folder
whose `warren.json` came from someone else (a shared drive, a repository, a colleague),
read that file the way you would read a script. Only the servers listed in `mcps-on` start on
their own, and the file warren writes for you lists none.

warren itself cannot change that file. Its file tools can read `warren.json` and `sessions/`,
but they refuse to write, edit or delete either. A web page that tries to talk the model into
changing what warren runs gets nowhere.

The classifier also checks tool calls against these rules before they run:

- Files change only in the folder you started warren in.
- Nothing remote changes: no orders or trades, payments, messages, posts or uploads.
- Secrets, such as keys, passwords and `.env` files, are not read or sent anywhere.
- The helper agents open only public web addresses, never a file or an address on your computer or
  your local network.

warren refuses a call that the classifier judges at least 80% likely to break a rule. A refused
helper agent carries on with the rest of its task and says in its answer what was refused. Four
things to know:

- **If the classifier fails or takes more than five seconds, the call runs without a check.** Do
  not use this check as your only protection, and add only data servers that you trust.
- The check looks at the call, not at what comes back. A web page can still hold misleading text.
- warren's own file tools are not sent to the classifier, because they cannot leave the folder.
- The other tool calls, with their arguments, are sent to the classifier's provider. That includes
  the searches, page addresses and tickers of the helper agents. When the
  classifier finds that no call to a tool can break a rule, warren stops checking that tool until
  you restart.

Your key is never written to `warren.json`, so the file is safe to keep alongside the
research it belongs to.

## Troubleshooting

| Message | Cause | Fix |
|---|---|---|
| `subagents: web-reader: web tools: error starting mcp donsetch: exec: "npx": executable file not found in $PATH` | The web-reader cannot start its web tools | Install [Node.js](https://nodejs.org), which brings `npx`, or set `subagents.web-reader.enabled` to `false` |
| `subagents: financial-data: finance tools: error starting mcp yfinance: exec: "uvx": executable file not found in $PATH` | The financial-data agent cannot start its Yahoo Finance server | Install [`uv`](https://github.com/astral-sh/uv), which brings `uvx`, or set `subagents.financial-data.enabled` to `false` |
| `rejected by warren: the call breaks the session rules` | The classifier judged that a tool call breaks one of the rules in [Safety](#safety) | Read what warren wanted to do. If the refusal is wrong, do that step yourself or ask in another way |
| `skill folder not found: …` | A skill is missing from `~/.claude/skills` | Install it (step 2 above). Every missing skill is listed at once |
| `api key variable is not set` | `api-key-env` names a variable with no value | `export` it, or point `api-key-env` at the one you use |
| `no answer to read` | Setup ran with nothing to read, for example through a pipe, a redirect, or Ctrl-D at a question | Run warren in a terminal and answer the questions. Nothing was written; the next run asks again |
| `provider is not openrouter, ollama, anthropic or llamacpp` | Unknown `llm.provider` | Use one of the four |
| `llamacpp: sending request: … connection refused` | No llama.cpp server answers at `llm.base-url`. warren does not start one | Start your server, or correct `llm.base-url` |
| `json: unknown field "effort"` | The file comes from an older warren, with `effort` in `llm` or in a `subagents` entry | Delete `effort` in every place |
| `classifier provider is not openrouter, ollama or llamacpp` or `classifier: model is not set` | `warren.json` has no `classifier` section, or it is incomplete | Add the section from [Configure](#configure) |
| No message, but every reply uses the standard model with `medium` effort | The classifier may be failing. warren then uses that model, and runs tool calls without a check | Check the `classifier` settings and its key in `warren.json`, and that its provider is available |
| `llm.models.…: model is not set` | One of the three models is missing | Name it in `llm.models` |
| `json: unknown field "model"` | The file comes from an older warren | In `llm`, delete `model` and write `models` as in [Configure](#configure). In `subagents`, delete `model` |
| `model: … model not found` | The provider does not have one of the three models | Correct the name in `llm.models` |
| `skill name is not a bare name` | A name in `skills` uses something other than letters, digits, `_` and `-` | Use the skill's folder name in `~/.claude/skills` |
| `mcps-on names a server that is not registered` | A name in `mcps-on` has no entry in `mcps` | Add the server, or remove the name |
| `mcp name is not a bare name` | An `mcps` name uses something other than letters, digits, `_` and `-` | Rename the server |
| `mcp command is not set` | An `mcps` entry has no `command` | Add the command that starts the server, or remove the entry |
| `json: unknown field …` | A misspelled key in `warren.json` | Fix the spelling |
| `resume: session not found` | No `sessions/<id>.json` in this folder | Start warren in the folder the session was exported from |
| `resume: invalid session id` | The id is not one `/export` printed | Copy the id exactly as `/export` showed it |
| `config not found: warren.json` | The file was removed between setup and startup | Run warren again; it asks the six questions |

A server in `mcps-on` that fails to start does *not* stop warren. The error is printed
before the chat opens, `/mcp` shows the server as `off`, and `/mcp on <name>` tries again.

## Development

warren is small: the prompt, the configuration and the wiring. The agent loop, model clients
and tools come from [ai-toolkit](https://github.com/jjmrocha/ai-toolkit); the chat, terminal
UI and slash commands from [ai-chat](https://github.com/jjmrocha/ai-chat).

`make` lists the targets. `make test` runs the tests with the race detector and `make lint`
runs golangci-lint (v2.14.0 or newer). CI runs both, plus `govulncheck` and a gitleaks
secret scan, on every push
([`.github/workflows/ci.yml`](.github/workflows/ci.yml)).

## License

[MIT](LICENSE) © 2026 Joaquim Rocha
