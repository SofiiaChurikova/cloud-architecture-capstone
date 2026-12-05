# MCP server

`cmd/mcp` is an MCP server over stdio (ADR-0018). The MCP client starts it on my laptop, and it calls the coordinator API. Nothing new is open on the network.

## Tools

| Tool | What it does | Store call |
|---|---|---|
| `list_tables` | list tables | `GET /tables` |
| `exists_item` | does an item exist | `HEAD /tables/{t}/items/{k}` |
| `read_item` | read one item and its version | `GET /tables/{t}/items/{k}` |
| `create_item` | create one new item, fails if it exists | `HEAD`, then `PUT /tables/{t}/items/{k}` |
| `delete_item` | delete one item, only with `confirm: true`, at most 5 per session | `DELETE /tables/{t}/items/{k}` |

Not exposed on purpose: creating or deleting tables, overwriting items, `w` / `r`, `/internal/*`.

Every tool has annotations: `readOnlyHint` on list/exists/read, `destructiveHint` on delete. A client may use them to ask the user, but in my demo Claude Desktop did not, so the limits that count are the ones in the server: no table or overwrite tools, one key per delete, at most 5 deletes per session (`MCP_MAX_DELETES`).

Errors (missing table or item, wrong token, store down, delete without confirm, item exists, delete limit) come back as tool errors with a short message, so the agent can tell the user what happened. A `503` after the leader already wrote the item says so ("the leader already has it as version X"), so the agent checks before retrying. Numbers in items are kept exactly (no float64 round trip).

## Build

```bash
GOOS=darwin GOARCH=amd64 go build -o bin/mcp ./cmd/mcp     # Intel Mac
GOOS=darwin GOARCH=arm64 go build -o bin/mcp ./cmd/mcp     # Apple Silicon
```

The pipeline also builds both and keeps them in the `binaries` artifact.

## Claude Desktop

Settings - Developer - Edit Config, then add to `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "kvstore": {
      "command": "/Users/macbook/Desktop/cloud-architecture-capstone/bin/mcp",
      "env": {
        "KV_URL": "http://<coordinator-ip>:8080",
        "KV_TOKEN": "<the agent token from API_TOKENS>"
      }
    }
  }
}
```

Restart Claude Desktop, the `kvstore` tools show up in the tools menu.

## Protocol

MCP over stdio is JSON-RPC 2.0, one message per line. The server answers `initialize`, `ping`, `tools/list` and `tools/call`, and ignores notifications. I wrote it without the Go SDK: it's 4 methods, and the SDK pulls in packages from `golang.org/x` that I couldn't download in my build environment. I checked it with the official MCP client (Python `mcp` package) against a local cluster, see `docs/m4/evidence/local-run.md`.

## Token

The agent has its own token in `API_TOKENS` (ADR-0023), with `read,write,delete` and a limit of 5 deletes per hour. It can't create tables or call `/admin`. If the coordinator says no, the agent gets a tool error: `403` = "this token has no right for this action", `429` = "the delete limit for this token is reached". The MCP server still has its own limit of 5 deletes per session, so there are two checks.

