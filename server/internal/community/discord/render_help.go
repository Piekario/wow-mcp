// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/help"
)

const colorHelp = 0x5865F2

func renderHelp(e help.Entry) *discordgo.MessageEmbed {
	return fitEmbed(&discordgo.MessageEmbed{Title: e.Title, Description: e.Body, Color: colorHelp})
}
