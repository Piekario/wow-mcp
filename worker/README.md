# Upload endpoint for shared dumps

A Cloudflare Worker that lets players share an anonymized dump without a GitHub account
(`wow_send_shared_dump`, `wow-mcp --share-dump --send`). What it checks and limits: [docs/SHARING_DUMPS.md](../docs/SHARING_DUMPS.md#sending-without-a-github-account).

`GET /` is the sharing page. The game's `/mcp share` gives one address, `https://share.piekasz.tv/#<blob>`: the page moves
the text after the `#` (which a browser sends nowhere) into its box, and the player adds an optional note and presses Share.
The same text, or the whole address, can also be pasted into the box.
The page posts `{"blob": "<text>", "note"?}` to `/dumps`. A blob is `WowMcpDump1!` + base64 of deflate-compressed JSON + `!`
(raw deflate, zlib or gzip are detected; whitespace is ignored; at most 5 MB unpacked). A damaged or cut blob answers
`400 {"error", "form"}`; a decoded blob goes through the same checks as `dump`.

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
