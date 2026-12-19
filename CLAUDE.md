# Repository guide
- `server/`: Go MCP server; `addon/`: Lua addon; `worker/`: community worker.
- `scripts/`: build, publication and project automation; `.github/workflows/`: CI.
- `make test` runs project tests; `make dist` builds platform archives.
- Shell scripts use Bash with strict error handling. Workflow changes need Security review.
- Release archives must exclude private fixtures and data; never execute downloaded artifacts.
- Do not publish npm again when recovering GitHub assets. Preserve existing release assets.
