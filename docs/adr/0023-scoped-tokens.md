# ADR-0023: Tokens with rights and a delete limit

**Status:** Accepted

## Context
ADR-0018 left one token (`API_TOKEN`) for everyone: the MCP agent, the autoscaler, YCSB and me. So:
- every client can do everything, the agent token can create tables and drain shards;
- the coordinator can't tell clients apart, the logs don't say who did what;
- the agent limits (5 deletes) live only in the MCP server. Anyone with the token can call `DELETE` directly as many times as they want.

ADR-0018 already named "roles per token" as the next step, and both AI reviews pointed at it.

## Options
1. **Keep one token** - nothing to change, but the problems above stay.
2. **Several tokens, each with rights by action** (`read`, `write`, `delete`, `admin`) - small change in the coordinator, every client gets only what it needs.
3. **Rights by action and by table** - finer, but more config and more code, and I have one or two tables.
4. **OAuth** - the right way for many users and a remote MCP server; for a stdio MCP server and 4 clients it's a lot of setup for nothing.

For the delete limit:
1. **Keep it only in the MCP server** - works for the agent only.
2. **Count deletes per token in the coordinator** - works for any client with that token, also with curl.

## Decision
Option 2 for tokens and option 2 for the limit.

`API_TOKENS="name:token:scopes[:max_deletes];..."`, for example:

| Name | Rights | Delete limit |
|---|---|---|
| `agent` (MCP) | `read,write,delete` | 5 per hour |
| `autoscaler` | `read,admin` | - |
| `bench` (YCSB) | `read,write,admin` | - |
| `me` | `*` | - |

- unknown or missing token = `401`, no right = `403`, over the delete limit = `429` with `Retry-After`;
- the window is fixed (`DELETE_WINDOW`, default 1 h), counted per token in the coordinator's memory;
- denied requests are logged with the token name, never the token;
- `API_TOKEN` still works as a token with `*`, so local runs and tests don't change; no tokens = open API (local only, the pipeline always passes tokens).

The MCP server keeps its own limit too (5 per session), so there are two independent checks.

## Consequences
- (+) The agent token can't create tables or drain shards, and can't delete more than 5 keys an hour even with curl.
- (+) A leaked token gives only its own rights, and one token can be changed without touching the others.
- (+) Logs say which client was denied.
- (-) The delete counter is in memory: a coordinator restart resets it.
- (-) Tokens are still static, they don't expire, and they go over plain HTTP (no TLS in the sandbox).
- (-) All tokens are in one secret and one CloudFormation parameter; changing one means redeploying.

**Where it lives:** `cmd/coordinator` (`auth.go`), `cmd/mcp`, `infra/app.yaml` (`ApiTokens`)
