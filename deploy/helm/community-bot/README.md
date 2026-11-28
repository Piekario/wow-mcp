# community-bot Helm chart

Deploys the wow-mcp Discord community bot: one pod (strategy `Recreate`, SQLite has a single
writer), a 1Gi volume at `/data`, no Service and no Ingress. The bot only opens outbound
connections (Discord gateway, api.github.com) and serves `GET /healthz` for the probes.

The image is `ghcr.io/piekario/wow-mcp-community-bot`, built by
`.github/workflows/community-bot-image.yml` on every `v*` tag.

## Install

1. Create the Secret once. The chart never creates it and never holds a token:

   ```bash
   kubectl create namespace <namespace>
   kubectl -n <namespace> create secret generic wow-mcp-community-bot \
     --from-literal=DISCORD_BOT_TOKEN=<discord-bot-token> \
     --from-literal=GITHUB_TOKEN=<optional-github-token>
   ```

   `GITHUB_TOKEN` is optional (omit the flag to poll GitHub unauthenticated). Env from a Secret
   is read at pod start: after changing it run
   `kubectl -n <namespace> rollout restart deploy/wow-mcp-community-bot`.

2. Write `my-values.yaml`:

   ```yaml
   config:
     discordGuildId: "123456789012345678"   # required
     announcementsChannelId: "..."
     shareDumpsChannelId: "..."
     testerRoleId: "..."
   ```

3. Install or upgrade (same command):

   ```bash
   helm upgrade --install wow-mcp-community-bot deploy/helm/community-bot \
     -n <namespace> --create-namespace -f my-values.yaml
   ```

   Pin a version with `--set image.tag=1.2.3` (default: the chart's `appVersion`, `latest`).

## Roll back

```bash
helm -n <namespace> history wow-mcp-community-bot
helm -n <namespace> rollback wow-mcp-community-bot <revision>
```

The volume is annotated `helm.sh/resource-policy: keep`, so rollback and uninstall leave the
database in place. Delete the PVC by hand only when the data is not needed.

## Values

| Key | Default | Description |
|---|---|---|
| `image.repository` | `ghcr.io/piekario/wow-mcp-community-bot` | Image repository |
| `image.tag` | `""` | Image tag; empty uses `appVersion` |
| `image.pullPolicy` | `IfNotPresent` | |
| `imagePullSecrets` | `[]` | Names of docker-registry Secrets (the image is public) |
| `existingSecret` | `wow-mcp-community-bot` | Existing Secret with `DISCORD_BOT_TOKEN` (required), `GITHUB_TOKEN` (optional) and `GITHUB_ISSUE_TOKEN` (optional, turns `/issue` on) |
| `config.discordGuildId` | `""` | `DISCORD_GUILD_ID`. Required: rendering fails when empty |
| `config.announcementsChannelId` | `""` | `ANNOUNCEMENTS_CHANNEL_ID` |
| `config.shareDumpsChannelId` | `""` | `SHARE_DUMPS_CHANNEL_ID` |
| `config.testerRoleId` | `""` | `TESTER_ROLE_ID` |
| `config.githubRepo` | `Piekario/wow-mcp` | `GITHUB_REPO` polled for releases |
| `config.releasePollInterval` | `5m` | `RELEASE_POLL_INTERVAL` |
| `config.databasePath` | `/data/community.db` | `DATABASE_PATH`; keep it under `/data` |
| `config.healthAddr` | `:8080` | `HEALTH_ADDR`; the probes use its port |
| `persistence.storageClass` | `""` | Empty = cluster default |
| `persistence.size` | `1Gi` | Size of the `/data` volume |
| `resources` | 20m/32Mi requests, 200m/128Mi limits | Container resources |
| `networkPolicy.enabled` | `true` | Deny all ingress; egress only to DNS (53) and TCP 443 outside private ranges. Needs an enforcing CNI |

The pod runs as 65532 with a read-only root filesystem, no capabilities and the `RuntimeDefault`
seccomp profile; `fsGroup: 65532` makes the volume writable.
