// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package releases

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func day(d int) time.Time { return time.Date(2026, 5, d, 12, 0, 0, 0, time.UTC) }

func tags(rs []Release) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Tag)
	}
	return out
}

var sample = []Release{
	{Tag: "v0.23.0-rc1", PublishedAt: day(9), Prerelease: true},
	{Tag: "v0.22.0", PublishedAt: day(5)},
	{Tag: "v0.24.0", Draft: true},
	{Tag: "v0.21.0", PublishedAt: day(1)},
}

func TestPending(t *testing.T) {
	tests := []struct {
		name      string
		announced map[string]bool
		firstRun  bool
		want      []string
	}{
		{"all oldest first, drafts skipped", nil, false, []string{"v0.21.0", "v0.22.0", "v0.23.0-rc1"}},
		{"announced skipped", map[string]bool{"v0.21.0": true}, false, []string{"v0.22.0", "v0.23.0-rc1"}},
		{"everything announced", map[string]bool{"v0.21.0": true, "v0.22.0": true, "v0.23.0-rc1": true}, false, nil},
		{"first run", nil, true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tags(Pending(sample, tt.announced, tt.firstRun)); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFind(t *testing.T) {
	tests := []struct {
		version string
		want    string
		ok      bool
	}{
		{"0.22.0", "v0.22.0", true},
		{"v0.22.0", "v0.22.0", true},
		{"  v0.21.0 ", "v0.21.0", true},
		{"v0.23.0-rc1", "v0.23.0-rc1", true},
		{"", "v0.22.0", true},
		{"0.24.0", "", false},
		{"9.9.9", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			got, ok := Find(sample, tt.version)
			if ok != tt.ok || got.Tag != tt.want {
				t.Fatalf("got %q %v, want %q %v", got.Tag, ok, tt.want, tt.ok)
			}
		})
	}
	if _, ok := Find([]Release{{Tag: "v1", Prerelease: true}}, ""); ok {
		t.Fatal("only a prerelease exists: want no result")
	}
}

func TestAnnounceNotes(t *testing.T) {
	r := Release{Tag: "v0.22.0", Name: "Quest tools"}
	tests := []struct {
		name      string
		notes     string
		limit     int
		want      string
		truncated bool
	}{
		{"short", "- one\n- two", 100, "- one\n- two", false},
		{"exact fit", "abc\ndef", 7, "abc\ndef", false},
		{"cut at line", "aaa\nbbb\nccc", 8, "aaa\nbbb", true},
		{"never mid line", "aaa\nbbb\nccc", 6, "aaa", true},
		{"strip tag heading", "## v0.22.0\n\n- one", 100, "- one", false},
		{"strip name heading", "# Quest tools\n- one", 100, "- one", false},
		{"keep other heading", "## Added\n- one", 100, "## Added\n- one", false},
		{"long first line", "alpha beta gamma delta", 12, "alpha beta…", true},
		{"long single word", "abcdefghij", 5, "abcd…", true},
		{"runes not bytes", "ééé\nààà", 3, "ééé", true},
		{"crlf", "a\r\nb", 10, "a\nb", false},
		{"empty", "", 10, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := Announce(Release{Tag: r.Tag, Name: r.Name, Notes: tt.notes}, tt.limit)
			if a.Notes != tt.want || a.Truncated != tt.truncated {
				t.Fatalf("got %q %v, want %q %v", a.Notes, a.Truncated, tt.want, tt.truncated)
			}
			if n := len([]rune(a.Notes)); n > tt.limit {
				t.Fatalf("notes are %d runes, limit %d", n, tt.limit)
			}
		})
	}
}

func TestAnnounceLinksAndMention(t *testing.T) {
	r := Release{Tag: "v1", URL: "https://github.com/x/y/releases/tag/v1", Prerelease: true}
	a := Announce(r, 100)
	if !a.MentionTester {
		t.Fatal("prerelease must mention testers")
	}
	labels := []string{}
	for _, l := range a.Links {
		labels = append(labels, l.Label)
		if !strings.HasPrefix(l.URL, "https://") {
			t.Fatalf("bad link %+v", l)
		}
	}
	if !reflect.DeepEqual(labels, []string{"GitHub release", "CurseForge", "npm"}) || a.Links[0].URL != r.URL {
		t.Fatalf("links: %+v", a.Links)
	}
	if Announce(Release{Tag: "v2"}, 10).MentionTester {
		t.Fatal("stable release must not mention testers")
	}
}
