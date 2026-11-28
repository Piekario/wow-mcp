// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package store

import (
	"context"
	"time"
)

func (s *Store) AnnouncedTags(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT tag FROM announced`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tags := map[string]bool{}
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		tags[tag] = true
	}
	return tags, rows.Err()
}

// MarkAnnounced stores all tags or none; tags already stored keep their original time.
func (s *Store) MarkAnnounced(ctx context.Context, tags ...string) error {
	if len(tags) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	for _, tag := range tags {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO announced (tag, announced_at) VALUES (?, ?)`, tag, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
