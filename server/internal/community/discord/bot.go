// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package discord is the Discord adapter of the community bot: it turns gateway events into calls on the use
// cases and their typed results into embeds. Every decision lives in the use cases and rule packages.
package discord

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/help"
)

type Config struct {
	GuildID, AnnouncementsChannelID, ShareDumpsChannelID, TesterRoleID string
	// PollInterval is how often releases are polled; <= 0 disables the announcer.
	PollInterval time.Duration
}

type Deps struct {
	Characters app.Characters
	Releases   app.ReleaseFeed
	Help       help.Library
	// Board stores the coverage board's message; nil disables the board, the status line still updates.
	Board app.BoardStore
	// SharedIssues imports dumps shared through the web page; nil turns the import off.
	SharedIssues *app.SharedIssues
	// Issues opens GitHub issues for /issue; nil leaves the command unregistered.
	Issues *app.IssueDesk
	Log    *slog.Logger
}

type Bot struct {
	s       session
	cfg     Config
	chars   characters
	feed    releaseFeed
	help    helpLibrary
	board   boardStore
	issues  sharedIssues
	tracker issueTracker
	// boardMu keeps two refreshes from both creating the board message.
	boardMu sync.Mutex
	log     *slog.Logger
	fetch   fetchFunc
	ready   atomic.Bool
	ctx     context.Context
}

func New(token string, cfg Config, deps Deps) (*Bot, error) {
	if token == "" {
		return nil, errors.New("discord: empty bot token")
	}
	if cfg.GuildID == "" {
		return nil, errors.New("discord: empty guild id")
	}
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("discord: %w", err)
	}
	dg.Identify.Intents = intents
	bot := newBot(liveSession{dg}, cfg, deps.Characters, deps.Releases, deps.Help, deps.Log)
	if deps.Board != nil {
		bot.board = deps.Board
	}
	if deps.SharedIssues != nil {
		bot.issues = deps.SharedIssues
	}
	if deps.Issues != nil {
		bot.tracker = deps.Issues
	}
	return bot, nil
}

func newBot(s session, cfg Config, c characters, f releaseFeed, h helpLibrary, log *slog.Logger) *Bot {
	if log == nil {
		log = slog.Default()
	}
	return &Bot{s: s, cfg: cfg, chars: c, feed: f, help: h, log: log, fetch: newFetcher().fetch, ctx: context.Background()}
}

// Ready is true while the gateway session is open.
func (b *Bot) Ready() bool { return b.ready.Load() }

// Run opens the gateway, registers the guild commands and serves until ctx is done.
func (b *Bot) Run(ctx context.Context) error {
	b.ctx = ctx
	b.addHandlers()
	if err := b.s.Open(); err != nil {
		return fmt.Errorf("discord: open gateway: %w", err)
	}
	b.ready.Store(true)
	defer b.s.Close()
	defer b.ready.Store(false)
	if _, err := b.s.ApplicationCommandBulkOverwrite(b.s.AppID(), b.cfg.GuildID, commandDefinitions(b.tracker != nil)); err != nil {
		return fmt.Errorf("discord: register commands: %w", err)
	}
	b.refreshCoverage(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		b.runAnnouncer(ctx)
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		b.runSharedIssues(ctx)
	}()
	<-ctx.Done()
	wg.Wait()
	return nil
}

func (b *Bot) addHandlers() {
	b.s.AddHandler(func(_ *discordgo.Session, i *discordgo.InteractionCreate) {
		b.handleInteraction(b.ctx, i.Interaction)
	})
	b.s.AddHandler(func(_ *discordgo.Session, m *discordgo.MessageCreate) {
		b.handleMessage(b.ctx, m.Message)
	})
	b.s.AddHandler(func(_ *discordgo.Session, _ *discordgo.Disconnect) { b.ready.Store(false) })
	b.s.AddHandler(func(_ *discordgo.Session, _ *discordgo.Resumed) { b.ready.Store(true) })
	b.s.AddHandler(func(_ *discordgo.Session, _ *discordgo.Connect) {
		b.ready.Store(true)
		// A new gateway session starts without a status line.
		b.refreshCoverage(b.ctx)
	})
}
