# Proposal

## Why

The store has one token (`API_TOKEN`). The MCP agent, the autoscaler, YCSB and I all use it, so every one of them can do everything: create tables, delete any number of keys, drain shards. The coordinator can't tell who sent a request. The limits for the agent (one key per delete, at most 5 deletes) live only in the MCP server, so anyone with the token can skip them by calling the API directly. Both AI reviews (M4 point 24, M5 gap about opsmcp) and the defense pointed at this.

## What Changes

- The coordinator reads several tokens from `API_TOKENS`, each with a name and its own rights (scopes): `read`, `write`, `delete`, `admin`, or `*` for all
- Every `/tables` and `/admin` request needs a token that has the right for this action: unknown or missing token = `401`, token without the right = `403`
- A token can have a delete limit: at most N deletes per window (`DELETE_WINDOW`, default 1 h). Over the limit = `429`. The limit is counted in the coordinator, so it works for direct API calls too
- Denied requests are logged with the token name
- `API_TOKEN` still works as one token with all rights, so local runs and old configs don't break
- The MCP server explains `403` and `429` to the agent
- The app stack takes `ApiTokens` instead of `ApiToken`, the pipeline takes the `API_TOKENS` secret

## Capabilities

### New Capabilities

- `api-auth`: tokens, rights, delete limit

### Modified Capabilities

None. The M4 `mcp-server` spec is not archived yet; its "Token" requirement is replaced by `api-auth`.

## Impact

- Code: `cmd/coordinator` (tokens, auth, delete limit), `cmd/mcp` (messages for 403 / 429)
- Infra: `infra/app.yaml` (`ApiTokens`), `.github/workflows/pipeline.yml` (`API_TOKENS` secret)
- Docs: ADR-0023, README, `api/openapi.yaml`, `docs/m4/mcp.md`
- Out of scope: OAuth, tokens that expire, TLS, limits per table
