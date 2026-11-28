# Make and post an anonymized dump
> The server writes a file, you read it, then you attach it to a public issue.

1. In the game, open the windows you use (trainer, vendor, bank, mailbox, auction house, professions, talents). Type `/mcp probe`, then `/mcp reload`.
2. Ask your MCP client: "Share an anonymized dump of my character." It calls `wow_share_dump`. Without an MCP client, run `wow-mcp --wow-dir "<game directory>" --share-dump`. Add `--share-character <name>` for another character.
3. The answer names the file in the server's share folder (`--share-dir` changes it). Nothing is uploaded.
4. **Open the file and read it.** It is plain JSON.
5. Attach it to a new [Share a dump from your class](https://github.com/Piekario/wow-mcp/issues/new?template=share_dump.yml) issue. The issue is public.

Post only the anonymized file. The raw `WowMcp.lua` is not anonymized: it holds your real character, realm and guild names.
