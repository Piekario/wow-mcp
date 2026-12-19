# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

"""Build deliberately invented, minimal historical-format regression snapshots.

No player recordings are inputs. Numeric samples exercise arithmetic and boundary
contracts; item/spell/zone names are public game vocabulary. Historical addon versions and regression contracts are retained; identities,
clocks, telemetry and free text are deliberately manufactured.
"""
import copy
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "server/testdata/historical"
OUT.mkdir(exist_ok=True)
AT = 1700000000
NAME = "HistoricalHero"
REALM = "Synthetic Realm"


def item(name, **fields):
    return {"name": name, "count": 1, "quality": 1, "sellPrice": 0, **fields}


def snapshot():
    arrows = [item("Sharp Arrow", id=2515, count=200, type="Projectile", subType="Arrow") for _ in range(10)]
    pack = [item("Sharp Arrow", id=2515, count=100, type="Projectile", subType="Arrow"),
            item("Refreshing Spring Water", id=159, count=10, type="Consumable", subType="Drink"),
            item("Blood Sausage", id=3220, count=3, type="Consumable", subType="Food & Drink"),
            item("Scroll of Agility", id=3012, type="Consumable"),
            item("Hearthstone", id=6948), item("Light Feather", id=17056, type="Reagent", count=2), item("Blump Family Fishing Pole", equipLoc="INVTYPE_2HWEAPON", subType="Fishing Poles"),
            item("Mining Pick", id=2901), item("Skinning Knife", id=7005),
            item("Parker's Lunch", id=725, type="Quest"), item("An Unsent Letter", id=2874, type="Quest"),
            item("Coarse Stone", id=2836, type="Trade Goods", sellPrice=10),
            item("Pattern: Rugged Leather Pants", quality=2, type="Recipe", sellPrice=10),
            item("Pattern: Totemic Leather Armor", quality=3, type="Recipe", sellPrice=10)]
    nodes = [{"tree": tree, "name": f"Synthetic Talent {tree}-{row}-{col}",
              "spellID": 100000 + tree_index * 100 + row * 4 + col,
              "description": "Invented regression talent.", "rank": 0, "maxRank": 5,
              "row": row, "column": col, "posX": col * 100, "posY": row * 100}
             for tree_index, tree in enumerate(["Beast Mastery", "Marksmanship", "Survival"])
             for row in range(1, 8) for col in range(1, 5)]
    zones = ["Westfall", "Redridge Mountains", "Duskwood", "Loch Modan", "Wetlands", "Dun Morogh", "Stormwind City"]
    flights = [{"name": name, "zone": "Eastern Kingdoms", "state": "REACHABLE"}
               for name in ["Sentinel Hill, Westfall", "Lakeshire, Redridge", "Darkshire, Duskwood", "Thelsamar, Loch Modan",
                            "Menethil Harbor, Wetlands", "Ironforge, Dun Morogh", "Stormwind, Elwynn"]]
    flights += [{"name": f"Synthetic Flight Point {i}", "zone": "Eastern Kingdoms", "state": "REACHABLE"} for i in range(10)]
    abilities = [("Arcane Resistance", "Rank 1"), ("Cower", "Rank 1"), ("Faster Attack", "V"),
                 ("Fire Resistance", "Rank 1"), ("Frost Resistance", "Rank 1"), ("Great Stamina", "Rank 3"),
                 ("Growl", "Rank 3"), ("Natural Armor", "Rank 3"), ("Nature Resistance", "Rank 1"), ("Shadow Resistance", "Rank 1")]
    return {
        "addonVersion": "0.7.0", "dumpedAt": AT, "dumpedAtText": "synthetic clock",
        "character": {"name": NAME, "realm": REALM, "addonVersion": "0.7.0", "class": "Hunter", "classToken": "HUNTER",
                      "race": "Night Elf", "raceToken": "NightElf", "faction": "Alliance", "level": 22,
                      "xp": 10000, "xpMax": 20000, "moneyCopper": 40000, "zone": "Westfall", "maxQuests": 25},
        "bags": [{"index": 0, "size": 28, "free": 14, "name": "Synthetic Backpack", "items": pack},
                 {"index": 1, "size": 10, "free": 0, "name": "Synthetic Quiver", "items": arrows}],
        "equipment": [{"slot": "ranged", "name": "Synthetic Bow", "type": "Weapon", "subType": "Bows", "equipLoc": "INVTYPE_RANGED"}],
        "stats": {"healthMax": 500, "manaMax": 250},
        "spells": [{"id": 200000 + i, "name": f"Synthetic Spell {i}"} for i in range(52)],
        "talents": {"source": "classic", "spent": 0, "unspent": 13, "points": [], "nodes": nodes,
                    "trees": [{"name": tree, "points": 0} for tree in ["Beast Mastery", "Marksmanship", "Survival"]]},
        "professions": [{"name": "Mining", "rank": 60, "maxRank": 150}, {"name": "Skinning", "rank": 75, "maxRank": 75}, {"name": "Fishing", "rank": 1, "maxRank": 75}],
        "reputation": [{"name": "Stormwind", "standing": "Friendly", "standingID": 5, "value": 5000, "floor": 3000, "topValue": 9000},
                       {"name": "Darnassus", "standing": "Honored", "standingID": 6, "value": 10000, "floor": 9000, "topValue": 21000}],
        "quests": [{"id": 300000 + i, "title": "A Free Lunch" if i == 0 else f"Synthetic Quest {i}", "zone": zone,
                    "level": 22, "complete": False, "objectives": [{"text": "Deliver Parker's Lunch"}] if i == 0 else [], "rewards": {}} for i, zone in enumerate(zones + ["Darkshore", "The Deadmines"])],
        "flightPaths": {"capturedAt": AT, "nodes": flights + [{"name": "zzOLDSynthetic Retired Point", "zone": "Eastern Kingdoms"}]},
        "pet": {"exists": True, "name": "SyntheticPet", "family": "Cat", "level": 22, "xp": 100, "xpMax": 1000,
                "foodTypes": ["Meat", "Fish"], "abilities": [{"name": n, "rank": r} for n, r in abilities] + [{"name": "Follow", "rank": "Pet Command"}], "actionBar": []},
        "trainer": {"capturedAt": AT, "services": [{"name": "Growl", "rank": "Rank 3", "category": "used", "costCopper": 1}]},
        "auras": [{"name": "Aspect of the Cheetah", "id": 5118}, {"name": "Might of Stormwind", "duration": 3600, "expiresAt": AT + 3540},
                  {"name": "Power Word: Fortitude", "duration": 120, "expiresAt": AT + 120},
                  {"name": "Mark of the Wild", "duration": 60, "expiresAt": AT + 60}],
        "played": {"totalSeconds": 20000, "levelSeconds": 1000},
        "loot": {"since": AT - 100, "items": []}, "xpGains": {"since": AT - 100, "total": 0},
        "errors": [], "completedQuests": [], "recipes": {},
    }


