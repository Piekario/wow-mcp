// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"wowmcp/internal/community/app"
)

type fakeTracker struct {
	titles, bodies []string
	err            error
}

func (f *fakeTracker) CreateIssue(_ context.Context, title, body string, labels []string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.titles, f.bodies = append(f.titles, title), append(f.bodies, body)
	return "https://github.com/o/r/issues/1", nil
}

func TestIssueDesk(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(1_800_000_000, 0)
	tracker := &fakeTracker{}
	desk := &app.IssueDesk{Tracker: tracker, Now: func() time.Time { return now }, Cooldown: 10 * time.Minute, DailyLimit: 2}
	draft := app.IssueDraft{Title: "  Bags \n tool  fails ", Details: "ping @someone please"}

	if r, _ := desk.Open(ctx, "a", app.IssueDraft{Title: " ", Details: "x"}); r.Outcome != app.IssueIncomplete {
		t.Errorf("empty title: %+v", r)
	}
	r, err := desk.Open(ctx, "a", draft)
	if err != nil || r.Outcome != app.IssueOpened || r.URL == "" {
		t.Fatalf("first: %+v %v", r, err)
	}
	if tracker.titles[0] != "Bags tool fails" || strings.Contains(tracker.bodies[0], "@someone") || !strings.Contains(tracker.bodies[0], "/issue") {
		t.Errorf("sent title=%q body=%q", tracker.titles[0], tracker.bodies[0])
	}
	now = now.Add(4 * time.Minute)
	if r, _ := desk.Open(ctx, "a", draft); r.Outcome != app.IssueTooSoon || r.Wait != 6*time.Minute {
		t.Errorf("cooldown: %+v", r)
	}
	if r, _ := desk.Open(ctx, "b", draft); r.Outcome != app.IssueOpened {
		t.Errorf("other member: %+v", r)
	}
	if r, _ := desk.Open(ctx, "c", draft); r.Outcome != app.IssueDeskBusy {
		t.Errorf("daily limit: %+v", r)
	}
	now = now.Add(25 * time.Hour)
	if r, _ := desk.Open(ctx, "c", draft); r.Outcome != app.IssueOpened {
		t.Errorf("next day: %+v", r)
	}
}

func TestIssueDeskFailureDoesNotUseTheSlot(t *testing.T) {
	ctx := context.Background()
	tracker := &fakeTracker{err: errors.New("down")}
	desk := &app.IssueDesk{Tracker: tracker, Now: time.Now, Cooldown: time.Hour, DailyLimit: 1}
	draft := app.IssueDraft{Title: "t", Details: "d"}
	if _, err := desk.Open(ctx, "a", draft); err == nil {
		t.Fatal("no error")
	}
	tracker.err = nil
	if r, err := desk.Open(ctx, "a", draft); err != nil || r.Outcome != app.IssueOpened {
		t.Errorf("after a failure: %+v %v", r, err)
	}
}
