# Tasks

## 1. Decisions

- [x] 1.1 ADR-0023: tokens with rights and a delete limit

## 2. Code

- [x] 2.1 Coordinator: parse `API_TOKENS`, keep `API_TOKEN`
- [x] 2.2 Coordinator: rights per request, `401` / `403`
- [x] 2.3 Coordinator: delete limit per token, `429`
- [x] 2.4 Coordinator: log denied requests with the token name
- [x] 2.5 MCP server: messages for `403` / `429`
- [x] 2.6 Tests

## 3. Infra and docs

- [x] 3.1 `infra/app.yaml`: `ApiTokens`
- [x] 3.2 Pipeline: `API_TOKENS` secret
- [x] 3.3 README, OpenAPI, `docs/m4/mcp.md`, note in ADR-0018
