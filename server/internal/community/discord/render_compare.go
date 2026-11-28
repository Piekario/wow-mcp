// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/card"
)

func renderComparison(a, b card.Card, nameA, nameB string) *discordgo.MessageEmbed {
	e := &discordgo.MessageEmbed{Title: nameA + " vs " + nameB, Color: colorCard}
	addField(e, nameA, comparisonLines(a), true)
	addField(e, nameB, comparisonLines(b), true)
	return fitEmbed(e)
}

func comparisonLines(c card.Card) string {
	lines := []string{strings.TrimSpace(c.Class + " " + c.Race)}
	if c.Level > 0 {
		lines = append(lines, "Level "+strconv.FormatInt(c.Level, 10))
	}
	if c.HasItemLevel {
		lines = append(lines, fmt.Sprintf("Item level %.1f", c.ItemLevel))
	}
	if t := talentsLine(c.Talents); t != "" {
		lines = append(lines, "Talents "+t)
	}
	if c.Achievements.Known {
		lines = append(lines, fmt.Sprintf("Achievements %d points", c.Achievements.Points))
	}
	if c.Legacy.Known {
		lines = append(lines, fmt.Sprintf("Legacy %d earned", c.Legacy.Earned))
	}
	if c.PlayedSeconds > 0 {
		lines = append(lines, fmt.Sprintf("Played %d h", c.PlayedSeconds/3600))
	}
	if p := professionLines(c.Professions); p != "" {
		lines = append(lines, p)
	}
	return strings.Join(lines, "\n")
}
