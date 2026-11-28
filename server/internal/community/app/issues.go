// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package app

import (
	"context"
	"strings"
	"sync"
	"time"
)

const (
	IssueTitleLimit   = 120
	IssueDetailsLimit = 4000
	issueLabel        = "from-discord"
	issueFooter       = "\n\n---\nOpened from the community Discord server with `/issue`."
	issueDay          = 24 * time.Hour
)

// IssueDraft is what a member typed into the /issue form.
type IssueDraft struct {
	Title, Details string
}

type IssueOutcome int

const (
	IssueOpened IssueOutcome = iota
	// IssueIncomplete: the title or the details were empty.
	IssueIncomplete
	// IssueTooSoon: this member opened one a moment ago; Wait says how long is left.
	IssueTooSoon
	// IssueDeskBusy: the daily limit for all members together is used up.
	IssueDeskBusy
)

type IssueResult struct {
	Outcome IssueOutcome
	URL     string
	Wait    time.Duration
}

type IssueTracker interface {
	CreateIssue(ctx context.Context, title, body string, labels []string) (url string, err error)
}

// IssueDesk opens GitHub issues for members. The issues are written with the project's own token, so the desk
// limits how many one member and all members together can open.
type IssueDesk struct {
	Tracker  IssueTracker
	Now      func() time.Time
	Cooldown time.Duration
	// DailyLimit is for all members together; 0 means no limit.
	DailyLimit int

	// shortcut: the limits live in memory and start over when the bot restarts, store them if that is abused.
	mu     sync.Mutex
	byUser map[string]time.Time
	recent []time.Time
}

func (d *IssueDesk) Open(ctx context.Context, userID string, draft IssueDraft) (IssueResult, error) {
	title := clip(strings.Join(strings.Fields(draft.Title), " "), IssueTitleLimit)
	details := clip(strings.TrimSpace(draft.Details), IssueDetailsLimit)
	if title == "" || details == "" {
		return IssueResult{Outcome: IssueIncomplete}, nil
	}
	if refusal, refused := d.reserve(userID); refused {
		return refusal, nil
	}
	url, err := d.Tracker.CreateIssue(ctx, plain(title), plain(details)+issueFooter, []string{issueLabel})
	if err != nil {
		d.release(userID)
		return IssueResult{}, err
	}
	return IssueResult{Outcome: IssueOpened, URL: url}, nil
}

// reserve takes the member's slot before the request, so two submissions at once cannot both pass.
func (d *IssueDesk) reserve(userID string) (IssueResult, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.Now()
	if last, ok := d.byUser[userID]; ok && now.Sub(last) < d.Cooldown {
		return IssueResult{Outcome: IssueTooSoon, Wait: d.Cooldown - now.Sub(last)}, true
	}
	for len(d.recent) > 0 && now.Sub(d.recent[0]) >= issueDay {
		d.recent = d.recent[1:]
	}
	if d.DailyLimit > 0 && len(d.recent) >= d.DailyLimit {
		return IssueResult{Outcome: IssueDeskBusy}, true
	}
	if d.byUser == nil {
		d.byUser = map[string]time.Time{}
	}
	d.byUser[userID] = now
	d.recent = append(d.recent, now)
	return IssueResult{}, false
}

func (d *IssueDesk) release(userID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.byUser, userID)
	if len(d.recent) > 0 {
		d.recent = d.recent[:len(d.recent)-1]
	}
}

// plain keeps a member's text from mentioning GitHub accounts.
func plain(text string) string {
	return strings.ReplaceAll(text, "@", "@\u200b")
}

func clip(text string, limit int) string {
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit])
	}
	return text
}
