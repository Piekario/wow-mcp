// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/card"
)

const colorCoverage = 0xE0A526

func renderCoverage(c card.Coverage) *discordgo.MessageEmbed {
	e := &discordgo.MessageEmbed{
		Title:       "Shared dump coverage",
		Description: fmt.Sprintf("%d dumps shared so far. Share yours: see `/faq share-dump`.", c.Total),
		Color:       colorCoverage,
	}
	addField(e, "Classes", classLines(c.Classes), false)
	if missing := c.Missing(); len(missing) > 0 {
		addField(e, "Still missing", "**"+strings.Join(missing, "**, **")+"**", false)
	}
	addField(e, "Languages", strings.Join(c.Locales, ", "), true)
	addField(e, "Client builds", strings.Join(c.Builds, ", "), true)
	return fitEmbed(e)
}

func classLines(classes []card.ClassCoverage) string {
	lines := make([]string, len(classes))
	for i, c := range classes {
		if c.Dumps == 0 {
			lines[i] = fmt.Sprintf("**%s**: missing", c.Class)
			continue
		}
		lines[i] = fmt.Sprintf("%s: %d, highest level %d", c.Class, c.Dumps, c.MaxLevel)
	}
	return strings.Join(lines, "\n")
}
