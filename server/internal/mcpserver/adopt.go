// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mcpserver

import (
	"log"

	"wowmcp/internal/game/progress"
	"wowmcp/internal/snapshot"
)

// A character's key changes when the client stops or starts telling the realm: "Name-Realm Name", then "Name", then
// "Name-<realm number>", then "Name-<realm number>-<character id>". Its history must follow, or the long history
// starts again from nothing.

type keyedHistory interface {
	Keys() ([]string, error)
	HasAdopted(to, from string) bool
	Adopt(from, to string, times []int64) error
	Expel(key string, times []int64) error
}

type adoptingLedger interface {
	Adopt(from, to string, spans []progress.Span) error
	Import(character string, files progress.History) error
	Forget(character string) error
}

// adoptFormerKeys gives every character that has a realm in its key the history kept under its former keys.
// Called before the dump is recorded, so the copied dumps are imported before the keep limit trims them.
func adoptFormerKeys(db *snapshot.Database, history History, ledger Ledger) {
	files, ok := history.(keyedHistory)
	if !ok {
		return
	}
	keys, err := files.Keys()
	if err != nil || len(keys) == 0 {
		return
	}
	for _, key := range db.CharacterNames() {
		if snapshot.RealmOf(key) == "" {
			continue
		}
		expelStrangers(key, db.Characters[key], keys, history, files, ledger)
		adopted := false
		for _, old := range formerKeys(db, key, keys, history, files) {
			adopted = adoptShare(shareOf(db.Characters[key], history, old), key, files, ledger) || adopted
		}
		if long, ok := ledger.(adoptingLedger); ok && adopted {
			if err := long.Import(key, history); err != nil {
				log.Printf("history database: importing %q: %v", key, err)
			}
		}
	}
}

// formerKeys are the history keys with the character's name that can hold its earlier dumps: a key without the
// character id that no character in the dump uses, while the character has no history of its own yet, and the
// "Name-<realm number>" key of its realm, once.
// shortcut: two characters with one name, class and race cannot be told apart in dumps from before the character
// id; each takes the old history. Upgrade when those dumps can be matched some other way.
func formerKeys(db *snapshot.Database, key string, keys []string, history History, files keyedHistory) []string {
	own := snapshot.ParseKey(key)
	var former []string
	fresh := -1
	for _, old := range keys {
		was := snapshot.ParseKey(old)
		if old == key || was.Name != own.Name || was.ID != "" {
			continue
		}
		if was.SharedByNamesakes() && own.ID != "" {
			if was.Realm == own.Realm && !files.HasAdopted(key, old) {
				former = append(former, old)
			}
			continue
		}
		if _, live := db.Characters[old]; live {
			continue
		}
		if fresh < 0 {
			fresh = 0
			if times, err := history.List(key); err == nil && len(times) == 0 {
				fresh = 1
			}
		}
		if fresh == 1 {
			former = append(former, old)
		}
	}
	return former
}

// share is the part of a former key's history that belongs to one character.
type share struct {
	from  string
	times []int64
	spans []progress.Span
}

// shareOf picks the dumps under the former key that have the character's class and race.
func shareOf(character snapshot.Snapshot, history History, from string) share {
	class, race := character.ClassAndRace()
	times, err := history.List(from)
	if err != nil || class == "" || race == "" {
		return share{from: from}
	}
	owned := map[int64]bool{}
	for _, at := range times {
		if s, err := history.Load(from, at); err == nil {
			c, r := s.ClassAndRace()
			owned[at] = c == class && r == race
		}
	}
	out := share{from: from, spans: progress.SpansOf(times, func(at int64) bool { return owned[at] })}
	for _, at := range times {
		if owned[at] {
			out.times = append(out.times, at)
		}
	}
	return out
}

// adoptShare copies the share to the key; an empty share is still remembered as looked at. Reports whether anything
// was there to copy.
func adoptShare(s share, key string, files keyedHistory, ledger Ledger) bool {
	if err := files.Adopt(s.from, key, s.times); err != nil {
		log.Printf("history: adopting %q as %q: %v", s.from, key, err)
	}
	if long, ok := ledger.(adoptingLedger); ok && len(s.spans) > 0 {
		if err := long.Adopt(s.from, key, s.spans); err != nil {
			log.Printf("history database: adopting %q as %q: %v", s.from, key, err)
		}
	}
	return len(s.times) > 0
}

// expelStrangers undoes what a server from before the character id did: it copied a shared history whole to the
// first character that logged in under a new key. A key with a character id holds one character, so the dumps of
// another class or race are removed from it, as long as the shared key still has them, and its long history is
// built again by the adoption that follows.
func expelStrangers(key string, character snapshot.Snapshot, keys []string, history History, files keyedHistory, ledger Ledger) {
	own := snapshot.ParseKey(key)
	class, race := character.ClassAndRace()
	if own.ID == "" || class == "" || race == "" {
		return
	}
	shared := map[int64]bool{}
	for _, old := range keys {
		if was := snapshot.ParseKey(old); was.Name == own.Name && was.Realm == own.Realm && was.SharedByNamesakes() {
			times, _ := history.List(old)
			for _, at := range times {
				shared[at] = true
			}
		}
	}
	var strangers []int64
	times, _ := history.List(key)
	for _, at := range times {
		if s, err := history.Load(key, at); err == nil && shared[at] {
			if c, r := s.ClassAndRace(); c != "" && (c != class || r != race) {
				strangers = append(strangers, at)
			}
		}
	}
	if len(strangers) == 0 {
		return
	}
	if err := files.Expel(key, strangers); err != nil {
		log.Printf("history: removing foreign dumps from %q: %v", key, err)
		return
	}
	if long, ok := ledger.(adoptingLedger); ok {
		if err := long.Forget(key); err != nil {
			log.Printf("history database: forgetting %q: %v", key, err)
		}
	}
}
