// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package snapshot

import "time"

// AddonFile is the SavedVariables file of another addon as the game last wrote it. A file that does not exist is
// not an error: the addon is not installed or has never saved, and Found says so.
type AddonFile struct {
	Globals  map[string]any
	Modified time.Time
	Found    bool
}

// AddonFileMeta says which file an answer came from and how old it is.
func (f Freshness) AddonFileMeta(name string, file AddonFile) map[string]any {
	meta := map[string]any{"file": name, "found": file.Found}
	if !file.Found {
		meta["note"] = "The file does not exist: the addon is not installed, or the game has not saved it yet (/reload or log out)."
		return meta
	}
	meta["modified"] = FormatTime(file.Modified.Unix())
	meta["ageMinutes"] = int64(f.Age(file.Modified.Unix()).Minutes())
	return meta
}
