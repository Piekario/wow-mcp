# Is it allowed by Blizzard's terms?
> The project's own description. It is not an approval from Blizzard, and not legal advice.

Everything is read-only. The addon uses the official API and clicks nothing in the game. It never automates gameplay.
- The addon reads only your own character and sends nothing to other players.
- The addon makes no network connections. The server connects only to send an anonymized dump you agreed to share (`wow_send_shared_dump`, `--auto-share`).
- Friends and guild lists are read only after you open those windows. The addon never asks the game server for them.
- Besides reading, the calls are `ReloadUI()` after `/mcp reload` or the Save button, and a play-time request after login (`/mcp played off` turns it off).
- The server reads one file, `WowMcp.lua`, and writes only in its own folder, never in the game folder.

The project is meant for personal use on your own account. The full description is in `docs/TOS_COMPLIANCE.md`.
