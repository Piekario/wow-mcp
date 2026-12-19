# wow-mcp development

Read CONTRIBUTING.md for architecture, privacy rules and code conventions.

## Layout
- `server/`: Go MCP server; `main.go` wires adapters and domain packages.
- `server/internal/game/`: domain contexts; `storage/`: I/O; `mcpserver/`: MCP adapter.
- `addon/WowMcp/`: read-only Lua addon, ordered by `WowMcp.toc`.
- `addon/tests/`: Python/Lupa API mocks; `server/testdata/`: fixtures and goldens.
- `worker/`: shared-dump upload endpoint; `npm/`: launcher template.

## Build, test and run
- Requirements: Go 1.25+, make, Python 3 with lupa, luacheck; zip/tar for packaging.
- `make test`: Go vet/tests, addon fixtures, Lua lint and path checks.
- `make build`: local binary in `bin/`; run with `--wow-dir <game directory>`.
- `make dist`: local cross-platform release archives in `dist/`.
- `scripts/npm-pack.sh`: local npm package directories in `dist/npm/`.
- Neither packaging command publishes; never push a version tag during preparation.

## Versions and conventions
- Keep `serverVersion`, `addon.ExpectedVersion`, `Core.lua` ADDON_VERSION and the TOC version aligned.
- `npm/wow-mcp/package.json` intentionally uses `0.0.0-dev`: npm-pack.sh replaces it
  and generates matching optional dependency versions from serverVersion.
- Preserve historical real/shared dumps and dependency versions.
- Regenerate synthetic addon fixtures and Go goldens after version changes;
  review differences before committing. See CONTRIBUTING.md for commands.
- Use English and keep the addon read-only; never write into the game directory.
- Keep domain rules separate from I/O and response rendering.
