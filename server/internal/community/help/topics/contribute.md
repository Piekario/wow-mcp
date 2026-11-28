# Contribute code, docs or tests
> Fork, branch, run the checks, open a pull request.

The rules: the addon stays read-only, the server never writes in the game folder, and everything is in English.

1. Fork the repository and branch from `main`. Name the branch after the change, for example `fix/flight-zone-names`.
2. Keep the change focused: one fix or feature per pull request.
3. Run `make test`. It needs Go 1.25 or newer, Python 3 with `lupa`, `luacheck`, and `shellcheck`.
4. Add an entry to `CHANGELOG.md` under the next version.
5. Open a pull request against `main`. CI must pass on Linux, macOS and Windows.

A dump from a class, faction, client or language nobody has tested yet is one of the most useful contributions, and needs no code. See the share-dump answer.
