# Which MCP clients work
> Any client that speaks MCP over stdio.

wow-mcp is a standard MCP server over stdio, so any MCP client can use it. The repository does not name tested clients.

Most clients take a JSON entry under `mcpServers`, with a `command` and `args`:
`"command": "/path/to/wow-mcp"` and `"args": ["--wow-dir", "/path/to/World of Warcraft"]`.
Use the absolute path of the installed binary, or `npx -y @piekasz/wow-mcp`. The `WOW_DIR` environment variable can replace the `--wow-dir` argument.

Restart the client completely after you change its configuration, including its tray or menu bar icon. Logs go to stderr, never to stdout.
