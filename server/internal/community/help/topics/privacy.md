# What the anonymizer removes and keeps
> Names, notes and mail subjects are replaced. Game data stays.

**Removed or replaced**
- Your character name becomes `Player`, also inside texts. Realm, realm number and GUIDs are removed.
- The guild becomes `Guild 1`. Its message of the day and info text are removed.
- Guild members, friends and group members become `Player 2`, `Player 3`, and so on. The same player keeps the same alias. Notes are removed.
- Mail senders become `Sender 1`, and mail subjects are removed.
- Macros become `Macro 1` and their bodies are removed. Equipment sets become `Set 1`. Pets become `Pet 1` unless the name is the family or species.
- Your `/mcp note` is removed.
- Item tooltip lines in angle brackets, such as `<Made by Name>`, are removed.
- A section the server has no rules for is left out.

The server refuses to write the file if a known name is still found anywhere in it.

**Kept**
- Class, race, faction, level, client version, build and language.
- Gear, bags, bank, spells, talents, professions, quests, reputation, gold, zone and coordinates, cooldowns, vendors and trainers (NPC names), auction prices, play time and the `/mcp probe` result.

The data describes a character, not a person, but a rare item or an unusual profession pair can still be recognizable. Read the file and decide.
