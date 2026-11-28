// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package queststory

import (
	"testing"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/snapshot"
)

func config() map[string]any {
	quest := func(sub string, id, level, at int64) map[string]any {
		return map[string]any{"Event": "Quest", "SubType": sub, "Quest": id, "Level": level, "Timestamp": at}
	}
	return map[string]any{"char": map[string]any{
		"Ana Tv": map[string]any{
			"journey": []any{
				quest("Complete", 10, 3, 300),
				quest("Accept", 10, 2, 100),
				map[string]any{"Event": "Level", "NewLevel": int64(3), "Timestamp": int64(200)},
				quest("Abandon", 11, 3, 400),
				quest("Unknown", 12, 3, 500),
				map[string]any{"Event": "Note", "Timestamp": int64(600)},
			},
			"complete": map[string]any{"10": true, "11": false, "12": true},
		},
		"Ana Bank": map[string]any{},
	}}
}

func TestRead(t *testing.T) {
	dump := snapshot.Snapshot{"quests": []any{map[string]any{"id": int64(10), "title": "Cave Mushrooms"}}}

	j, keys, found := Read(config(), charkey.Identity{Name: "Ana", Surname: "Tv"}, dump)
	if !found || j.AddonKey != "Ana Tv" || j.CompletedCount != 2 || len(keys) != 2 {
		t.Fatalf("journey %+v keys %v found %v", j, keys, found)
	}
	want := []Entry{
		{Kind: Accepted, QuestID: 10, Name: "Cave Mushrooms", Level: 2, At: 100},
		{Kind: LevelUp, Level: 3, At: 200},
		{Kind: Completed, QuestID: 10, Name: "Cave Mushrooms", Level: 3, At: 300},
		{Kind: Abandoned, QuestID: 11, Level: 3, At: 400},
	}
	if len(j.Entries) != len(want) {
		t.Fatalf("entries %+v", j.Entries)
	}
	for i, e := range want {
		if j.Entries[i] != e {
			t.Errorf("entry %d: %+v", i, j.Entries[i])
		}
	}
	if _, keys, found := Read(config(), charkey.Identity{Name: "Ana"}, dump); found || len(keys) != 2 {
		t.Errorf("a namesake without a surname must not be matched: %v %v", keys, found)
	}
}

func TestTell(t *testing.T) {
	j, _, _ := Read(config(), charkey.Identity{Name: "Ana", Surname: "Tv"}, snapshot.Snapshot{})

	all := Tell(j, Query{})
	if all.Matching != 4 || len(all.Entries) != 4 || all.Unnamed != 3 || all.CompletedCount != 2 {
		t.Errorf("no filter: %+v", all)
	}
	if got := Tell(j, Query{Limit: 1}); got.Matching != 4 || len(got.Entries) != 1 || got.Entries[0].Kind != Abandoned {
		t.Errorf("limit keeps the newest: %+v", got)
	}
	if got := Tell(j, Query{Since: 300, Level: 3}); got.Matching != 2 {
		t.Errorf("since and level: %+v", got)
	}
	if out := Render(Tell(j, Query{Limit: 1})); out["truncatedNote"] == nil || out["unnamedNote"] == nil {
		t.Errorf("notes missing: %v", out)
	}
}
