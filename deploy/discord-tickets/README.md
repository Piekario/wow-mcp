# Discord Tickets for the community server

Private support tickets on the wow-mcp Discord, run with [Discord Tickets](https://github.com/discord-tickets/bot) (v4) on the
project's k3s cluster. Public questions stay in the `#help` and `#bug-reports` forums; tickets are for things that should not be
public, such as a dump with personal data or a report about another member.

## Layout

```
chart/      Helm chart: bot (SQLite on a local-path volume, one replica, Recreate) and its own cloudflared
terraform/  namespace, dedicated Cloudflare Tunnel and DNS record, Secrets, the Helm release
```

The settings panel is served at `https://<hostname>` (default `tickets.piekasz.tv`) through the tunnel; nothing is exposed on the
server's IP.

## One-time setup

1. In the [Discord Developer Portal](https://discord.com/developers/applications) create an application, add a bot, turn on the
   Presence, Server Members and Message Content intents and turn off "Public Bot". Add the OAuth2 redirect
   `https://<hostname>/auth/callback`.
2. On the server, next to this file, create `terraform/secrets.auto.tfvars` (git-ignored):

   ```hcl
   cloudflare_api_token  = "..."   # Account > Cloudflare Tunnel > Edit, Zone > DNS > Edit
   cloudflare_account_id = "..."
   discord_token         = "..."
   discord_secret        = "..."
   super_users           = "<your Discord user ID>"
   ```

3. `cd terraform && tofu init && tofu apply`.
4. Invite the bot from the panel and set up a ticket category there.

## Data

The database is `database.db` on the `discord-tickets-data` volume (kept when the release is removed). It is encrypted with
`ENCRYPTION_KEY`, which Terraform generates once and keeps in its state: back up `terraform.tfstate` together with the database,
because a lost key makes the tickets unreadable.
