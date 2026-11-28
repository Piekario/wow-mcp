// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"github.com/bwmarrin/discordgo"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/card"
	"wowmcp/internal/community/help"
	"wowmcp/internal/community/releases"
)

type sentMessage struct {
	Channel string
	Data    *discordgo.MessageSend
}

type fakeSession struct {
	responses []*discordgo.InteractionResponse
	edits     []*discordgo.WebhookEdit
	deletedIR int
	followups []*discordgo.WebhookParams
	sent      []sentMessage
	deleted   []string
	sendErr   error
	order     []string
	statuses  []string
	boardEdit []*discordgo.MessageEdit
	editErr   error
	deleteErr error
	pinned    []string
}

func (f *fakeSession) AppID() string         { return "app" }
func (f *fakeSession) Open() error           { return nil }
func (f *fakeSession) Close() error          { return nil }
func (f *fakeSession) AddHandler(any) func() { return func() {} }
func (f *fakeSession) ApplicationCommandBulkOverwrite(string, string, []*discordgo.ApplicationCommand, ...discordgo.RequestOption) ([]*discordgo.ApplicationCommand, error) {
	return nil, nil
}

func (f *fakeSession) InteractionRespond(_ *discordgo.Interaction, r *discordgo.InteractionResponse, _ ...discordgo.RequestOption) error {
	f.responses = append(f.responses, r)
	return nil
}

func (f *fakeSession) InteractionResponseEdit(_ *discordgo.Interaction, e *discordgo.WebhookEdit, _ ...discordgo.RequestOption) (*discordgo.Message, error) {
	f.edits = append(f.edits, e)
	return nil, nil
}

func (f *fakeSession) InteractionResponseDelete(*discordgo.Interaction, ...discordgo.RequestOption) error {
	f.deletedIR++
	return nil
}

func (f *fakeSession) FollowupMessageCreate(_ *discordgo.Interaction, _ bool, d *discordgo.WebhookParams, _ ...discordgo.RequestOption) (*discordgo.Message, error) {
	f.followups = append(f.followups, d)
	return nil, nil
}

func (f *fakeSession) ChannelMessageSendComplex(ch string, d *discordgo.MessageSend, _ ...discordgo.RequestOption) (*discordgo.Message, error) {
	if f.sendErr != nil {
		return nil, f.sendErr
	}
	f.order = append(f.order, "send")
	f.sent = append(f.sent, sentMessage{ch, d})
	return &discordgo.Message{ID: fmt.Sprintf("sent%d", len(f.sent))}, nil
}

func (f *fakeSession) ChannelMessageEditComplex(m *discordgo.MessageEdit, _ ...discordgo.RequestOption) (*discordgo.Message, error) {
	if f.editErr != nil {
		return nil, f.editErr
	}
	f.boardEdit = append(f.boardEdit, m)
	return &discordgo.Message{ID: m.ID}, nil
}

func (f *fakeSession) ChannelMessagePin(ch, id string, _ ...discordgo.RequestOption) error {
	f.pinned = append(f.pinned, ch+"/"+id)
	return nil
}

func (f *fakeSession) UpdateCustomStatus(state string) error {
	f.statuses = append(f.statuses, state)
	return nil
}

type fakeBoard struct{ ids map[string]string }

func (f *fakeBoard) BoardMessage(_ context.Context, ch string) (string, bool, error) {
	id, ok := f.ids[ch]
	return id, ok, nil
}

func (f *fakeBoard) SaveBoardMessage(_ context.Context, ch, id string) error {
	f.ids[ch] = id
	return nil
}

func (f *fakeSession) ChannelMessageDelete(ch, id string, _ ...discordgo.RequestOption) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.order = append(f.order, "delete")
	f.deleted = append(f.deleted, ch+"/"+id)
	return nil
}

type fakeChars struct {
	link     app.Submission
	linked   app.Linked
	found    bool
	posted   app.Submission
	cov      card.Coverage
	err      error
	linkedBy []string
	postKeys []string
	files    [][]byte
	// byUser answers Show for one user ID; other IDs get linked/found.
	byUser   map[string]app.Linked
	ranking  []card.Standing
	rankedBy []card.Metric
}

func (f *fakeChars) Link(_ context.Context, user string, file []byte) (app.Submission, error) {
	f.linkedBy = append(f.linkedBy, user)
	f.files = append(f.files, file)
	return f.link, f.err
}
func (f *fakeChars) Show(_ context.Context, user string) (app.Linked, bool, error) {
	if l, ok := f.byUser[user]; ok {
		return l, true, f.err
	}
	return f.linked, f.found, f.err
}
func (f *fakeChars) Ranking(_ context.Context, by card.Metric, _ int) ([]card.Standing, error) {
	f.rankedBy = append(f.rankedBy, by)
	return f.ranking, f.err
}
func (f *fakeChars) Unlink(context.Context, string) (bool, error) { return f.found, f.err }
func (f *fakeChars) Posted(_ context.Context, key string, _ []byte) (app.Submission, error) {
	f.postKeys = append(f.postKeys, key)
	return f.posted, f.err
}
func (f *fakeChars) Coverage(context.Context) (card.Coverage, error) { return f.cov, f.err }

type fakeFeed struct {
	due       []releases.Announcement
	dueErr    error
	confirmed []string
	primed    int
	lookup    releases.Announcement
	found     bool
}

func (f *fakeFeed) Prime(context.Context) error { f.primed++; return nil }
func (f *fakeFeed) Due(context.Context) ([]releases.Announcement, error) {
	return f.due, f.dueErr
}
func (f *fakeFeed) Confirm(_ context.Context, tag string) error {
	f.confirmed = append(f.confirmed, tag)
	return nil
}
func (f *fakeFeed) Lookup(context.Context, string) (releases.Announcement, bool, error) {
	return f.lookup, f.found, nil
}

type fakeHelp struct{ topics, tools []help.Entry }

func find(es []help.Entry, id string) (help.Entry, bool) {
	for _, e := range es {
		if e.ID == id {
			return e, true
		}
	}
	return help.Entry{}, false
}

func (f fakeHelp) Topic(id string) (help.Entry, bool)     { return find(f.topics, id) }
func (f fakeHelp) Tool(name string) (help.Entry, bool)    { return find(f.tools, name) }
func (f fakeHelp) SuggestTopics(string, int) []help.Entry { return f.topics }
func (f fakeHelp) SuggestTools(string, int) []help.Entry  { return f.tools }

type rig struct {
	s     *fakeSession
	chars *fakeChars
	feed  *fakeFeed
	bot   *Bot
	files map[string][]byte
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{s: &fakeSession{}, chars: &fakeChars{}, feed: &fakeFeed{}, files: map[string][]byte{}}
	h := fakeHelp{
		topics: []help.Entry{{ID: "install", Title: "Install", Body: "Steps."}, {ID: "share-dump", Title: "Share a dump", Body: "How."}},
		tools:  []help.Entry{{ID: "wow_share_dump", Title: "wow_share_dump", Body: "Makes a dump."}},
	}
	cfg := Config{GuildID: "g", AnnouncementsChannelID: "ann", ShareDumpsChannelID: "share", TesterRoleID: "role"}
	r.bot = newBot(r.s, cfg, r.chars, r.feed, h, slog.New(slog.NewTextHandler(io.Discard, nil)))
	r.bot.fetch = func(_ context.Context, ref attachmentRef) ([]byte, error) {
		if b, ok := r.files[ref.URL]; ok {
			return b, nil
		}
		return nil, errAttachmentURL
	}
	return r
}
