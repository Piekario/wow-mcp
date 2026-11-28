// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"errors"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/intake"
)

func opt(name string, t discordgo.ApplicationCommandOptionType, v any) *discordgo.ApplicationCommandInteractionDataOption {
	return &discordgo.ApplicationCommandInteractionDataOption{Name: name, Type: t, Value: v}
}

func sub(name string, opts ...*discordgo.ApplicationCommandInteractionDataOption) *discordgo.ApplicationCommandInteractionDataOption {
	return &discordgo.ApplicationCommandInteractionDataOption{Name: name, Type: discordgo.ApplicationCommandOptionSubCommand, Options: opts}
}

func interaction(typ discordgo.InteractionType, data commandData) *discordgo.Interaction {
	return &discordgo.Interaction{
		Type: typ, Data: data,
		Member: &discordgo.Member{Nick: "Kasia", User: &discordgo.User{ID: "u1", Username: "kasia"}},
	}
}

func command(name string, opts ...*discordgo.ApplicationCommandInteractionDataOption) *discordgo.Interaction {
	return interaction(discordgo.InteractionApplicationCommand, commandData{Name: name, Options: opts})
}

func linkCommand(attachments map[string]*discordgo.MessageAttachment) *discordgo.Interaction {
	i := command(cmdCharacter, sub(subLink, opt(optFile, discordgo.ApplicationCommandOptionAttachment, "att1")))
	d := i.Data.(commandData)
	d.Resolved = &discordgo.ApplicationCommandInteractionDataResolved{Attachments: attachments}
	i.Data = d
	return i
}

func finalMessage(t *testing.T, s *fakeSession) (content string, embeds int) {
	t.Helper()
	if len(s.edits) == 0 {
		t.Fatalf("no final answer: responses=%d followups=%d", len(s.responses), len(s.followups))
	}
	e := s.edits[len(s.edits)-1]
	return *e.Content, len(*e.Embeds)
}

func TestLinkAccepted(t *testing.T) {
	r := newRig(t)
	r.files["https://cdn.discordapp.com/a.json"] = []byte("dump")
	r.chars.link = app.Submission{Assessment: intake.Assessment{Verdict: intake.Accepted}, Card: sampleCard()}
	i := linkCommand(map[string]*discordgo.MessageAttachment{"att1": {ID: "att1", URL: "https://cdn.discordapp.com/a.json", Size: 4}})

	r.bot.handleInteraction(t.Context(), i)

	if got := r.s.responses[0]; got.Type != discordgo.InteractionResponseDeferredChannelMessageWithSource || got.Data.Flags != discordgo.MessageFlagsEphemeral {
		t.Errorf("not deferred ephemeral: %+v", got)
	}
	content, embeds := finalMessage(t, r.s)
	if !strings.HasPrefix(content, "Linked") || embeds != 1 {
		t.Errorf("content=%q embeds=%d", content, embeds)
	}
	if len(r.chars.linkedBy) != 1 || r.chars.linkedBy[0] != "u1" || string(r.chars.files[0]) != "dump" {
		t.Errorf("link call: %v %q", r.chars.linkedBy, r.chars.files)
	}
}

func TestLinkRejectedShowsReasonOnly(t *testing.T) {
	r := newRig(t)
	r.files["https://cdn.discordapp.com/a.json"] = []byte("SECRET-CONTENT")
	r.chars.link = app.Submission{Assessment: intake.Assessment{Verdict: intake.RawDump, Reason: "This looks like a raw dump."}}
	i := linkCommand(map[string]*discordgo.MessageAttachment{"att1": {ID: "att1", URL: "https://cdn.discordapp.com/a.json", Size: 14}})

	r.bot.handleInteraction(t.Context(), i)

	content, embeds := finalMessage(t, r.s)
	if !strings.Contains(content, "This looks like a raw dump.") || !strings.Contains(content, "/faq share-dump") || embeds != 0 {
		t.Errorf("content=%q embeds=%d", content, embeds)
	}
	if strings.Contains(content, "SECRET") {
		t.Error("file content echoed")
	}
}

func TestLinkDownloadFailureIsGeneric(t *testing.T) {
	r := newRig(t)
	i := linkCommand(map[string]*discordgo.MessageAttachment{"att1": {ID: "att1", URL: "https://evil.example/a.json"}})
	r.bot.handleInteraction(t.Context(), i)
	if content, _ := finalMessage(t, r.s); content != genericFailure {
		t.Errorf("content = %q", content)
	}
}

func TestShowWithoutLinkIsPrivateHint(t *testing.T) {
	r := newRig(t)
	r.bot.handleInteraction(t.Context(), command(cmdCharacter, sub(subShow)))

	if r.s.responses[0].Data.Flags == discordgo.MessageFlagsEphemeral {
		t.Error("show should defer publicly")
	}
	if r.s.deletedIR != 1 || len(r.s.followups) != 1 {
		t.Fatalf("deleted=%d followups=%d", r.s.deletedIR, len(r.s.followups))
	}
	f := r.s.followups[0]
	if f.Flags != discordgo.MessageFlagsEphemeral || !strings.Contains(f.Content, "/character link") {
		t.Errorf("followup = %+v", f)
	}
}

