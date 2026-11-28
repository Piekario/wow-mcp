// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package card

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
	return nil
}
