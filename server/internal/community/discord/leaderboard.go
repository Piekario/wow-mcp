// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/card"
)

const leaderboardSize = 10

func (b *Bot) handleLeaderboard(ctx context.Context, r *reply, by string) {
	if !r.wait(false) {
		return
	}
	metric := card.Metric(by)
	if metric == "" {
		metric = card.ByLevel
	}
	standings, err := b.chars.Ranking(ctx, metric, leaderboardSize)
	if err != nil {
		r.fail("rank characters", err)
		return
	}
	if len(standings) == 0 {
		r.send(message{Content: "Nobody is ranked yet. Link a character with `/character link`.", Private: true})
		return
	}
	r.send(message{Embeds: []*discordgo.MessageEmbed{renderLeaderboard(metric, standings)}})
}
