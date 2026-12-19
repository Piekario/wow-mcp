# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

"""Manufacture shared-format test inputs from the synthetic addon API harness.

No player-shared file is an input. Versions, locales and public game catalogue IDs
are test cases; character telemetry and free text are invented.
"""
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "server/testdata/shared"
CASES = [
    ("hunter-addon070", "Hunter", 22, "", "0.7.0", "0.20.0"),
    ("hunter-enUS-addon0110", "Hunter", 23, "enUS", "0.11.0", "0.20.0"),
    ("rogue-esES-addon02201", "Rogue", 20, "esES", "0.22.0.1", "0.22.0-test1"),
    ("rogue-frFR-addon0231", "Rogue", 20, "frFR", "0.23.1", None),
    ("rogue-enUS-addon0220", "Rogue", 20, "enUS", "0.22.0", None),
    ("warlock-enUS-addon0220", "Warlock", 20, "enUS", "0.22.0", None),
    ("paladin-enUS-addon0231", "Paladin", 20, "enUS", "0.23.1", None),
    ("mage-esES-addon0231", "Mage", 20, "esES", "0.23.1", None),
    ("hunter-enUS-addon02201", "Hunter", 20, "enUS", "0.22.0.1", None),
]


def documents():
    ids = [int(x) for x in re.findall(r"(\d+): true", (ROOT / "server/internal/game/legacy/challenge_ids.go").read_text())]
    result = {}
    for suffix, cls, level, locale, addon, server in CASES:
        char = {"class": cls, "classToken": cls.upper(), "race": "Night Elf" if cls == "Hunter" else "Human", "raceToken": "NightElf" if cls == "Hunter" else "Human", "faction": "Alliance", "level": level,
                "clientVersion": "1.60.1", "clientBuild": "70938", "addonVersion": addon}
        if locale:
            char["locale"] = locale
        snap = {"addonVersion": addon, "character": char, "dumpedAt": 1700000000,
                "equipment": [{"slot": "shoulder", "name": "Canvas Shoulderpads" if addon == "0.7.0" else "Patched Leather Shoulderpads", "quality": 0, "itemLevel": 20}],
                "professions": [{"name": n, "rank": rank, "maxRank": maximum} for n, rank, maximum in
                                [("Mining", 60, 150), ("Skinning", 75, 75), ("Fishing", 1, 75), ("Cooking", 10, 75), ("First Aid", 50, 75)]],
                "talents": {"trees": [{"name": n, "points": points} for n, points in [("Beast Mastery", 14), ("Marksmanship", 0), ("Survival", 0)]]}}
        if addon not in ("0.7.0", "0.11.0"):
            snap["dungeons"] = {"activities": [{"id": 1, "name": "Synthetic Dungeon", "category": "Synthetic Localized Category", "categoryID": 2, "minLevel": 10, "maxLevel": 60, "maxPlayers": 5}], "lfg": [], "lockouts": []}
            snap["achievements"] = {"list": [{"id": i, "name": f"Synthetic Challenge {index}", "completed": False} for index, i in enumerate(ids)]}
            snap["legacy"] = {"configs": []}
        doc = {"format": "wow-mcp-shared-dump", "formatVersion": 1, "character": {k: v for k, v in char.items() if k not in ("classToken", "raceToken")},
               "report": {"sections": sorted(k for k in snap if k not in ("addonVersion", "dumpedAt"))}, "snapshot": snap, "source": "addon " + addon}
        if server:
            doc["serverVersion"] = server
        result[f"synthetic-{suffix}.json"] = doc
    return result


if __name__ == "__main__":
    import sys
    expected = documents()
    check = sys.argv[1:] == ["--check"]
    if sys.argv[1:] and not check:
        raise SystemExit("usage: generator [--check]")
    if check and {p.name for p in OUT.glob("*.json")} != set(expected):
        raise SystemExit("unexpected fixture inventory: " + str(OUT.relative_to(ROOT)))
    for name, value in expected.items():
        data = json.dumps(value, indent=2, ensure_ascii=False) + "\n"
        path = OUT / name
        if check:
            if not path.exists() or path.read_text() != data:
                raise SystemExit("synthetic fixture differs: " + str(path.relative_to(ROOT)))
        else:
            path.write_text(data)
