// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package card

import (
	"reflect"
	"testing"
)

func lvl(id string, level int64) Entrant { return Entrant{ID: id, Card: Card{Level: level}} }

func ranks(s []Standing) [][2]any {
	var out [][2]any
	for _, x := range s {
		out = append(out, [2]any{x.Rank, x.ID})
	}
	return out
}

func TestRankSharesRanksAndBreaksTiesByID(t *testing.T) {
	got := Rank([]Entrant{lvl("d", 10), lvl("c", 20), lvl("b", 20), lvl("a", 30), lvl("none", 0)}, ByLevel, 0)
	want := [][2]any{{1, "a"}, {2, "b"}, {2, "c"}, {4, "d"}}
	if !reflect.DeepEqual(ranks(got), want) {
		t.Fatalf("got %v, want %v", ranks(got), want)
	}
}

func TestRankLimitAndUnknownMetric(t *testing.T) {
	got := Rank([]Entrant{lvl("a", 1), lvl("b", 3), lvl("c", 2)}, Metric("nope"), 2)
	if want := [][2]any{{1, "b"}, {2, "c"}}; !reflect.DeepEqual(ranks(got), want) {
		t.Fatalf("got %v, want %v", ranks(got), want)
	}
}

func TestRankSkipsEntrantsWithoutTheMetric(t *testing.T) {
	known := Entrant{ID: "k", Card: Card{Achievements: Achievements{Known: true}}}
	points := Entrant{ID: "p", Card: Card{Achievements: Achievements{Known: true, Points: 5}}}
	unknown := Entrant{ID: "u", Card: Card{Achievements: Achievements{Points: 9}}}
	got := Rank([]Entrant{known, points, unknown}, ByAchievements, 0)
	if want := [][2]any{{1, "p"}, {2, "k"}}; !reflect.DeepEqual(ranks(got), want) {
		t.Fatalf("achievements: got %v, want %v", ranks(got), want)
	}
	played := Rank([]Entrant{{ID: "a", Card: Card{PlayedSeconds: 60}}, {ID: "b"}}, ByPlayed, 0)
	if len(played) != 1 || played[0].ID != "a" || played[0].Value != 60 {
		t.Fatalf("played: %+v", played)
	}
}
