// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/help"
)

func (b *Bot) handleFAQ(r *reply, topic string) {
	e, ok := b.help.Topic(topic)
	if !ok {
		r.send(message{Content: "Unknown topic. Start typing in the `topic` field to see the list.", Private: true})
		return
	}
	r.send(message{Embeds: []*discordgo.MessageEmbed{renderHelp(e)}})
}

func (b *Bot) handleTool(r *reply, name string) {
	e, ok := b.help.Tool(name)
	if !ok {
		r.send(message{Content: "Unknown tool. Start typing in the `name` field to see the list.", Private: true})
		return
	}
	r.send(message{Embeds: []*discordgo.MessageEmbed{renderHelp(e)}})
}

func (b *Bot) suggest(command, typed string) []*discordgo.ApplicationCommandOptionChoice {
	var entries []help.Entry
	switch command {
	case cmdFAQ:
		entries = b.help.SuggestTopics(typed, maxChoices)
	case cmdTool:
		entries = b.help.SuggestTools(typed, maxChoices)
	}
	choices := make([]*discordgo.ApplicationCommandOptionChoice, 0, len(entries))
	for _, e := range entries[:min(len(entries), maxChoices)] {
		choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
			Name: truncate(e.Title, maxChoiceName), Value: truncate(e.ID, maxChoiceName),
		})
	}
	return choices
}
