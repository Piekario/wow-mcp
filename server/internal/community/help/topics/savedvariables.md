# Where the dump file lives
> The file the server reads, and when the game writes it.

The addon collects the character state. The game writes it to disk as `WowMcp.lua`, in the account's SavedVariables folder:
`<game directory>/_forever_/WTF/Account/<ACCOUNT>/SavedVariables/WowMcp.lua`

The file is written when:
- you type `/mcp reload`: it dumps and writes to disk at once (the interface reloads);
- you type `/reload` or log out: the addon takes a dump as the logout starts, so fresh data is on disk;
- you type plain `/mcp`: the dump reaches the disk on the next `/reload` or logout.

One file covers the whole account: every character that did `/mcp reload` or logged out with the addon enabled.

To check the file, run `wow-mcp --check --wow-dir "<game directory>"`. It prints the file path, the character and the dump time.
