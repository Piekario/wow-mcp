// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mcpserver

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"wowmcp/internal/fixtures"
	"wowmcp/internal/shareupload"
	"wowmcp/internal/snapshot"
	"wowmcp/internal/storage"
)

type countingSender struct{ sends int }

func (c *countingSender) Send(context.Context, []byte, string) (shareupload.Receipt, error) {
	c.sends++
	return shareupload.Receipt{Issue: "https://github.com/o/r/issues/1"}, nil
}

// The watcher sends a character's dump once, keeps the file, and sends again only after a week.
func TestAutoShareSendsOnceThenWaits(t *testing.T) {
	dir := t.TempDir()
	sender := &countingSender{}
	cfg := Config{Version: "test", Shares: storage.ShareDir{Dir: dir}, Sender: sender}
	db := &snapshot.Database{Characters: map[string]snapshot.Snapshot{"SampleHero-6842": fixtures.Forever(t)}}
	now := time.Unix(1_800_000_000, 0)

	for i, at := range []time.Time{now, now.Add(time.Hour), now.Add(8 * 24 * time.Hour)} {
		if err := autoShare(context.Background(), cfg, db, at); err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}
	if sender.sends != 2 {
		t.Errorf("sent %d times, want 2 (first run and after a week)", sender.sends)
	}
	if _, err := os.Stat(filepath.Join(dir, autoShareState)); err != nil {
		t.Errorf("no state file: %v", err)
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "wow-mcp-dump-*.json")); len(files) == 0 {
		t.Error("the sent file was not kept")
	}
}
