// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package store

import (
	"context"
	"database/sql"
	"errors"
)

func (s *Store) BoardMessage(ctx context.Context, channelID string) (string, bool, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT message_id FROM boards WHERE channel_id = ?`, channelID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return id, err == nil, err
}

func (s *Store) SaveBoardMessage(ctx context.Context, channelID, messageID string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO boards (channel_id, message_id) VALUES (?, ?)
		 ON CONFLICT (channel_id) DO UPDATE SET message_id = excluded.message_id`, channelID, messageID)
	return err
}
