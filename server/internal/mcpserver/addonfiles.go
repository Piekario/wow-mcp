// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mcpserver

import (
	"errors"

	"wowmcp/internal/game/charkey"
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
