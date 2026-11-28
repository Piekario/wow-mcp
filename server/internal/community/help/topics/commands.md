# In-game /mcp commands
> Typed in the game chat. The alias /wmcp works too.

- `/mcp reload`: dump now and write to disk (reloads the interface)
- `/mcp`: dump only; it reaches the disk on the next `/reload` or logout
- `/mcp status`: addon version, time of the last dump, disabled sections and errors
- `/mcp note <text>`: a note kept in the dump; `/mcp note` alone removes it
- `/mcp quest <name or ID>`: where a quest starts, what it needs and where it ends (uses the installed Questie database)
- `/mcp item <ID, link or name>` and `/mcp spell <ID, link or name>`: the description, saved in the dump
- `/mcp loot [dungeon]`: what the bosses drop, from the Encounter Journal; only when you type it
- `/mcp off <section>` and `/mcp on <section>`: stop or resume collecting a section
- `/mcp probe`: client API diagnostics, useful when reporting a bug
- `/mcp share`: one address to copy that opens the sharing page with an anonymized copy of your dump filled in
- `/mcp panel`, `/mcp minimap on` or `off`, `/mcp compact on` or `off`: the panel and its button
- `/mcp options`: the WowMcp settings page
- `/mcp help`: the list of commands
