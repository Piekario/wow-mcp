// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"errors"
	"testing"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/card"
)

func rankedRig(t *testing.T) *rig {
	r := newRig(t)
	c := sampleCard()
	c.PlayedSeconds = 90000
	r.chars.ranking = []card.Standing{
		{Rank: 1, ID: "u1", Card: c, Value: 90000},
		{Rank: 1, ID: "u2", Card: c, Value: 90000},
		{Rank: 3, ID: "u3", Card: c, Value: 3600},
	}
	return r
}

func TestLeaderboardDefaultsToLevel(t *testing.T) {
	r := rankedRig(t)
	r.bot.handleInteraction(t.Context(), command(cmdLeaderboard))
	if len(r.chars.rankedBy) != 1 || r.chars.rankedBy[0] != card.ByLevel {
		t.Fatalf("asked for %v", r.chars.rankedBy)
	}
	if _, embeds := finalMessage(t, r.s); embeds != 1 {
		t.Fatalf("embeds = %d", embeds)
	}
}

func TestLeaderboardPassesTheMetricAndMatchesGolden(t *testing.T) {
	r := rankedRig(t)
	r.bot.handleInteraction(t.Context(), command(cmdLeaderboard, opt(optBy, discordgo.ApplicationCommandOptionString, "played")))
	if r.chars.rankedBy[0] != card.ByPlayed {
		t.Fatalf("asked for %v", r.chars.rankedBy)
	}
	assertGolden(t, "leaderboard", renderLeaderboard(card.ByPlayed, r.chars.ranking))
}

func TestLeaderboardEmptyIsPrivate(t *testing.T) {
	r := newRig(t)
	r.bot.handleInteraction(t.Context(), command(cmdLeaderboard))
	if len(r.s.followups) != 1 || r.s.followups[0].Flags != discordgo.MessageFlagsEphemeral {
		t.Fatalf("followups = %+v", r.s.followups)
	}
}

func TestLeaderboardErrorIsGeneric(t *testing.T) {
	r := rankedRig(t)
	r.chars.err = errors.New("boom")
	r.bot.handleInteraction(t.Context(), command(cmdLeaderboard))
	if len(r.s.followups) != 1 || r.s.followups[0].Content != genericFailure {
		t.Fatalf("followups = %+v", r.s.followups)
	}
}
