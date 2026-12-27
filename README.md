# warren

**The AI financial analyst that shows its work.**

[![CI](https://github.com/jjmrocha/warren/actions/workflows/ci.yml/badge.svg)](https://github.com/jjmrocha/warren/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/go-1.27.5%2B-00ADD8)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

warren runs in your terminal. Name a company and it reads the annual report with its footnotes,
the results calls, the ownership disclosures and the reviews, then writes a report in which every
figure names the document it came from. Ask what the business is worth and it values the whole
company from the cash an owner could take out of it, with every input on show.

It never tells you to buy or sell, because that decision is yours. The name comes from
[Warren Buffett](https://en.wikipedia.org/wiki/Warren_Buffett).

[See an example](#what-you-get) · [Get started](#getting-started) · [Use it](#using-warren) · [Configure it](#configure) · [Fix a problem](#troubleshooting)

## What you get

These examples use Johnson & Johnson and come from
[investing-skills](https://github.com/jjmrocha/investing-skills), the research and valuation
methods that warren follows.

The first is from a
[sample research report](https://github.com/jjmrocha/investing-skills/blob/main/company-research/examples/sample.md),
on why the reserve for talc lawsuits fell by about $8 billion:

> After the March 2025 dismissal, the Q4 2025 reserve is approximately **$3.4B**, roughly a third
> of it current — and the 10-K states it now comprises previously executed settlements, litigation
> defence and other costs. The reserve fell by ~$8B not because exposure fell but because it
> stopped representing a comprehensive resolution.
>
> *Source: FY2025 10-K, Legal Proceedings*

The second is part of what the valuation script prints for the
[example inputs](https://github.com/jjmrocha/investing-skills/blob/main/buffett-valuation/examples/jnj-2026.json),
in millions of dollars:

```
Johnson & Johnson   as of 2026-09-01

Enterprise value       681,818   (mkt cap 653,540 + debt 49,036 - cash 20,758)

Growth candidates: owner earnings 0.25%, revenue 4.58%, caps 15%/10%
  applied: years 1-5 0.25%   years 6-10 0.25%
Discount rate: max(10%, 4.77% + 4% [formidable]) = 10.00%  <- floor binds
Terminal multiple: 13x  [formidable]

  1. INTRINSIC VALUE      213,598
  2. IV x 70%             149,519
```

If you think 0.25% growth is too low for this company, you can see exactly which line to argue with.

## What you can ask it

```
What am I missing about Rolls-Royce?
Due diligence on Greggs before I present it
Is Nestlé cheap right now?
Run a DCF on ASML
What was Ferrari's FY2025 revenue?
What does a 20-F cover that a 10-K doesn't?
```

| You want... | warren... | You get |
|---|---|---|
| **To understand a company** | runs *company-research* | A full research report |
| **To know what a business is worth**, or whether it has a moat or a management you can trust | runs *buffett-valuation*, doing the research first if it hasn't already | Four results, each with its reasoning |
| **One figure or one fact** | looks it up | The figure, with its document and period |
| **A term or a mechanism explained** | answers | The explanation |

To start either job directly, type `/company-research <company>` or `/buffett-valuation <company>`.

### Research

Every report covers the same ground, whether or not you already know the company. For a company
you know well, the sections that surprise you are the ones you were missing.

warren looks for all of these every time:

- the latest annual report, footnotes included (10-K, 20-F, or the local equivalent)
- the latest interim report
- the last two results calls, prepared remarks and Q&A
- ownership disclosures
- a year of material events and news
- employee reviews (Glassdoor and similar)
- customer and product reviews

The footnotes matter most. Investor relations writes the narrative sections, but lawyers and
accountants write the footnotes. That is where you find that three distributors are half of
revenue, or that an accounting change makes this year incomparable with last.

The report goes from a factual summary through products, customers, ownership, history, strategy
and risks to what employees and customers say. It ends with *What I could not establish*, which
lists every fact warren could not source and every document it could not reach. A long list tells
you that the company discloses little.

### Valuation

| Part | What it holds |
|---|---|
| **Header** | Enterprise value (market cap + debt − cash), its date, and where the price came from |
| **1. Intrinsic value** | One number for the whole company: ten years of discounted owner earnings plus a terminal value. Shows the bridge from reported net income, how maintenance capex was derived, the growth rates, the discount rate and the terminal multiple |
| **2. Intrinsic value × 70%** | The same number with a margin of safety applied |
| **3. Moat tier** | Inevitable, Formidable, Strong or None, with the mechanism behind it and what would break it |
| **4. Management** | Green flags met and red flags present, each tied to a disclosure |

A script does the arithmetic and enforces these rules, so a persuasive growth story cannot move them:

- Growth is capped at 15% for years 1–5 and 10% for years 6–10, whatever the company has
  done recently.
- The discount rate never falls below 10%, so cheap money cannot inflate the result.
- Stock-based compensation counts as a cost.
- Maintenance capex is derived from the filings. Total capex is not used in its place.
- The terminal value is an exit multiple set by moat tier, from 15× down to 9×.

Every business gets a number. Where an input is weak, warren says so on the line that uses it. It
puts enterprise value and intrinsic value side by side, and you make the comparison.

### Where the figures come from

warren is instructed to work the way a careful analyst does:

- It finds the company's filings first: EDGAR for a US filer, otherwise the investor relations
  site, the national regulator or the company registry. It prefers the filing to the press
  release, and the press release to the news.
- It takes no figure from the model's memory. Each one carries its document and period, such as
  "FY2025 20-F, Legal Proceedings". It gives no page numbers, because they are the easiest part to
  get wrong.
- If it cannot find a figure, it says so. It does not estimate one or borrow it from a similar
  company.
- It dates every figure by the period its source covers, and tells you how recent its newest
  document is.
- If a name or ticker fits more than one company, it asks you which one you mean.

A language model can still make mistakes, so check a figure against its source before you rely on it.

## Getting started

### 1. What you need

| What | Why |
|---|---|
| A model provider: an API key for [OpenRouter](https://openrouter.ai) or [Anthropic](https://console.anthropic.com), or your own [Ollama](https://ollama.com) or [llama.cpp](https://github.com/ggml-org/llama.cpp) server | The models warren thinks with |
| A classifier provider: OpenRouter, Ollama 0.35 or newer, or llama.cpp | The small decision model that [picks a model for each message](#which-model-answers) and [checks tool calls](#safety). Anthropic cannot do this job, so with Anthropic you need one of these as well |
| `npx`, from [Node.js](https://nodejs.org), on your `PATH` | Starts [donsetch](https://github.com/dondai44423/donsetch), which searches and reads the web. It needs no key or account. **warren will not start without it** while the [web-reader](#the-web-reader) is on |
| [`uv`](https://github.com/astral-sh/uv) on your `PATH` | Runs the valuation script and the Yahoo Finance server. **warren will not start without it** while the [financial-data agent](#the-financial-data-agent) is on |
| [Go 1.27.5 or newer](https://go.dev/dl/) | To build warren |

### 2. Install the two skills

The research and valuation methods are plain files that you can read and edit. warren loads them
from `~/.claude/skills` and refuses to start without them. Clone them once and link them in, so
that a `git pull` updates what warren uses:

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
export OPEN_ROUTER_KEY=sk-...   # used for the models, the classifier, or both
export ANTHROPIC_API_KEY=sk-... # only if your models come from Anthropic
```

Add the keys you need to your shell profile so they are there in every new terminal. warren never
stores a key. Its configuration holds only the *name* of the variable.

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

warren saves your answers to `warren.json` in that folder and opens the chat. Now ask it something,
for example `What am I missing about Rolls-Royce?`

## Using warren

Give each piece of work its own folder: one per company, per portfolio or per question.
Each folder keeps its own configuration, its own write-ups and its own saved sessions, and
warren's file tools can only reach the folder you started it in. The first run in a new folder asks
the same six questions.

Answers arrive in the chat. warren writes a file only when you ask for one, or when a skill needs a
working file for its script. Files are Markdown, named for the company and their contents, and saved
in the folder you started warren in.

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

### Your own skills

List more skills from `~/.claude/skills` under `skills` in `warren.json`, for example
`"skills": ["removing-ai-tells"]`. warren uses one whenever its description fits your request
better than research or valuation. `/skills` shows what is loaded.

## How it works

warren plans the work and writes the answer. Two helper agents do the reading, so long filings and
data tables stay out of the main conversation.

```mermaid
flowchart LR
    You -->|message| C[Classifier]
    C -->|picks a model| W[warren]
    S[Research and valuation skills] --> W
    W -->|reading tasks| R[web-reader]
    W -->|ticker requests| F[financial-data agent]
    R --> Web[Filings, calls, news, reviews]
    F --> Y[Yahoo Finance]
```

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

### The web-reader

warren does not read the web itself. It hands each piece of reading to a helper agent, the
web-reader: which company, which documents and periods, and what to bring back. The
web-reader searches, reads the filings and pages, and returns only what was asked for, with
every figure copied as printed and given its document, period and URL. The pages it read
never enter warren's conversation. warren can give it several tasks at the same time, and the
status line shows how many helper agents are running.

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

## Safety

The entries under `mcps` are commands that warren runs. Before you run warren in a folder
whose `warren.json` came from someone else (a shared drive, a repository, a colleague),
read that file the way you would read a script. Only the servers listed in `mcps-on` start on
their own, and the file warren writes for you lists none.

warren itself cannot change that file. Its file tools can read `warren.json` and `sessions/`,
but they refuse to write, edit or delete either. A web page that tries to talk the model into
changing what warren runs cannot use those tools to do it.

The classifier also checks tool calls against these rules before they run:

- Files change only in the folder you started warren in.
- Nothing remote changes: no orders or trades, payments, messages, posts or uploads.
- Secrets, such as keys, passwords and `.env` files, are not read or sent anywhere.
- The helper agents open only public web addresses, never a file or an address on your computer or
  your local network.

warren refuses a call that the classifier judges at least 80% likely to break a rule. A refused
helper agent carries on with the rest of its task and says in its answer what was refused.

The check has limits:

- **If the classifier fails or takes more than five seconds, the call runs without a check.** Do
  not use this check as your only protection, and add only data servers that you trust.
- The check does not see what a call returns, so a web page can still hold misleading text.
- warren refuses a call without asking the classifier when the call is over 64,000 bytes.
- warren's own file tools are not sent to the classifier, because they cannot leave the folder.
- The other tool calls, with their arguments, are sent to the classifier's provider. That includes
  the searches, page addresses and tickers of the helper agents. When the
  classifier finds that no call to a tool can break a rule, warren stops checking that tool until
  you restart.

Your key is never written to `warren.json`, so the file is safe to keep alongside the
research it belongs to.

## Troubleshooting

### warren does not start

| Message | Cause | Fix |
|---|---|---|
| `subagents: web-reader: web tools: error starting mcp donsetch: exec: "npx": executable file not found in $PATH` | The web-reader cannot start its web tools | Install [Node.js](https://nodejs.org), which brings `npx`, or set `subagents.web-reader.enabled` to `false` |
| `subagents: financial-data: finance tools: error starting mcp yfinance: exec: "uvx": executable file not found in $PATH` | The financial-data agent cannot start its Yahoo Finance server | Install [`uv`](https://github.com/astral-sh/uv), which brings `uvx`, or set `subagents.financial-data.enabled` to `false` |
| `skill folder not found: …` | A skill is missing from `~/.claude/skills` | Install it (step 2 above). Every missing skill is listed at once |
| `api key variable is not set` | `api-key-env` names a variable with no value | `export` it, or point `api-key-env` at the one you use |
| `no answer to read` | Setup ran with nothing to read, for example through a pipe, a redirect, or Ctrl-D at a question | Run warren in a terminal and answer the questions. Nothing was written; the next run asks again |
| `llamacpp: sending request: … connection refused` | No llama.cpp server answers at `llm.base-url`. warren does not start one | Start your server, or correct `llm.base-url` |
| `model: … model not found` | The provider does not have one of the three models | Correct the name in `llm.models` |
| `config not found: warren.json` | The file was removed between setup and startup | Run warren again; it asks the six questions |

### An error names a setting in `warren.json`

<details>
<summary>Show the messages about a wrong or missing value</summary>

| Message | Cause | Fix |
|---|---|---|
| `provider is not openrouter, ollama, anthropic or llamacpp` | Unknown `llm.provider` | Use one of the four |
| `json: unknown field "effort"` | The file comes from an older warren, with `effort` in `llm` or in a `subagents` entry | Delete `effort` in every place |
| `classifier provider is not openrouter, ollama or llamacpp` or `classifier: model is not set` | `warren.json` has no `classifier` section, or it is incomplete | Add the section from [Configure](#configure) |
| `llm.models.…: model is not set` | One of the three models is missing | Name it in `llm.models` |
| `json: unknown field "model"` | The file comes from an older warren | In `llm`, delete `model` and write `models` as in [Configure](#configure). In `subagents`, delete `model` |
| `skill name is not a bare name` | A name in `skills` uses something other than letters, digits, `_` and `-` | Use the skill's folder name in `~/.claude/skills` |
| `mcps-on names a server that is not registered` | A name in `mcps-on` has no entry in `mcps` | Add the server, or remove the name |
| `mcp name is not a bare name` | An `mcps` name uses something other than letters, digits, `_` and `-` | Rename the server |
| `mcp command is not set` | An `mcps` entry has no `command` | Add the command that starts the server, or remove the entry |
| `json: unknown field …` | A misspelled key in `warren.json` | Fix the spelling |

</details>

### Something goes wrong in a session

| Message | Cause | Fix |
|---|---|---|
| `rejected by warren: the call breaks the session rules` | The classifier judged that a tool call breaks one of the rules in [Safety](#safety) | Read what warren wanted to do. If the refusal is wrong, do that step yourself or ask in another way |
| `rejected by warren: the call is too big` | A tool call is over 64,000 bytes, so the classifier cannot check it | Ask warren to split the step into smaller ones |
| No message, but every reply uses the standard model with `medium` effort | The classifier may be failing. warren then uses that model, and runs tool calls without a check | Check the `classifier` settings and its key in `warren.json`, and that its provider is available |
| `resume: session not found` | No `sessions/<id>.json` in this folder | Start warren in the folder the session was exported from |
| `resume: invalid session id` | The id is not one `/export` printed | Copy the id exactly as `/export` showed it |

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
