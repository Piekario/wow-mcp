// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"time"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) runSharedIssues(ctx context.Context) {
	if b.issues == nil || b.cfg.ShareDumpsChannelID == "" || b.cfg.PollInterval <= 0 {
		return
	}
	b.importSharedIssues(ctx)
	t := time.NewTicker(b.cfg.PollInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			b.importSharedIssues(ctx)
		}
	}
}

func (b *Bot) importSharedIssues(ctx context.Context) {
	imported, err := b.issues.Import(ctx)
	if err != nil {
		b.log.Error("import shared issues", "error", err)
	}
	if len(imported) == 0 {
		return
	}
	for _, dump := range imported[:min(len(imported), maxSummaries)] {
		_, err := b.s.ChannelMessageSendComplex(b.cfg.ShareDumpsChannelID, &discordgo.MessageSend{
			Content:         "A dump shared from the game was saved: " + dump.IssueURL,
			Embeds:          []*discordgo.MessageEmbed{renderSummary(dump.Assessment.Dump)},
			AllowedMentions: noMentions(),
		})
		if err != nil {
			b.log.Error("announce shared issue", "error", err)
		}
	}
	b.refreshCoverage(ctx)
}
