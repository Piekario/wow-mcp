// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package app holds the bot's use cases. It knows nothing about Discord: the adapter in community/discord
// calls these services and renders what they return.
package app

import (
	"context"
	"time"

	"wowmcp/internal/community/releases"
	"wowmcp/internal/sharedump"
)

// LinkedCharacter is the anonymized dump one Discord account attached with /character link.
type LinkedCharacter struct {
	UserID   string
	Dump     []byte
	Identity sharedump.Identity
	LinkedAt time.Time
}

// SharedSample is a dump posted for sharing; Key identifies the post so it is counted once. Dump is the
// anonymized file, kept because the post itself is removed from the channel.
type SharedSample struct {
	Key      string
	Dump     []byte
	Identity sharedump.Identity
}

type CharacterStore interface {
	SaveCharacter(ctx context.Context, c LinkedCharacter) error
	FindCharacter(ctx context.Context, userID string) (LinkedCharacter, bool, error)
	// DeleteCharacter reports whether there was something to delete.
	DeleteCharacter(ctx context.Context, userID string) (bool, error)
	CharacterIdentities(ctx context.Context) ([]sharedump.Identity, error)
	Characters(ctx context.Context) ([]LinkedCharacter, error)
}

type SampleStore interface {
	RecordSample(ctx context.Context, s SharedSample) error
	HasSample(ctx context.Context, key string) (bool, error)
	SampleIdentities(ctx context.Context) ([]sharedump.Identity, error)
}

// BoardStore remembers which message in a channel is the self-updating coverage board.
type BoardStore interface {
	BoardMessage(ctx context.Context, channelID string) (messageID string, found bool, err error)
	SaveBoardMessage(ctx context.Context, channelID, messageID string) error
}

type AnnouncementLog interface {
	// AnnouncedTags returns the tags already announced; empty on a new installation.
	AnnouncedTags(ctx context.Context) (map[string]bool, error)
	MarkAnnounced(ctx context.Context, tags ...string) error
}

type ReleaseSource interface {
	// Releases returns the project's releases, newest first.
	Releases(ctx context.Context) ([]releases.Release, error)
}
