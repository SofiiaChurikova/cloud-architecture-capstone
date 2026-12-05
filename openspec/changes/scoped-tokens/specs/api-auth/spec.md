# Spec Delta

## Purpose

Every client of the store has its own token with only the rights it needs.

## ADDED Requirements

### Requirement: Tokens with rights
The coordinator SHALL read tokens from `API_TOKENS`: entries split by `;`, each entry `name:token:scopes[:max_deletes]`, scopes split by `,`. A scope SHALL be `read`, `write`, `delete`, `admin` or `*` (all). A wrong entry SHALL stop the coordinator at start. `API_TOKEN` SHALL still work as a token named `default` with `*`. With no tokens at all, the API SHALL stay open (local runs).

#### Scenario: Wrong config
- **WHEN** `API_TOKENS` has an entry with an unknown scope
- **THEN** the coordinator does not start and says which entry is wrong

### Requirement: Rights per request
The coordinator SHALL need this right for each request:

| Request | Right |
|---|---|
| `GET /tables`, `GET /tables/{t}`, `GET`/`HEAD` an item | `read` |
| `PUT` an item | `write` |
| `DELETE` an item | `delete` |
| `PUT /tables/{t}`, `/admin/*` | `admin` |

A missing or unknown token SHALL get `401`. A known token without the right SHALL get `403`. `/health` and `/version` SHALL stay open.

#### Scenario: Agent token without admin
- **WHEN** a token with `read,write,delete` calls `PUT /tables/orders`
- **THEN** it gets `403` and the table is not created

#### Scenario: Read-only token
- **WHEN** a token with `read` deletes an item
- **THEN** it gets `403` and the item stays

### Requirement: Delete limit per token
A token with `max_deletes` SHALL be allowed at most that many item deletes per window (`DELETE_WINDOW`, default `1h`). Over the limit it SHALL get `429` with `Retry-After`. The count SHALL live in the coordinator, so it applies to direct API calls too.

#### Scenario: Sixth delete
- **WHEN** a token with `max_deletes` 5 sends a 6th delete inside one window
- **THEN** it gets `429` and the item stays

### Requirement: Logs
A denied request (`401`, `403`, `429`) SHALL be logged with the token name (if known), method, path and trace ID. The token itself SHALL NOT be logged.

#### Scenario: Denied delete
- **WHEN** the agent token gets `429`
- **THEN** the log has `client=agent` and no token value

### Requirement: MCP messages
The MCP server SHALL turn `403` into "this token has no right for this action" and `429` into "the delete limit for this token is reached", as tool errors.

#### Scenario: Limit reached
- **WHEN** `delete_item` gets `429` from the coordinator
- **THEN** the agent gets a tool error that says the delete limit is reached
