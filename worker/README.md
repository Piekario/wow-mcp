# Upload endpoint for shared dumps

A Cloudflare Worker that lets players share an anonymized dump without a GitHub account
(`wow_send_shared_dump`, `wow-mcp --share-dump --send`). What it checks and limits: [docs/SHARING_DUMPS.md](../docs/SHARING_DUMPS.md#sending-without-a-github-account).

`POST /dumps` with `{"dump": <the file wow_share_dump wrote>, "note": "optional"}` answers `201 {"issue", "number"}`,
`200 {"issue", "duplicate": true}` for a file sent before, or an error with `{"error", "problems"?, "form"?}`.

## Test

```sh
npm test
```

`src/rules.json` and `test/sample.json` come from the server: `cd ../server && go test ./internal/sharedump -run EndpointFiles -update`.

## Deploy

```sh
npx wrangler@4 login
npx wrangler@4 kv namespace create SHARES     # put the id into wrangler.toml
npx wrangler@4 secret put GITHUB_TOKEN        # a classic token with public_repo, gist and project
npx wrangler@4 deploy
```

The repository, label, project and daily limit are `[vars]` in `wrangler.toml`.
