// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package releases

import (
	"sort"
	"strings"
)

// Pending returns the published releases that are not in announced, oldest first. Drafts are never returned.
// With firstRun set nothing is pending: a new installation must not replay the whole release history.
func Pending(all []Release, announced map[string]bool, firstRun bool) []Release {
	if firstRun {
		return nil
	}
	var out []Release
	for _, r := range all {
		if !r.Draft && !announced[r.Tag] {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].PublishedAt.Before(out[j].PublishedAt) })
	return out
}

// Find returns the release for a version written as "0.22.0" or "v0.22.0"; an empty version means the newest
// published non-prerelease.
func Find(all []Release, version string) (Release, bool) {
	want := normalizeVersion(version)
	var best Release
	found := false
	for _, r := range all {
		if r.Draft {
			continue
		}
		if want != "" {
			if normalizeVersion(r.Tag) == want {
				return r, true
			}
			continue
		}
		if !r.Prerelease && (!found || r.PublishedAt.After(best.PublishedAt)) {
			best, found = r, true
		}
	}
	return best, found
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	if len(v) > 1 && (v[0] == 'v' || v[0] == 'V') {
		v = v[1:]
	}
	return v
}
