# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.
"""Check scrub fixture provenance from literal invented addon-harness inputs.

The Lua harness checks actual scrub output; Go's parity test independently checks
that output against the server scrubber. This check needs only Python's stdlib.
"""
import ast
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def check():
    wanted = {"SCRUB_SECRETS", "SCRUB_REALMS", "SCRUB_TEXTS", "SCRUB_TOOLTIPS"}
    source = ast.parse((ROOT / "addon/tests/run_addon.py").read_text(encoding="utf-8"))
    inputs = {}
    for node in source.body:
        if isinstance(node, ast.Assign):
            for target in node.targets:
                if isinstance(target, ast.Name) and target.id in wanted:
                    inputs[target.id] = ast.literal_eval(node.value)
    assert set(inputs) == wanted, "scrub inputs must remain explicit literals"
    fixture = json.loads((ROOT / "server/testdata/ingame/scrub_cases.json").read_text(encoding="utf-8"))
    assert fixture["secrets"] == inputs["SCRUB_SECRETS"], "scrub secrets provenance differs"
    assert fixture["realms"] == inputs["SCRUB_REALMS"], "scrub realms provenance differs"
    for key, name in [("texts", "SCRUB_TEXTS"), ("tooltips", "SCRUB_TOOLTIPS")]:
        assert [case["text"] for case in fixture[key]] == inputs[name], "scrub input provenance differs"
    assert inputs["SCRUB_TEXTS"][0] == "SampleHero samplehero SAMPLEHERO; SampleHeroic stays."
    assert fixture["texts"][0]["clean"] == "Player Player Player; SampleHeroic stays."


if __name__ == "__main__":
    if sys.argv[1:] != ["--check"]:
        raise SystemExit("usage: check_scrub_fixture.py --check")
    check()
