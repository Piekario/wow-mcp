# wow-mcp

Read [CONTRIBUTING.md](CONTRIBUTING.md) first: path guard, code style, testdata and privacy rules.

## Layout

- `addon/WowMcp/` Lua addon that writes the dump; `server/` Go MCP server; `worker/` upload endpoint.
- Checks: `make test`. Go only: `cd server && go test ./...` (Go version from `server/go.mod`).
- Golden tool output: `cd server && go test -run Golden -update .`, then review the diff.

## Architecture

- Domain: `server/internal/game/<context>`, imports only `snapshot` and other `game/*`; `read.go` maps dump values to
  types, rule files hold behaviour on those types, `render.go` builds the answer.
- Infrastructure: `storage`, `savedvars`, `shareupload`. Interface: `mcpserver`. Composition root: `server/main.go`.
- `server/architecture_test.go` enforces the boundaries. Names from the game are compared in the client's language.
