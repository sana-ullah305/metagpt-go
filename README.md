# MetaGPT-Go

MetaGPT-Go is a complete Go migration/reimplementation of [FoundationAgents/MetaGPT](https://github.com/FoundationAgents/MetaGPT) — a multi-agent framework where roles collaborate through a shared environment, publish/subscribe messages, and execute actions to produce software artifacts.

Every Python file in the upstream `metagpt/` package has a corresponding Go file here (509 source files mapped). Core modules are fully implemented; third-party/ext integrations are compilable migration stubs that preserve the original file structure and can be fleshed out as needed.

## Status

- ✅ Complete file-by-file mapping: all 509 `metagpt/*.py` files → Go files
- ✅ `go build ./...` and `go vet ./...` pass
- ✅ Core framework implemented: messages, LLM provider registry, actions, roles, memory, environment, team, config
- ✅ OpenAI-compatible LLM provider (real HTTP client) + mock provider for offline/demo runs
- ✅ Working "software company" SOP: ProductManager → Architect → ProjectManager → Engineer (PRD → Design → Tasks → Code)
- ✅ CLI: `metagpt run "<idea>"` with `--out`, `--provider`, `--model`, `--base-url`, `--n-round`, `--config`
- ✅ TUI: `metagpt tui` — interactive Bubble Tea dashboard (role status, message log, live run output)
- ✅ Interactive REPL: `metagpt` — session management with slash commands (`/models`, `/new`, `/session`, `/exit`, etc.)
- 🚧 Ext/third-party integrations (browser, TTS, Android, Minecraft, Werewolf, Stanford Town, AFlow, SELa, SPO, etc.) are compilable stubs preserving structure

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

Env overrides: `OPENAI_API_KEY`, `METAGPT_MODEL`, `METAGPT_BASE_URL`, `METAGPT_PROVIDER`.

### Run

```bash
export OPENAI_API_KEY=...
./bin/metagpt run "Create a 2048 game" --out ./workspace/2048
```

Offline demo (no API key):

```bash
./bin/metagpt run "Create a CLI todo app" --provider mock --out ./workspace/todo
```

Artifacts (PRD, design, tasks, generated code) are written to the output workspace.

### TUI (interactive dashboard)

Launch the interactive Bubble Tea dashboard:

```bash
./bin/metagpt tui
```

Controls:
- **Tab** — toggle input focus
- **Enter** — submit idea and run the agent team
- **q / Esc / Ctrl+C** — quit

The dashboard shows a live message log, per-role status (Product Manager, Architect, Project Manager, Engineer), and recent logs. Requires a real terminal (TTY).

### Interactive REPL (session management)

Run without arguments to start the interactive REPL with OpenCode-style slash commands:

```bash
./bin/metagpt
```

The REPL persists sessions to `~/.local/share/metagpt-go/sessions/` (or `$XDG_DATA_HOME/metagpt-go/sessions`).

Slash commands:

| Command | Description |
|---------|-------------|
| `/models` | List available LLM providers |
| `/model <provider> [model]` | Set/show provider & model for current session |
| `/new [idea]` | Create a new session |
| `/session` | Show current session |
| `/session list` | List all sessions |
| `/session switch <id>` | Switch to a session |
| `/session delete <id>` | Delete a session |
| `/help` | Show help |
| `/exit`, `/quit` | Leave the REPL |

Any non-slash line is treated as a project idea and runs the agent team immediately, saving results to the current session.

Example:
```bash
./bin/metagpt
> /new
> Build a CLI todo app in Go
> /session list
> /exit
```

## Architecture (Go)

- `cmd/metagpt` — CLI entrypoint
- `internal/message` — message schema, IDs, routing metadata
- `internal/llm` — LLM `Provider` interface + registry
- `internal/provider/*` — concrete providers: openai, anthropic, azure, ollama, gemini, dashscope, openrouter, qianfan, spark, zhipuai, metagpt, general, ark, human, mock, bedrock
- `internal/config` — LLM/config loading (JSON + env)
- `internal/action` — `Action` interface + built-in SOP actions (UserRequirement, WritePRD, WriteDesign, WriteTasks, WriteCode, ...)
- `internal/role` — `Role` interface, `Base`, `Simple` (react/observe/act)
- `internal/env` — environment, pub/sub routing, round runner
- `internal/team` — team runner (rounds, investment)
- `internal/memory` — in-memory message store with indexing
- `internal/consts`, `internal/context`, `internal/logs`, `internal/utils`, `internal/tools`, `internal/documentstore`, `internal/rag`, `internal/prompts`, `internal/strategy`, `internal/base`, `internal/exppool`, `internal/learn`, `internal/management`, `internal/skills`, `internal/subscription`, `internal/document`, `internal/repo_parser`, `internal/environment/*`, `internal/ext/*`, `internal/tui`, `internal/command`, `internal/session`

## Migration notes

- Target language: **Go** (Go 1.22 toolchain; Rust not available in the build environment).
- Preserves MetaGPT's role/action/environment/team model using idiomatic Go interfaces.
- Providers register via `init()` into the `llm` registry, mirroring MetaGPT's `LLMProviderRegistry`.
- Third-party-heavy ext modules are kept as compiling stubs so nothing from the source tree is dropped.

## License

MIT. Original MetaGPT (Python) is MIT-licensed; see upstream for its license/attribution.
