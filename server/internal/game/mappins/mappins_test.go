// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mappins

import (
	"os"
	"testing"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/savedvars"
	"wowmcp/internal/snapshot"
)

func load(t *testing.T, file, global string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/addons/" + file)
	if err != nil {
		t.Fatal(err)
	}
	vars, err := savedvars.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot.AsMap(vars[global])
}

func TestReadTomTom(t *testing.T) {
	config := load(t, TomTomFile, TomTomGlobal)
	pins, profile, profiles, found := ReadTomTom(config, charkey.Identity{Name: "SampleHero"})
	if !found || profile != "SampleHero" || len(profiles) != 2 || len(pins) != 2 {
		t.Fatalf("pins %+v profile %q profiles %v found %v", pins, profile, profiles, found)
	}
	titles := map[string]MapPin{}
	for _, p := range pins {
		titles[p.Title] = p
	}
	if m := titles["Mine"]; m.MapID != 1429 || m.X != 0.482 || m.Y != 0.612 || m.Kind != Waypoint {
		t.Errorf("Mine: %+v", m)
	}
	if _, ok := titles["Bank"]; !ok {
		t.Errorf("the desc must stand in for a missing title: %+v", pins)
	}
	if _, _, _, found := ReadTomTom(config, charkey.Identity{Name: "Stranger"}); found {
		t.Error("an unknown character must not be matched")
	}
}

func TestReadTomTomProfileKeyRenames(t *testing.T) {
	config := map[string]any{
		"profileKeys": map[string]any{"Ana Tv": "Shared"},
		"profiles": map[string]any{"Shared": map[string]any{"1": map[string]any{
			"u": map[string]any{"1": int64(7), "2": 0.5, "3": 0.25, "title": "x"},
		}}},
	}
	pins, profile, _, found := ReadTomTom(config, charkey.Identity{Name: "Ana", Surname: "Tv"})
	if !found || profile != "Shared" || len(pins) != 1 {
		t.Fatalf("pins %+v profile %q found %v", pins, profile, found)
	}
}

func TestCollectAndRender(t *testing.T) {
	config := load(t, TomTomFile, TomTomGlobal)
	tomtom, profile, _, _ := ReadTomTom(config, charkey.Identity{Name: "SampleHero"})
	data := Data{
		TomTom:        tomtom,
		TomTomProfile: profile,
		OpenMap:       ReadOpenMapPins(load(t, OpenMapFile, OpenMapGlobal)),
		Flights:       ReadFlightPoints(load(t, OpenMapFile, OpenMapCharGlobal)),
	}
	if len(data.OpenMap) != 2 || len(data.Flights) != 2 {
		t.Fatalf("openmap %+v flights %+v", data.OpenMap, data.Flights)
	}
	dump := snapshot.Snapshot{"character": map[string]any{"mapID": int64(1453), "zone": "Stormwind City"}}

	res := Collect(data, Query{}, dump)
	if res.Matching != 6 || res.Pins[0].MapID != 0 {
		t.Fatalf("matching %d first %+v", res.Matching, res.Pins[0])
	}
	out := Render(res)
	if out["note"] == nil || out["tomtomProfile"] != "SampleHero" {
		t.Errorf("render: %v", out)
	}
	var bank map[string]any
	for _, p := range out["pins"].([]map[string]any) {
		if p["title"] == "Bank" {
			bank = p
		}
	}
	if bank["x"] != 62.0 || bank["y"] != 71.0 || bank["mapName"] != "Stormwind City" {
		t.Errorf("bank pin: %v", bank)
	}

	only := Collect(data, Query{Source: "tomtom", Limit: 1}, dump)
	if only.Matching != 2 || len(only.Pins) != 1 || Render(only)["truncatedNote"] == nil {
		t.Errorf("tomtom only: %+v", only)
	}
	if got := Collect(data, Query{Source: "openmap"}, dump).Matching; got != 4 {
		t.Errorf("openmap only: %d", got)
	}
	if _, has := renderPin(MapPin{Kind: FlightPoint, Title: "x"}, nil)["mapID"]; has {
		t.Error("a flight point has no map")
	}
}
