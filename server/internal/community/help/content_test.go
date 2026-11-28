// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package help

import (
	"testing"
	"unicode/utf8"
)

const (
	maxBodyRunes    = 1500
	maxSummaryRunes = 100
)

func TestDefaultEntriesAreWellFormed(t *testing.T) {
	lib, err := Default()
	if err != nil {
		t.Fatalf("Default: %v", err)
	}
	for kind, entries := range map[string][]Entry{"topic": lib.topics, "tool": lib.tools} {
		for _, e := range entries {
			if e.Title == "" {
				t.Errorf("%s %s: empty title", kind, e.ID)
			}
			if e.Body == "" {
				t.Errorf("%s %s: empty body", kind, e.ID)
			}
			if n := utf8.RuneCountInString(e.Body); n > maxBodyRunes {
				t.Errorf("%s %s: body is %d runes, limit %d", kind, e.ID, n, maxBodyRunes)
			}
			if n := utf8.RuneCountInString(e.Summary); n > maxSummaryRunes {
				t.Errorf("%s %s: summary is %d runes, limit %d", kind, e.ID, n, maxSummaryRunes)
			}
		}
	}
}

func TestDefaultHasRequiredTopics(t *testing.T) {
	lib, err := Default()
	if err != nil {
		t.Fatalf("Default: %v", err)
	}
	for _, id := range []string{"install", "share-dump"} {
		if _, ok := lib.Topic(id); !ok {
			t.Errorf("topic %q missing", id)
		}
	}
}
