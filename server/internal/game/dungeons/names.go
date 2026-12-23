// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package dungeons

import (
	"strings"

	"wowmcp/internal/snapshot"
)

// How clients append a wing to an instance name: "X (North)", "X: Library", "X - Library".
var wingSeparators = []string{" (", ":", " - "}

// Names are the dungeon and raid names of the client, in its own language.
type Names struct{ list []Dungeon }

// ClientNames reads the names from the dungeons section; the English table only adds other names of those it knows.
func ClientNames(s snapshot.Snapshot) Names {
	return Names{withTableData(readClientDungeons(s))}
}

// Covers tells whether the name is a dungeon or raid, also when the client lists that instance only by its wings.
func (n Names) Covers(name string) bool {
	for _, d := range n.list {
		if strings.EqualFold(d.Name, name) || hasWing(d.Name, name) {
			return true
		}
		for _, alias := range d.Aliases {
			if strings.EqualFold(alias, name) {
				return true
			}
		}
	}
	return false
}

func hasWing(full, instance string) bool {
	for _, sep := range wingSeparators {
		if base, _, found := strings.Cut(full, sep); found && strings.EqualFold(base, instance) {
			return true
		}
	}
	return false
}
