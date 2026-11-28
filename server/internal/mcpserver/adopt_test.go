// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mcpserver

import (
	"path/filepath"
	"slices"
	"testing"

	"wowmcp/internal/game/progress"
	"wowmcp/internal/ledger"
	"wowmcp/internal/snapshot"
	"wowmcp/internal/storage"
)

func dumpOf(at int64, class, race string) snapshot.Snapshot {
	return snapshot.Snapshot{
		"dumpedAt":  at,
		"character": map[string]any{"level": int64(30), "moneyCopper": at, "classToken": class, "raceToken": race, "health": int64(50)},
		"spells":    []any{map[string]any{"name": "Attack"}},
		"equipment": []any{map[string]any{"slot": "Chest"}},
	}
}

func TestACharacterWithANewKeyTakesItsOldHistory(t *testing.T) {
	dir := t.TempDir()
	files := storage.NewHistory(dir, 3)
	long, err := ledger.Open(filepath.Join(dir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer long.Close()
	save := func(key string, at int64, class, race string) {
		t.Helper()
		if err := files.Save(key, dumpOf(at, class, race)); err != nil {
			t.Fatal(err)
		}
	}
	save("Ana-Old Realm Two", 100, "WARLOCK", "Scourge")
	save("Ana-Old Realm Two", 200, "WARLOCK", "Scourge")
	save("Ana", 300, "WARLOCK", "Scourge")
	save("Ana", 400, "WARLOCK", "Scourge")
	save("Ana-Old Realm Seven", 150, "HUNTER", "NightElf")
	save("Anabel", 160, "WARLOCK", "Scourge")
	save("Ana-77", 170, "WARLOCK", "Scourge")

	db := &snapshot.Database{Characters: map[string]snapshot.Snapshot{
		"Ana-55": dumpOf(500, "WARLOCK", "Scourge"),
		"Ana-77": dumpOf(510, "WARLOCK", "Scourge"),
	}}
	adoptFormerKeys(db, files, long)
	files.Record(db)
	long.Record(db, files)

	points, err := long.Points("Ana-55")
	if err != nil {
		t.Fatal(err)
	}
	var times []int64
	for _, p := range points {
		times = append(times, p.At)
	}
	if want := []int64{100, 200, 300, 400, 500}; len(times) != len(want) || times[0] != 100 || times[4] != 500 {
		t.Fatalf("ledger points of the new key = %v, want %v (the keep limit must not cut the import)", times, want)
	}
	if kept, _ := files.List("Ana-55"); len(kept) != 3 || kept[2] != 500 {
		t.Fatalf("file history of the new key = %v", kept)
	}
	if old, _ := files.List("Ana"); len(old) != 2 {
		t.Fatalf("the old key lost its dumps: %v", old)
	}
	if other, _ := long.Points("Ana-77"); len(other) != 2 {
		t.Fatalf("a character with its own history adopted someone else's: %+v", other)
	}

	adoptFormerKeys(db, files, long)
	if again, _ := long.Points("Ana-55"); len(again) != 5 {
		t.Fatalf("a second run changed the history: %d points", len(again))
	}
}

// Addons 0.20.0 to 0.22.0 saved every same-named character of a realm under "Name-<realm number>". Each character
// takes its own dumps, points and events out of that history, in whatever order the characters log in, also when a
// server from before the fix already recorded the new key.
func TestNamesakesSplitTheirSharedHistory(t *testing.T) {
	dir := t.TempDir()
	files := storage.NewHistory(dir, 20)
	long, err := ledger.Open(filepath.Join(dir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer long.Close()
	event := func(at int64) map[string]any {
		return map[string]any{"entries": []any{map[string]any{"kind": "level", "level": at, "at": at}}}
	}
	record := func(key string, at int64, class, race string) *snapshot.Database {
		t.Helper()
		dump := dumpOf(at, class, race)
		dump["eventLog"] = event(at - 5)
		db := &snapshot.Database{Characters: map[string]snapshot.Snapshot{key: dump}}
		adoptFormerKeys(db, files, long)
		files.Record(db)
		long.Record(db, files)
		return db
	}
	record("Ana-77", 100, "WARLOCK", "Scourge")
	record("Ana-77", 200, "WARLOCK", "Scourge")
	record("Ana-77", 300, "SHAMAN", "Troll")
	record("Ana-77", 400, "WARLOCK", "Scourge")
	record("Ana-77", 500, "ROGUE", "Orc")

	// The Warlock logs in first, while the shared key still holds the Rogue's dump, and an older server has already
	// recorded the new key.
	if err := files.Save("Ana-77-00AA11", dumpOf(600, "WARLOCK", "Scourge")); err != nil {
		t.Fatal(err)
	}
	db := &snapshot.Database{Characters: map[string]snapshot.Snapshot{
		"Ana-77":        dumpOf(500, "ROGUE", "Orc"),
		"Ana-77-00AA11": dumpOf(610, "WARLOCK", "Scourge"),
		"Ana-78-00CC33": dumpOf(620, "WARLOCK", "Scourge"),
	}}
	for range 2 {
		adoptFormerKeys(db, files, long)
		files.Record(db)
		long.Record(db, files)
	}
	record("Ana-77-00BB22", 700, "ROGUE", "Orc")

	for key, want := range map[string][]int64{
		"Ana-77-00AA11": {100, 200, 400, 600, 610},
		"Ana-77-00BB22": {500, 700},
		"Ana-78-00CC33": {620},
	} {
		if kept, _ := files.List(key); !sameTimes(kept, want) {
			t.Errorf("%s: file history %v, want %v", key, kept, want)
		}
		points, _ := long.Points(key)
		var at []int64
		for _, p := range points {
			at = append(at, p.At)
		}
		if !sameTimes(at, want) {
			t.Errorf("%s: ledger points %v, want %v", key, at, want)
		}
	}
	events, _ := long.Events("Ana-77-00AA11", 0, 1000)
	if len(events) != 3 {
		t.Errorf("the Warlock's events: %+v, want those before the dumps at 100, 200 and 400", events)
	}
	if events, _ := long.Events("Ana-77-00BB22", 0, 1000); len(events) != 2 {
		t.Errorf("the Rogue's events: %+v, want those before the dumps at 500 and 700", events)
	}
	if shared, _ := files.List("Ana-77"); len(shared) != 5 {
		t.Errorf("the shared key lost dumps: %v", shared)
	}
}

func sameTimes(got, want []int64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// A server from before the character id copied the shared history whole to the first character with a new key.
func TestForeignDumpsLeaveAKeyWithACharacterID(t *testing.T) {
	dir := t.TempDir()
	files := storage.NewHistory(dir, 50)
	long, err := ledger.Open(filepath.Join(dir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer long.Close()
	rogue, warlock := "Ana-6842-00AA11", "Ana-6842-00BB22"
	for at, class := range map[int64]string{100: "WARLOCK", 200: "WARLOCK", 300: "ROGUE"} {
		race := map[string]string{"WARLOCK": "Scourge", "ROGUE": "Orc"}[class]
		for _, key := range []string{"Ana-6842", rogue} {
			if err := files.Save(key, dumpOf(at, class, race)); err != nil {
				t.Fatal(err)
			}
		}
	}
	shared := &snapshot.Database{Characters: map[string]snapshot.Snapshot{"Ana-6842": dumpOf(300, "ROGUE", "Orc")}}
	long.Record(shared, files)
	if err := long.Adopt("Ana-6842", rogue, []progress.Span{{After: 0, Until: 300}}); err != nil {
		t.Fatal(err)
	}

	db := &snapshot.Database{Characters: map[string]snapshot.Snapshot{
		rogue: dumpOf(400, "ROGUE", "Orc"), warlock: dumpOf(410, "WARLOCK", "Scourge"),
	}}
	for range 2 {
		adoptFormerKeys(db, files, long)
		files.Record(db)
		long.Record(db, files)
	}

	for key, want := range map[string][]int64{rogue: {300, 400}, warlock: {100, 200, 410}, "Ana-6842": {100, 200, 300}} {
		kept, _ := files.List(key)
		if !slices.Equal(kept, want) {
			t.Errorf("files of %s = %v, want %v", key, kept, want)
		}
	}
	for key, want := range map[string]int{rogue: 2, warlock: 3} {
		if points, _ := long.Points(key); len(points) != want {
			t.Errorf("ledger points of %s = %d, want %d", key, len(points), want)
		}
	}
}
