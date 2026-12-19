// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package achievements

import (
	"strings"

	"wowmcp/internal/snapshot"
)

// RewardEntry is an achievement whose reward text matched, with its category as "Parent > Child".
type RewardEntry struct {
	Achievement
	Category string
	// Missing lists the criteria still to do for an incomplete achievement; MoreMissing counts those not listed.
	Missing     []string
	MoreMissing int64
}

// WithReward lists the achievements of the dump whose reward text contains fragment (case-insensitive), in the dump's
// order. found is false when the dump has no achievements section. Other contexts use it to read rewards.
func WithReward(s snapshot.Snapshot, fragment string) (entries []RewardEntry, found bool) {
	fragment = strings.ToLower(fragment)
	return selectEntries(s, func(a Achievement) bool {
		return a.Reward != "" && strings.Contains(strings.ToLower(a.Reward), fragment)
	})
}

// WithIDs lists the achievements of the dump whose ID is in ids, in the dump's order. It is the language-independent
// way to find achievements that WithReward finds by English client text.
func WithIDs(s snapshot.Snapshot, ids map[int64]bool) (entries []RewardEntry, found bool) {
	return selectEntries(s, func(a Achievement) bool { return ids[a.ID] })
}

func selectEntries(s snapshot.Snapshot, keep func(Achievement) bool) (entries []RewardEntry, found bool) {
	section, found := readAchievements(s)
	if !found {
		return nil, false
	}
	catalog := newCatalog(section.Categories)
	for _, a := range section.List {
		if !keep(a) {
			continue
		}
		entry := RewardEntry{Achievement: a, Category: catalog.Path(a.CategoryID)}
		if !a.Completed {
			entry.Missing, entry.MoreMissing = a.Missing()
		}
		entries = append(entries, entry)
	}
	return entries, true
}
