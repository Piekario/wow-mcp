# Update or roll back
> Run the installer again, or go back to the previous version.

**To update:** run the installer again from the new archive (`install.ps1` on Windows, `./install.sh` on macOS and Linux). It copies the new addon over the old one, keeps a backup, and replaces the server binary.
- If the addon gained or lost files, close the game completely and start it again. `/reload` does not re-read the file list.
- Restart your MCP client, then type `/reload` and `/mcp reload` in the game.
- If `wow_status` reports `addonUpdate`, the dump comes from an older addon. Run the installer, then do the steps above.

**To roll back:** run `./install.sh --rollback` (macOS, Linux) or `install.ps1 -Rollback` (Windows). Then restart the MCP client and type `/reload` in the game.
