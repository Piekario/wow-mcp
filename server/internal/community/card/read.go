// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package card

import "wowmcp/internal/snapshot"

func readIdentity(s snapshot.Snapshot) (race, faction string) {
	c := s.Character()
	race, _ = c["race"].(string)
	faction, _ = c["faction"].(string)
	return race, faction
}

func readGear(s snapshot.Snapshot) []GearPiece {
	var out []GearPiece
	for _, raw := range s.Equipment() {
		item := snapshot.AsMap(raw)
		piece := GearPiece{}
		piece.Slot, _ = item["slot"].(string)
		piece.Name, _ = item["name"].(string)
		piece.Quality, _ = snapshot.AsInt(item["quality"])
		piece.ItemLevel, _ = snapshot.AsInt(item["itemLevel"])
		out = append(out, piece)
	}
	return out
}

func readAchievements(s snapshot.Snapshot) Achievements {
	m := s.Map("achievements")
	if m == nil {
		return Achievements{}
	}
	a := Achievements{Known: true}
	a.Points, _ = snapshot.AsInt(m["points"])
	a.Completed, _ = snapshot.AsInt(m["completed"])
	return a
}

func readClient(s snapshot.Snapshot) Client {
	c := s.Character()
	var client Client
	client.Version, _ = c["clientVersion"].(string)
	client.Build, _ = c["clientBuild"].(string)
	client.Locale, _ = c["locale"].(string)
	client.AddonVersion, _ = s["addonVersion"].(string)
	if client.AddonVersion == "" {
		client.AddonVersion, _ = c["addonVersion"].(string)
	}
	return client
}
