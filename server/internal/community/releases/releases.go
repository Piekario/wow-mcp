// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package releases decides which project releases still have to be announced and shapes their notes for a
// Discord embed. It does no I/O; the release list and the set of announced tags are handed in.
package releases

import "time"

type Release struct {
	Tag, Name, Notes, URL string
	PublishedAt           time.Time
	Prerelease, Draft     bool
}

type Link struct {
	Label, URL string
}

// Announcement is one release ready to be rendered. Notes fit the limit given to Announce; Truncated says
// that the full notes are longer and the reader should follow URL.
type Announcement struct {
	Release       Release
	Notes         string
	Truncated     bool
	Links         []Link
	MentionTester bool
}

// Pending returns the published releases that are not in announced, oldest first. Drafts are never returned.
// With firstRun set nothing is pending: a new installation must not replay the whole release history.
func Pending(all []Release, announced map[string]bool, firstRun bool) []Release {
	panic("not implemented")
}

// Announce shapes one release: notes cut at a line boundary to at most limit runes, download links
// (GitHub release, CurseForge, npm), and MentionTester for a prerelease.
func Announce(r Release, limit int) Announcement {
	panic("not implemented")
}

// Find returns the release for a version written as "0.22.0" or "v0.22.0"; an empty version means the newest
// published non-prerelease.
func Find(all []Release, version string) (Release, bool) {
	panic("not implemented")
}
