// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"errors"
	"testing"
	"time"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/intake"
	"wowmcp/internal/sharedump"
)

type fakeIssueImport struct {
	dumps []app.ImportedDump
	err   error
	calls int
}

func (f *fakeIssueImport) Import(context.Context) ([]app.ImportedDump, error) {
	f.calls++
	return f.dumps, f.err
}

func importedDump(url string) app.ImportedDump {
	return app.ImportedDump{IssueURL: url, Submission: app.Submission{Assessment: intake.Assessment{
		Verdict: intake.Accepted,
		Dump:    sharedump.Shared{Identity: sharedump.Identity{Class: "Mage", Race: "Gnome", Level: 70, Locale: "enUS"}},
	}}}
}

func TestSharedIssuePostsSummaryAndRefreshesCoverage(t *testing.T) {
	r := newRig(t)
	r.bot.issues = &fakeIssueImport{dumps: []app.ImportedDump{importedDump("https://github.com/o/r/issues/31")}}
	r.bot.importSharedIssues(t.Context())

	if len(r.s.sent) != 1 || r.s.sent[0].Channel != "share" {
		t.Fatalf("sent = %+v", r.s.sent)
	}
	m := r.s.sent[0].Data
	if m.Content != "A dump shared from the game was saved: https://github.com/o/r/issues/31" || len(m.Embeds) != 1 ||
		len(m.AllowedMentions.Parse) != 0 || len(m.AllowedMentions.Users) != 0 {
		t.Errorf("message = %+v", m)
	}
	if len(r.s.statuses) != 1 {
		t.Errorf("statuses = %v", r.s.statuses)
	}
}

func TestSharedIssueMessagesAreCappedAndNothingIsDoneWhenEmpty(t *testing.T) {
	r := newRig(t)
	dumps := make([]app.ImportedDump, maxSummaries+2)
	for i := range dumps {
		dumps[i] = importedDump("u")
	}
	r.bot.issues = &fakeIssueImport{dumps: dumps, err: errors.New("one issue failed")}
	r.bot.importSharedIssues(t.Context())
	if len(r.s.sent) != maxSummaries || len(r.s.statuses) != 1 {
		t.Errorf("sent %d statuses %d", len(r.s.sent), len(r.s.statuses))
	}

	r = newRig(t)
	r.bot.issues = &fakeIssueImport{}
	r.bot.importSharedIssues(t.Context())
	if len(r.s.sent) != 0 || len(r.s.statuses) != 0 {
		t.Errorf("sent %d statuses %d", len(r.s.sent), len(r.s.statuses))
	}
}

func TestSharedIssueLoopRunsOnlyWhenConfigured(t *testing.T) {
	off := map[string]func(*Bot){
		"no channel":  func(b *Bot) { b.cfg.ShareDumpsChannelID = "" },
		"no interval": func(b *Bot) { b.cfg.PollInterval = 0 },
		"no source":   func(b *Bot) { b.issues = nil },
	}
	for name, disable := range off {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			imp := &fakeIssueImport{}
			r.bot.issues, r.bot.cfg.PollInterval = imp, time.Millisecond
			disable(r.bot)
			r.bot.runSharedIssues(t.Context())
			if imp.calls != 0 {
				t.Errorf("imported %d times", imp.calls)
			}
		})
	}

	r := newRig(t)
	imp := &fakeIssueImport{}
	r.bot.issues, r.bot.cfg.PollInterval = imp, time.Millisecond
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	r.bot.runSharedIssues(ctx)
	if imp.calls < 2 {
		t.Errorf("imported %d times", imp.calls)
	}
}
