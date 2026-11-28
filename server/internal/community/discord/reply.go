// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"log/slog"

	"github.com/bwmarrin/discordgo"
)

const genericFailure = "Something went wrong. Please try again in a moment."

// message is one answer to an interaction. Private answers are visible to the caller only.
type message struct {
	Content string
	Embeds  []*discordgo.MessageEmbed
	Private bool
}

// reply answers one interaction exactly once from the caller's point of view: an immediate answer, or a
// deferral followed by the final answer.
type reply struct {
	s         session
	i         *discordgo.Interaction
	log       *slog.Logger
	deferred  bool
	ephemeral bool
}

func (r *reply) wait(ephemeral bool) bool {
	data := &discordgo.InteractionResponseData{AllowedMentions: noMentions()}
	if ephemeral {
		data.Flags = discordgo.MessageFlagsEphemeral
	}
	err := r.s.InteractionRespond(r.i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource, Data: data,
	})
	if err != nil {
		r.log.Error("defer interaction", "error", err)
		return false
	}
	r.deferred, r.ephemeral = true, ephemeral
	return true
}

func (r *reply) send(m message) {
	var err error
	switch {
	case !r.deferred:
		err = r.respond(m)
	case m.Private && !r.ephemeral:
		err = r.replacePublic(m)
	default:
		err = r.edit(m)
	}
	if err != nil {
		r.log.Error("answer interaction", "error", err)
	}
}

func (r *reply) respond(m message) error {
	data := &discordgo.InteractionResponseData{Content: m.Content, Embeds: m.Embeds, AllowedMentions: noMentions()}
	if m.Private {
		data.Flags = discordgo.MessageFlagsEphemeral
	}
	return r.s.InteractionRespond(r.i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource, Data: data,
	})
}

func (r *reply) edit(m message) error {
	embeds := m.Embeds
	if embeds == nil {
		embeds = []*discordgo.MessageEmbed{}
	}
	_, err := r.s.InteractionResponseEdit(r.i, &discordgo.WebhookEdit{
		Content: &m.Content, Embeds: &embeds, AllowedMentions: noMentions(),
	})
	return err
}

// replacePublic turns a public deferral into a private answer, which Discord only allows as a follow-up.
func (r *reply) replacePublic(m message) error {
	if err := r.s.InteractionResponseDelete(r.i); err != nil {
		return err
	}
	_, err := r.s.FollowupMessageCreate(r.i, false, &discordgo.WebhookParams{
		Content: m.Content, Embeds: m.Embeds, Flags: discordgo.MessageFlagsEphemeral, AllowedMentions: noMentions(),
	})
	return err
}

// fail logs the real error and shows the caller a generic one.
func (r *reply) fail(what string, err error) {
	r.log.Error(what, "error", err)
	r.send(message{Content: genericFailure, Private: true})
}
