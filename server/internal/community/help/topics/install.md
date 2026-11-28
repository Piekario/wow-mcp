# Install the server and the addon
> Install the addon into the game, then add the server to your MCP client.

There are two ways. Both end with the addon in the game and the server in your MCP client.

**With npx** (Windows, macOS, Linux; needs Node.js 18 or newer)
- Run `npx -y @piekasz/wow-mcp install-addon` to copy the addon into the game.
- Restart the game completely, type `/mcp reload` once, then add the server to your MCP client.

**From a release archive**
- Unpack the archive for your platform. Run `install.ps1` on Windows or `./install.sh` on macOS and Linux (add `--dry-run` first to see the plan).
- The installer copies the addon, keeps a backup of the old copy, installs the server and prints the MCP configuration.

The only client verified in the real game is **World of Warcraft: Forever** (client 1.60.1). Other clients are untested.
