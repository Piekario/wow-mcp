// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package card turns one anonymized dump into the character card the community bot shows, and a set of dumps
// into the coverage table (which classes, languages and client builds have been shared).
package card

import (
	"strings"

	"wowmcp/internal/game/character"
	"wowmcp/internal/game/legacy"
	"wowmcp/internal/game/professions"
	"wowmcp/internal/game/talents"
	"wowmcp/internal/snapshot"
)

// Card is everything /character shows. It never holds a character, guild or realm name.
type Card struct {
	Class, Race, Faction string
	Level                int64
	ItemLevel            float64
	HasItemLevel         bool
	Talents              Talents
	Gear                 []GearPiece
	Professions          []Profession
	Legacy               Legacy
	Achievements         Achievements
	Client               Client
	DumpedAt             int64
	// PlayedSeconds is 0 when the dump has no play time.
	PlayedSeconds int64
}

// Talents is the point split per tree, in the client's tree order, and the tree with the most points.
type Talents struct {
	Trees    []TalentTree
	MainTree string
}

type TalentTree struct {
	Name   string
	Points int64
}

type GearPiece struct {
	Slot, Name string
	Quality    int64
	ItemLevel  int64
}

type Profession struct {
	Name      string
	Rank, Max int64
}

type Legacy struct {
	Known         bool
	Earned, Spent int64
}

type Achievements struct {
	Known             bool
	Points, Completed int64
}

type Client struct {
	Version, Build, Locale, AddonVersion string
}

// Build reads a card from an anonymized dump. Sections the dump lacks leave their part of the card empty.
func Build(s snapshot.Snapshot) Card {
	c := Card{}
	token, _ := s.ClassAndRace()
	c.Class = titleCase(token)
	c.Level, _ = s.LevelAndMoney()
	c.Race, c.Faction = readIdentity(s)
	c.ItemLevel, c.HasItemLevel = character.AverageItemLevel(s)
	c.Talents = buildTalents(s)
	c.Gear = readGear(s)
	c.Professions = buildProfessions(s)
	c.Legacy = buildLegacy(s)
	c.Achievements = readAchievements(s)
	c.Client = readClient(s)
	c.DumpedAt, _ = s.DumpedAt()
	c.PlayedSeconds, _ = snapshot.AsInt(s.Map("played")["totalSeconds"])
	return c
}

func titleCase(token string) string {
	if token == "" {
		return ""
	}
	return strings.ToUpper(token[:1]) + strings.ToLower(token[1:])
}

func buildTalents(s snapshot.Snapshot) Talents {
	report := talents.Analyse(s, talents.Query{})
	var t Talents
	for _, tree := range report.Sheet.Trees {
		t.Trees = append(t.Trees, TalentTree{Name: tree.Name, Points: tree.Points})
	}
	t.MainTree = report.MainTree
	return t
}

func buildProfessions(s snapshot.Snapshot) []Profession {
	var out []Profession
	for _, p := range professions.Known(s) {
		out = append(out, Profession{Name: p.Name, Rank: p.Rank, Max: p.MaxRank})
	}
	return out
}

func buildLegacy(s snapshot.Snapshot) Legacy {
	report := legacy.Analyse(s, legacy.Query{})
	if !report.Found || !report.Points.Present {
		return Legacy{}
	}
	main := report.Points.Main
	earned, _ := snapshot.AsInt(main.TotalEarned)
	spent, _ := snapshot.AsInt(main.Spent)
	return Legacy{Known: true, Earned: earned, Spent: spent}
}
