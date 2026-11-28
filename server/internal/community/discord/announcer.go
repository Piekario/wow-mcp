// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"time"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/releases"
)

func (b *Bot) runAnnouncer(ctx context.Context) {
	if b.cfg.AnnouncementsChannelID == "" || b.cfg.PollInterval <= 0 {
		return
	}
	primed := b.prime(ctx)
	t := time.NewTicker(b.cfg.PollInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if !primed {
				primed = b.prime(ctx)
			}
			b.announceDue(ctx)
		}
	}
}

func (b *Bot) prime(ctx context.Context) bool {
	if err := b.feed.Prime(ctx); err != nil {
		b.log.Error("prime release feed", "error", err)
		return false
	}
	return true
}

// announceDue posts the due releases in order; it stops at the first failure so the rest is retried next tick.
func (b *Bot) announceDue(ctx context.Context) {
	due, err := b.feed.Due(ctx)
	if err != nil {
		b.log.Error("check releases", "error", err)
		return
	}
	for _, a := range due {
		if _, err := b.s.ChannelMessageSendComplex(b.cfg.AnnouncementsChannelID, b.announcement(a)); err != nil {
			b.log.Error("send announcement", "tag", a.Release.Tag, "error", err)
			return
		}
		if err := b.feed.Confirm(ctx, a.Release.Tag); err != nil {
			b.log.Error("confirm announcement", "tag", a.Release.Tag, "error", err)
			return
		}
	}
}

func (b *Bot) announcement(a releases.Announcement) *discordgo.MessageSend {
	msg := &discordgo.MessageSend{Embeds: []*discordgo.MessageEmbed{renderRelease(a)}, AllowedMentions: noMentions()}
	if a.MentionTester && b.cfg.TesterRoleID != "" {
		msg.Content = "<@&" + b.cfg.TesterRoleID + ">"
		msg.AllowedMentions = &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}, Roles: []string{b.cfg.TesterRoleID}}
	}
	return msg
}
