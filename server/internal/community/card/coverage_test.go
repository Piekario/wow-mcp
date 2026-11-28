// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package card

import (
	"reflect"
	"testing"
)

func TestCover(t *testing.T) {
	cases := []struct {
		name       string
		samples    []Sample
		total      int
		hunter     ClassCoverage
		locales    []string
		builds     []string
		missingLen int
	}{
		{"empty", nil, 0, ClassCoverage{Class: "Hunter"}, nil, nil, 9},
		{"case-insensitive", []Sample{
			{Class: "HUNTER", Locale: "enUS", ClientBuild: "70938", Level: 22},
			{Class: "Hunter", Locale: "deDE", ClientBuild: "70938", Level: 40},
			{Class: "hunter", Level: 5},
		}, 3, ClassCoverage{Class: "Hunter", Dumps: 3, MaxLevel: 40}, []string{"deDE", "enUS"}, []string{"70938"}, 8},
		{"unknown class counted in total only", []Sample{{Class: "DEATHKNIGHT", Locale: "enUS", Level: 60}}, 1,
			ClassCoverage{Class: "Hunter"}, []string{"enUS"}, nil, 9},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Cover(tc.samples)
			if got.Total != tc.total || len(got.Classes) != 9 {
				t.Fatalf("total/classes = %d/%d", got.Total, len(got.Classes))
			}
			if got.Classes[2] != tc.hunter {
				t.Errorf("hunter = %+v, want %+v", got.Classes[2], tc.hunter)
			}
			if !reflect.DeepEqual(got.Locales, tc.locales) || !reflect.DeepEqual(got.Builds, tc.builds) {
				t.Errorf("locales/builds = %v/%v", got.Locales, got.Builds)
			}
			if len(got.Missing()) != tc.missingLen {
				t.Errorf("missing = %v", got.Missing())
			}
		})
	}
}

func TestCoverClassOrder(t *testing.T) {
	var names []string
	for _, c := range Cover(nil).Classes {
		names = append(names, c.Class)
	}
	want := []string{"Warrior", "Paladin", "Hunter", "Rogue", "Priest", "Shaman", "Mage", "Warlock", "Druid"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("classes = %v", names)
	}
}
