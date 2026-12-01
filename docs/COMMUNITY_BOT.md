# Community Discord bot

The community bot is a second program in the same Go module as the MCP server. It runs in the project's Discord server
and does three things: it shows, compares and ranks character cards built from shared dumps, announces project releases, and answers common
questions from canned Markdown files.

The MCP server does not depend on it: `wow-mcp` connects only to the upload endpoint, to send a dump the player agreed to share. The bot never touches the game. It reads
only what members post in the sharing channel, the commands they type, and the project's public GitHub releases.

- Source: `server/cmd/community-bot` (entry point, settings, health endpoint) and `server/internal/community/` (rules,
  use cases and adapters, see [Code layout](#code-layout)).
- Image: `deploy/community-bot/Dockerfile`. Deployment: the Helm chart in `deploy/helm/community-bot/`.
- Outbound connections only: the Discord gateway and REST API, and `api.github.com`. Its one listening port serves
  `/healthz` for the Kubernetes probes.

## Commands

| Command | Answer | Visible to |
|---|---|---|
| `/character show [user]` | The card of your linked character, or of another member | Everyone |
| `/character link file` | Links a dump made by `wow_share_dump` to your account, replacing an earlier link | You |
| `/character unlink` | Deletes your linked dump | You |
| `/coverage` | Classes, languages and client builds that have been shared | Everyone |
| `/release [version]` | A release with its notes and links (default: the newest stable release) | Everyone |
| `/faq topic` | The canned answer for a topic; the field suggests topics as you type | Everyone |
| `/install` | The same answer as `/faq install` | Everyone |
| `/tool name` | What a tool does and how to use it; the field suggests tool names as you type | Everyone |
| `/compare user [other]` | Two members' linked characters side by side (default second member: you) | Everyone |
| `/leaderboard [by]` | The top 10 linked characters by level, achievement points or play time | Everyone |
| `/issue` | A short form (title, description) that opens a GitHub issue; registered only when `GITHUB_ISSUE_TOKEN` is set | You |

Errors and "not found" answers are visible to you only. Commands are registered for the one server named by
`DISCORD_GUILD_ID`, and the registration is replaced at every start.

Three things happen without a command:

- **Sharing channel intake.** A file posted in `SHARE_DUMPS_CHANNEL_ID` is checked. A dump that passes is stored, the post is removed
  so files do not pile up in the channel, and the bot thanks the poster with a short summary; the dump is counted in
  `/coverage`. A raw or edited dump is removed and the poster is mentioned with the reason. Other files are left alone, and files over 5 MiB are ignored.
- **Live coverage.** The bot's status line reads like `3/9 classes · 12 dumps`, and one message in the sharing channel
  holds the `/coverage` table. Both are refreshed when a dump is posted, linked or unlinked and when the bot starts. The
  message is posted and pinned once and edited afterwards; delete it and the bot posts a new one at the next refresh.
- **Release announcements.** Every `RELEASE_POLL_INTERVAL` the bot reads the project's releases and posts each new
  published release once, oldest first, in `ANNOUNCEMENTS_CHANNEL_ID`. The notes are cut to about 3500 characters and
  the post links to the GitHub release, CurseForge and npm. Drafts are never posted. A prerelease mentions the tester
  role when `TESTER_ROLE_ID` is set. On a new installation the existing releases are marked as announced, so a first
  start does not replay the history.

## Privacy

- **Only anonymized dumps are kept.** A file is stored only when running the anonymizer over it again leaves it
  unchanged. The stored copy is the re-encoded file.
- **Raw dumps do not stay public.** A file that still holds names, such as a SavedVariables file, or one that was
  edited after anonymizing, is removed from the sharing channel and never stored.
- **Cards show no character, guild or realm name.** The dump does not contain them. The card title is the member's
  Discord display name. The card shows class, race, faction, level, item level, talents, professions, legacy points,
  achievements, and gear with item names.
- **`/character unlink` deletes the stored dump** of your account. A dump posted in the sharing channel is kept as the
  anonymized file with its identity fields, for the project's maintainers to use when supporting that class, and no
  command removes it.

The database has four tables and nothing else:

| Table | Holds |
|---|---|
| `characters` | One row per linked account: the Discord user ID, the stored dump, its identity fields, the link time |
| `samples` | One row per dump posted in the sharing channel (keyed by message and attachment) or shared through the web page (keyed `issue:<number>`): the anonymized dump, identity fields, time |
| `announced` | The tag of each release already announced, and when |
| `boards` | The ID of the coverage message in the sharing channel |

Identity fields are class, race, faction, level, locale, client version, client build, addon version and dump time. The
bot stores no character, guild, realm or player name.

## Dumps shared through the web page

Players can also share from the game or the MCP server through the web page. That path ends in a GitHub issue with the
label `shared-dump`, whose body links a secret gist holding the anonymized dump. The bot reads those issues on the
same poll interval as releases, fetches the gist of each new one, runs it through the same check as a posted file and
stores an accepted dump once, keyed `issue:<number>`. It then posts a short summary in the sharing channel and refreshes
the status line and the board. This import only reads: it never comments on, closes or deletes anything on GitHub.

- **Only the owner's own issues are read.** Anyone can open an issue with that label, so the bot imports an issue
  only when its author and the gist's owner are both the owner of `GITHUB_REPO` (`Piekario` for `Piekario/wow-mcp`).
  It never fetches a link chosen by anyone else.
- **Keep the bot as new as the addon.** A dump from a newer addon can hold a section the running bot has no privacy
  rules for; the bot refuses such a dump and logs `import shared issues` with the issue number and the reason, once.
  Upgrading the bot and restarting it imports the issue.
- **Each issue is looked at once.** A stored issue is skipped from then on. An issue whose gist was not accepted, or
  was not the owner's, is remembered until the bot restarts; a gist that cannot be fetched is tried three times.
- **Request budget.** Each poll costs one list request plus one gist request per new issue. With the default
  interval that is about 12 requests an hour next to the 12 for releases, which fits the 60 an hour that GitHub allows
  without a token; a `GITHUB_TOKEN` is still recommended.
- Needs `SHARE_DUMPS_CHANNEL_ID`; without it nothing is imported.

## Issues from Discord

`/issue` is the one place where the bot writes to GitHub, and it is off until `GITHUB_ISSUE_TOKEN` is set. Use a
fine-grained token limited to this repository with the permission **Issues: read and write** and nothing else; the
token for polling (`GITHUB_TOKEN`) is never used for writing.

- The issue is opened by the token's account with the label `from-discord` and a footer saying where it came from. The
  member's Discord name and ID are not written to GitHub; the bot answers the member privately with the issue's address.
- `@` in the member's text is defused so that it cannot mention GitHub accounts. The title is cut to 120 characters and
  the description to 4000.
- One member can open one issue every 10 minutes, and all members together 20 in 24 hours. The limits are kept in
  memory and start over when the bot restarts.

## Discord application setup

1. In the Discord Developer Portal, create an application and add a bot user. Copy the bot token (`<bot token>` below)
   and keep it in a Secret; the token is shown once.
2. Under **Bot**, enable the **Message Content** intent. It is a privileged intent and the bot needs it to read the
   attachments in the sharing channel. The bot uses no other privileged intent.
3. Under **OAuth2 > URL Generator**, select the scopes `bot` and `applications.commands`, and the bot permissions View
   Channel, Send Messages, Embed Links and Read Message History. Open the generated URL and add the bot to your server.
4. Give the bot **Manage Messages** in the sharing channel only, as a channel permission. Do not grant it server-wide:
   the bot needs it to remove raw dumps and the posts of dumps it has stored. Add **Pin Messages** on the same channel so the coverage board can be
   pinned; without it the board is still posted and kept up to date, only not pinned.
5. Copy the server ID and the channel and role IDs you need. In Discord, enable Developer Mode under Advanced settings,
   then right-click the item and choose Copy ID.

## Configuration

Settings come from the environment only, from `server/cmd/community-bot/config.go`.

| Variable | Default | Meaning |
|---|---|---|
| `DISCORD_BOT_TOKEN` | none, required | Bot token |
| `DISCORD_GUILD_ID` | none, required | The server the commands are registered in |
| `ANNOUNCEMENTS_CHANNEL_ID` | empty | Channel for release announcements; empty turns them off |
| `SHARE_DUMPS_CHANNEL_ID` | empty | Sharing channel; empty turns intake off |
| `TESTER_ROLE_ID` | empty | Role mentioned for prereleases |
| `GITHUB_TOKEN` | empty | Optional; raises the GitHub rate limit for release and shared-dump polling |
| `GITHUB_ISSUE_TOKEN` | empty | Token that may write issues, used only by `/issue`; empty leaves the command unregistered |
| `GITHUB_REPO` | `Piekario/wow-mcp` | Repository whose releases and shared-dump issues are read; its owner is the only trusted issue author |
| `RELEASE_POLL_INTERVAL` | `5m` | How often releases and shared-dump issues are polled; values below `1m` are raised to `1m` |
| `DATABASE_PATH` | `community.db` | SQLite file, created if missing |
| `HEALTH_ADDR` | `:8080` | Address of the health endpoint |

The health endpoint answers `GET /healthz` with 200 while the Discord gateway session is open and 503 otherwise, so
Kubernetes restarts a bot that has lost Discord.

## Running locally

From the `server` directory, with the variables set:

```sh
cd server
export DISCORD_BOT_TOKEN='<bot token>'
export DISCORD_GUILD_ID='<server ID>'
export SHARE_DUMPS_CHANNEL_ID='<sharing channel ID>'
export ANNOUNCEMENTS_CHANNEL_ID='<announcements channel ID>'
export DATABASE_PATH="$PWD/community.db"
go run ./cmd/community-bot
```

Check it with `curl -i http://localhost:8080/healthz`. The community packages and the architecture rules are tested with
`go test ./internal/community/... && go test -run Architecture .`.

## Deploying to Kubernetes

The image is `ghcr.io/piekario/wow-mcp-community-bot`. The workflow
`.github/workflows/community-bot-image.yml` builds it for linux/amd64 and linux/arm64 on every `v*` tag and tags it with
the version and `latest`. It can also be run by hand with a version input. The image is public.

1. Create the Secret once. The chart never creates it and never holds a token. Use placeholders, or write the values
   from a secret manager:

   ```sh
   kubectl create namespace <namespace>
   kubectl -n <namespace> create secret generic wow-mcp-community-bot \
     --from-literal=DISCORD_BOT_TOKEN='<bot token>' \
     --from-literal=GITHUB_TOKEN='<optional GitHub token>'
   ```

   Leave out `GITHUB_TOKEN` to poll GitHub unauthenticated. A SealedSecret with the same name and keys works as well.
   After changing the Secret, run `kubectl -n <namespace> rollout restart deploy/wow-mcp-community-bot`.

2. Write `my-values.yaml` with the IDs from the setup step:

   ```yaml
   config:
     discordGuildId: "<server ID>"
     announcementsChannelId: "<announcements channel ID>"
     shareDumpsChannelId: "<sharing channel ID>"
     testerRoleId: "<tester role ID>"
   ```

3. Install or upgrade with one command:

   ```sh
   helm upgrade --install wow-mcp-community-bot deploy/helm/community-bot \
     -n <namespace> --create-namespace -f my-values.yaml
   ```

   Pin a version with `--set image.tag=<version>`. The default tag is `latest`.

The pod has one replica and the `Recreate` strategy, because SQLite has a single writer and the old pod must release the
database before the new one opens it. Its data is a 1Gi volume at `/data` that survives uninstall and rollback. The
chart creates no Service and no Ingress: nothing connects to the bot except the kubelet probes. The network policy
allows ingress from nothing, and egress only to DNS and TCP 443 outside private ranges; it needs a CNI that enforces
NetworkPolicy. The full value list is in `deploy/helm/community-bot/README.md`.

### Following releases automatically

A dump from a new addon needs a bot of the same release, so the bot should be upgraded with every release.
`deploy/community-bot/auto-update/` does that on the cluster host itself. The host asks GitHub for the newest stable
release and upgrades; nothing outside the host holds a credential for the cluster.

The script expects a checkout of the chart and a values file with a pinned tag on its own line:

```yaml
image:
  tag: "0.23.0"
```

Install it once, as root on the host:

```sh
install -m 0755 wow-mcp-bot-update.sh /usr/local/sbin/wow-mcp-bot-update
install -m 0644 wow-mcp-bot-update.service wow-mcp-bot-update.timer /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now wow-mcp-bot-update.timer
```

Every 15 minutes the timer runs the script, which:

- reads the newest stable release (pre-releases are ignored) and stops unless it is newer than the tag in the values
  file, so a hand-installed development build is never downgraded;
- waits for the next run if the image of that release is not published yet;
- writes the new tag to the values file and runs `helm upgrade --atomic`; when the new pod does not become ready,
  Helm rolls back and the old tag is restored.

Only the image tag changes. A release that changes the chart or needs a new value is still applied by hand. Paths
and names default to `/root/wow-mcp-community-bot` and `wow-mcp-community-bot`; the variables at the top of the
script override them (set them with `Environment=` in a drop-in for the service). `journalctl -u wow-mcp-bot-update`
shows what it did, and `systemctl disable --now wow-mcp-bot-update.timer` turns it off.

## Code layout

Packages under `server/internal/community`:

| Package | Kind | Contents |
|---|---|---|
| `card` | rules | Turns an anonymized dump into a card, a set of dumps into the coverage table and a set of cards into a ranking |
| `intake` | rules | Classifies a file posted for sharing: accepted, raw, tampered, too large or not a dump |
| `releases` | rules | Picks the pending releases, finds a version and shapes the notes for an announcement |
| `help` | rules | The canned answers, loaded from Markdown files embedded in the binary |
| `app` | use cases | Ports and the use cases `Characters`, `ReleaseFeed`, `SharedIssues` and `IssueDesk`; calls no Discord API |
| `store` | adapter | SQLite storage (`modernc.org/sqlite`, no cgo) with the four tables |
| `github` | adapter | Lists releases (conditional requests), shared-dump issues and their gists from the GitHub REST API; opens an issue for `/issue` |
| `discord` | adapter | discordgo session, command handlers, sharing channel, announcer, embeds |

`server/architecture_test.go` enforces the layering. The rule and use case packages (everything except `discord`,
`github` and `store`) may import only the standard library and other `wowmcp` packages. They may not use the network or
run processes, and they may not import an adapter. The rule packages do no I/O and no logging; the adapters do the
Discord, GitHub and database I/O and the logging.

## Editing the canned answers

The answers are Markdown files in `server/internal/community/help/`:

- `topics/*.md` are the answers of `/faq` (and `/install` for `install.md`).
- `tools/*.md` are the answers of `/tool`.

The file name without `.md` is the ID the command takes, for example `topics/share-dump.md` is `/faq share-dump` and
`tools/wow_bags.md` is `/tool wow_bags`. A file has this shape:

```markdown
# Install the server and the addon
> One line shown in the autocomplete list, at most 100 characters.

The body, Markdown, at most 1500 characters.
```

- The first non-empty line must be `# ` followed by the title. Without it the bot does not start.
- The `> ` summary line is optional.
- The rest of the file is the body, shown as the embed description.

The files are embedded with `go:embed`, so an edit takes effect after the image is rebuilt and deployed.
`go test ./internal/community/help/...` checks the title, the length limits and the required topics.
