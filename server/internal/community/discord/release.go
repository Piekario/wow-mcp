// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) handleRelease(ctx context.Context, r *reply, version string) {
	if !r.wait(false) {
		return
	}
	a, found, err := b.feed.Lookup(ctx, version)
	if err != nil {
		r.fail("release lookup", err)
		return
	}
	if !found {
		r.send(message{Content: "No such release.", Private: true})
		return
	}
	r.send(message{Embeds: []*discordgo.MessageEmbed{renderRelease(a)}})
}
