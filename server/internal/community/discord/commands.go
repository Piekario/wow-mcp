// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import "github.com/bwmarrin/discordgo"

const (
	cmdCharacter = "character"
	cmdCoverage  = "coverage"
	cmdRelease   = "release"
	cmdFAQ       = "faq"
	cmdInstall   = "install"
	cmdTool      = "tool"

	subShow   = "show"
	subLink   = "link"
	subUnlink = "unlink"

	optUser    = "user"
	optFile    = "file"
	optVersion = "version"
	optTopic   = "topic"
	optName    = "name"
)

func commandDefinitions() []*discordgo.ApplicationCommand {
	guildOnly := false
	cmds := []*discordgo.ApplicationCommand{
		{
			Name:        cmdCharacter,
			Description: "Your shared character card",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: subShow, Description: "Show a character card",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionUser, Name: optUser, Description: "Member to show (default: you)"},
					}},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: subLink, Description: "Link an anonymized dump to your account",
					Options: []*discordgo.ApplicationCommandOption{
						{Type: discordgo.ApplicationCommandOptionAttachment, Name: optFile, Description: "File made by wow_share_dump", Required: true},
					}},
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: subUnlink, Description: "Remove your linked character"},
			},
		},
		{Name: cmdCoverage, Description: "Which classes, languages and client builds have been shared"},
		{Name: cmdRelease, Description: "Show a release of the project",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: optVersion, Description: "Version, e.g. 0.22.0 (default: latest)"},
			}},
		{Name: cmdFAQ, Description: "Answers to common questions",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: optTopic, Description: "Topic", Required: true, Autocomplete: true},
			}},
		{Name: cmdInstall, Description: "How to install the addon and the server"},
		{Name: cmdTool, Description: "What a tool does and how to use it",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: optName, Description: "Tool name", Required: true, Autocomplete: true},
			}},
	}
	for _, c := range cmds {
		c.DMPermission = &guildOnly
	}
	return cmds
}
