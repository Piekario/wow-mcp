# Sharing a dump

wow-mcp reads whatever the game client gives the addon, and that differs between classes, factions, client versions and
languages. Only a Hunter and a Warlock on an English WoW: Forever client have been checked in the real game. A dump from
your character lets every later change be tested against your class too.

Sharing is your decision. Making the file only writes it on your disk. Nothing leaves your computer until you have read
it and said yes: then you either attach it to an issue yourself or let the server send it for you (no GitHub account needed).

## How

1. In game, open the windows you use (trainer, vendor, bank, mailbox, auction house, professions, talents), type
   `/mcp probe` and then `/mcp reload`. The probe adds the list of client API functions, the most useful part for a client
   nobody has seen yet.
2. Ask your assistant: *"Share an anonymized dump of my character."* It calls `wow_share_dump`. Without an assistant, run
   the server in a terminal with the same options your MCP client uses and `--share-dump`:

   ```sh
   wow-mcp --wow-dir "<path to World of Warcraft>" --share-dump
   ```

   `--share-character <name>` picks a character other than the most recently dumped one.
3. The answer names the file, for example `shared/wow-mcp-dump-warlock-31-enUS-20261124-161500.json`, next to the server's
   history directory (`--share-dir` changes the place; a path inside the game directory is rejected).
