// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) handleCompare(ctx context.Context, r *reply, data commandData) {
	if !r.wait(false) {
		return
	}
	idA := stringOption(data.Options, optUser)
	nameA := resolvedName(data, idA)
	idB, nameB := callerID(r.i), callerName(r.i)
	if id := stringOption(data.Options, optOther); id != "" {
		idB, nameB = id, resolvedName(data, id)
	}
	if idA == idB {
		r.send(message{Content: "Pick two different members.", Private: true})
		return
	}
	a, foundA, err := b.chars.Show(ctx, idA)
	if err != nil {
		r.fail("show character", err)
		return
	}
	c, foundB, err := b.chars.Show(ctx, idB)
	if err != nil {
		r.fail("show character", err)
		return
	}
	if missing := missingName(foundA, foundB, nameA, nameB); missing != "" {
		r.send(message{Content: missing + " Link one with `/character link`.", Private: true})
		return
	}
	r.send(message{Embeds: []*discordgo.MessageEmbed{renderComparison(a.Card, c.Card, nameA, nameB)}})
}

func missingName(foundA, foundB bool, nameA, nameB string) string {
	switch {
	case !foundA && !foundB:
		return nameA + " and " + nameB + " have no linked character."
	case !foundA:
		return nameA + " has no linked character."
	case !foundB:
		return nameB + " has no linked character."
	}
	return ""
}
