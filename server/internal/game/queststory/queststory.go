// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package queststory tells when a character accepted, finished and abandoned its quests and at which level, from
// the journey the Questie addon keeps in its own SavedVariables (QuestieConfig). The idea and the file format come
// from Alfredo Enrione's fork of this project.
package queststory

const DefaultLimit = 100

type Query struct {
	Character string `json:"character,omitempty" jsonschema:"character name; empty = most recently dumped character"`
	Limit     int    `json:"limit,omitempty" jsonschema:"journey entries to return, the newest ones (default 100)"`
	Since     int64  `json:"since,omitempty" jsonschema:"only entries at or after this Unix time"`
	Level     int64  `json:"level,omitempty" jsonschema:"only entries recorded at this character level"`
}

type Kind string

const (
	Accepted  Kind = "accepted"
	Completed Kind = "completed"
	Abandoned Kind = "abandoned"
	LevelUp   Kind = "level"
)

// Entry is one line of the journey. A level entry has Level (the level reached) and no quest.
type Entry struct {
	Kind    Kind
	QuestID int64
	Name    string // "" when the dump does not know the quest
	Level   int64
	At      int64
}

// Journey is everything Questie saved for one character, oldest entry first.
type Journey struct {
	// AddonKey is the name Questie keeps the character under.
	AddonKey       string
	Entries        []Entry
	CompletedCount int
}

// Story is the answer to one query: the entries that passed the filters, cut to the newest Limit.
type Story struct {
	AddonKey       string
	Entries        []Entry
	Matching       int
	CompletedCount int
	Unnamed        int
}

func Tell(j Journey, q Query) Story {
	story := Story{AddonKey: j.AddonKey, CompletedCount: j.CompletedCount}
	for _, e := range j.Entries {
		if (q.Since == 0 || e.At >= q.Since) && (q.Level == 0 || e.Level == q.Level) {
			story.Entries = append(story.Entries, e)
		}
	}
	story.Matching = len(story.Entries)
	limit := q.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	if len(story.Entries) > limit {
		story.Entries = story.Entries[len(story.Entries)-limit:]
	}
	for _, e := range story.Entries {
		if e.Kind != LevelUp && e.Name == "" {
			story.Unnamed++
		}
	}
	return story
}