func TestShowRendersCardUnderDisplayName(t *testing.T) {
	r := newRig(t)
	r.chars.found = true
	r.chars.linked = app.Linked{Card: sampleCard()}
	r.bot.handleInteraction(t.Context(), command(cmdCharacter, sub(subShow)))
	e := r.s.edits[0]
	if (*e.Embeds)[0].Title != "Kasia" {
		t.Errorf("title = %q", (*e.Embeds)[0].Title)
	}
}

func TestShowOtherMemberUsesResolvedName(t *testing.T) {
	r := newRig(t)
	r.chars.found = true
	r.chars.linked = app.Linked{Card: sampleCard()}
	i := command(cmdCharacter, sub(subShow, opt(optUser, discordgo.ApplicationCommandOptionUser, "u2")))
	d := i.Data.(commandData)
	d.Resolved = &discordgo.ApplicationCommandInteractionDataResolved{Users: map[string]*discordgo.User{"u2": {ID: "u2", Username: "bob", GlobalName: "Bob"}}}
	i.Data = d
	r.bot.handleInteraction(t.Context(), i)
	if title := (*r.s.edits[0].Embeds)[0].Title; title != "Bob" {
		t.Errorf("title = %q", title)
	}
}

func TestErrorsAreAnsweredGenerically(t *testing.T) {
	for _, c := range []*discordgo.Interaction{
		command(cmdCharacter, sub(subShow)),
		command(cmdCharacter, sub(subUnlink)),
		command(cmdCoverage),
	} {
		r := newRig(t)
		r.chars.err = errors.New("db path /secret/store.db exploded")
		r.bot.handleInteraction(t.Context(), c)
		content := ""
		switch {
		case len(r.s.followups) > 0:
			content = r.s.followups[0].Content
		case len(r.s.edits) > 0:
			content = *r.s.edits[0].Content
		}
		if content != genericFailure {
			t.Errorf("%v: content = %q", c.Data.(commandData).Name, content)
		}
	}
}

func TestUnlink(t *testing.T) {
	for _, c := range []struct {
		found bool
		want  string
	}{{true, "unlinked"}, {false, "no linked"}} {
		r := newRig(t)
		r.chars.found = c.found
		r.bot.handleInteraction(t.Context(), command(cmdCharacter, sub(subUnlink)))
		if content, _ := finalMessage(t, r.s); !strings.Contains(strings.ToLower(content), c.want) {
			t.Errorf("found=%v content=%q", c.found, content)
		}
	}
}

func TestFAQAndInstall(t *testing.T) {
	r := newRig(t)
	r.bot.handleInteraction(t.Context(), command(cmdInstall))
	r.bot.handleInteraction(t.Context(), command(cmdFAQ, opt(optTopic, discordgo.ApplicationCommandOptionString, "nope")))
	if got := r.s.responses[0].Data.Embeds[0].Title; got != "Install" {
		t.Errorf("install title = %q", got)
	}
	if d := r.s.responses[1].Data; d.Flags != discordgo.MessageFlagsEphemeral || len(d.Embeds) != 0 {
		t.Errorf("unknown topic answer = %+v", d)
	}
}

func TestToolCommand(t *testing.T) {
	r := newRig(t)
	r.bot.handleInteraction(t.Context(), command(cmdTool, opt(optName, discordgo.ApplicationCommandOptionString, "wow_share_dump")))
	if got := r.s.responses[0].Data.Embeds[0].Description; got != "Makes a dump." {
		t.Errorf("description = %q", got)
	}
}

func TestAutocomplete(t *testing.T) {
	r := newRig(t)
	focused := &discordgo.ApplicationCommandInteractionDataOption{Name: optTopic, Value: "sh", Focused: true}
	i := interaction(discordgo.InteractionApplicationCommandAutocomplete, commandData{Name: cmdFAQ, Options: []*discordgo.ApplicationCommandInteractionDataOption{focused}})
	r.bot.handleInteraction(t.Context(), i)

	resp := r.s.responses[0]
	if resp.Type != discordgo.InteractionApplicationCommandAutocompleteResult {
		t.Fatalf("type = %v", resp.Type)
	}
	got := resp.Data.Choices
	if len(got) != 2 || got[1].Name != "Share a dump" || got[1].Value != "share-dump" {
		t.Errorf("choices = %+v", got)
	}
}

func TestCommandDefinitionsAreValid(t *testing.T) {
	names := map[string]bool{}
	for _, c := range commandDefinitions(true) {
		names[c.Name] = true
		if c.Description == "" {
			t.Errorf("%s: bad definition", c.Name)
		}
	}
	for _, want := range []string{cmdCharacter, cmdCoverage, cmdRelease, cmdFAQ, cmdInstall, cmdTool, cmdCompare, cmdLeaderboard, cmdIssue} {
		if !names[want] {
			t.Errorf("missing command %s", want)
		}
	}
	for _, c := range commandDefinitions(false) {
		if c.Name == cmdIssue {
			t.Error("/issue registered without a tracker")
		}
	}
}
