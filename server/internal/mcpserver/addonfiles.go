// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mcpserver

import (
	"errors"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/game/mappins"
	"wowmcp/internal/game/queststory"
	"wowmcp/internal/snapshot"
)

var errNoAddonFiles = errors.New("this server was started without access to other addons' SavedVariables files")

// accountAddonFile reads another addon's account file and describes it for the answer's source field.
func (s *service) accountAddonFile(name string) (snapshot.AddonFile, map[string]any, error) {
	if s.AddonFiles == nil {
		return snapshot.AddonFile{}, nil, errNoAddonFiles
	}
	file, err := s.AddonFiles.Account(name)
	if err != nil {
		return snapshot.AddonFile{}, nil, err
	}
	return file, s.Freshness.AddonFileMeta(name, file), nil
}

func (s *service) questStory(character string, snap snapshot.Snapshot, args queststory.Query) (map[string]any, error) {
	file, source, err := s.accountAddonFile(queststory.File)
	if err != nil {
		return nil, err
	}
	if !file.Found {
		return map[string]any{"found": false, "source": source}, nil
	}
	config := snapshot.AsMap(file.Globals[queststory.Global])
	journey, addonKeys, found := queststory.Read(config, charkey.Of(character, snap), snap)
	out := queststory.RenderUnknown(addonKeys)
	if found {
		out = queststory.Render(queststory.Tell(journey, args))
	}
	out["source"] = source
	return out, nil
}

// characterAddonFile reads another addon's file from the character's own directory.
func (s *service) characterAddonFile(who charkey.Identity, name string) (snapshot.AddonFile, error) {
	if s.AddonFiles == nil {
		return snapshot.AddonFile{}, errNoAddonFiles
	}
	return s.AddonFiles.Character(who.Directories(), name)
}

func (s *service) mapPins(character string, snap snapshot.Snapshot, args mappins.Query) (map[string]any, error) {
	who := charkey.Of(character, snap)
	tomtom, tomtomSource, err := s.accountAddonFile(mappins.TomTomFile)
	if err != nil {
		return nil, err
	}
	openmap, openmapSource, err := s.accountAddonFile(mappins.OpenMapFile)
	if err != nil {
		return nil, err
	}
	own, err := s.characterAddonFile(who, mappins.OpenMapFile)
	if err != nil {
		return nil, err
	}
	data := mappins.Data{
		OpenMap: mappins.ReadOpenMapPins(snapshot.AsMap(openmap.Globals[mappins.OpenMapGlobal])),
		Flights: mappins.ReadFlightPoints(snapshot.AsMap(own.Globals[mappins.OpenMapCharGlobal])),
	}
	var profiles []string
	data.TomTom, data.TomTomProfile, profiles, _ = mappins.ReadTomTom(snapshot.AsMap(tomtom.Globals[mappins.TomTomGlobal]), who)
	out := mappins.Render(mappins.Collect(data, args, snap))
	if tomtom.Found && data.TomTomProfile == "" {
		out["tomtomProfiles"] = profiles
		out["tomtomNote"] = "TomTom has no profile that can be tied to this character; with several characters of one name the dump must carry the character's surname (update the WowMcp addon and /mcp reload)."
	}
	out["sources"] = []map[string]any{tomtomSource, openmapSource}
	return out, nil
}

// addonFileTools read the SavedVariables files of other addons.
func (s *service) addonFileTools() []tool {
	return []tool{
		characterTool(s, "wow_quest_story", "Quest history (Questie)",
			"When the character accepted, finished and abandoned its quests and at which level, and when it levelled up: the journey the Questie addon keeps in its own SavedVariables file. Newest entries (limit, default 100), optionally since a Unix time or at one level; completedQuests is how many quests Questie marks as done. USE THIS for \"when did I do that quest\" or \"what did I do at level 20\". The server only reads the file; source says which file and how old it is (the game writes it on /reload and logout). Needs the Questie addon."+freshness,
			func(a queststory.Query) string { return a.Character },
			func(character string, snap snapshot.Snapshot, args queststory.Query) (map[string]any, error) {
				return s.questStory(character, snap, args)
			}),

		characterTool(s, "wow_map_pins", "Saved map pins and waypoints",
			"The waypoints and pins the player saved on the map in other addons: TomTom's persistent waypoints and OpenMap's pins and seen flight points, each with its map ID and coordinates in map percent. Filter with source (tomtom or openmap); limit defaults to 100. USE THIS when the player refers to a pin or waypoint they set. The server only reads these files: it never sets, moves or clears a waypoint. sources says which files were read and how old they are (the game writes them on /reload and logout); the server has no world map, so a map is named only when the dump knows it."+freshness,
			func(a mappins.Query) string { return a.Character },
			func(character string, snap snapshot.Snapshot, args mappins.Query) (map[string]any, error) {
				return s.mapPins(character, snap, args)
			}),
	}
}
