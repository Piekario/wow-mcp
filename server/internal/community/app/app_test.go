// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package app_test

import (
	"context"
	"os"
	"testing"
	"time"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/card"
	"wowmcp/internal/community/releases"
	"wowmcp/internal/community/store"
	"wowmcp/internal/fixtures"
)

func openStore(t *testing.T) *store.Store {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func sharedFile(t *testing.T) []byte {
	t.Helper()
	file, err := os.ReadFile(fixtures.Testdata(fixtures.SharedFiles(t)[0]))
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func TestCharacterLifecycle(t *testing.T) {
	ctx := context.Background()
	db := openStore(t)
	characters := app.Characters{Store: db, Samples: db, Now: func() time.Time { return time.Unix(1_800_000_000, 0) }}

	if sub, err := characters.Link(ctx, "user", []byte("WowMcpDB = {\n}")); err != nil || sub.Accepted() {
		t.Fatalf("raw dump: accepted=%v err=%v", sub.Accepted(), err)
	}
	if _, found, _ := characters.Show(ctx, "user"); found {
		t.Fatal("a rejected file was stored")
	}

	sub, err := characters.Link(ctx, "user", sharedFile(t))
	if err != nil || !sub.Accepted() {
		t.Fatalf("shared dump: accepted=%v err=%v reason=%q", sub.Accepted(), err, sub.Assessment.Reason)
	}
	linked, found, err := characters.Show(ctx, "user")
	if err != nil || !found || linked.Card.Class != "Hunter" || linked.Card.Level != sub.Card.Level {
		t.Fatalf("show = %+v found=%v err=%v", linked.Card, found, err)
	}

	for range 2 {
		if _, err := characters.Posted(ctx, "message:1", sharedFile(t)); err != nil {
			t.Fatal(err)
		}
	}
	coverage, err := characters.Coverage(ctx)
	if err != nil || coverage.Total != 2 {
		t.Fatalf("coverage total = %d, want the link and one post; err=%v", coverage.Total, err)
	}

	if removed, _ := characters.Unlink(ctx, "user"); !removed {
		t.Error("unlink found nothing")
	}
	if _, found, _ := characters.Show(ctx, "user"); found {
		t.Error("the character is still there after unlink")
	}
}

type fixedReleases []releases.Release

func (f fixedReleases) Releases(context.Context) ([]releases.Release, error) { return f, nil }

func TestReleaseFeedAnnouncesOnlyNewReleases(t *testing.T) {
	ctx := context.Background()
	db := openStore(t)
	day := func(n int) time.Time { return time.Date(2026, 11, n, 0, 0, 0, 0, time.UTC) }
	old := releases.Release{Tag: "v0.21.0", Notes: "old", PublishedAt: day(1)}
	fresh := releases.Release{Tag: "v0.22.0", Notes: "new", PublishedAt: day(2)}

	feed := app.ReleaseFeed{Source: fixedReleases{old}, Log: db, NotesLimit: 1000}
	if err := feed.Prime(ctx); err != nil {
		t.Fatal(err)
	}
	if due, _ := feed.Due(ctx); len(due) != 0 {
		t.Fatalf("a new installation replays history: %v", due)
	}

	feed.Source = fixedReleases{fresh, old}
	due, err := feed.Due(ctx)
	if err != nil || len(due) != 1 || due[0].Release.Tag != "v0.22.0" {
		t.Fatalf("due = %v err=%v", due, err)
	}
	if again, _ := feed.Due(ctx); len(again) != 1 {
		t.Error("Due recorded the announcement before it was confirmed")
	}
	if err := feed.Confirm(ctx, "v0.22.0"); err != nil {
		t.Fatal(err)
	}
	if after, _ := feed.Due(ctx); len(after) != 0 {
		t.Errorf("announced twice: %v", after)
	}
	if latest, found, _ := feed.Lookup(ctx, ""); !found || latest.Release.Tag != "v0.22.0" {
		t.Errorf("lookup = %v %v", latest.Release.Tag, found)
	}
}

func TestRankingSkipsUnacceptedDumps(t *testing.T) {
	ctx := context.Background()
	db := openStore(t)
	characters := app.Characters{Store: db, Samples: db, Now: func() time.Time { return time.Unix(1_800_000_000, 0) }}
	if _, err := characters.Link(ctx, "user", sharedFile(t)); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveCharacter(ctx, app.LinkedCharacter{UserID: "junk", Dump: []byte("not a dump"), LinkedAt: time.Unix(1, 0)}); err != nil {
		t.Fatal(err)
	}
	got, err := characters.Ranking(ctx, card.ByLevel, 10)
	if err != nil || len(got) != 1 || got[0].ID != "user" || got[0].Rank != 1 || got[0].Value != got[0].Card.Level {
		t.Fatalf("ranking = %+v err=%v", got, err)
	}
}
