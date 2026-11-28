// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package store

import (
	"context"
	"encoding/json"
	"time"

	"wowmcp/internal/community/app"
	"wowmcp/internal/sharedump"
)

// RecordSample stores a posted dump once: a key that is already stored is left as it was.
func (s *Store) RecordSample(ctx context.Context, sample app.SharedSample) error {
	identity, err := json.Marshal(sample.Identity)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO samples (key, identity, dump, recorded_at) VALUES (?, ?, ?, ?)`,
		sample.Key, string(identity), sample.Dump, time.Now().Unix())
	return err
}

func (s *Store) SampleIdentities(ctx context.Context) ([]sharedump.Identity, error) {
	return s.identities(ctx, `SELECT identity FROM samples ORDER BY recorded_at, key`)
}

func (s *Store) HasSample(ctx context.Context, key string) (bool, error) {
	var found int
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM samples WHERE key = ?)`, key).Scan(&found)
	return found == 1, err
}
