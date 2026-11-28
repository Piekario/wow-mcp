// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Command community-bot is the Discord bot of the wow-mcp community server: character cards from shared
// dumps, release announcements and canned help. It is separate from the MCP server and shares only its
// dump model and anonymizer.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/discord"
	"wowmcp/internal/community/github"
	"wowmcp/internal/community/help"
	"wowmcp/internal/community/store"
)

var version = "dev"

const (
	releaseNotesLimit = 3500
	issueCooldown     = 10 * time.Minute
	issueDailyLimit   = 20
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("community bot stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := readSettings(os.Getenv)
	if err != nil {
		return err
	}
	db, err := store.Open(cfg.databasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	answers, err := help.Default()
	if err != nil {
		return err
	}
	source := github.New(cfg.githubRepo, cfg.githubToken)
	owner, _, _ := strings.Cut(cfg.githubRepo, "/")
	var issues *app.IssueDesk
	if cfg.issueToken != "" {
		issues = &app.IssueDesk{
			Tracker: github.New(cfg.githubRepo, cfg.issueToken), Now: time.Now,
			Cooldown: issueCooldown, DailyLimit: issueDailyLimit,
		}
	}
	bot, err := discord.New(cfg.token, discord.Config{
		GuildID: cfg.guildID, AnnouncementsChannelID: cfg.announcements,
		ShareDumpsChannelID: cfg.shareDumps, TesterRoleID: cfg.tester, PollInterval: cfg.pollInterval,
	}, discord.Deps{
		Characters: app.Characters{Store: db, Samples: db, Now: time.Now},
		Releases: app.ReleaseFeed{
			Source: source, Log: db, NotesLimit: releaseNotesLimit,
		},
		SharedIssues: &app.SharedIssues{
			Source: source, Characters: app.Characters{Store: db, Samples: db, Now: time.Now}, Samples: db, Owner: owner,
		},
		Help: answers, Board: db, Issues: issues, Log: log,
	})
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	health := make(chan error, 1)
	go func() { health <- serveHealth(ctx, cfg.healthAddr, bot.Ready) }()
	log.Info("community bot starting", "version", version, "repo", cfg.githubRepo)
	if err := bot.Run(ctx); err != nil {
		return err
	}
	return <-health
}
