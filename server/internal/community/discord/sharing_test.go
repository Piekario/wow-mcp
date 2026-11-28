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
	"wowmcp/internal/sharedump"
)

func posted(channel string, bot bool, atts ...*discordgo.MessageAttachment) *discordgo.Message {
	return &discordgo.Message{
		ID: "m1", ChannelID: channel, GuildID: "g", Attachments: atts,
		Author: &discordgo.User{ID: "u9", Bot: bot},
	}
}

func att() *discordgo.MessageAttachment {
	return &discordgo.MessageAttachment{ID: "a1", URL: "https://cdn.discordapp.com/x.json", Size: 10}
}

func TestPostedAcceptedGetsSummaryReply(t *testing.T) {
	r := newRig(t)
	r.files[att().URL] = []byte("x")
	r.chars.posted = app.Submission{Assessment: intake.Assessment{
		Verdict: intake.Accepted,
		Dump: sharedump.Shared{
			Identity: sharedump.Identity{Class: "Mage", Race: "Gnome", Level: 70, ClientBuild: "12340", Locale: "enUS"},
			Report:   sharedump.Report{Sections: []string{"a", "b"}},
		},
	}}
	r.bot.handleMessage(t.Context(), posted("share", false, att()))

	if len(r.chars.postKeys) != 1 || r.chars.postKeys[0] != "m1:a1" {
		t.Errorf("keys = %v", r.chars.postKeys)
	}
	if len(r.s.sent) != 1 || len(r.s.deleted) != 1 || r.s.deleted[0] != "share/m1" {
		t.Fatalf("sent=%d deleted=%v", len(r.s.sent), r.s.deleted)
	}
	if strings.Join(r.s.order, ",") != "delete,send" {
		t.Errorf("order = %v", r.s.order)
	}
	m := r.s.sent[0].Data
	if m.Reference != nil || len(m.Embeds) != 1 || !strings.Contains(m.Content, "<@u9> thank you") || !strings.Contains(m.Content, "removed") {
		t.Errorf("thanks = %+v", m)
	}
	if len(m.AllowedMentions.Parse) != 0 || len(m.AllowedMentions.Users) != 0 {
		t.Errorf("mentions = %+v", m.AllowedMentions)
	}
}

func TestPostedNotStoredIsLeftInPlace(t *testing.T) {
	r := newRig(t)
	r.files[att().URL] = []byte("x")
	r.chars.posted = app.Submission{Assessment: intake.Assessment{Verdict: intake.Accepted}}
	r.chars.err = errors.New("disk full")
	r.bot.handleMessage(t.Context(), posted("share", false, att()))
	if len(r.s.deleted) != 0 || len(r.s.sent) != 0 {
		t.Errorf("deleted=%v sent=%d", r.s.deleted, len(r.s.sent))
	}
}

func TestPostedDeleteFailureStillThanksWithoutClaimingRemoval(t *testing.T) {
	r := newRig(t)
	r.files[att().URL] = []byte("x")
	r.chars.posted = app.Submission{Assessment: intake.Assessment{Verdict: intake.Accepted}}
	r.s.deleteErr = errors.New("missing permissions")
	r.bot.handleMessage(t.Context(), posted("share", false, att()))
	if len(r.s.sent) != 1 || strings.Contains(r.s.sent[0].Data.Content, "removed") {
		t.Errorf("sent = %+v", r.s.sent)
	}
}

func TestPostedUnsafeIsRemovedWithNotice(t *testing.T) {
	r := newRig(t)
	r.files[att().URL] = []byte("raw")
	r.chars.posted = app.Submission{Assessment: intake.Assessment{Verdict: intake.RawDump, Reason: "It contains character names."}}
	r.bot.handleMessage(t.Context(), posted("share", false, att()))

	if len(r.s.deleted) != 1 || r.s.deleted[0] != "share/m1" {
		t.Fatalf("deleted = %v", r.s.deleted)
	}
	if strings.Join(r.s.order, ",") != "delete,send" {
		t.Errorf("order = %v", r.s.order)
	}
	m := r.s.sent[0].Data
	for _, want := range []string{"<@u9>", "not anonymized", "It contains character names.", "/faq share-dump"} {
		if !strings.Contains(m.Content, want) {
			t.Errorf("notice lacks %q: %s", want, m.Content)
		}
	}
	if strings.Contains(m.Content, "x.json") || len(m.Embeds) != 0 {
		t.Errorf("notice leaks file info: %+v", m)
	}
	if len(m.AllowedMentions.Parse) != 0 || len(m.AllowedMentions.Users) != 1 || m.AllowedMentions.Users[0] != "u9" {
		t.Errorf("mentions = %+v", m.AllowedMentions)
	}
}

func TestPostedIgnored(t *testing.T) {
	cases := map[string]*discordgo.Message{
		"other channel": posted("elsewhere", false, att()),
		"bot author":    posted("share", true, att()),
		"no attachment": posted("share", false),
		"too large":     posted("share", false, &discordgo.MessageAttachment{ID: "a", URL: att().URL, Size: intake.MaxFileBytes + 1}),
	}
	for name, m := range cases {
		r := newRig(t)
		r.files[att().URL] = []byte("x")
		r.bot.handleMessage(t.Context(), m)
		if len(r.chars.postKeys) != 0 || len(r.s.sent) != 0 || len(r.s.deleted) != 0 {
			t.Errorf("%s: acted on the message", name)
		}
	}
}

func TestPostedNotADumpDoesNothing(t *testing.T) {
	r := newRig(t)
	r.files[att().URL] = []byte("hello")
	r.chars.posted = app.Submission{Assessment: intake.Assessment{Verdict: intake.NotADump}}
	r.bot.handleMessage(t.Context(), posted("share", false, att()))
	if len(r.s.sent) != 0 || len(r.s.deleted) != 0 {
		t.Error("reacted to a non-dump")
	}
}
