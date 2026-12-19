# Migration Plan: MetaGPT (Python) -> MetaGPT-Go

## Goal

Migrate the core MetaGPT multi-agent software-company workflow from Python to Go, delivering a runnable Go product with an extensible architecture.

## Agent-based plan (used to drive the migration)

### 1. Analyst/Planner agent (assessment)
- Inspect upstream MetaGPT repository structure and key abstractions.
- Identify core concepts to preserve: `Message`, `Action`, `Role`, `Environment`, `Team`, LLM provider abstraction, and SOP flow (requirements -> PRD -> design -> tasks -> code).
- Decide target language: **Go** (available toolchain in environment; good fit for a single-binary CLI).

### 2. Architect agent (design)
- Define Go module layout:
  - `internal/message` – message schema/routing metadata
  - `internal/llm` – provider interface + registry
  - `internal/provider/*` – provider implementations (`openai`, `mock`)
  - `internal/action` – action interface + built-in actions
  - `internal/role` – role base and concrete roles
  - `internal/env` – environment/pubsub orchestration
  - `internal/team` – round-based team runner
  - `cmd/metagpt` – CLI entrypoint
- Preserve MetaGPT's role/action/environment model while using idiomatic Go.

### 3. Engineer agent (implementation)
- Implement config loading (JSON + env overrides).
- Implement OpenAI-compatible chat completions provider.
- Implement mock provider for offline/demo runs.
- Implement core SOP roles:
  - `ProductManager` (UserRequirement -> PRD)
  - `Architect` (PRD -> Design)
  - `ProjectManager` (Design -> Tasks)
  - `Engineer` (Tasks -> Code files)
- Implement workspace artifact writing (`docs/*.md` and generated source files).
- Build and validate with `go build ./...`.

### 4. QA/Release agent (validation & delivery)
- Run offline demo (`--provider mock`) to verify end-to-end flow.
- Add README and migration notes.
- Create new GitHub repository and push final migrated product.

## What was migrated

| MetaGPT (Python) concept | MetaGPT-Go |
|---|---|
| `metagpt/schema.py` Message | `internal/message/message.go` |
| `metagpt/actions/action.py` + action classes | `internal/action/action.go`, `internal/action/builtin.go` |
| `metagpt/roles/role.py` + concrete roles | `internal/role/role.go`, `internal/role/software.go` |
| `metagpt/environment/base_env.py` / messaging | `internal/env/env.go` |
| `metagpt/team.py` orchestration | `internal/team/team.go` |
| `metagpt/llm.py` / provider abstraction | `internal/llm/llm.go`, `internal/provider/*` |
| `metagpt/software_company.py` CLI flow | `cmd/metagpt/main.go` |

## Not yet migrated (future work)

- Full MetaGPT tool ecosystem (browser, search, code execution sandbox, RAG, etc.)
- All upstream LLM providers and advanced config compatibility
- Memory/RAG/vector stores
- Multi-agent debate/complex SOP graphs
- SWE-bench/benchmark integrations
- GUI/web UI

## Result

The result is a runnable Go multi-agent framework that preserves MetaGPT's core SOP and can be extended incrementally.
