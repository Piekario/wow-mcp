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

func (b *Bot) handleMessage(ctx context.Context, m *discordgo.Message) {
	if b.cfg.ShareDumpsChannelID == "" || m.ChannelID != b.cfg.ShareDumpsChannelID {
		return
	}
	if m.Author == nil || m.Author.Bot || len(m.Attachments) == 0 {
		return
	}
	for _, att := range m.Attachments {
		if att.Size > intake.MaxFileBytes {
			continue
		}
		if !b.handleAttachment(ctx, m, att) {
			return
		}
	}
}

// handleAttachment reports false when the message was removed and later attachments must be left alone.
func (b *Bot) handleAttachment(ctx context.Context, m *discordgo.Message, att *discordgo.MessageAttachment) bool {
	file, err := b.fetch(ctx, attachmentRef{URL: att.URL, Size: att.Size})
	if err != nil {
		b.log.Warn("download shared file", "error", err)
		return true
	}
	sub, err := b.chars.Posted(ctx, m.ID+":"+att.ID, file)
	if err != nil {
		b.log.Error("record shared file", "error", err)
		return true
	}
	switch {
	case sub.Accepted():
		b.thank(m, sub)
		b.refreshCoverage(ctx)
	case sub.Assessment.Verdict.Unsafe():
		b.removeUnsafe(m, sub.Assessment.Reason)
		return false
	}
	return true
}

func (b *Bot) thank(m *discordgo.Message, sub app.Submission) {
	_, err := b.s.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
		Content:         "Thank you for sharing!",
		Embeds:          []*discordgo.MessageEmbed{renderSummary(sub.Assessment.Dump)},
		AllowedMentions: noMentions(),
		Reference:       &discordgo.MessageReference{MessageID: m.ID, ChannelID: m.ChannelID, GuildID: m.GuildID},
	})
	if err != nil {
		b.log.Error("thank for shared file", "error", err)
	}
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
