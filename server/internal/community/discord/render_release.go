// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"time"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/releases"
)

const (
	colorRelease    = 0x2E9E5B
	colorPrerelease = 0xD9822B
)

func renderRelease(a releases.Announcement) *discordgo.MessageEmbed {
	r := a.Release
	title := r.Name
	if title == "" {
		title = r.Tag
	}
	e := &discordgo.MessageEmbed{Title: title, URL: r.URL, Description: a.Notes, Color: colorRelease}
	if r.Prerelease {
		e.Color = colorPrerelease
		e.Footer = &discordgo.MessageEmbedFooter{Text: "Prerelease"}
	}
	if !r.PublishedAt.IsZero() {
		e.Timestamp = r.PublishedAt.UTC().Format(time.RFC3339)
	}
	if a.Truncated && r.URL != "" {
		tail := "\n\n[Read the full notes](" + r.URL + ")"
		e.Description = truncate(a.Notes, maxDescription-runeLen(tail)) + tail
	}
	for _, l := range a.Links {
		addField(e, l.Label, l.URL, true)
	}
	return fitEmbed(e)
}