4. **Open the file and read it.** It is plain JSON.
5. Share it in one of two ways. Either way the result is public.
   - **Send it from the server:** tell your assistant you read the file and want it sent (`wow_send_shared_dump`), or
     run `wow-mcp --share-dump --send`, which asks you to type `yes` after writing the file. See
     [Sending without a GitHub account](#sending-without-a-github-account).
   - **Attach it yourself** to a new [Share a dump from your class](https://github.com/Piekario/wow-mcp/issues/new?template=share_dump.yml)
     issue. This always works, also when sending fails.

## Sending without a GitHub account

The server sends the file exactly as it is on your disk to the project's upload endpoint (`--share-endpoint`; an empty
value turns sending off). It is the only network connection the server ever makes, and only on your explicit yes. The
endpoint ([`worker/`](../worker) in this repository, a Cloudflare Worker):

- checks the anonymization again with the same rules the server used (`worker/src/rules.json` is generated from
  `server/internal/sharedump`), and refuses a file with a known section missing its rules, a name that is not an alias,
  a note or macro body that was not removed, a realm field or a player GUID;
- accepts at most 5 MB, two dumps a minute from one address and a fixed number a day in total, and answers a file sent
  twice with the first issue;
- publishes the file as a gist, opens a `shared-dump` issue that links it (with your optional note, quoted) and adds it
  to the project board, then answers with the issue address.

## Automatic sharing

Start the server with `--auto-share` (add it to the arguments in your MCP client's configuration) and it sends dumps
by itself: putting the flag there is your standing yes instead of one per file. It is off by default. While it is on,
the server log says so at start and `wow_status` shows `autoShare`.

- It runs only when the game saves (the server's save watcher, which needs the history directory), never when a tool
  reads your data.
- A character's dump is sent when it adds something: the first time, a new class, client build or version, language,
  addon version or a new section. Otherwise at most once a week per character.
- Every sent file stays in the shared dumps directory, and `auto-share.json` there records when each character was sent
  and the issue it went to.
- **Nobody reads the file before it is published.** What protects you is the anonymizer (sections without privacy rules
  are left out) and the endpoint's second check. If you want to read each file first, leave the flag off and use
  `--share-dump --send` or ask your assistant.

Nothing else is stored: the endpoint keeps only a hash of each file (30 days, to spot a repeat) and a daily counter.
Your IP address is used for the per-minute limit and is not saved.

## From inside the game

`/mcp share` opens a window laid out like QuestieTrace's export window: one address to copy, a few counters (sections
in the dump, addon errors, dump time, client API functions listed) and the buttons "I reported this" and "Close".

Copy the address (click it, Ctrl+A, Ctrl+C) and paste it into the address bar of your browser. The sharing page
(<https://share.piekasz.tv>) opens with your dump already in its box: add a note if you like and press Share. The
address is long (about 100 kB) because the dump is in it, after the `#`. A browser never sends that part of an
address to a server, so nothing leaves your computer until you press Share. If your browser refuses such a long
address, open the page and paste the same text into its box.

The text after the `#` is your last saved dump, anonymized inside the game by the same rules the server uses (the addon's
`ShareRules.lua` is generated from `server/internal/sharedump`, and a test requires both to make the same of the same
dump), written as JSON, compressed by the client and encoded in base64. It starts with `WowMcpDump1!` and ends with
`!`, so one that was cut short is refused. To stay small enough to paste it leaves out the quest database (`questDb`),
the event log (`eventLog`) and the auction house price list (`auctions.prices`). The page hands the text to the same
upload endpoint as [sending from the server](#sending-without-a-github-account): it is unpacked, checked again and
published as an issue. The addon itself cannot send anything or open a browser: it shows the address and you copy
it.

### The client report (the fallback)

A client that cannot compress text (no `C_EncodingUtil.CompressString`) shows one address instead: the issue form with
a short client report already in its "Client report from the game" field and a title filled in. You paste the address
into your browser, read the report and press Submit.

The report starts with `WowMcp:1!` and ends with `!End:WowMcp:1!`, so one that was cut short is easy to spot. An
address has a length limit, so a long report loses detail instead of its end: first the API namespace sizes become one
total, then the section sizes are dropped and the section names stay.

The text is plain and readable, not compressed, so you can see what you are sending. It is built from a fixed list of fields, not by filtering the dump: addon and schema version, client version,
build, interface number and language, class, race, faction and level, why and how fast the last dump was taken, the
name and size of every section, sections that are missing or disabled, the addon's own error texts, the events the
client rejected and, after `/mcp probe`, how many functions each client API namespace has. It contains no name of a
character, realm, guild or player, no item and no gold. The character's own name is cut out of error texts.

The addon cannot send anything: it shows the address and you copy it. The same holds for the reminder.

### The reminder

At most once a day, some time after login, the addon may print one chat line offering the window,
with a link that opens it. It appears only for a class, client build and language for which this account has not clicked
"I reported this" yet, and never before the character has a saved dump. "I reported this" ends
it for that combination; a new client build or another class is new data, so it may ask once more then.
`/mcp share remind` prints the line on demand, whatever the limits say. `/mcp share off` or the "Sharing reminder" switch on the options page turns it off for good; `/mcp share on` turns it
back on.

## What is removed or replaced

| In the dump | In the shared file |
|---|---|
| Character name | `Player`, also inside other texts (a quest text that greets the character, a title) |
| Realm name, realm number (`character.realmId`), player GUIDs, the character key | removed |
| Guild name | `Guild 1`; the guild's message of the day and information text are removed |
| Guild members | names become `Player 2`, `Player 3`, ...; member notes are removed |
| Friends | names become aliases, friend notes are removed |
| Group members and inspected players | names become aliases (the same player keeps the same alias everywhere) |
| Mail | senders become `Sender 1`, ... (a sender who is a known player keeps that player's alias); subjects are removed |
| Auction owners, when a client lists them | aliases |
| Your note for the assistant (`/mcp note`) | removed |
| Macros | names become `Macro 1`, ...; bodies are removed |
| Equipment sets | names become `Set 1`, ... |
| Pet names | `Pet 1`, ... unless the pet still carries the name of its family or species |
| Item tooltips | lines in angle brackets other than the game's standard hints are removed, which covers `<Made by Name>` in any language |
| A section this server version has no rules for | left out whole, and listed under `report.sectionsLeftOut` |

Every name collected from the fields above is also searched for, as a whole word and in any letter case, in all remaining
text and keys of the dump. If a known name is still found after that, the server refuses to write the file.

The file starts with a `report`: how many names were replaced, how many texts removed, which sections it holds. The report
contains no original text.

## What stays

- Class, race, faction, level, client version, build and language.
- All game data: gear, bags, bank, spells, talents, professions and recipes, quests, reputations, gold, zone and
  coordinates, cooldowns, flight points, vendors and trainers visited (NPC names), auction prices, play time, dump times.
- The `/mcp probe` result and the addon's own diagnostics (section errors, timings).

These describe a character, not a person, but the combination can still be recognizable to someone who knows you in
game (a rare item, an unusual profession pair). Read the file and decide.

The account name is never part of a dump: it exists only in the path of the SavedVariables file.

## What happens to an accepted dump

A maintainer investigates the report, then builds a minimal synthetic regression case instead of committing the
player's submitted snapshot. `server/testdata/shared/` contains manufactured shared-format examples, not retained
player submissions. `TestSharedDumps` still checks every tool and verifies that anonymizing each file again changes
nothing. `docs/TEST_FIXTURES.md` describes their constructors and checks.

To withdraw a previously shared dump, open an issue. Removing a current-tree fixture does not remove older Git
history or previously distributed releases; those require a separate inventory and authorized remediation.

## For maintainers: reproducing an issue

Construct only the fields needed to reproduce the bug using invented identity, telemetry and free text. Preserve
public game IDs and the relevant old schema/version where needed. Never copy a submitted dump into testdata.
Extend the synthetic constructors and their expected behavior, then run:

```sh
python3 addon/tests/build_historical_fixtures.py
python3 addon/tests/build_shared_fixtures.py
cd server && go test ./...
```

A new addon section must be added to `knownSections` in `server/internal/sharedump/rules.go` together with a rule for
every field that holds a player's name or free text, and a case in `sharedump_test.go`. Until then the section is not
shared.
