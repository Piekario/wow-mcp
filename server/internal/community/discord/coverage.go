// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) handleCoverage(ctx context.Context, r *reply) {
	if !r.wait(false) {
		return
	}
	cov, err := b.chars.Coverage(ctx)
	if err != nil {
		r.fail("coverage", err)
		return
	}
	r.send(message{Embeds: []*discordgo.MessageEmbed{renderCoverage(cov)}})
}
