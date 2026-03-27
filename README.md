# Claudekit

A CLI tool that installs and manages Claude Code skills, agents, MCP servers, hooks, and commands directly in your project. No plugins, no marketplace — just files copied into your `.claude/` directory.

## How It Works

claudekit ships a curated registry of Claude Code configurations bundled inside a single Go binary. When you run it in a project, it:

1. **Analyzes your project with Claude Code** — shells out to `claude` CLI to read your project structure, config files, and source code, then returns smart recommendations tailored to your architecture
2. **Explains every recommendation** — each suggested item comes with a reason specific to your project, not just generic "this is compatible"
3. **Installs directly** — copies files into `.claude/skills/`, `.claude/agents/`, `.claude/commands/`, or merges into `.mcp.json`

No API keys needed. Uses your existing Claude Code authentication. Falls back to static file-based detection if `claude` CLI is not installed.

Everything is tracked in `.claude/.claudekit.yaml` so you can update and remove items later.

## Prerequisites

- **Go 1.23+** — to build from source
- **[Claude Code CLI](https://claude.ai/code)** (optional, recommended) — for AI-powered project analysis

If `claude` is on your PATH, `claudekit init` uses it automatically. Without it, claudekit still works using static file-based detection (checking for `go.mod`, `package.json`, etc.).

## Install

### From source

```bash
go install github.com/PashaBoiko/claudekit@latest
```

### Build locally

```bash
git clone https://github.com/PashaBoiko/claudekit.git
cd claudekit
go mod tidy
make build
# Binary is at bin/claudekit
```

## Quick Start

```bash
cd your-project
claudekit init
```

That's it. claudekit analyzes your project, shows recommendations, lets you pick, and installs everything.

## Commands

### `claudekit init`

The main command. Analyzes your project and walks you through an interactive installer.

With `claude` CLI on your PATH, you get AI-powered analysis:

```
Analyzing project with Claude AI...

  Project Analysis
  Go CLI tool for managing Claude Code configurations with embedded registry

  Languages:    Go
  Frameworks:   Cobra, Bubbletea
  Build Tools:  go, make
  Architecture: CLI application

  Recommendations
  + skill:code-review — Project has multiple packages with complex logic that benefits from review
  + skill:go-best-practices — Go project following standard layout with internal packages
  + skill:commit — Active development with many files, conventional commits improve history
  + agent:debugger — Complex installer/merger logic with edge cases worth debugging support
  + agent:unit-test-writer — No tests yet, critical for merger and installer packages
  + mcp:context7 — Uses multiple third-party libraries (cobra, bubbletea)
  + command:test-all — Needed once tests are added

  AI recommended 7 items.

Select items to install:
  space: toggle  a: all  n: none  enter: confirm  q: cancel

  Skills
> [x] code-review          Comprehensive code review with best practices
  [x] go-best-practices    Go conventions, idioms, and performance patterns
  [x] commit               Smart commit message generation
  Agents
  [x] debugger             Expert debugging agent
  [x] unit-test-writer     Agent specialized in writing unit tests
  MCP Servers
  [x] context7             Up-to-date library documentation
  Commands
  [x] test-all             Run all project tests and analyze failures
```

Without `claude` CLI, falls back to static detection:

```
  Tip: Install Claude Code CLI for AI-powered analysis

Analyzing project...

  Languages:  go
  Build:      go, make

Found 12 compatible items.
```

Flags:

```bash
claudekit init --no-interactive  # Skip selection, install all suggestions
claudekit init --no-ai           # Force static analysis even if claude is available
```

### `claudekit install`

Install specific items by name.

```bash
claudekit install code-review
claudekit install skill:go-best-practices mcp:context7
claudekit install --global agent:debugger
claudekit install --force code-review
```

Accepts qualified names (`skill:code-review`, `mcp:context7`) or bare names. Dependencies are resolved automatically — installing `react-best-practices` also installs `typescript-best-practices`.

### `claudekit list`

See what's available and what's installed.

```bash
claudekit list                 # List everything
claudekit list --type skill    # Filter by type
claudekit list --installed     # Show only installed
claudekit list --json          # JSON output for scripting
```

### `claudekit remove`

Remove installed items. For MCP/hooks, entries are cleanly removed from `.mcp.json` / `settings.json` without touching other entries.

```bash
claudekit remove code-review
claudekit remove mcp:context7
claudekit remove --force code-review   # Skip confirmation
```

### `claudekit update`

Update installed items to the latest bundled versions. Since the registry is embedded in the binary, "update" means you've rebuilt or reinstalled claudekit with newer templates.

```bash
claudekit update              # Update all
claudekit update code-review  # Update one item
```

### `claudekit create`

Scaffold a new custom skill, agent, or command with the correct frontmatter format.

```bash
claudekit create skill my-custom-skill
claudekit create agent my-agent
claudekit create command my-command
```

## What Gets Installed Where

| Type    | Project Location                              | Global (`--global`)               |
|---------|-----------------------------------------------|-----------------------------------|
| Skill   | `.claude/skills/{name}/SKILL.md`              | —                                 |
| Agent   | `.claude/agents/{name}.md`                    | `~/.claude/agents/{name}.md`      |
| Command | `.claude/commands/{name}.md`                  | —                                 |
| MCP     | `.mcp.json` (merged into `mcpServers`)        | `~/.claude/.mcp.json`             |
| Hook    | `.claude/settings.json` (merged into `hooks`) | `~/.claude/settings.json`         |

## Bundled Registry

### Skills

| Name | Compatible With | Description |
|------|-----------------|-------------|
| `code-review` | All | Code review for quality, security, and performance |
| `go-best-practices` | Go | Go conventions, idioms, and performance patterns |
| `python-best-practices` | Python | Python typing, style, and modern patterns |
| `typescript-best-practices` | TypeScript, JS | TypeScript strict typing and patterns |
| `react-best-practices` | TypeScript, JS | React hooks, performance, accessibility |
| `fastapi-best-practices` | Python | FastAPI async patterns and Pydantic models |
| `commit` | All | Conventional commit message generation |

### Agents

| Name | Description |
|------|-------------|
| `debugger` | Troubleshooting and root cause analysis |
| `unit-test-writer` | Comprehensive unit test generation |
| `code-reviewer` | Quality, security, and maintainability review |

### MCP Servers

| Name | Description |
|------|-------------|
| `context7` | Up-to-date library docs and code examples |
| `sequential-thinking` | Enhanced reasoning through thought chains |

### Commands

| Name | Description |
|------|-------------|
| `test-all` | Run all tests and analyze failures |
| `review` | Review uncommitted changes |
| `docs` | Generate documentation |

## Global Flags

```
-p, --project-dir   Project directory (default: current directory)
-g, --global         Install to ~/.claude/ instead of project
-f, --force          Overwrite without prompting
-v, --verbose        Verbose output
```

## Adding Your Own Items

Add template files under `registry/` and register them in `registry/registry.yaml`:

```yaml
- name: my-skill
  type: skill
  description: "What it does and when Claude should use it"
  tags: [relevant, tags]
  compatible-with: [go, python]  # or ["*"] for all languages
  version: "0.1.0"
  path: skills/my-skill
  scope: project
```

Then rebuild: `make build`. The registry is embedded into the binary at compile time via `go:embed`.

## Architecture

```
claudekit/
├── main.go                 go:embed registry/, passes FS to registry package
├── cmd/                    Cobra CLI commands (init, install, list, remove, update, create)
├── internal/
│   ├── ai/                 Shells out to `claude -p` for intelligent project analysis
│   ├── analyzer/           Static file-based stack detection (fallback)
│   ├── installer/          File copy engine + JSON merge for .mcp.json and settings.json
│   ├── manifest/           Tracks installed items in .claude/.claudekit.yaml
│   ├── registry/           Parses embedded registry.yaml, search, dependency resolution
│   ├── tui/                Interactive multi-select and confirm prompts (bubbletea)
│   └── types/              Shared domain types
└── registry/               Bundled skills, agents, MCP configs, commands
```

### How AI Analysis Works

When `claude` is on PATH, `claudekit init` runs:

```bash
claude -p "<prompt>" \
  --output-format json \
  --json-schema '<schema>' \
  --model sonnet \
  --max-turns 1 \
  --bare
```

It sends Claude:
1. **File tree** — project structure up to 3 levels deep
2. **Config files** — `go.mod`, `package.json`, `pyproject.toml`, `Dockerfile`, etc.
3. **Sample source files** — up to 3 source files to understand coding patterns
4. **Registry catalog** — the full list of available items with descriptions

Claude returns validated JSON via `--json-schema`:
- Detected languages, frameworks, build tools, architecture
- Specific recommendations with per-project reasoning

Key flags:
- `--bare` skips loading plugins/hooks for fast startup
- `--max-turns 1` prevents agentic loops
- `--model sonnet` keeps it fast and cheap
- `--json-schema` ensures structured, parseable output

No API key needed — uses your existing Claude Code authentication.

## Development

```bash
make build     # Build to bin/claudekit
make test      # Run tests
make lint      # Run golangci-lint
make install   # Install to $GOPATH/bin
```

## License

MIT
