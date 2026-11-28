// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package snapshot

import (
	"regexp"
	"strings"
)

// Key is a character key from the dump, split into its parts. The addon writes "Name-Realm" when the client tells
// the realm name, "Name-<realm number>-<character id>" (both from the player's GUID) when it does not, and before
// 0.23.0 also "Name-<realm number>" and the bare "Name".
type Key struct {
	Name  string
	Realm string // realm name or realm number; "" for a key saved without one
	ID    string // character id from the GUID; "" in keys without it
}

var numberedRealmAndID = regexp.MustCompile(`^(\d+)-([0-9A-Fa-f]{4,})$`)

func ParseKey(key string) Key {
	name, rest, _ := strings.Cut(key, "-")
	if m := numberedRealmAndID.FindStringSubmatch(rest); m != nil {
		return Key{Name: name, Realm: m[1], ID: m[2]}
	}
	return Key{Name: name, Realm: rest}
}

// SharedByNamesakes says the key is "Name-<realm number>": addons 0.20.0 to 0.22.0 saved every same-named character
// of a realm under it, so its history can hold the dumps of several characters.
func (k Key) SharedByNamesakes() bool {
	return k.ID == "" && k.Realm != "" && strings.Trim(k.Realm, "0123456789") == ""
}

// RealmOf is the realm part of a character key; "" for a key saved without one.
func RealmOf(key string) string { return ParseKey(key).Realm }
