// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mappins

import (
	"sort"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/snapshot"
)

const (
	// TomTomFile and TomTomGlobal are where TomTom keeps persistent waypoints: one account table with a profile
	// per character.
	TomTomFile   = "TomTom.lua"
	TomTomGlobal = "TomTomWaypointsM"

	// OpenMapFile holds both OpenMap globals: pins for the account, seen flight points per character.
	OpenMapFile       = "OpenMap.lua"
	OpenMapGlobal     = "OpenMapDB"
	OpenMapCharGlobal = "OpenMapCharDB"
)

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// ReadTomTom finds the character's profile in TomTomWaypointsM and reads its waypoints. It is not found when
// TomTom has no profile for the character; profiles then lists the names it does have.
func ReadTomTom(config map[string]any, who charkey.Identity) (pins []MapPin, profile string, profiles []string, found bool) {
	byChar := snapshot.AsMap(config["profileKeys"])
	all := snapshot.AsMap(config["profiles"])
	profiles = sortedKeys(all)
	key, found := who.Find(sortedKeys(byChar))
	if found {
		profile, _ = byChar[key].(string)
	}
	if profile == "" {
		if profile, found = who.Find(profiles); !found {
			return nil, "", profiles, false
		}
	}
	for _, byMap := range snapshot.AsMap(all[profile]) {
		for _, raw := range snapshot.AsMap(byMap) {
			if pin, ok := readWaypoint(snapshot.AsMap(raw)); ok {
				pins = append(pins, pin)
			}
		}
	}
	return pins, profile, profiles, true
}

// readWaypoint reads a table that mixes list items (map ID, x, y) with named fields; the parser keys the list
// items "1".."3" because named fields sit next to them.
func readWaypoint(w map[string]any) (MapPin, bool) {
	mapID, okMap := snapshot.AsInt(w["1"])
	x, okX := snapshot.AsFloat(w["2"])
	y, okY := snapshot.AsFloat(w["3"])
	if !okMap || !okX || !okY {
		return MapPin{}, false
	}
	pin := MapPin{Source: TomTom, Kind: Waypoint, MapID: mapID, X: x, Y: y}
	if title, _ := w["title"].(string); title != "" {
		pin.Title = title
	} else {
		pin.Title, _ = w["desc"].(string)
	}
	return pin, true
}

// ReadOpenMapPins reads the pins of OpenMapDB.worldmap.pins.list.
func ReadOpenMapPins(db map[string]any) []MapPin {
	var pins []MapPin
	for _, raw := range snapshot.AsList(snapshot.AsMap(snapshot.AsMap(db["worldmap"])["pins"])["list"]) {
		e := snapshot.AsMap(raw)
		pin := MapPin{Source: OpenMap, Kind: Pin}
		var okMap, okX, okY bool
		pin.MapID, okMap = snapshot.AsInt(e["map"])
		pin.X, okX = snapshot.AsFloat(e["x"])
		pin.Y, okY = snapshot.AsFloat(e["y"])
		if !okMap || !okX || !okY {
			continue
		}
		pin.Title, _ = e["note"].(string)
		pin.At, _ = snapshot.AsInt(e["at"])
		pins = append(pins, pin)
	}
	return pins
}

// ReadFlightPoints reads OpenMapCharDB.worldmap.flightsKnown, a set of flight point names.
func ReadFlightPoints(charDB map[string]any) []MapPin {
	var pins []MapPin
	for name, known := range snapshot.AsMap(snapshot.AsMap(charDB["worldmap"])["flightsKnown"]) {
		if known == true {
			pins = append(pins, MapPin{Source: OpenMap, Kind: FlightPoint, Title: name})
		}
	}
	sort.Slice(pins, func(i, j int) bool { return pins[i].Title < pins[j].Title })
	return pins
}
