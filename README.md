<h1 align="center">mcp-memory-libravdb</h1>

<p align="center">
  <strong>The official MCP server for the libravdbd cognitive memory kernel.</strong><br/>
  Give any AI coding agent persistent, semantic, causal-graph memory — with zero configuration.
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/xDarkicex/mcp-libravdb-server"><img src="https://pkg.go.dev/badge/github.com/xDarkicex/mcp-libravdb-server.svg" alt="Go Reference"></a>
  <a href="https://goreportcard.com/report/github.com/xDarkicex/mcp-libravdb-server"><img src="https://goreportcard.com/badge/github.com/xDarkicex/mcp-libravdb-server" alt="Go Report Card"></a>
  <a href="https://github.com/xDarkicex/mcp-libravdb-server/actions/workflows/go.yml"><img src="https://img.shields.io/github/actions/workflow/status/xDarkicex/mcp-libravdb-server/go.yml?branch=main&style=flat-square" alt="Test"></a>
  <a href="https://github.com/xDarkicex/mcp-libravdb-server/actions/workflows/go.yml"><img src="https://img.shields.io/endpoint?style=flat-square&url=https://raw.githubusercontent.com/xDarkicex/mcp-libravdb-server/coverage/coverage.json?v=0f608f8" alt="Coverage"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg?style=flat-square" alt="License"></a>
</p>

<p align="center">
  <a href="https://libravdb.com"><strong>Website</strong></a> ·
  <a href="https://discord.gg/x4cu4RA2p"><strong>Discord</strong></a> ·
  <a href="#quick-start"><strong>Quick Start</strong></a> ·
  <a href="#install"><strong>Install</strong></a>
</p>

---

## What is this?

Claude Code remembers what you tell it. Codex remembers. Cursor remembers. But they each remember *different things* — in *different places* — and none of them remember across sessions.

**libravdbd gives them a shared brain.** This MCP server is the bridge — any MCP-compatible client plugs into the same cognitive memory kernel. Semantic search. Deontic gating. Causal graph traversal. Workspace-aware multi-tenant isolation. One daemon, one protocol, every agent sees the same truth.

## Features

<table>
<tr>
<td width="50%">

###  Cognitive Memory
Six cognitive kinds — identity, constraint, decision, fact, preference, episode. The daemon classifies every memory. The MCP server just passes it through.

</td>
<td width="50%">

###  Shared Workspace
Every coding agent in the same project shares one tenant identity. Claude Code's refactor and Codex's bug fix feed the same causal graph.

</td>
</tr>
<tr>
<td width="50%">

###  Per-Project Isolation
Each directory gets its own tenant key via CWD hashing. No config. No setup. `--shared` when you want to collude.

</td>
<td width="50%">

###  Causal Graph Traversal
Walk why-IDs, how-IDs, and hop-targets from any memory record. The daemon's TopoRegistry does the math. You get the edges.

</td>
</tr>
<tr>
<td width="50%">

###  Zero Config
Point the MCP server at the daemon socket. Configure your client once. Everything else is automatic.

</td>
<td width="50%">

###  Works Everywhere
macOS, Linux, Windows, Docker. Homebrew tap. APT repo. Go install. Static binaries on every release.

</td>
</tr>
</table>

## Architecture

```mermaid
graph TD
    A[Claude Code] --> M[mcp-memory-libravdb]
    B[Codex] --> M
    C[Cursor] --> M
    D[Cline] --> M
    E[Zed] --> M
    F[Aider] --> M
    M -->|gRPC / Unix socket| L[libravdbd]
    L --> G[(Workspace Store)]
    L --> H[Causal Graph Engine]
    L --> I[Embedding Cache]
    L --> J[Tenant IAM]

    style M fill:#6366f1,color:#fff
    style L fill:#8b5cf6,color:#fff
```

**The daemon does the intelligence.** This server translates MCP ↔ gRPC. That's it.

