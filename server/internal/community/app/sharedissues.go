// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// SharedIssue is a GitHub issue opened by the web share page.
type SharedIssue struct {
	Number int
	URL    string
	Author string
	Body   string
}

type IssueSource interface {
	// SharedIssues returns the issues labelled as shared dumps, newest first.
	SharedIssues(ctx context.Context) ([]SharedIssue, error)
	// GistFile returns the content of the first file of the gist.
	GistFile(ctx context.Context, gistID string) ([]byte, error)
}

// ImportedDump is a newly stored dump and the issue it came from.
type ImportedDump struct {
	IssueURL string
	Submission
}

// maxStrikes is how many failed fetches of one issue are tolerated before it is left alone.
const maxStrikes = 3

var gistLink = regexp.MustCompile(`https://gist\.github\.com/([A-Za-z0-9-]{1,39})/([0-9a-f]{20,64})(?:$|[^0-9A-Za-z_-])`)

// SharedIssues stores the dumps shared through the web page, each issue once. Anyone can open an issue with
// the label, so only the owner's own issues pointing at the owner's own gists are fetched.
type SharedIssues struct {
	Source     IssueSource
	Characters Characters
	Samples    SampleStore
	// Owner is the account that owns the repository and creates the issues.
	Owner string

	mu sync.Mutex
	// strikes lives for the process only: a restart tries the leftovers once more, which is cheap enough.
	strikes map[int]int
}

// Import fetches the dumps of issues not seen before. A failing issue is skipped and reported in the error,
// next to the dumps that were stored.
func (s *SharedIssues) Import(ctx context.Context) ([]ImportedDump, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.strikes == nil {
		s.strikes = map[int]int{}
	}
	issues, err := s.Source.SharedIssues(ctx)
	if err != nil {
		return nil, err
	}
	var imported []ImportedDump
	var failures []error
	for _, issue := range issues {
		if s.strikes[issue.Number] >= maxStrikes {
			continue
		}
		dump, ok, err := s.importIssue(ctx, issue)
		if err != nil {
			s.strikes[issue.Number]++
			failures = append(failures, fmt.Errorf("issue %d: %w", issue.Number, err))
		} else if ok {
			imported = append(imported, dump)
		}
	}
	return imported, errors.Join(failures...)
}

func (s *SharedIssues) importIssue(ctx context.Context, issue SharedIssue) (ImportedDump, bool, error) {
	key := "issue:" + strconv.Itoa(issue.Number)
	stored, err := s.Samples.HasSample(ctx, key)
	if err != nil || stored {
		return ImportedDump{}, false, err
	}
	gistID, trusted := s.trustedGist(issue)
	if !trusted {
		s.strikes[issue.Number] = maxStrikes
		return ImportedDump{}, false, nil
	}
	file, err := s.Source.GistFile(ctx, gistID)
	if err != nil {
		return ImportedDump{}, false, err
	}
	sub, err := s.Characters.Posted(ctx, key, file)
	if err != nil {
		return ImportedDump{}, false, err
	}
	if !sub.Accepted() {
		// Reported once: a dump from a newer addon than this build is refused for a section it does not know.
		s.strikes[issue.Number] = maxStrikes - 1
		return ImportedDump{}, false, fmt.Errorf("dump refused: %s", sub.Assessment.Reason)
	}
	return ImportedDump{IssueURL: issue.URL, Submission: sub}, true, nil
}

// trustedGist returns the gist ID when the issue and its gist both belong to the owner.
func (s *SharedIssues) trustedGist(issue SharedIssue) (string, bool) {
	m := gistLink.FindStringSubmatch(issue.Body)
	if m == nil || s.Owner == "" || !strings.EqualFold(issue.Author, s.Owner) || !strings.EqualFold(m[1], s.Owner) {
		return "", false
	}
	return m[2], true
}
