// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/intake"
)

// maxSummaries keeps a thank-you for a post with many dumps inside Discord's size limit for one message.
const maxSummaries = 3

func (b *Bot) handleMessage(ctx context.Context, m *discordgo.Message) {
	if b.cfg.ShareDumpsChannelID == "" || m.ChannelID != b.cfg.ShareDumpsChannelID {
		return
	}
	if m.Author == nil || m.Author.Bot || len(m.Attachments) == 0 {
		return
	}
	var accepted []app.Submission
	for _, att := range m.Attachments {
		if att.Size > intake.MaxFileBytes {
			continue
		}
		sub, ok := b.assessAttachment(ctx, m, att)
		if !ok {
			continue
		}
		if sub.Assessment.Verdict.Unsafe() {
			b.removeUnsafe(m, sub.Assessment.Reason)
			if len(accepted) > 0 {
				b.refreshCoverage(ctx)
			}
			return
		}
		if sub.Accepted() {
			accepted = append(accepted, sub)
		}
	}
	if len(accepted) > 0 {
		b.takeIn(ctx, m, accepted)
	}
}

// assessAttachment reports false when the file could not be read or stored; the post is then left alone.
func (b *Bot) assessAttachment(ctx context.Context, m *discordgo.Message, att *discordgo.MessageAttachment) (app.Submission, bool) {
	file, err := b.fetch(ctx, attachmentRef{URL: att.URL, Size: att.Size})
	if err != nil {
		b.log.Warn("download shared file", "error", err)
		return app.Submission{}, false
	}
	sub, err := b.chars.Posted(ctx, m.ID+":"+att.ID, file)
	if err != nil {
		b.log.Error("record shared file", "error", err)
		return app.Submission{}, false
	}
	return sub, true
}

// takeIn removes the post once its dumps are stored, so files do not pile up in the channel, and thanks the poster.
func (b *Bot) takeIn(ctx context.Context, m *discordgo.Message, accepted []app.Submission) {
	text := fmt.Sprintf("<@%s> thank you for sharing! The dump is saved, so your post was removed.", m.Author.ID)
	if err := b.s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
		b.log.Error("delete stored dump post", "error", err)
		text = fmt.Sprintf("<@%s> thank you for sharing! The dump is saved.", m.Author.ID)
	}
	embeds := make([]*discordgo.MessageEmbed, 0, len(accepted))
	for _, sub := range accepted[:min(len(accepted), maxSummaries)] {
		embeds = append(embeds, renderSummary(sub.Assessment.Dump))
	}
	_, err := b.s.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
		Content: text, Embeds: embeds, AllowedMentions: noMentions(),
	})
	if err != nil {
		b.log.Error("thank for shared file", "error", err)
	}
	b.refreshCoverage(ctx)
}

func (b *Bot) removeUnsafe(m *discordgo.Message, reason string) {
	if err := b.s.ChannelMessageDelete(m.ChannelID, m.ID); err != nil {
		b.log.Error("delete unsafe message", "error", err)
		return
	}
	notice := fmt.Sprintf("<@%s> your file was removed because it was not anonymized: %s Share dumps made by `wow_share_dump`; see `/faq share-dump`.",
		m.Author.ID, reason)
	_, err := b.s.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
		Content:         truncate(notice, 2000),
		AllowedMentions: &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}, Users: []string{m.Author.ID}},
	})
	if err != nil {
		b.log.Error("post removal notice", "error", err)
	}
}
