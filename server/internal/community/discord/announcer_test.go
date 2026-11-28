// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"errors"
	"testing"

	"wowmcp/internal/community/releases"
)

func TestAnnouncerConfirmsAfterSuccessfulSend(t *testing.T) {
	r := newRig(t)
	r.feed.due = []releases.Announcement{sampleRelease(false, false), sampleRelease(false, true)}
	r.feed.due[1].Release.Tag = "v0.23.0-rc1"

	r.bot.announceDue(t.Context())

	if len(r.s.sent) != 2 || len(r.feed.confirmed) != 2 || r.feed.confirmed[1] != "v0.23.0-rc1" {
		t.Fatalf("sent=%d confirmed=%v", len(r.s.sent), r.feed.confirmed)
	}
	stable, pre := r.s.sent[0], r.s.sent[1]
	if stable.Channel != "ann" || stable.Data.Content != "" || len(stable.Data.AllowedMentions.Roles) != 0 {
		t.Errorf("stable = %+v", stable.Data)
	}
	if pre.Data.Content != "<@&role>" || len(pre.Data.AllowedMentions.Roles) != 1 || len(pre.Data.AllowedMentions.Parse) != 0 {
		t.Errorf("prerelease = %+v mentions=%+v", pre.Data, pre.Data.AllowedMentions)
	}
}

func TestAnnouncerDoesNotConfirmFailedSend(t *testing.T) {
	r := newRig(t)
	r.feed.due = []releases.Announcement{sampleRelease(false, false)}
	r.s.sendErr = errors.New("missing access")
	r.bot.announceDue(t.Context())
	if len(r.feed.confirmed) != 0 {
		t.Errorf("confirmed %v after a failed send", r.feed.confirmed)
	}
}

func TestAnnouncerWithoutTesterRoleDoesNotMention(t *testing.T) {
	r := newRig(t)
	r.bot.cfg.TesterRoleID = ""
	r.feed.due = []releases.Announcement{sampleRelease(false, true)}
	r.bot.announceDue(t.Context())
	if got := r.s.sent[0].Data; got.Content != "" || len(got.AllowedMentions.Roles) != 0 {
		t.Errorf("message = %+v", got)
	}
}

func TestAnnouncerDisabled(t *testing.T) {
	r := newRig(t)
	r.bot.cfg.PollInterval = 0
	r.bot.runAnnouncer(t.Context())
	if r.feed.primed != 0 {
		t.Error("announcer ran while disabled")
	}
	r.bot.cfg.PollInterval, r.bot.cfg.AnnouncementsChannelID = 1, ""
	r.bot.runAnnouncer(t.Context())
	if r.feed.primed != 0 {
		t.Error("announcer ran without a channel")
	}
}
