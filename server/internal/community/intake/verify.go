// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package intake

import (
	"bytes"
	"encoding/json"

	"wowmcp/internal/sharedump"
	"wowmcp/internal/snapshot"
)

// sharedCharacter is the key a shared dump is anonymized under again: the alias its character already has.
const sharedCharacter = "Player"

// reanonymize runs the current rules over the enclosed dump once more. The file is accepted only when that
// changes nothing: no field rewritten, no section left out, no error. On failure it returns the reason.
func reanonymize(snap snapshot.Snapshot) (sharedump.Shared, string) {
	for name := range snap {
		if !snapshot.IsMetaField(name) && !sharedump.KnownSection(name) {
			return sharedump.Shared{}, reasonUnknownSection
		}
	}
	again, err := sharedump.Anonymize(sharedCharacter, snap)
	if err != nil {
		return sharedump.Shared{}, reasonChanged
	}
	if len(again.Report.LeftOut) > 0 {
		return sharedump.Shared{}, reasonUnknownSection
	}
	if !sameData(again.Snapshot, snap) {
		return sharedump.Shared{}, reasonChanged
	}
	return again, ""
}

// sameData compares two dumps by their JSON encoding (map keys sorted), as the shared-dump test does; sharedump
// exports no comparison of its own.
func sameData(a, b snapshot.Snapshot) bool {
	left, errLeft := json.Marshal(map[string]any(a))
	right, errRight := json.Marshal(map[string]any(b))
	return errLeft == nil && errRight == nil && bytes.Equal(left, right)
}
