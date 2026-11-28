// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package store

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"wowmcp/internal/community/app"
	"wowmcp/internal/sharedump"
)

var ctx = context.Background()

func openers(t *testing.T) map[string]func() *Store {
	t.Helper()
	dir := t.TempDir()
	return map[string]func() *Store{
		"memory": func() *Store { return mustOpen(t, ":memory:") },
		"file":   func() *Store { return mustOpen(t, filepath.Join(dir, "bot.db")) },
	}
}

func mustOpen(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func identity(class string, level int64) sharedump.Identity {
	return sharedump.Identity{Class: class, Race: "Orc", Faction: "Horde", Level: level, Locale: "enUS", ClientBuild: "1", AddonVersion: "2", DumpedAt: 99}
}

func TestCharacterLifecycle(t *testing.T) {
	for name, open := range openers(t) {
		t.Run(name, func(t *testing.T) {
			s := open()
			if _, ok, err := s.FindCharacter(ctx, "u1"); err != nil || ok {
				t.Fatalf("empty store: ok=%v err=%v", ok, err)
			}
			first := app.LinkedCharacter{UserID: "u1", Dump: []byte{0, 1, 2}, Identity: identity("Mage", 10), LinkedAt: time.Unix(1000, 0).UTC()}
			if err := s.SaveCharacter(ctx, first); err != nil {
				t.Fatal(err)
			}
			got, ok, err := s.FindCharacter(ctx, "u1")
			if err != nil || !ok || !reflect.DeepEqual(got, first) {
				t.Fatalf("round trip: got %+v ok=%v err=%v", got, ok, err)
			}
			second := app.LinkedCharacter{UserID: "u1", Dump: []byte("new"), Identity: identity("Priest", 20), LinkedAt: time.Unix(2000, 0).UTC()}
			if err := s.SaveCharacter(ctx, second); err != nil {
				t.Fatal(err)
			}
			ids, err := s.CharacterIdentities(ctx)
			if err != nil || !reflect.DeepEqual(ids, []sharedump.Identity{second.Identity}) {
				t.Fatalf("upsert kept one row: %+v err=%v", ids, err)
			}
			if existed, err := s.DeleteCharacter(ctx, "u1"); err != nil || !existed {
				t.Fatalf("first delete: %v %v", existed, err)
			}
			if existed, err := s.DeleteCharacter(ctx, "u1"); err != nil || existed {
				t.Fatalf("second delete: %v %v", existed, err)
			}
			if ids, err := s.CharacterIdentities(ctx); err != nil || ids == nil || len(ids) != 0 {
				t.Fatalf("after delete: %+v %v", ids, err)
			}
		})
	}
}

func TestSamplesCountOncePerKey(t *testing.T) {
	for name, open := range openers(t) {
		t.Run(name, func(t *testing.T) {
			s := open()
			for _, sample := range []app.SharedSample{
				{Key: "a", Identity: identity("Mage", 10)},
				{Key: "a", Identity: identity("Rogue", 60)},
				{Key: "b", Identity: identity("Rogue", 60)},
			} {
				if err := s.RecordSample(ctx, sample); err != nil {
					t.Fatal(err)
				}
			}
			ids, err := s.SampleIdentities(ctx)
			if err != nil || len(ids) != 2 || ids[0].Class != "Mage" {
				t.Fatalf("got %+v err=%v", ids, err)
			}
		})
	}
}

func TestAnnouncementLog(t *testing.T) {
	for name, open := range openers(t) {
		t.Run(name, func(t *testing.T) {
			s := open()
			tags, err := s.AnnouncedTags(ctx)
			if err != nil || tags == nil || len(tags) != 0 {
				t.Fatalf("new installation: %v %v", tags, err)
			}
			for range 2 {
				if err := s.MarkAnnounced(ctx, "v1", "v2"); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.MarkAnnounced(ctx); err != nil {
				t.Fatal(err)
			}
			tags, err = s.AnnouncedTags(ctx)
			if err != nil || !reflect.DeepEqual(tags, map[string]bool{"v1": true, "v2": true}) {
				t.Fatalf("got %v err=%v", tags, err)
			}
		})
	}
}

func TestReopenKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bot.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	c := app.LinkedCharacter{UserID: "u", Dump: []byte("d"), Identity: identity("Mage", 5), LinkedAt: time.Unix(5, 0).UTC()}
	if err := s.SaveCharacter(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkAnnounced(ctx, "v1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = mustOpen(t, path)
	if got, ok, err := s.FindCharacter(ctx, "u"); err != nil || !ok || !reflect.DeepEqual(got, c) {
		t.Fatalf("character after reopen: %+v %v %v", got, ok, err)
	}
	if tags, _ := s.AnnouncedTags(ctx); !tags["v1"] {
		t.Fatalf("tags after reopen: %v", tags)
	}
}

func TestMigrationFromEmptyFile(t *testing.T) {
	s := mustOpen(t, filepath.Join(t.TempDir(), "fresh.db"))
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil || version != len(migrations) {
		t.Fatalf("user_version = %d, err=%v", version, err)
	}
	for _, table := range []string{"characters", "samples", "announced"} {
		if _, err := s.db.ExecContext(ctx, "SELECT 1 FROM "+table); err != nil {
			t.Errorf("table %s: %v", table, err)
		}
	}
}

func TestNewerSchemaIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "future.db")
	s := mustOpen(t, path)
	if _, err := s.db.ExecContext(ctx, "PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := Open(path); err == nil {
		t.Fatal("expected an error for a newer schema")
	}
}

func TestBoardMessageIsReplacedPerChannel(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := t.Context()
	if _, found, err := s.BoardMessage(ctx, "c1"); found || err != nil {
		t.Fatalf("empty: found=%v err=%v", found, err)
	}
	for _, id := range []string{"m1", "m2"} {
		if err := s.SaveBoardMessage(ctx, "c1", id); err != nil {
			t.Fatal(err)
		}
	}
	if id, found, err := s.BoardMessage(ctx, "c1"); id != "m2" || !found || err != nil {
		t.Errorf("id=%q found=%v err=%v", id, found, err)
	}
}

func TestSampleKeepsThePostedDump(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.RecordSample(ctx, app.SharedSample{Key: "a", Dump: []byte("dump"), Identity: identity("Mage", 10)}); err != nil {
		t.Fatal(err)
	}
	var dump []byte
	if err := s.db.QueryRowContext(ctx, `SELECT dump FROM samples WHERE key = 'a'`).Scan(&dump); err != nil || string(dump) != "dump" {
		t.Errorf("dump=%q err=%v", dump, err)
	}
}

func TestCharactersListsEveryLinkOldestFirst(t *testing.T) {
	s := mustOpen(t, ":memory:")
	if got, err := s.Characters(ctx); err != nil || len(got) != 0 {
		t.Fatalf("empty store: %v err=%v", got, err)
	}
	for _, c := range []app.LinkedCharacter{
		{UserID: "b", Dump: []byte("2"), Identity: identity("Mage", 10), LinkedAt: time.Unix(2000, 0).UTC()},
		{UserID: "a", Dump: []byte("1"), Identity: identity("Priest", 20), LinkedAt: time.Unix(1000, 0).UTC()},
	} {
		if err := s.SaveCharacter(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Characters(ctx)
	if err != nil || len(got) != 2 || got[0].UserID != "a" || got[1].UserID != "b" || got[0].Identity.Class != "Priest" || string(got[1].Dump) != "2" {
		t.Fatalf("got %+v err=%v", got, err)
	}
}
