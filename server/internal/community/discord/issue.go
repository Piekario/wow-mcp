// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/app"
)

const (
	modalIssue        = "issue"
	inputIssueTitle   = "title"
	inputIssueDetails = "details"
)

func (b *Bot) handleIssue(r *reply) {
	if b.tracker == nil {
		r.send(message{Content: "Opening issues from Discord is turned off here.", Private: true})
		return
	}
	err := b.s.InteractionRespond(r.i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{CustomID: modalIssue, Title: "Report a bug or suggest something", Components: issueForm()},
	})
	if err != nil {
		b.log.Error("open issue form", "error", err)
	}
}

func issueForm() []discordgo.MessageComponent {
	return []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.TextInput{
			CustomID: inputIssueTitle, Label: "Title", Style: discordgo.TextInputShort,
			Required: true, MaxLength: app.IssueTitleLimit,
		}}},
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.TextInput{
			CustomID: inputIssueDetails, Label: "What happened, or what would you like?", Style: discordgo.TextInputParagraph,
			Placeholder: "This becomes a public GitHub issue. Do not paste a raw dump or anything private.",
			Required:    true, MaxLength: app.IssueDetailsLimit,
		}}},
	}
}

func (b *Bot) handleModal(ctx context.Context, i *discordgo.Interaction, data discordgo.ModalSubmitInteractionData) {
	if data.CustomID != modalIssue || b.tracker == nil {
		return
	}
	r := &reply{s: b.s, i: i, log: b.log}
	if !r.wait(true) {
		return
	}
	fields := modalValues(data)
	result, err := b.tracker.Open(ctx, callerID(i), app.IssueDraft{Title: fields[inputIssueTitle], Details: fields[inputIssueDetails]})
	if err != nil {
		r.fail("open issue", err)
		return
	}
	r.send(message{Content: issueAnswer(result), Private: true})
}

func modalValues(data discordgo.ModalSubmitInteractionData) map[string]string {
	out := map[string]string{}
	for _, row := range data.Components {
		actions, ok := row.(*discordgo.ActionsRow)
		if !ok {
			continue
		}
		for _, c := range actions.Components {
			if input, ok := c.(*discordgo.TextInput); ok {
				out[input.CustomID] = input.Value
			}
		}
	}
	return out
}

func issueAnswer(r app.IssueResult) string {
	switch r.Outcome {
	case app.IssueOpened:
		return "Thank you. Your issue is open: " + r.URL
	case app.IssueTooSoon:
		return fmt.Sprintf("You opened an issue a moment ago. Try again in %d min.", int(r.Wait.Round(time.Minute)/time.Minute)+1)
	case app.IssueDeskBusy:
		return "Too many issues were opened from Discord today. Please try tomorrow, or open one on GitHub."
	default:
		return "Both the title and the description are needed."
	}
}
