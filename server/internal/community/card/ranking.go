// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package card

import "sort"

// Metric is what a leaderboard ranks by.
type Metric string

const (
	ByLevel        Metric = "level"
	ByAchievements Metric = "achievements"
	ByPlayed       Metric = "played"
)

// Entrant is one linked character; ID is whatever the caller identifies its owner by.
type Entrant struct {
	ID   string
	Card Card
}

// Standing is an entrant's place. Entrants with the same value share a rank.
type Standing struct {
	Rank  int
	ID    string
	Card  Card
	Value int64
}

// Rank orders the entrants by the metric, highest first, and keeps the first limit places. An entrant whose
// dump lacks the metric is left out. An unknown metric ranks by level.
func Rank(entrants []Entrant, by Metric, limit int) []Standing {
	var out []Standing
	for _, e := range entrants {
		if v, ok := metricValue(e.Card, by); ok {
			out = append(out, Standing{ID: e.ID, Card: e.Card, Value: v})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Value != out[j].Value {
			return out[i].Value > out[j].Value
		}
		return out[i].ID < out[j].ID
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	for i := range out {
		out[i].Rank = i + 1
		if i > 0 && out[i].Value == out[i-1].Value {
			out[i].Rank = out[i-1].Rank
		}
	}
	return out
}

func metricValue(c Card, by Metric) (int64, bool) {
	switch by {
	case ByAchievements:
		return c.Achievements.Points, c.Achievements.Known
	case ByPlayed:
		return c.PlayedSeconds, c.PlayedSeconds > 0
	default:
		return c.Level, c.Level > 0
	}
}
