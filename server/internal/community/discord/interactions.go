// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type commandData = discordgo.ApplicationCommandInteractionData

func (b *Bot) handleInteraction(ctx context.Context, i *discordgo.Interaction) {
	switch data := i.Data.(type) {
	case commandData:
		switch i.Type {
		case discordgo.InteractionApplicationCommand:
			b.handleCommand(ctx, i, data)
		case discordgo.InteractionApplicationCommandAutocomplete:
			b.handleAutocomplete(i, data)
		}
	case discordgo.ModalSubmitInteractionData:
		b.handleModal(ctx, i, data)
	}
}

func (b *Bot) handleCommand(ctx context.Context, i *discordgo.Interaction, data commandData) {
	r := &reply{s: b.s, i: i, log: b.log}
	defer func() {
		if p := recover(); p != nil {
			b.log.Error("command panicked", "command", data.Name, "panic", p)
			r.send(message{Content: genericFailure, Private: true})
		}
	}()
	switch data.Name {
	case cmdCharacter:
		b.handleCharacter(ctx, r, data)
	case cmdCoverage:
		b.handleCoverage(ctx, r)
	case cmdRelease:
		b.handleRelease(ctx, r, stringOption(data.Options, optVersion))
	case cmdFAQ:
		b.handleFAQ(r, stringOption(data.Options, optTopic))
	case cmdInstall:
		b.handleFAQ(r, "install")
	case cmdTool:
		b.handleTool(r, stringOption(data.Options, optName))
	case cmdCompare:
		b.handleCompare(ctx, r, data)
	case cmdLeaderboard:
		b.handleLeaderboard(ctx, r, stringOption(data.Options, optBy))
	case cmdIssue:
		b.handleIssue(r)
	default:
		r.send(message{Content: "Unknown command.", Private: true})
	}
}

func findOption(opts []*discordgo.ApplicationCommandInteractionDataOption, name string) *discordgo.ApplicationCommandInteractionDataOption {
	for _, o := range opts {
		if o.Name == name {
			return o
		}
	}
	return nil
}

func stringOption(opts []*discordgo.ApplicationCommandInteractionDataOption, name string) string {
	if o := findOption(opts, name); o != nil {
		if s, ok := o.Value.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func callerID(i *discordgo.Interaction) string {
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User.ID
	}
	if i.User != nil {
		return i.User.ID
	}
	return ""
}

func callerName(i *discordgo.Interaction) string {
	switch {
	case i.Member != nil && i.Member.Nick != "":
		return i.Member.Nick
	case i.Member != nil && i.Member.User != nil:
		return userName(i.Member.User)
	case i.User != nil:
		return userName(i.User)
	}
	return "Member"
}

func userName(u *discordgo.User) string {
	if u.GlobalName != "" {
		return u.GlobalName
	}
	return u.Username
}

func (b *Bot) handleAutocomplete(i *discordgo.Interaction, data commandData) {
	var choices []*discordgo.ApplicationCommandOptionChoice
	for _, o := range data.Options {
		if !o.Focused {
			continue
		}
		typed, _ := o.Value.(string)
		choices = b.suggest(data.Name, typed)
	}
	if choices == nil {
		choices = []*discordgo.ApplicationCommandOptionChoice{}
	}
	err := b.s.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionApplicationCommandAutocompleteResult,
		Data: &discordgo.InteractionResponseData{Choices: choices},
	})
	if err != nil {
		b.log.Error("answer autocomplete", "error", err)
	}
}
