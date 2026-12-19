// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package snapshot

import (
	"strings"
	"testing"
)

func TestLookupSameNameOnDifferentRealms(t *testing.T) {
	db := &Database{Last: "SampleHero-Alpha", Characters: map[string]Snapshot{
		"SampleHero-Alpha": {"id": 1}, "SampleHero-Beta": {"id": 2}, "Other-Alpha": {"id": 3},
	}}
	if name, s, err := db.Lookup("SampleHero-Beta"); err != nil || name != "SampleHero-Beta" || s["id"] != 2 {
		t.Errorf("full key: %v %v %v", name, s, err)
	}
	if name, _, err := db.Lookup("other"); err != nil || name != "Other-Alpha" {
		t.Errorf("unique name part, any case: %v %v", name, err)
	}
	_, _, err := db.Lookup("samplehero")
	if err == nil || !strings.Contains(err.Error(), "SampleHero-Alpha, SampleHero-Beta") || !strings.Contains(err.Error(), "Name-Realm") {
		t.Errorf("ambiguous name must list the full keys: %v", err)
	}
	if _, _, err := db.Lookup("Nobody"); err == nil || !strings.Contains(err.Error(), "Available") {
		t.Errorf("unknown: %v", err)
	}
	if name, _, err := db.Lookup(""); err != nil || name != "SampleHero-Alpha" {
		t.Errorf("empty = last dumped: %v %v", name, err)
	}
}

func TestLookupNamesakesOnOneRealm(t *testing.T) {
	character := func(class, token string, level int64) Snapshot {
		return Snapshot{"character": map[string]any{"class": class, "classToken": token, "level": level}}
	}
	db := &Database{Characters: map[string]Snapshot{
		"SampleHero-6842-00AA11": character("Warlock", "WARLOCK", 34),
		"SampleHero-6842-00BB22": character("Rogue", "ROGUE", 4),
	}}
	if name, _, err := db.Lookup("rogue"); err != nil || name != "SampleHero-6842-00BB22" {
		t.Errorf("the class picks one of the namesakes: %v %v", name, err)
	}
	_, _, err := db.Lookup("SampleHero")
	if err == nil || !strings.Contains(err.Error(), "SampleHero-6842-00AA11 (Warlock 34), SampleHero-6842-00BB22 (Rogue 4)") {
		t.Errorf("namesakes must be listed with class and level: %v", err)
	}
}

func TestParseKey(t *testing.T) {
	for key, want := range map[string]Key{
		"SampleHero":               {Name: "SampleHero"},
		"SampleHero-Realm 7 PvE":   {Name: "SampleHero", Realm: "Realm 7 PvE"},
		"SampleHero-Azjol-Nerub":   {Name: "SampleHero", Realm: "Azjol-Nerub"},
		"SampleHero-6842":          {Name: "SampleHero", Realm: "6842"},
		"SampleHero-6842-0A1B2C3D": {Name: "SampleHero", Realm: "6842", ID: "0A1B2C3D"},
	} {
		if got := ParseKey(key); got != want {
			t.Errorf("%s: %+v, want %+v", key, got, want)
		}
	}
	if !ParseKey("SampleHero-6842").SharedByNamesakes() || ParseKey("SampleHero-6842-0A1B2C3D").SharedByNamesakes() ||
		ParseKey("SampleHero-Realm 7").SharedByNamesakes() || ParseKey("SampleHero").SharedByNamesakes() {
		t.Error("only Name-<realm number> is shared by namesakes")
	}
	if RealmOf("SampleHero-6842-0A1B2C3D") != "6842" {
		t.Error("the realm of a key with a character id is the realm number: auction prices are kept per realm")
	}
}

func TestLookupBySurname(t *testing.T) {
	character := func(surname string) Snapshot {
		return Snapshot{"character": map[string]any{"surname": surname, "classToken": "ROGUE"}}
	}
	db := &Database{Characters: map[string]Snapshot{
		"Ana-6842-00AA11": character("Tv"), "Ana-6842-00BB22": character("Bank"),
	}}
	for _, query := range []string{"tv", "Ana Tv", "ana tv"} {
		if name, _, err := db.Lookup(query); err != nil || name != "Ana-6842-00AA11" {
			t.Errorf("%q: %v %v", query, name, err)
		}
	}
	if _, _, err := db.Lookup("ana"); err == nil {
		t.Error("the shared name alone must stay ambiguous")
	}
}
