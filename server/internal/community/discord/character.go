// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"errors"

	"github.com/bwmarrin/discordgo"
)

const shareHint = "See `/faq share-dump` for how to share a dump safely."

func (b *Bot) handleCharacter(ctx context.Context, r *reply, data commandData) {
	if len(data.Options) == 0 {
		r.send(message{Content: "Choose `show`, `link` or `unlink`.", Private: true})
		return
	}
	sub := data.Options[0]
	switch sub.Name {
	case subShow:
		b.characterShow(ctx, r, data, sub.Options)
	case subLink:
		b.characterLink(ctx, r, data, sub.Options)
	case subUnlink:
		b.characterUnlink(ctx, r)
	}
}

func (b *Bot) characterShow(ctx context.Context, r *reply, data commandData, opts []*discordgo.ApplicationCommandInteractionDataOption) {
	if !r.wait(false) {
		return
	}
	userID, name := callerID(r.i), callerName(r.i)
	if id := stringOption(opts, optUser); id != "" {
		userID, name = id, resolvedName(data, id)
	}
	linked, found, err := b.chars.Show(ctx, userID)
	if err != nil {
		r.fail("show character", err)
		return
	}
	if !found {
		r.send(message{Content: "No character is linked yet. Use `/character link` with a file made by `wow_share_dump`.", Private: true})
		return
	}
	r.send(message{Embeds: []*discordgo.MessageEmbed{renderCard(linked.Card, name)}})
}

func resolvedName(data commandData, id string) string {
	if data.Resolved == nil {
		return "Member"
	}
	if m := data.Resolved.Members[id]; m != nil && m.Nick != "" {
		return m.Nick
	}
	if u := data.Resolved.Users[id]; u != nil {
		return userName(u)
	}
	return "Member"
}

func (b *Bot) characterLink(ctx context.Context, r *reply, data commandData, opts []*discordgo.ApplicationCommandInteractionDataOption) {
	if !r.wait(true) {
		return
	}
	att := resolvedAttachment(data, stringOption(opts, optFile))
	if att == nil {
		r.send(message{Content: "Attach the file made by `wow_share_dump`.", Private: true})
		return
	}
	file, err := b.fetch(ctx, attachmentRef{URL: att.URL, Size: att.Size})
	if errors.Is(err, errAttachmentTooLarge) {
		r.send(message{Content: "That file is too large to be a shared dump. " + shareHint, Private: true})
		return
	}
	if err != nil {
		r.fail("download attachment", err)
		return
	}
	sub, err := b.chars.Link(ctx, callerID(r.i), file)
	if err != nil {
		r.fail("link character", err)
		return
	}
	if !sub.Accepted() {
		r.send(message{Content: sub.Assessment.Reason + " " + shareHint, Private: true})
		return
	}
	b.refreshCoverage(ctx)
	r.send(message{
		Content: "Linked. Show it to others with `/character show`.",
		Embeds:  []*discordgo.MessageEmbed{renderCard(sub.Card, callerName(r.i))},
		Private: true,
	})
}

func resolvedAttachment(data commandData, id string) *discordgo.MessageAttachment {
	if data.Resolved == nil || id == "" {
		return nil
	}
	return data.Resolved.Attachments[id]
}

func (b *Bot) characterUnlink(ctx context.Context, r *reply) {
	if !r.wait(true) {
		return
	}
	removed, err := b.chars.Unlink(ctx, callerID(r.i))
	if err != nil {
		r.fail("unlink character", err)
		return
	}
	text := "Your character was unlinked and its data deleted."
	if removed {
		b.refreshCoverage(ctx)
	} else {
		text = "You have no linked character."
	}
	r.send(message{Content: text, Private: true})
}
