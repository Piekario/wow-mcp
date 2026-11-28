// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/card"
	"wowmcp/internal/sharedump"
)

const (
	colorCard    = 0x3B7DDD
	colorSummary = 0x2E9E5B
)

// renderCard shows a card under the member's display name; the dump has no character name.
func renderCard(c card.Card, displayName string) *discordgo.MessageEmbed {
	e := &discordgo.MessageEmbed{Title: displayName, Color: colorCard}
	addField(e, "Class", c.Class, true)
	addField(e, "Race", c.Race, true)
	addField(e, "Faction", c.Faction, true)
	if c.Level > 0 {
		addField(e, "Level", strconv.FormatInt(c.Level, 10), true)
	}
	if c.HasItemLevel {
		addField(e, "Average item level", fmt.Sprintf("%.1f", c.ItemLevel), true)
	}
	addField(e, "Talents", talentsLine(c.Talents), true)
	addField(e, "Professions", professionLines(c.Professions), false)
	if c.Legacy.Known {
		addField(e, "Legacy points", fmt.Sprintf("%d earned, %d spent", c.Legacy.Earned, c.Legacy.Spent), true)
	}
	if c.Achievements.Known {
		addField(e, "Achievements", fmt.Sprintf("%d points, %d completed", c.Achievements.Points, c.Achievements.Completed), true)
	}
	addField(e, "Gear", gearLines(c.Gear), false)
	e.Footer = &discordgo.MessageEmbedFooter{Text: cardFooter(c)}
	return fitEmbed(e)
}

func talentsLine(t card.Talents) string {
	if len(t.Trees) == 0 {
		return ""
	}
	points := make([]string, len(t.Trees))
	for i, tree := range t.Trees {
		points[i] = strconv.FormatInt(tree.Points, 10)
	}
	line := strings.Join(points, "/")
	if t.MainTree != "" {
		line += " " + t.MainTree
	}
	return line
}

func professionLines(ps []card.Profession) string {
	lines := make([]string, len(ps))
	for i, p := range ps {
		lines[i] = fmt.Sprintf("%s %d/%d", p.Name, p.Rank, p.Max)
	}
	return strings.Join(lines, "\n")
}

func gearLines(gear []card.GearPiece) string {
	lines := make([]string, len(gear))
	for i, g := range gear {
		lines[i] = g.Slot + ": " + g.Name
		if g.ItemLevel > 0 {
			lines[i] += fmt.Sprintf(" (%d)", g.ItemLevel)
		}
	}
	return strings.Join(lines, "\n")
}

func cardFooter(c card.Card) string {
	var parts []string
	if c.Client.Version != "" || c.Client.Build != "" {
		parts = append(parts, strings.TrimSpace(c.Client.Version+" build "+c.Client.Build))
	}
	if c.Client.Locale != "" {
		parts = append(parts, c.Client.Locale)
	}
	if c.DumpedAt > 0 {
		parts = append(parts, "dump from "+time.Unix(c.DumpedAt, 0).UTC().Format("2006-01-02"))
	}
	return strings.Join(parts, " · ")
}

// renderSummary is the short embed under a dump posted in the sharing channel.
func renderSummary(s sharedump.Shared) *discordgo.MessageEmbed {
	id := s.Identity
	e := &discordgo.MessageEmbed{Title: "Dump accepted", Color: colorSummary}
	addField(e, "Class", id.Class, true)
	addField(e, "Race", id.Race, true)
	if id.Level > 0 {
		addField(e, "Level", strconv.FormatInt(id.Level, 10), true)
	}
	addField(e, "Client build", id.ClientBuild, true)
	addField(e, "Locale", id.Locale, true)
	addField(e, "Sections", strconv.Itoa(len(s.Report.Sections)), true)
	return fitEmbed(e)
}
