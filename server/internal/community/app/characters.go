// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package app

import (
	"context"
	"time"

	"wowmcp/internal/community/card"
	"wowmcp/internal/community/intake"
	"wowmcp/internal/sharedump"
)

// Characters is the use cases around shared dumps: linking one to an account, showing its card, and
// counting what the community has shared.
type Characters struct {
	Store   CharacterStore
	Samples SampleStore
	Now     func() time.Time
}

// Submission is the outcome of handing a file to the bot. Card is filled only for an accepted dump.
type Submission struct {
	Assessment intake.Assessment
	Card       card.Card
}

func (s Submission) Accepted() bool { return s.Assessment.Verdict == intake.Accepted }

func assess(file []byte) Submission {
	a := intake.Assess(file)
	if a.Verdict != intake.Accepted {
		return Submission{Assessment: a}
	}
	return Submission{Assessment: a, Card: card.Build(a.Dump.Snapshot)}
}

// Link stores the file as the account's character when it is an accepted dump; otherwise nothing is stored.
func (c Characters) Link(ctx context.Context, userID string, file []byte) (Submission, error) {
	sub := assess(file)
	if !sub.Accepted() {
		return sub, nil
	}
	linked := LinkedCharacter{
		UserID: userID, Dump: sub.Assessment.Canonical,
		Identity: sub.Assessment.Dump.Identity, LinkedAt: c.Now(),
	}
	return sub, c.Store.SaveCharacter(ctx, linked)
}

// Linked is a stored character read back as a card.
type Linked struct {
	Card     card.Card
	LinkedAt time.Time
}

func (c Characters) Show(ctx context.Context, userID string) (Linked, bool, error) {
	stored, found, err := c.Store.FindCharacter(ctx, userID)
	if err != nil || !found {
		return Linked{}, false, err
	}
	sub := assess(stored.Dump)
	if !sub.Accepted() {
		return Linked{}, false, nil
	}
	return Linked{Card: sub.Card, LinkedAt: stored.LinkedAt}, true, nil
}

func (c Characters) Unlink(ctx context.Context, userID string) (bool, error) {
	return c.Store.DeleteCharacter(ctx, userID)
}

// Posted handles a file posted in the sharing channel: an accepted dump is stored and counted once under key.
func (c Characters) Posted(ctx context.Context, key string, file []byte) (Submission, error) {
	sub := assess(file)
	if !sub.Accepted() {
		return sub, nil
	}
	return sub, c.Samples.RecordSample(ctx, SharedSample{
		Key: key, Dump: sub.Assessment.Canonical, Identity: sub.Assessment.Dump.Identity,
	})
}

func (c Characters) Coverage(ctx context.Context) (card.Coverage, error) {
	linked, err := c.Store.CharacterIdentities(ctx)
	if err != nil {
		return card.Coverage{}, err
	}
	posted, err := c.Samples.SampleIdentities(ctx)
	if err != nil {
		return card.Coverage{}, err
	}
	return card.Cover(samples(append(linked, posted...))), nil
}

func samples(ids []sharedump.Identity) []card.Sample {
	out := make([]card.Sample, len(ids))
	for i, id := range ids {
		out[i] = card.Sample{Class: id.Class, Locale: id.Locale, ClientBuild: id.ClientBuild, Level: id.Level}
	}
	return out
}

// Ranking is the leaderboard of the linked characters; a standing's ID is the Discord user ID.
func (c Characters) Ranking(ctx context.Context, by card.Metric, limit int) ([]card.Standing, error) {
	return nil, nil
}
