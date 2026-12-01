// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package app_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"wowmcp/internal/community/app"
)

const gistID = "82e2d3c9da0ec1bffcbe4a73ba8121d2"

type fakeIssues struct {
	issues   []app.SharedIssue
	files    map[string][]byte
	listErr  error
	fetches  map[string]int
	fetchErr map[string]error
}

func (f *fakeIssues) SharedIssues(context.Context) ([]app.SharedIssue, error) {
	return f.issues, f.listErr
}

func (f *fakeIssues) GistFile(_ context.Context, id string) ([]byte, error) {
	f.fetches[id]++
	if err := f.fetchErr[id]; err != nil {
		return nil, err
	}
	return f.files[id], nil
}

func issue(number int, author, owner, id string) app.SharedIssue {
	return app.SharedIssue{
		Number: number, URL: fmt.Sprintf("https://github.com/o/r/issues/%d", number), Author: author,
		Body: fmt.Sprintf("Shared.\n\n**The dump:** https://gist.github.com/%s/%s\n", owner, id),
	}
}

func newImporter(t *testing.T, issues ...app.SharedIssue) (*app.SharedIssues, *fakeIssues) {
	t.Helper()
	db := openStore(t)
	src := &fakeIssues{issues: issues, files: map[string][]byte{}, fetches: map[string]int{}, fetchErr: map[string]error{}}
	return &app.SharedIssues{
		Source: src, Samples: db, Owner: "Piekario",
		Characters: app.Characters{Store: db, Samples: db, Now: time.Now},
	}, src
}

func TestImportStoresAnAcceptedDumpOnce(t *testing.T) {
	ctx := context.Background()
	imp, src := newImporter(t, issue(31, "piekario", "PIEKARIO", gistID))
	src.files[gistID] = sharedFile(t)

	got, err := imp.Import(ctx)
	if err != nil || len(got) != 1 || got[0].IssueURL != "https://github.com/o/r/issues/31" || !got[0].Accepted() {
		t.Fatalf("first import = %+v, %v", got, err)
	}
	got, err = imp.Import(ctx)
	if err != nil || len(got) != 0 || src.fetches[gistID] != 1 {
		t.Fatalf("second import = %+v, %v, fetches %d", got, err, src.fetches[gistID])
	}
	cov, err := imp.Characters.Coverage(ctx)
	if err != nil || cov.Total != 1 {
		t.Fatalf("coverage total = %d, %v", cov.Total, err)
	}

	restarted := &app.SharedIssues{Source: src, Samples: imp.Samples, Characters: imp.Characters, Owner: "Piekario"}
	if got, _ := restarted.Import(ctx); len(got) != 0 || src.fetches[gistID] != 1 {
		t.Errorf("a stored issue was fetched again after a restart: %+v, fetches %d", got, src.fetches[gistID])
	}
}

func TestImportFetchesOnlyTheOwnersIssuesAndGists(t *testing.T) {
	imp, src := newImporter(t,
		issue(1, "stranger", "Piekario", gistID),
		issue(2, "Piekario", "stranger", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
		app.SharedIssue{Number: 3, Author: "Piekario", Body: "https://evil.example/gist.github.com/Piekario/" + gistID},
		app.SharedIssue{Number: 4, Author: "Piekario", Body: "https://gist.github.com/Piekario/" + gistID + "-x"},
	)
	got, err := imp.Import(context.Background())
	if err != nil || len(got) != 0 || len(src.fetches) != 0 {
		t.Fatalf("got %+v, %v, fetches %v", got, err, src.fetches)
	}
}

func TestImportWithoutAnOwnerTrustsNobody(t *testing.T) {
	imp, src := newImporter(t, issue(1, "", "", gistID))
	imp.Owner = ""
	if got, _ := imp.Import(context.Background()); len(got) != 0 || len(src.fetches) != 0 {
		t.Fatalf("got %+v, fetches %v", got, src.fetches)
	}
}

func TestImportRemembersWhatWasNotAccepted(t *testing.T) {
	imp, src := newImporter(t, issue(5, "Piekario", "Piekario", gistID))
	src.files[gistID] = []byte("WowMcpDB = {\n}")
	if got, err := imp.Import(context.Background()); err == nil || !strings.Contains(err.Error(), "issue 5: dump refused") || len(got) != 0 {
		t.Fatalf("first import: got %+v, %v", got, err)
	}
	for range 2 {
		if got, err := imp.Import(context.Background()); err != nil || len(got) != 0 {
			t.Fatalf("got %+v, %v", got, err)
		}
	}
	if src.fetches[gistID] != 1 {
		t.Errorf("fetches = %d, want 1", src.fetches[gistID])
	}
}

func TestImportOneFailingIssueDoesNotBlockTheOthers(t *testing.T) {
	other := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	imp, src := newImporter(t, issue(7, "Piekario", "Piekario", other), issue(6, "Piekario", "Piekario", gistID))
	src.files[gistID] = sharedFile(t)
	src.fetchErr[other] = errors.New("gist gone")

	got, err := imp.Import(context.Background())
	if len(got) != 1 || got[0].IssueURL != "https://github.com/o/r/issues/6" {
		t.Fatalf("got %+v", got)
	}
	if err == nil {
		t.Fatal("the failure was not reported")
	}
	for range 4 {
		_, _ = imp.Import(context.Background())
	}
	if src.fetches[other] != 3 {
		t.Errorf("a failing gist was fetched %d times, want 3", src.fetches[other])
	}
}

func TestImportListFailureIsReturned(t *testing.T) {
	imp, src := newImporter(t)
	src.listErr = errors.New("rate limited")
	if _, err := imp.Import(context.Background()); err == nil {
		t.Fatal("want the list error")
	}
}
