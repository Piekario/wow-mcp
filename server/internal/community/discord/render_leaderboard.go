// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/card"
	"wowmcp/internal/snapshot"
)

func renderLeaderboard(by card.Metric, standings []card.Standing) *discordgo.MessageEmbed {
	lines := make([]string, len(standings))
	for i, s := range standings {
		lines[i] = fmt.Sprintf("**%d.** <@%s> · %s %d · %s", s.Rank, s.ID, s.Card.Class, s.Card.Level, standingValue(by, s.Value))
	}
	return fitEmbed(&discordgo.MessageEmbed{
		Title: "Leaderboard: " + metricLabel(by), Color: colorCard, Description: strings.Join(lines, "\n"),
	})
}

func metricLabel(by card.Metric) string {
	switch by {
	case card.ByAchievements:
		return "achievement points"
	case card.ByPlayed:
		return "play time"
	default:
		return "level"
	}
}

func standingValue(by card.Metric, v int64) string {
	switch by {
	case card.ByAchievements:
		return fmt.Sprintf("%d points", v)
	case card.ByPlayed:
		return snapshot.FormatSeconds(v)
	default:
		return fmt.Sprintf("%d", v)
	}
}
