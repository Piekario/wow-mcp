// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/app"
)

func compareCommand(opts ...*discordgo.ApplicationCommandInteractionDataOption) *discordgo.Interaction {
	i := command(cmdCompare, opts...)
	d := i.Data.(commandData)
	d.Resolved = &discordgo.ApplicationCommandInteractionDataResolved{Members: map[string]*discordgo.Member{
		"u2": {Nick: "Marek"}, "u3": {Nick: "Ola"},
	}}
	i.Data = d
	return i
}

func userOpt(name, id string) *discordgo.ApplicationCommandInteractionDataOption {
	return opt(name, discordgo.ApplicationCommandOptionUser, id)
}

func TestCompareBothLinked(t *testing.T) {
	r := newRig(t)
	r.chars.byUser = map[string]app.Linked{"u1": {Card: sampleCard()}, "u2": {Card: sampleCard()}}

	r.bot.handleInteraction(t.Context(), compareCommand(userOpt(optUser, "u2")))

	if r.s.responses[0].Data.Flags == discordgo.MessageFlagsEphemeral {
		t.Error("deferral is private")
	}
	if _, embeds := finalMessage(t, r.s); embeds != 1 {
		t.Errorf("embeds=%d", embeds)
	}
}

func TestCompareSameMember(t *testing.T) {
	r := newRig(t)

	r.bot.handleInteraction(t.Context(), compareCommand(userOpt(optUser, "u1")))

	if len(r.s.followups) != 1 || r.s.followups[0].Content != "Pick two different members." {
		t.Errorf("followups=%+v", r.s.followups)
	}
}

func TestCompareNotLinked(t *testing.T) {
	r := newRig(t)
	r.chars.byUser = map[string]app.Linked{"u1": {Card: sampleCard()}}

	r.bot.handleInteraction(t.Context(), compareCommand(userOpt(optUser, "u2"), userOpt(optOther, "u1")))

	if len(r.s.followups) != 1 || !strings.Contains(r.s.followups[0].Content, "Marek") || !strings.Contains(r.s.followups[0].Content, "/character link") {
		t.Errorf("followups=%+v", r.s.followups)
	}
}

func TestCompareStoreError(t *testing.T) {
	r := newRig(t)
	r.chars.err = errAttachmentURL

	r.bot.handleInteraction(t.Context(), compareCommand(userOpt(optUser, "u2")))

	if len(r.s.followups) != 1 || r.s.followups[0].Content != genericFailure {
		t.Errorf("followups=%+v", r.s.followups)
	}
}

func TestComparisonGolden(t *testing.T) {
	b := sampleCard()
	b.Class, b.Level, b.PlayedSeconds, b.Legacy.Known = "Mage", 70, 7200, false
	assertGolden(t, "compare", renderComparison(sampleCard(), b, "Kasia", "Marek"))
}
