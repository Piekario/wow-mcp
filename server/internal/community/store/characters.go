// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"wowmcp/internal/community/app"
	"wowmcp/internal/sharedump"
)

// SaveCharacter keeps one character per user: a second link replaces the first.
func (s *Store) SaveCharacter(ctx context.Context, c app.LinkedCharacter) error {
	identity, err := json.Marshal(c.Identity)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO characters (user_id, dump, identity, linked_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET dump = excluded.dump, identity = excluded.identity, linked_at = excluded.linked_at`,
		c.UserID, c.Dump, string(identity), c.LinkedAt.Unix())
	return err
}

func (s *Store) FindCharacter(ctx context.Context, userID string) (app.LinkedCharacter, bool, error) {
	var (
		c        = app.LinkedCharacter{UserID: userID}
		identity string
		linked   int64
	)
	err := s.db.QueryRowContext(ctx, `SELECT dump, identity, linked_at FROM characters WHERE user_id = ?`, userID).
		Scan(&c.Dump, &identity, &linked)
	if errors.Is(err, sql.ErrNoRows) {
		return app.LinkedCharacter{}, false, nil
	}
	if err != nil {
		return app.LinkedCharacter{}, false, err
	}
	if err := decodeLinked(&c, identity, linked); err != nil {
		return app.LinkedCharacter{}, false, err
	}
	return c, true, nil
}

func (s *Store) DeleteCharacter(ctx context.Context, userID string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM characters WHERE user_id = ?`, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) CharacterIdentities(ctx context.Context) ([]sharedump.Identity, error) {
	return s.identities(ctx, `SELECT identity FROM characters ORDER BY linked_at, user_id`)
}

func (s *Store) identities(ctx context.Context, query string) ([]sharedump.Identity, error) {
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []sharedump.Identity{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var id sharedump.Identity
		if err := json.Unmarshal([]byte(raw), &id); err != nil {
			return nil, fmt.Errorf("stored identity: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// Characters returns every linked character, oldest link first.
func (s *Store) Characters(ctx context.Context) ([]app.LinkedCharacter, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT user_id, dump, identity, linked_at FROM characters ORDER BY linked_at, user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []app.LinkedCharacter{}
	for rows.Next() {
		var (
			c        app.LinkedCharacter
			identity string
			linked   int64
		)
		if err := rows.Scan(&c.UserID, &c.Dump, &identity, &linked); err != nil {
			return nil, err
		}
		if err := decodeLinked(&c, identity, linked); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func decodeLinked(c *app.LinkedCharacter, identity string, linked int64) error {
	if err := json.Unmarshal([]byte(identity), &c.Identity); err != nil {
		return fmt.Errorf("stored identity of user %s: %w", c.UserID, err)
	}
	c.LinkedAt = time.Unix(linked, 0).UTC()
	return nil
}
