// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package card

import (
	"testing"

	"wowmcp/internal/fixtures"
	"wowmcp/internal/snapshot"
)

func TestBuildFromSharedDumps(t *testing.T) {
	cases := []struct {
		file       string
		level      int64
		slot, name string
		quality    int64
		itemLevel  int64
		loc        string
		addon      string
	}{
		{"shared/wow-mcp-dump-hunter-22-20261115-224301.json", 22, "shoulder", "Canvas Shoulderpads", 0, 20, "", "0.7.0"},
		{"shared/wow-mcp-dump-hunter-23-enUS-20261116-144942.json", 23, "shoulder", "Patched Leather Shoulderpads", 0, 20, "enUS", "0.11.0"},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			c := Build(fixtures.Shared(t, tc.file))
			if c.Class != "Hunter" || c.Race != "Night Elf" || c.Faction != "Alliance" || c.Level != tc.level {
				t.Fatalf("identity = %+v", c)
			}
			if len(c.Gear) == 0 || c.Gear[0] != (GearPiece{Slot: tc.slot, Name: tc.name, Quality: tc.quality, ItemLevel: tc.itemLevel}) {
				t.Errorf("gear = %+v", c.Gear)
			}
			if !c.HasItemLevel || c.ItemLevel <= 0 {
				t.Errorf("item level = %v, %v", c.ItemLevel, c.HasItemLevel)
			}
			if len(c.Professions) != 5 || c.Professions[0] != (Profession{Name: "Mining", Rank: 62, Max: 150}) {
				t.Errorf("professions = %+v", c.Professions)
			}
			if c.Client.Version != "1.60.1" || c.Client.Build != "70938" || c.Client.Locale != tc.loc || c.Client.AddonVersion != tc.addon {
				t.Errorf("client = %+v", c.Client)
			}
			if len(c.Talents.Trees) != 3 || c.Talents.MainTree == "" || c.DumpedAt == 0 {
				t.Errorf("talents = %+v, dumpedAt = %d", c.Talents, c.DumpedAt)
			}
			if c.Legacy.Known || c.Achievements.Known {
				t.Errorf("sections absent from the dump must stay unknown: %+v %+v", c.Legacy, c.Achievements)
			}
		})
	}
}

func TestBuildTalentSplit(t *testing.T) {
	c := Build(fixtures.Shared(t, "shared/wow-mcp-dump-hunter-23-enUS-20261116-144942.json"))
	want := Talents{Trees: []TalentTree{{"Beast Mastery", 14}, {"Marksmanship", 0}, {"Survival", 0}}, MainTree: "Beast Mastery"}
	if len(c.Talents.Trees) != 3 || c.Talents.Trees[0] != want.Trees[0] || c.Talents.MainTree != want.MainTree {
		t.Errorf("talents = %+v, want %+v", c.Talents, want)
	}
}

func TestBuildEmptySnapshot(t *testing.T) {
	for _, s := range []snapshot.Snapshot{nil, {}, {"character": "bad", "equipment": 3}} {
		c := Build(s)
		if c.Class != "" || c.Level != 0 || c.HasItemLevel || len(c.Gear) != 0 || len(c.Professions) != 0 ||
			c.Legacy.Known || c.Achievements.Known || len(c.Talents.Trees) != 0 || c.Client != (Client{}) {
			t.Errorf("Build(%v) = %+v, want empty card", s, c)
		}
	}
}

func TestBuildLegacyAndAchievements(t *testing.T) {
	s := snapshot.Snapshot{
		"legacy": map[string]any{"configs": []any{map[string]any{
			"name":       "Legacy",
			"currencies": []any{map[string]any{"currencyID": int64(1), "available": int64(2), "spent": int64(5), "totalEarned": int64(7)}},
		}}},
		"achievements": map[string]any{"points": int64(120), "completed": int64(33)},
	}
	c := Build(s)
	if c.Legacy != (Legacy{Known: true, Earned: 7, Spent: 5}) {
		t.Errorf("legacy = %+v", c.Legacy)
	}
	if c.Achievements != (Achievements{Known: true, Points: 120, Completed: 33}) {
		t.Errorf("achievements = %+v", c.Achievements)
	}
}
