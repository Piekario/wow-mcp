// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package help

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func sampleFS() fstest.MapFS {
	return fstest.MapFS{
		"topics/zeta.md":         {Data: []byte("# Zeta topic\n> Last one.\n\nZeta body line.\n")},
		"topics/alpha.md":        {Data: []byte("\n\n# Alpha topic\n\nFirst line.\n\nSecond line.\n\n")},
		"tools/wow_bags.md":      {Data: []byte("# wow_bags\r\n> Bags and slots.\r\n\r\nWhat is in the bags.\r\n")},
		"tools/wow_character.md": {Data: []byte("# wow_character\n\nNo summary here.\n")},
		"topics/readme.txt":      {Data: []byte("# not loaded\n")},
	}
}

func TestLoadParsesTitleSummaryAndBody(t *testing.T) {
	lib, err := Load(sampleFS())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cases := []struct {
		name string
		got  func() (Entry, bool)
		want Entry
	}{
		{"topic with summary", func() (Entry, bool) { return lib.Topic("zeta") }, Entry{ID: "zeta", Title: "Zeta topic", Summary: "Last one.", Body: "Zeta body line."}},
		{"topic without summary keeps blank-separated body", func() (Entry, bool) { return lib.Topic("alpha") }, Entry{ID: "alpha", Title: "Alpha topic", Body: "First line.\n\nSecond line."}},
		{"CRLF tool with summary", func() (Entry, bool) { return lib.Tool("wow_bags") }, Entry{ID: "wow_bags", Title: "wow_bags", Summary: "Bags and slots.", Body: "What is in the bags."}},
		{"tool with title only", func() (Entry, bool) { return lib.Tool("wow_character") }, Entry{ID: "wow_character", Title: "wow_character", Body: "No summary here."}},
	}
	for _, c := range cases {
		got, ok := c.got()
		if !ok {
			t.Errorf("%s: not found", c.name)
			continue
		}
		if got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestLoadIgnoresOtherFiles(t *testing.T) {
	lib, err := Load(sampleFS())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, ok := lib.Topic("readme"); ok {
		t.Error("a .txt file was loaded as a topic")
	}
}

func TestLoadMissingTitleNamesFile(t *testing.T) {
	cases := []struct {
		name string
		data string
	}{
		{"no heading", "Just text.\n"},
		{"heading without space", "#Title\nbody\n"},
		{"empty title", "# \nbody\n"},
		{"empty file", ""},
	}
	for _, c := range cases {
		fsys := fstest.MapFS{"topics/broken.md": {Data: []byte(c.data)}}
		_, err := Load(fsys)
		if err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), "topics/broken.md") {
			t.Errorf("%s: error %q does not name the file", c.name, err)
		}
	}
}

func TestLoadSortsByID(t *testing.T) {
	fsys := fstest.MapFS{
		"tools/wow_vendor.md":    {Data: []byte("# wow_vendor\n")},
		"tools/wow_bags.md":      {Data: []byte("# wow_bags\n")},
		"tools/wow_character.md": {Data: []byte("# wow_character\n")},
	}
	lib, err := Load(fsys)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	var ids []string
	for _, e := range lib.SuggestTools("", 10) {
		ids = append(ids, e.ID)
	}
	want := []string{"wow_bags", "wow_character", "wow_vendor"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("order = %v, want %v", ids, want)
	}
}

func TestLookupIsCaseInsensitiveAndTrimmed(t *testing.T) {
	lib, err := Load(sampleFS())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cases := []struct {
		typed string
		want  string
		ok    bool
	}{
		{"WOW_BAGS", "wow_bags", true},
		{"  Wow_Bags  ", "wow_bags", true},
		{"wow_bag", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		e, ok := lib.Tool(c.typed)
		if ok != c.ok || e.ID != c.want {
			t.Errorf("Tool(%q) = %q, %v; want %q, %v", c.typed, e.ID, ok, c.want, c.ok)
		}
	}
	if e, ok := lib.Topic(" ZETA "); !ok || e.ID != "zeta" {
		t.Errorf("Topic(\" ZETA \") = %q, %v", e.ID, ok)
	}
}

func TestSuggestMatchesIDOrTitleInIDOrder(t *testing.T) {
	fsys := fstest.MapFS{
		"tools/wow_bags.md":      {Data: []byte("# wow_bags\n> Bags and slots.\n\nx\n")},
		"tools/wow_character.md": {Data: []byte("# wow_character\n> Level and gold.\n\nx\n")},
		"tools/wow_gold.md":      {Data: []byte("# Gold history\n\nx\n")},
		"tools/wow_quests.md":    {Data: []byte("# wow_quests\n\nx\n")},
	}
	lib, err := Load(fsys)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cases := []struct {
		name  string
		typed string
		limit int
		want  []string
	}{
		{"matches ID case-insensitively", "QUEST", 10, []string{"wow_quests"}},
		{"matches title", "gold", 10, []string{"wow_gold"}},
		{"matches summary text is not enough", "slots", 10, nil},
		{"empty text returns first limit", "", 2, []string{"wow_bags", "wow_character"}},
		{"limit caps results", "wow_", 3, []string{"wow_bags", "wow_character", "wow_gold"}},
		{"zero limit returns nothing", "", 0, nil},
	}
	for _, c := range cases {
		var got []string
		for _, e := range lib.SuggestTools(c.typed, c.limit) {
			got = append(got, e.ID)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSuggestTopicsUsesTopics(t *testing.T) {
	lib, err := Load(sampleFS())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := lib.SuggestTopics("topic", 5)
	if len(got) != 2 || got[0].ID != "alpha" || got[1].ID != "zeta" {
		t.Errorf("SuggestTopics = %+v", got)
	}
	if n := len(lib.SuggestTools("topic", 5)); n != 0 {
		t.Errorf("SuggestTools found %d topic entries", n)
	}
}
