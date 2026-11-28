// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package charkey

import (
	"testing"

	"wowmcp/internal/snapshot"
)

func snap(surname string) snapshot.Snapshot {
	character := map[string]any{}
	if surname != "" {
		character["surname"] = surname
	}
	return snapshot.Snapshot{"character": character}
}

func TestOf(t *testing.T) {
	cases := []struct {
		key, surname string
		want         Identity
	}{
		{"Ana-6842-0A1B2C3D", "Tv", Identity{Name: "Ana", Surname: "Tv"}},
		{"Ana-6842-0A1B2C3D", "", Identity{Name: "Ana"}},
		{"Ana-6842", "", Identity{Name: "Ana"}},
		{"Ana-Azjol-Nerub", "", Identity{Name: "Ana", Realm: "Azjol-Nerub"}},
		{"Ana", "", Identity{Name: "Ana"}},
	}
	for _, c := range cases {
		if got := Of(c.key, snap(c.surname)); got != c.want {
			t.Errorf("%s: %+v", c.key, got)
		}
	}
}

func TestFind(t *testing.T) {
	forever := []string{"Ana Bank", "Ana Tv", "Anabel Tv"}
	cases := []struct {
		name string
		id   Identity
		keys []string
		want string
	}{
		{"surname", Identity{Name: "Ana", Surname: "Tv"}, forever, "Ana Tv"},
		{"surname in another shape", Identity{Name: "Ana", Surname: "Tv"}, []string{"ana-tv"}, "ana-tv"},
		{"surname the addon does not have", Identity{Name: "Ana", Surname: "Ii"}, forever, ""},
		{"namesakes without a surname", Identity{Name: "Ana"}, forever, ""},
		{"one key with the name", Identity{Name: "Ana"}, []string{"Ana Tv", "Bob Tv"}, "Ana Tv"},
		{"AceDB name and realm", Identity{Name: "Ana", Realm: "Azjol-Nerub"}, []string{"Ana - Azjol-Nerub", "Ana - Other"}, "Ana - Azjol-Nerub"},
		{"bare name", Identity{Name: "Ana"}, []string{"Ana"}, "Ana"},
		{"no name", Identity{}, forever, ""},
	}
	for _, c := range cases {
		got, ok := c.id.Find(c.keys)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%s: %q %v", c.name, got, ok)
		}
	}
}

func TestDirectories(t *testing.T) {
	if got := (Identity{Name: "Ana", Surname: "Tv"}).Directories(); len(got) != 1 || got[0] != "Ana-Tv" {
		t.Errorf("with a surname: %v", got)
	}
	if got := (Identity{Name: "Ana"}).Directories(); len(got) != 1 || got[0] != "Ana" {
		t.Errorf("without: %v", got)
	}
}
