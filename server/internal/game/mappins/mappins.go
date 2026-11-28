// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package mappins lists the map pins the player keeps in other addons: TomTom's persistent waypoints, the pins
// saved in OpenMap and the flight points OpenMap saw the character know. The file formats and the idea come
// from Alfredo Enrione's fork of this project. The server only reads; it never sets or clears a waypoint.
package mappins

import (
	"sort"

	"wowmcp/internal/snapshot"
)

const DefaultLimit = 100

type Source string

const (
	TomTom  Source = "tomtom"
	OpenMap Source = "openmap"
)

type Kind string

const (
	Waypoint    Kind = "waypoint"
	Pin         Kind = "pin"
	FlightPoint Kind = "flightPoint"
)

type Query struct {
	Character string `json:"character,omitempty" jsonschema:"character name; empty = most recently dumped character"`
	Source    string `json:"source,omitempty" jsonschema:"only this addon: tomtom or openmap"`
	Limit     int    `json:"limit,omitempty" jsonschema:"pins to return (default 100)"`
}

// MapPin is one marker. Coordinates are fractions 0..1 of the map as the addons save them; a flight point has
// only a name, no map and no position.
type MapPin struct {
	Source Source
	Kind   Kind
	MapID  int64
	X, Y   float64
	Title  string
	At     int64 // Unix save time; 0 when the addon does not keep it
}

// Data is what the addons saved: the character's TomTom waypoints, the account's OpenMap pins and the
// character's flight points.
type Data struct {
	TomTom        []MapPin
	TomTomProfile string
	OpenMap       []MapPin
	Flights       []MapPin
}

// Result is the answer to one query: the pins that passed the filter, cut to Limit, in map order.
type Result struct {
	Pins     []MapPin
	Matching int
	Profile  string
	// MapNames names the maps the dump knows by ID (the current zone only).
	MapNames map[int64]string
}

func Collect(d Data, q Query, s snapshot.Snapshot) Result {
	var pins []MapPin
	if q.Source == "" || q.Source == string(TomTom) {
		pins = append(pins, d.TomTom...)
	}
	if q.Source == "" || q.Source == string(OpenMap) {
		pins = append(pins, d.OpenMap...)
		pins = append(pins, d.Flights...)
	}
	sort.SliceStable(pins, func(i, j int) bool {
		a, b := pins[i], pins[j]
		if a.MapID != b.MapID {
			return a.MapID < b.MapID
		}
		if a.X != b.X {
			return a.X < b.X
		}
		return a.Y < b.Y
	})
	res := Result{Matching: len(pins), Profile: d.TomTomProfile, MapNames: mapNames(s)}
	limit := q.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	if len(pins) > limit {
		pins = pins[:limit]
	}
	res.Pins = pins
	return res
}

func mapNames(s snapshot.Snapshot) map[int64]string {
	c := s.Character()
	id, _ := snapshot.AsInt(c["mapID"])
	if zone, _ := c["zone"].(string); id > 0 && zone != "" {
		return map[int64]string{id: zone}
	}
	return nil
}
