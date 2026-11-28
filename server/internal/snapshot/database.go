// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package snapshot

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Database holds the snapshots of all characters on the account (SavedVariables are shared per account).
type Database struct {
	Path    string    // where it was loaded from (for wow_status)
	ModTime time.Time // when the file changed
	Last    string    // the most recently dumped character
	// Account is the WTF account folder the dump was read from ("" when the path does not say, e.g. --file).
	Account string
	// OtherAccounts are the folder names of other accounts that also have a dump (never read); sorted.
	OtherAccounts []string
	// AccountPinned says the account was chosen by the player (--account / WOW_ACCOUNT), not by "newest dump".
	AccountPinned bool
	Characters    map[string]Snapshot
}

// AltsHint says where the characters in the database come from.
const AltsHint = "A character appears here after logging in with it with the addon enabled and running /mcp reload (or after logging out, because the addon dumps then by itself)."

// Lookup returns the snapshot of the given character; an empty name means the most recently dumped one.
// The full key always wins; otherwise the query is matched case-insensitively against the full key, then the name
// part, then the class (characters of one account can share a name on one realm). A query that fits several
// characters is an error that lists them.
func (db *Database) Lookup(character string) (string, Snapshot, error) {
	name := character
	if name == "" {
		name = db.Last
	}
	if name == "" && len(db.Characters) == 1 {
		for only := range db.Characters {
			name = only
		}
	}
	s, ok := db.Characters[name]
	if ok {
		return name, s, nil
	}
	if name != "" {
		matches := db.match(name)
		switch len(matches) {
		case 1:
			return matches[0], db.Characters[matches[0]], nil
		case 0:
		default:
			return "", nil, fmt.Errorf("%q matches several characters: %s. Give the full Name-Realm key, or the class when only one of them has it",
				name, strings.Join(db.described(matches), ", "))
		}
	}
	return "", nil, fmt.Errorf("no character %q in the snapshot. Available: %v", name, db.CharacterNames())
}

// match returns the sorted keys the query names: by full key or "Name Surname", else by name part, else by surname
// or class.
func (db *Database) match(query string) []string {
	low := strings.ToLower(strings.TrimSpace(query))
	var full, short, class []string
	for _, key := range db.CharacterNames() {
		token, _ := db.Characters[key].ClassAndRace()
		localized, _ := db.Characters[key].Character()["class"].(string)
		surname, _ := db.Characters[key].Character()["surname"].(string)
		surname = strings.ToLower(surname)
		switch {
		case strings.ToLower(key) == low || (surname != "" && strings.ToLower(ParseKey(key).Name)+" "+surname == low):
			full = append(full, key)
		case strings.ToLower(ParseKey(key).Name) == low:
			short = append(short, key)
		case low != "" && (surname == low || strings.ToLower(token) == low || strings.ToLower(localized) == low):
			class = append(class, key)
		}
	}
	for _, tier := range [][]string{full, short} {
		if len(tier) > 0 {
			return tier
		}
	}
	return class
}

// described adds the class and level to each key, so same-named characters can be told apart.
func (db *Database) described(keys []string) []string {
	out := make([]string, len(keys))
	for i, key := range keys {
		class, _ := db.Characters[key].Character()["class"].(string)
		out[i] = key
		if level, _ := db.Characters[key].LevelAndMoney(); class != "" && level > 0 {
			out[i] = fmt.Sprintf("%s (%s %d)", key, class, level)
		}
	}
	return out
}

// CharacterNames returns the sorted character names.
func (db *Database) CharacterNames() []string {
	names := make([]string, 0, len(db.Characters))
	for name := range db.Characters {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
