// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/app"
)

type fakeTracker struct {
	result app.IssueResult
	users  []string
	drafts []app.IssueDraft
}

func (f *fakeTracker) Open(_ context.Context, user string, d app.IssueDraft) (app.IssueResult, error) {
	f.users, f.drafts = append(f.users, user), append(f.drafts, d)
	return f.result, nil
}

func issueModal(id string) *discordgo.Interaction {
	row := func(id, value string) discordgo.MessageComponent {
		return &discordgo.ActionsRow{Components: []discordgo.MessageComponent{&discordgo.TextInput{CustomID: id, Value: value}}}
	}
	return &discordgo.Interaction{
		Type:   discordgo.InteractionModalSubmit,
		Member: &discordgo.Member{User: &discordgo.User{ID: "u1"}},
		Data: discordgo.ModalSubmitInteractionData{CustomID: id, Components: []discordgo.MessageComponent{
			row(inputIssueTitle, "Bags fail"), row(inputIssueDetails, "Steps"),
		}},
	}
}

func TestIssueOpensTheForm(t *testing.T) {
	r := newRig(t)
	r.bot.tracker = &fakeTracker{}

	r.bot.handleInteraction(t.Context(), command(cmdIssue))

	got := r.s.responses[0]
	if got.Type != discordgo.InteractionResponseModal || got.Data.CustomID != modalIssue || len(got.Data.Components) != 2 {
		t.Errorf("response %+v", got)
	}
}

func TestIssueWithoutTrackerIsRefused(t *testing.T) {
	r := newRig(t)

	r.bot.handleInteraction(t.Context(), command(cmdIssue))
	r.bot.handleInteraction(t.Context(), issueModal(modalIssue))

	if len(r.s.responses) != 1 || r.s.responses[0].Type != discordgo.InteractionResponseChannelMessageWithSource ||
		r.s.responses[0].Data.Flags != discordgo.MessageFlagsEphemeral {
		t.Errorf("responses %+v", r.s.responses)
	}
}

func TestIssueFormSubmitted(t *testing.T) {
	r := newRig(t)
	tracker := &fakeTracker{result: app.IssueResult{Outcome: app.IssueOpened, URL: "https://github.com/o/r/issues/7"}}
	r.bot.tracker = tracker

	r.bot.handleInteraction(t.Context(), issueModal("other"))
	if len(tracker.users) != 0 {
		t.Fatal("a foreign form reached the tracker")
	}
	r.bot.handleInteraction(t.Context(), issueModal(modalIssue))

	if r.s.responses[0].Data.Flags != discordgo.MessageFlagsEphemeral {
		t.Error("answer is not private")
	}
	content, _ := finalMessage(t, r.s)
	if !strings.Contains(content, "issues/7") {
		t.Errorf("content=%q", content)
	}
	if tracker.users[0] != "u1" || tracker.drafts[0] != (app.IssueDraft{Title: "Bags fail", Details: "Steps"}) {
		t.Errorf("tracker got %v %+v", tracker.users, tracker.drafts)
	}
}

func TestIssueAnswers(t *testing.T) {
	cases := map[string]app.IssueResult{
		"in 7 min":    {Outcome: app.IssueTooSoon, Wait: 6*time.Minute + 20*time.Second},
		"today":       {Outcome: app.IssueDeskBusy},
		"description": {Outcome: app.IssueIncomplete},
	}
	for want, result := range cases {
		if got := issueAnswer(result); !strings.Contains(got, want) {
			t.Errorf("%+v: %q", result, got)
		}
	}
}
