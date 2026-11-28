// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"errors"
	"fmt"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/card"
)

// refreshCoverage brings the bot's status line and the pinned coverage board in line with what is stored.
// Failures are logged only: the command or message that caused the refresh has already been answered.
func (b *Bot) refreshCoverage(ctx context.Context) {
	b.boardMu.Lock()
	defer b.boardMu.Unlock()
	cov, err := b.chars.Coverage(ctx)
	if err != nil {
		b.log.Error("coverage for status", "error", err)
		return
	}
	if err := b.s.UpdateCustomStatus(statusLine(cov)); err != nil {
		b.log.Warn("update status line", "error", err)
	}
	if b.board == nil || b.cfg.ShareDumpsChannelID == "" {
		return
	}
	if err := b.updateBoard(ctx, cov); err != nil {
		b.log.Error("update coverage board", "error", err)
	}
}

func statusLine(c card.Coverage) string {
	noun := "dumps"
	if c.Total == 1 {
		noun = "dump"
	}
	return fmt.Sprintf("%d/%d classes · %d %s", c.Covered(), len(c.Classes), c.Total, noun)
}

// updateBoard edits the board in place; a board that was never posted, or was deleted by hand, is posted and pinned.
func (b *Bot) updateBoard(ctx context.Context, cov card.Coverage) error {
	channel := b.cfg.ShareDumpsChannelID
	embeds := []*discordgo.MessageEmbed{renderCoverage(cov)}
	id, found, err := b.board.BoardMessage(ctx, channel)
	if err != nil {
		return err
	}
	if found {
		_, err := b.s.ChannelMessageEditComplex(&discordgo.MessageEdit{Channel: channel, ID: id, Embeds: &embeds})
		if !isUnknownMessage(err) {
			return err
		}
	}
	msg, err := b.s.ChannelMessageSendComplex(channel, &discordgo.MessageSend{Embeds: embeds, AllowedMentions: noMentions()})
	if err != nil {
		return err
	}
	if err := b.board.SaveBoardMessage(ctx, channel, msg.ID); err != nil {
		return err
	}
	return b.s.ChannelMessagePin(channel, msg.ID)
}

func isUnknownMessage(err error) bool {
	var rest *discordgo.RESTError
	return errors.As(err, &rest) && rest.Message != nil && rest.Message.Code == discordgo.ErrCodeUnknownMessage
}
