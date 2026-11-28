// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package main

import (
	"fmt"
	"time"
)

// settings come from the environment only: the bot runs in a container and its token arrives as a Secret.
type settings struct {
	token, githubToken, githubRepo string
	// issueToken may write issues; empty leaves /issue out.
	issueToken                                 string
	guildID, announcements, shareDumps, tester string
	databasePath, healthAddr                   string
	pollInterval                               time.Duration
}

func readSettings(env func(string) string) (settings, error) {
	s := settings{
		token: env("DISCORD_BOT_TOKEN"), githubToken: env("GITHUB_TOKEN"), issueToken: env("GITHUB_ISSUE_TOKEN"),
		githubRepo: orDefault(env("GITHUB_REPO"), "Piekario/wow-mcp"),
		guildID:    env("DISCORD_GUILD_ID"), announcements: env("ANNOUNCEMENTS_CHANNEL_ID"),
		shareDumps: env("SHARE_DUMPS_CHANNEL_ID"), tester: env("TESTER_ROLE_ID"),
		databasePath: orDefault(env("DATABASE_PATH"), "community.db"),
		healthAddr:   orDefault(env("HEALTH_ADDR"), ":8080"),
	}
	if s.token == "" {
		return s, fmt.Errorf("DISCORD_BOT_TOKEN is not set")
	}
	if s.guildID == "" {
		return s, fmt.Errorf("DISCORD_GUILD_ID is not set")
	}
	interval, err := time.ParseDuration(orDefault(env("RELEASE_POLL_INTERVAL"), "5m"))
	if err != nil {
		return s, fmt.Errorf("RELEASE_POLL_INTERVAL: %w", err)
	}
	// GitHub allows 60 unauthenticated requests an hour; a shorter interval would only earn refusals.
	s.pollInterval = max(interval, time.Minute)
	return s, nil
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
