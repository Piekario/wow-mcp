// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package app

import (
	"context"

	"wowmcp/internal/community/card"
)

// Ranking is the leaderboard of the linked characters; a standing's ID is the Discord user ID.
func (c Characters) Ranking(ctx context.Context, by card.Metric, limit int) ([]card.Standing, error) {
	stored, err := c.Store.Characters(ctx)
	if err != nil {
		return nil, err
	}
	var entrants []card.Entrant
	// shortcut: every stored dump is parsed on each call, cache the cards if the server grows past a few hundred links.
	for _, ch := range stored {
		if sub := assess(ch.Dump); sub.Accepted() {
			entrants = append(entrants, card.Entrant{ID: ch.UserID, Card: sub.Card})
		}
	}
	return card.Rank(entrants, by, limit), nil
}
