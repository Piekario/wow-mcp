// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package card turns one anonymized dump into the character card the community bot shows, and a set of dumps
// into the coverage table (which classes, languages and client builds have been shared).
package card

import "wowmcp/internal/snapshot"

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
	panic("not implemented")
}
