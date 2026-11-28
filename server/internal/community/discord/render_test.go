// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/card"
	"wowmcp/internal/community/help"
	"wowmcp/internal/community/releases"
	"wowmcp/internal/sharedump"
)

func sampleCard() card.Card {
	return card.Card{
		Class: "Warlock", Race: "Orc", Faction: "Horde", Level: 80,
		ItemLevel: 245.4, HasItemLevel: true,
		Talents:      card.Talents{Trees: []card.TalentTree{{Name: "Affliction", Points: 12}, {Name: "Demonology", Points: 5}, {Name: "Destruction", Points: 0}}, MainTree: "Affliction"},
		Gear:         []card.GearPiece{{Slot: "Head", Name: "Helm of Testing", Quality: 4, ItemLevel: 251}, {Slot: "Back", Name: "Plain Cloak"}},
		Professions:  []card.Profession{{Name: "Alchemy", Rank: 375, Max: 450}},
		Legacy:       card.Legacy{Known: true, Earned: 12, Spent: 7},
		Achievements: card.Achievements{Known: true, Points: 1210, Completed: 133},
		Client:       card.Client{Version: "3.3.5", Build: "12340", Locale: "enUS"},
		DumpedAt:     1767225600,
	}
}

func sampleRelease(truncated, pre bool) releases.Announcement {
	return releases.Announcement{
		Release: releases.Release{
			Tag: "v0.22.0", Name: "0.22.0", URL: "https://example.test/releases/v0.22.0",
			PublishedAt: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC), Prerelease: pre,
		},
		Notes: "- Added the community bot\n- Fixed a crash", Truncated: truncated, MentionTester: pre,
		Links: []releases.Link{{Label: "GitHub", URL: "https://example.test/releases/v0.22.0"}, {Label: "npm", URL: "https://example.test/npm"}},
	}
}

func TestRenderGolden(t *testing.T) {
	sparse := card.Card{Class: "Priest", Level: 12}
	cov := card.Coverage{
		Classes: []card.ClassCoverage{{Class: "Mage", Dumps: 3, MaxLevel: 80}, {Class: "Priest"}, {Class: "Rogue", Dumps: 1, MaxLevel: 41}},
		Locales: []string{"deDE", "enUS"}, Builds: []string{"12340"}, Total: 4,
	}
	shared := sharedump.Shared{
		Identity: sharedump.Identity{Class: "Mage", Race: "Gnome", Level: 70, ClientBuild: "12340", Locale: "enUS"},
		Report:   sharedump.Report{Sections: []string{"character", "gear", "talents"}},
	}
	cases := []struct {
		name  string
		embed *discordgo.MessageEmbed
	}{
		{"card_full", renderCard(sampleCard(), "Kasia")},
		{"card_sparse", renderCard(sparse, "Tomek")},
		{"coverage", renderCoverage(cov)},
		{"coverage_empty", renderCoverage(card.Coverage{})},
		{"release_stable", renderRelease(sampleRelease(false, false))},
		{"release_truncated_prerelease", renderRelease(sampleRelease(true, true))},
		{"help_entry", renderHelp(help.Entry{ID: "install", Title: "Install", Body: "1. Download.\n2. Run."})},
		{"summary", renderSummary(shared)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { assertGolden(t, c.name, c.embed) })
	}
}

func TestFitEmbedLimits(t *testing.T) {
	e := &discordgo.MessageEmbed{Title: strings.Repeat("t", 300), Description: strings.Repeat("d", 5000)}
	for i := 0; i < 30; i++ {
		e.Fields = append(e.Fields, &discordgo.MessageEmbedField{Name: "n", Value: strings.Repeat("v", 1500)})
	}
	fitEmbed(e)
	if runeLen(e.Title) > maxTitle || runeLen(e.Description) > maxDescription {
		t.Errorf("title/description not cut: %d/%d", runeLen(e.Title), runeLen(e.Description))
	}
	if len(e.Fields) > maxFields {
		t.Errorf("fields = %d", len(e.Fields))
	}
	if n := embedSize(e); n > maxEmbedTotal {
		t.Errorf("total = %d", n)
	}
	for _, f := range e.Fields {
		if runeLen(f.Value) > maxFieldValue {
			t.Fatalf("field value = %d", runeLen(f.Value))
		}
	}
}

func TestTruncate(t *testing.T) {
	for _, c := range []struct {
		in   string
		max  int
		want string
	}{
		{"short", 10, "short"},
		{"abcdefghij", 5, "abcd…"},
		{"zażółć gęślą", 6, "zażół…"},
		{"x", 0, ""},
	} {
		if got := truncate(c.in, c.max); got != c.want {
			t.Errorf("truncate(%q,%d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
}

func TestRenderCardNeverPrintsDumpNames(t *testing.T) {
	e := renderCard(sampleCard(), "Kasia")
	if e.Title != "Kasia" {
		t.Errorf("title = %q", e.Title)
	}
}
