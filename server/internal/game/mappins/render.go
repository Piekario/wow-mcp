// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mappins

import "wowmcp/internal/snapshot"

const readOnlyNote = "Read-only: the server never sets or clears waypoints or pins. x and y are percent of the map."

func Render(res Result) map[string]any {
	pins := make([]map[string]any, len(res.Pins))
	for i, p := range res.Pins {
		pins[i] = renderPin(p, res.MapNames)
	}
	out := map[string]any{"pins": pins, "matching": res.Matching, "note": readOnlyNote}
	if res.Profile != "" {
		out["tomtomProfile"] = res.Profile
	}
	if res.Matching > len(res.Pins) {
		out["truncatedNote"] = "Only the first pins by map are shown; filter with source or raise limit."
	}
	return out
}

func renderPin(p MapPin, names map[int64]string) map[string]any {
	m := map[string]any{"source": string(p.Source), "kind": string(p.Kind)}
	if p.Title != "" {
		m["title"] = p.Title
	}
	if p.Kind == FlightPoint {
		return m
	}
	m["mapID"] = p.MapID
	if name := names[p.MapID]; name != "" {
		m["mapName"] = name
	}
	m["x"] = snapshot.Round1(p.X * 100)
	m["y"] = snapshot.Round1(p.Y * 100)
	if p.At > 0 {
		m["at"] = snapshot.FormatTime(p.At)
	}
	return m
}

// RenderUnknown is the answer when TomTom has no profile for the character and OpenMap has nothing either.
func RenderUnknown(profiles []string) map[string]any {
	return map[string]any{
		"found":          false,
		"tomtomProfiles": profiles,
		"note":           readOnlyNote + " No TomTom profile can be tied to this character: with several characters of one name the dump must carry the character's surname, so update the WowMcp addon and type /mcp reload on that character.",
	}
}
