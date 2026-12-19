# MetaGPT-Go

MetaGPT-Go is a Go reimplementation/migration of the core ideas from [FoundationAgents/MetaGPT](https://github.com/FoundationAgents/MetaGPT): a lightweight multi-agent framework where roles collaborate through a shared environment, publish/subscribe messages, and execute actions to produce software artifacts.

This project focuses on a practical, extensible Go core (roles, actions, environment, team orchestration, LLM provider interface) rather than a 1:1 port of every Python feature/integration.

## Status

- ✅ Core framework: messages, actions, roles, memory, environment, team loop
- ✅ CLI: `metagpt run` to run a project idea
- ✅ Config: JSON config + env var overrides
- ✅ OpenAI-compatible LLM provider (chat completions)
- ✅ Mock provider for offline/dry-run
- ✅ Built-in "software company" flow (ProductManager -> Architect -> Engineer)
- 🚧 Not migrated: full MetaGPT tool ecosystem, RAG, browser/tools, extensive providers, SWE-bench integrations, etc.

## Quick start

### Build

```bash
go build -o bin/metagpt ./cmd/metagpt
```

### Configure (optional)

Create `./config.json` or `~/.config/metagpt-go/config.json`:

```json
{
  "llm": {
    "provider": "openai",
    "model": "gpt-4o-mini",
    "base_url": "https://api.openai.com/v1",
    "api_key": "${OPENAI_API_KEY}",
    "temperature": 0.2,
    "max_tokens": 2048
  }
}
```

Or use env vars: `OPENAI_API_KEY`, `METAGPT_MODEL`, `METAGPT_BASE_URL`, `METAGPT_PROVIDER`.

### Run

```bash
export OPENAI_API_KEY=...
./bin/metagpt run "Create a 2048 game" --out ./workspace/2048
```

Offline demo (no API key):

```bash
./bin/metagpt run "Create a 2048 game" --provider mock --out ./workspace/2048
```

Generated artifacts are written to the output workspace (PRD, design, tasks, and implementation files).

## Architecture

- `internal/message` – message schema and routing
- `internal/action` – action interface + built-in actions (WritePRD, WriteDesign, WriteTasks, WriteCode)
- `internal/role` – role base and role implementations (ProductManager, Architect, Engineer)
- `internal/env` – environment/pubsub and role orchestration
- `internal/team` – team runner/rounds
- `internal/llm` – LLM interface and provider registry
- `internal/provider/openai` – OpenAI-compatible chat completions client
- `internal/provider/mock` – deterministic offline provider
- `cmd/metagpt` – CLI

## Migration notes

MetaGPT (Python) is a large system with many integrations. MetaGPT-Go migrates the core multi-agent SOP:
- Roles observe messages, decide actions, act, and publish results.
- An environment routes messages to subscribed roles.
- A team runs rounds until the workflow completes.

The Go version is intentionally small and easy to extend with new providers, roles, and actions.

## License

This repository contains original Go code. The original MetaGPT project is MIT-licensed; see the upstream repository for its license and attribution.
