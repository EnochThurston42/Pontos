# Pontos

**A local-first, brain-inspired AI agent for Termux and Android, written in Go.**

Pontos is an experiment in building an agent that improves its internal models and procedures through experience instead of growing by accumulating integrations. Its center is a durable, inspectable memory and learning system. Tools are capabilities at the edge—not the architecture.

> **Status:** early prototype. The first model-backed agent loop can retrieve local memories, call enabled capabilities, and continue reasoning within a bounded context. Interactive sessions, streaming, richer memory consolidation, and self-improvement remain in development.

## Principles

- Local-first and useful offline; no hosted memory service required.
- Evidence and inference remain distinct. Every retained claim has provenance and epistemic type.
- Memories are temporal and revisable; corrections supersede rather than erase history.
- Episodic, semantic, procedural, working, and prospective memory cooperate.
- Retrieval is associative: entities and typed relationships connect otherwise distant experiences.
- Consolidation extracts patterns, contradictions, and useful procedures from episodes.
- Learning is evaluated, versioned, inspectable, and reversible—not silent self-modification.
- Capabilities are small, explicit, permissioned, and added only when existing ones cannot solve the task.
- Android is a first-class deployment target: bounded work, cancellation, no always-on daemon assumption, no CGO requirement in the core.

## Setup

### Termux

If you have not cloned Pontos yet, run:

```sh
pkg install -y git
git clone https://github.com/EnochThurston42/Pontos.git
cd Pontos
bash setup.sh
```

If the repository is already on your device, the only setup command is:

```sh
cd ~/Pontos && bash setup.sh
```

That's it. The script checks for Go (and installs it through Termux if needed), resolves dependencies and generates missing checksums, runs the tests, builds Pontos, and installs the `pontos` command into Termux's executable directory.

Start Pontos with:

```sh
pontos
```

See available commands with `pontos --help`.

### Desktop

Install Go 1.23 or newer, clone the repository, and run `bash setup.sh`. The executable is installed to `$HOME/.local/bin`.

The setup script is the recommended path on every platform. Manual Go commands are only needed when developing Pontos itself.

Data defaults to `$HOME/.pontos/pontos.db`; set `PONTOS_HOME` to change the data directory.

## First inference path

The initial `pontos ask` command uses an OpenAI-compatible Chat Completions endpoint, retrieves relevant local memories, assembles a bounded context, and runs a bounded model/tool cycle for the task. Configure `PONTOS_BASE_URL`, `PONTOS_API_PATH`, `PONTOS_MODEL`, and `PONTOS_API_KEY`. `PONTOS_EXTRA_HEADERS` accepts a JSON object for provider-specific headers; `PONTOS_TOKEN_FIELD` selects `max_tokens` or `max_completion_tokens`, and `PONTOS_TIMEOUT_SECONDS` sets the request timeout. For local endpoints, the API key may be omitted. Unknown context limits default conservatively to 32K; set `PONTOS_CONTEXT_LIMIT` only when you know the deployment limit. The working budget starts at 32K and adapts from reported token usage. Per-model context limits can be saved with `pontos model set-limits --provider openai-compatible --model MODEL --input TOKENS --output TOKENS`; Pontos loads that model's profile automatically. `pontos model show --provider openai-compatible --model MODEL` displays the saved limits and working budget. `PONTOS_WORKING_BUDGET` and `PONTOS_MAX_WORKING_BUDGET` can override the defaults.

The agent supports bounded multi-step tool calls. Its first built-in capability is read-only `memory_recall`; capability permissions are checked before execution. It is not yet a persistent interactive chat session or a general-purpose autonomous planner.

## Current direction

1. Durable memory with provenance, temporal validity, entities, and relationships.
2. Retrieval that combines lexical relevance, recency, confidence, and graph context.
3. A model-independent agent loop and provider adapters.
4. Evidence-grounded extraction and consolidation.
5. Skill learning from repeated outcomes, with evaluation and rollback.
6. A minimal explicit capability runtime with per-capability permissions.

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [docs/MEMORY.md](docs/MEMORY.md), [docs/COGNITION.md](docs/COGNITION.md), [docs/SELF_IMPROVEMENT.md](docs/SELF_IMPROVEMENT.md), [docs/PROVIDERS.md](docs/PROVIDERS.md), and [docs/SETTINGS.md](docs/SETTINGS.md).

## Name

Pontos (Πόντος) is the primordial personification of the sea in Greek mythology: an apt name for an agent navigating a vast, connected body of knowledge.
