// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package questroute

import (
	"slices"
	"strings"

	"wowmcp/internal/game/dungeons"
)

// Groups of quests whose log header is not a place, so their location is unknown.
const (
	noZone           = "(no zone)"
	classQuests      = "(class quests)"
	professionQuests = "(profession quests)"
)

// headers tells what a quest log header stands for. All names are the client's own, in its language.
type headers struct {
	class       string
	professions []string
	instances   dungeons.Names
}

// classify returns the group a quest belongs to and whether that group is a dungeon or raid.
// A header with a map ID is an open-world zone, whatever else shares its name.
func (h headers) classify(header string, mapID int64) (group string, instance bool) {
	same := func(name string) bool { return strings.EqualFold(name, header) }
	switch {
	case header == "":
		return noZone, false
	case mapID != 0:
		return header, false
	case same(h.class):
		return classQuests, false
	case slices.ContainsFunc(h.professions, same):
		return professionQuests, false
	}
	return header, h.instances.Covers(header)
}
