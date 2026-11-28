// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package charkey finds a character of the dump in the data other addons keep. Addons name a character in their
// own ways: AceDB writes "Name - Realm", and on Forever, where the characters of an account share a name and
// differ by a surname, "Name Surname"; the game's own directory is "Name" or "Name-Surname".
package charkey

import (
	"sort"
	"strings"

	"wowmcp/internal/snapshot"
)

// Identity is how other addons can know one character of the dump.
type Identity struct {
	Name    string
	Surname string // Forever; "" on other clients and in dumps of an addon that did not save it
	Realm   string // realm name; "" when the key has only the realm number
}

func Of(key string, s snapshot.Snapshot) Identity {
	parsed := snapshot.ParseKey(key)
	id := Identity{Name: parsed.Name}
	id.Surname, _ = s.Character()["surname"].(string)
	if parsed.ID == "" && strings.Trim(parsed.Realm, "0123456789") != "" {
		id.Realm = parsed.Realm
	}
	return id
}

func words(text string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return r == ' ' || r == '-' }), " ")
}

// Find returns the one key among an addon's character keys that names the character. With a surname or a realm
// the key must carry it; a bare name is trusted only while a single key starts with it, so one namesake is never
// answered with another's data.
func (id Identity) Find(keys []string) (string, bool) {
	name := words(id.Name)
	if name == "" {
		return "", false
	}
	var exact, loose []string
	for _, key := range keys {
		switch canon := words(key); {
		case id.Surname != "" && canon == words(id.Name+" "+id.Surname):
			exact = append(exact, key)
		case id.Realm != "" && canon == words(id.Name+" "+id.Realm):
			exact = append(exact, key)
		case canon == name || strings.HasPrefix(canon, name+" "):
			loose = append(loose, key)
		}
	}
	if len(exact) > 0 {
		sort.Strings(exact)
		return exact[0], true
	}
	if id.Surname == "" && len(loose) == 1 {
		return loose[0], true
	}
	return "", false
}

// Directories are the names the game can give the character's own directory, the most exact first.
func (id Identity) Directories() []string {
	if id.Surname != "" {
		return []string{id.Name + "-" + id.Surname}
	}
	return []string{id.Name}
}