## Quick Start

```bash
# 1. Start the daemon
libravdbd

# 2. Start the MCP server
mcp-memory-libravdb stdio

# 3. Connect your client
claude mcp add libravdb-memory -- mcp-memory-libravdb stdio
```

## Install

| Platform | Command |
|----------|---------|
| **macOS** | `brew install xDarkicex/homebrew-mcp-libravdb/mcp-memory-libravdb` |
| **Linux** | `curl -fsSL https://xDarkicex.github.io/apt-mcp-libravdb/gpg.key \| sudo gpg --dearmor -o /usr/share/keyrings/mcp-libravdb.gpg`<br>`echo "deb [signed-by=/usr/share/keyrings/mcp-libravdb.gpg] https://xDarkicex.github.io/apt-mcp-libravdb stable main" \| sudo tee /etc/apt/sources.list.d/mcp-libravdb.list`<br>`sudo apt update && sudo apt install mcp-memory-libravdb` |
| **Windows** | Download `mcp-memory-libravdb-windows-amd64.exe` from [releases](https://github.com/xDarkicex/mcp-libravdb-server/releases), or install via Go below |
| **Go** | `go install github.com/xDarkicex/mcp-libravdb-server/cmd/mcp-memory-libravdb@latest` |
| **Docker** | `docker pull ghcr.io/xdarkicex/mcp-memory-libravdb` |

Or grab a binary from [releases](https://github.com/xDarkicex/mcp-libravdb-server/releases).

## Configuration

| Flag | Default | Description |
|------|---------|-------------|
| `--backend-addr` | `unix://~/.libravdbd/run/libravdb.sock` (macOS/Linux)<br>`127.0.0.1:37421` (Windows) | gRPC backend address (`unix:///path`, `tcp://host:port`, `tcp:host:port`, or `host:port`) |
| `--tenant-key` | `libravdb-mcp-server` | Tenant key for data isolation |
| `--shared` | `false` | Disable per-workspace isolation |
| `--workspace` | (auto: CWD hash) | Explicit workspace name |
| `--degraded-ok` | `false` | Start even if daemon is unavailable |
| `--log-level` | `info` | debug, info, warn, error |

All flags map to env vars with `LIBRAVDB_` prefix (for example `LIBRAVDB_BACKEND_ADDR=127.0.0.1:37421`). See `mcp-memory-libravdb --help` for the full list.

### Windows Configuration

On Windows, `libravdbd` listens on `127.0.0.1:37421` by default and `mcp-memory-libravdb` automatically connects to `127.0.0.1:37421` with no extra flags. To point at a custom TCP address, pass `--backend-addr` or set `LIBRAVDB_BACKEND_ADDR`:

```json
{
  "mcpServers": {
    "libravdb-memory": {
      "type": "stdio",
      "command": "mcp-memory-libravdb-windows-amd64.exe",
      "args": ["stdio", "--backend-addr", "127.0.0.1:37421"]
    }
  }
}
```

For Streamable HTTP clients (`2025-03-26` spec), start `mcp-memory-libravdb http` and connect to `http://127.0.0.1:8082/mcp` (supports `POST`, `GET`, and `DELETE`). Legacy SSE (`2024-11-05`) is served on `/sse`.

## CLI

```
mcp-memory-libravdb stdio              Start MCP server over stdio
mcp-memory-libravdb http               Start MCP server over Streamable HTTP
mcp-memory-libravdb status             Daemon health + tenant list
mcp-memory-libravdb status -v          + MCP server process info
mcp-memory-libravdb workspaces         Focused tenant list
mcp-memory-libravdb tenant list        All open tenants
mcp-memory-libravdb tenant inspect <k> Tenant details
mcp-memory-libravdb tenant evict <k>   Unload tenant
```

## MCP Tools

| Tool | Description |
|------|-------------|
| `memory.search` | Semantic search across collections |
| `memory.add` | Add a memory record (auto-UUID) |
| `memory.delete` | Delete by ID (single-ID only) |
| `memory.recall` | Search + deontic gating enrichment |
| `memory.graph` | Walk causal graph from any record |
| `memory.predict` | Predict next relevant memories |
| `memory.stats` | Node counts, kind/tier breakdowns |

## Client Setup

<details>
<summary><strong>Claude Code</strong></summary>

```bash
claude mcp add libravdb-memory -- mcp-memory-libravdb stdio
```
</details>

<details>
<summary><strong>Claude Desktop</strong></summary>

```json
{ "mcpServers": { "libravdb-memory": { "type": "stdio", "command": "mcp-memory-libravdb", "args": ["stdio"] } } }
```
</details>

<details>
<summary><strong>Codex</strong></summary>

```toml
[mcp_servers.libravdb-memory]
command = "mcp-memory-libravdb"
args = ["stdio"]
```
</details>

<details>
<summary><strong>Cursor</strong></summary>

```json
{ "mcpServers": { "libravdb-memory": { "type": "stdio", "command": "mcp-memory-libravdb", "args": ["stdio"] } } }
```
</details>

<details>
<summary><strong>Cline, Zed, Aider, and others</strong></summary>

Any MCP-compatible client — add a stdio server with command `mcp-memory-libravdb stdio`.
</details>

## Automatic Change Logging

Coding agents don't remember to call `memory.add` — so wire it to happen automatically. Claude Code supports `mcp_tool` hooks that fire after every file write.

Add this to your Claude Code settings (`~/.claude/settings.json` for global, or `.claude/settings.json` in any project):

```json
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "Write|Edit",
        "hooks": [
          {
            "type": "mcp_tool",
            "server": "libravdb-memory",
            "tool": "memory.add",
            "input": {
              "collection": "agent-changelog",
              "text": "${tool_name}: ${tool_input.file_path}",
              "metadata": {
                "agent": "claude-code",
                "file": "${tool_input.file_path}",
                "workspace": "${cwd}",
                "tool": "${tool_name}"
              }
            }
          }
        ]
      }
    ]
  }
}
```

After every `Write` or `Edit`, the agent automatically logs the file path and workspace to the daemon. Then any agent can ask: *"what did claude-code change in this project?"*

This repo ships with `.claude/settings.json` already configured — clone and start working, your changes are logged.

**Code agents with shared memory.** Claude Code, Codex, and Aider in the same project see each other's decisions, constraints, and architecture choices through the shared workspace graph.

**Chat agents with read access.** OpenClaw or Hermes connect directly to the daemon with a chat tenant — read-only access to the code agent's workspace means they can answer "what did Claude build last week?" with full context.

**Per-project isolation.** Every workspace gets its own tenant automatically (resolved via `.libravdbroot` → git/worktree root → project manifest → CWD). Drop a 1-line `.libravdbroot` file containing a shared project name (e.g. `libravdb`) into sibling repos to group multi-repo pipelines into one shared tenant, or leave it empty in a parent folder to group nested sub-modules. Explicitly share everything with `--shared`.

## Development

```bash
make          # lint + test-race + coverage + build
make test     # go test ./...
make build    # build binary
```

Go 1.25+. Coverage target: 90%+. CC limit: 8.

## Ecosystem

- [libravdbd](https://github.com/zephyr-systems/libravdbd) — the cognitive memory daemon
- [nanite](https://github.com/xDarkicex/nanite) — zero-allocation HTTP router + SSE
- [OpenClaw Memory](https://github.com/xDarkicex/openclaw-memory-libravdb) — TypeScript plugin
- [Hermes Memory](https://github.com/xDarkicex/hermes-memory-libravdb) — Python plugin
- [libravdb.com](https://libravdb.com) — official website
- [Discord](https://discord.gg/x4cu4RA2p) — community

## License

MIT © 2026 xDarkicex
