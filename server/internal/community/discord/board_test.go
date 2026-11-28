// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"testing"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/card"
	"wowmcp/internal/community/intake"
)

func coverage(classes ...string) card.Coverage {
	samples := make([]card.Sample, len(classes))
	for i, c := range classes {
		samples[i] = card.Sample{Class: c, Level: 30}
	}
	return card.Cover(samples)
}

func TestStatusLine(t *testing.T) {
	cases := map[string]card.Coverage{
		"0/9 classes · 0 dumps": coverage(),
		"1/9 classes · 1 dump":  coverage("Mage"),
		"2/9 classes · 3 dumps": coverage("Mage", "mage", "Warlock"),
	}
	for want, cov := range cases {
		if got := statusLine(cov); got != want {
			t.Errorf("statusLine = %q, want %q", got, want)
		}
	}
}

func TestBoardIsPostedAndPinnedOnceThenEdited(t *testing.T) {
	r := newRig(t)
	board := &fakeBoard{ids: map[string]string{}}
	r.bot.board = board

	r.bot.refreshCoverage(t.Context())
	if len(r.s.sent) != 1 || r.s.sent[0].Channel != "share" || len(r.s.pinned) != 1 || r.s.pinned[0] != "share/sent1" {
		t.Fatalf("first refresh: sent=%d pinned=%v", len(r.s.sent), r.s.pinned)
	}
	if board.ids["share"] != "sent1" {
		t.Fatalf("stored id = %q", board.ids["share"])
	}

	r.chars.cov = coverage("Mage")
	r.bot.refreshCoverage(t.Context())
	if len(r.s.sent) != 1 || len(r.s.pinned) != 1 || len(r.s.boardEdit) != 1 {
		t.Fatalf("second refresh: sent=%d pinned=%d edits=%d", len(r.s.sent), len(r.s.pinned), len(r.s.boardEdit))
	}
	if e := r.s.boardEdit[0]; e.ID != "sent1" || e.Channel != "share" || e.Embeds == nil || len(*e.Embeds) != 1 {
		t.Errorf("edit = %+v", e)
	}
	if got := r.s.statuses; len(got) != 2 || got[1] != "1/9 classes · 1 dump" {
		t.Errorf("statuses = %v", got)
	}
}

func TestBoardDeletedByHandIsPostedAgain(t *testing.T) {
	r := newRig(t)
	board := &fakeBoard{ids: map[string]string{"share": "gone"}}
	r.bot.board = board
	r.s.editErr = &discordgo.RESTError{Message: &discordgo.APIErrorMessage{Code: discordgo.ErrCodeUnknownMessage}}

	r.bot.refreshCoverage(t.Context())
	if len(r.s.sent) != 1 || board.ids["share"] != "sent1" || len(r.s.pinned) != 1 {
		t.Errorf("sent=%d id=%q pinned=%v", len(r.s.sent), board.ids["share"], r.s.pinned)
	}
}

func TestBoardEditFailureDoesNotPostDuplicate(t *testing.T) {
	r := newRig(t)
	r.bot.board = &fakeBoard{ids: map[string]string{"share": "kept"}}
	r.s.editErr = &discordgo.RESTError{Message: &discordgo.APIErrorMessage{Code: discordgo.ErrCodeMissingPermissions}}

	r.bot.refreshCoverage(t.Context())
	if len(r.s.sent) != 0 || len(r.s.pinned) != 0 {
		t.Errorf("sent=%d pinned=%d", len(r.s.sent), len(r.s.pinned))
	}
}

func TestWithoutBoardStoreOnlyStatusUpdates(t *testing.T) {
	r := newRig(t)
	r.bot.refreshCoverage(t.Context())
	if len(r.s.statuses) != 1 || len(r.s.sent) != 0 {
		t.Errorf("statuses=%v sent=%d", r.s.statuses, len(r.s.sent))
	}
}

func TestAcceptedDumpAndLinkRefreshCoverage(t *testing.T) {
	r := newRig(t)
	accepted := app.Submission{Assessment: intake.Assessment{Verdict: intake.Accepted}}
	r.files[att().URL] = []byte("x")
	r.chars.posted, r.chars.link = accepted, accepted

	r.bot.handleMessage(t.Context(), posted("share", false, att()))
	r.bot.handleInteraction(t.Context(), linkCommand(map[string]*discordgo.MessageAttachment{"att1": att()}))
	if len(r.s.statuses) != 2 {
		t.Errorf("statuses = %v", r.s.statuses)
	}
}