def documents():
    first = snapshot()
    second = copy.deepcopy(first)
    second["addonVersion"] = second["character"]["addonVersion"] = "0.11.0"
    second["dumpedAt"] = AT + 86400
    second["character"]["level"] = 23
    second["flightPaths"]["nodes"] = second["flightPaths"]["nodes"][:-1]
    second["loot"] = {"since": AT + 86390, "items": []}
    second["xpGains"] = {"since": AT + 86390, "total": 0, "kills": {"count": 0, "xp": 0}}
    unloaded = {"addonVersion": "0.5.0", "dumpedAt": AT - 3600,
                "character": {"name": NAME, "realm": REALM}, "bags": [{"size": 0, "items": []}],
                "equipment": [], "spells": [], "stats": {"healthMax": 0}}
    probe = {"capturedAt": AT, "capturedAgeMinutes": 0, "snapshot": first,
             "probe": {"events": {name: False for name in ("AUCTION_ITEM_LIST_UPDATE", "AUCTION_OWNED_LIST_UPDATE", "BROWSE_RESULTS_ADDED", "BROWSE_RESULTS_UPDATED", "CRAFT_SHOW", "CRAFT_UPDATE", "TRADE_SKILL_UPDATE")}, "samples": [{"api": f"SyntheticAPI{i}", "result": "Invented diagnostic sample " * 20} for i in range(120)]}}
    return {"synthetic-addon070.json": first, "synthetic-addon0110.json": second,
            "synthetic-unloaded-addon050.json": unloaded, "synthetic-probe-addon070.json": probe}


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
