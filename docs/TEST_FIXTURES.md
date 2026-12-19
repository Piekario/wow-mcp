# Synthetic fixture provenance

Current regression inputs contain no retained player recordings. Historical game-validation statements in the
changelog describe past observations; they do not describe the provenance of the replacement fixtures.

- `addon/tests/run_addon.py` drives the actual addon with fixed API stubs and invented `SampleHero` identity.
  It produces `server/testdata/WowMcp*.lua`, `testdata/ingame/` shares and scrub cases.
- `addon/tests/build_historical_fixtures.py` constructs minimal historical-format scenarios from literals and loops,
  without reading recordings: addon 0.7.0 parser/grid/bags/flight/trainer diagnostics, addon 0.11.0 reload/logout
  periods, addon 0.5.0 unloaded signals, and a manufactured oversized probe. Identity, clock, balances, XP, free text
  and sample telemetry are invented. Public game vocabulary/IDs are retained where regression contracts need them.
- `addon/tests/build_shared_fixtures.py` constructs class/locale/version shared envelopes and public catalogue-ID
  challenge scenarios. It reads only the checked-in Legacy challenge catalogue, never a submitted dump.
- `fixtures.Real`, `Real0110`, `RealUnloaded` and the `golden/real` directory are compatibility names. Their sources
  are now synthetic. The current golden diagnostic scenario uses the addon API mock with an intentionally old
  version. Regenerate expected outputs with `cd server && go test -run Golden -update .` and inspect the diff.
- `worker/test/sample.json` comes from the same synthetic historical fixture via
  `cd server && go test ./internal/sharedump -run EndpointFiles -update`.

The Go privacy regression runs both standalone constructors with `--check`. They verify the full expected file
inventory and bytes, so an imported recording cannot silently replace or join these fixtures. No private identifier
is committed as a denylist. Python 3 is required for this provenance check.

When a bug is reported with a player dump, reproduce its relevant structure and boundary behavior with an invented,
minimal case. Preserve diagnostic/parser/regression assertions rather than copying the original telemetry.

This change concerns the current tree. It does not erase existing Git history, tags, releases, npm archives, CI
artifacts or caches. Inventory and any removal from earlier distribution require separate authorization.
