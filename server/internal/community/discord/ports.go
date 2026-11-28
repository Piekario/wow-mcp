// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/card"
	"wowmcp/internal/community/help"
	"wowmcp/internal/community/releases"
)

// The interfaces below are what the handlers need from the use cases; app.Characters, app.ReleaseFeed and
// help.Library satisfy them.
type characters interface {
	Link(ctx context.Context, userID string, file []byte) (app.Submission, error)
	Show(ctx context.Context, userID string) (app.Linked, bool, error)
	Unlink(ctx context.Context, userID string) (bool, error)
	Posted(ctx context.Context, key string, file []byte) (app.Submission, error)
	Coverage(ctx context.Context) (card.Coverage, error)
	Ranking(ctx context.Context, by card.Metric, limit int) ([]card.Standing, error)
}

// issueTracker opens an issue in the project's repository for a member.
type issueTracker interface {
	Open(ctx context.Context, userID string, draft app.IssueDraft) (app.IssueResult, error)
}

type sharedIssues interface {
	Import(ctx context.Context) ([]app.ImportedDump, error)
}

type boardStore interface {
	BoardMessage(ctx context.Context, channelID string) (string, bool, error)
	SaveBoardMessage(ctx context.Context, channelID, messageID string) error
}

type releaseFeed interface {
	Prime(ctx context.Context) error
	Due(ctx context.Context) ([]releases.Announcement, error)
	Confirm(ctx context.Context, tag string) error
	Lookup(ctx context.Context, version string) (releases.Announcement, bool, error)
}

type helpLibrary interface {
	Topic(id string) (help.Entry, bool)
	Tool(name string) (help.Entry, bool)
	SuggestTopics(typed string, limit int) []help.Entry
	SuggestTools(typed string, limit int) []help.Entry
}
