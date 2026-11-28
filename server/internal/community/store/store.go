// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package store is the bot's SQLite storage: linked characters, shared samples, the announcement log and
// the coverage board's message.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"

	_ "modernc.org/sqlite" // cgo-free driver, same as the server's history database

	"wowmcp/internal/community/app"
)

var (
	_ app.CharacterStore  = (*Store)(nil)
	_ app.SampleStore     = (*Store)(nil)
	_ app.AnnouncementLog = (*Store)(nil)
	_ app.BoardStore      = (*Store)(nil)
)

// migrations are applied in order; PRAGMA user_version is the number already applied. Never edit an entry, append.
var migrations = []string{
	`CREATE TABLE characters (
		user_id TEXT PRIMARY KEY,
		dump BLOB NOT NULL,
		identity TEXT NOT NULL,
		linked_at INTEGER NOT NULL
	)`,
	`CREATE TABLE samples (
		key TEXT PRIMARY KEY,
		identity TEXT NOT NULL,
		recorded_at INTEGER NOT NULL
	)`,
	`CREATE TABLE announced (
		tag TEXT PRIMARY KEY,
		announced_at INTEGER NOT NULL
	)`,
	`CREATE TABLE boards (
		channel_id TEXT PRIMARY KEY,
		message_id TEXT NOT NULL
	)`,
	// NULL for samples recorded before posts were removed from the channel.
	`ALTER TABLE samples ADD COLUMN dump BLOB`,
}

// Store is safe for concurrent use; all access goes through one connection.
type Store struct {
	db *sql.DB
}

// Open opens or creates the database file and brings its schema up to date. ":memory:" gives a private
// in-memory database.
func Open(path string) (*Store, error) {
	dsn := path
	if path != ":memory:" {
		pragmas := url.Values{"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(NORMAL)"}, "_txlock": {"immediate"}}
		dsn = (&url.URL{Scheme: "file", Opaque: filepath.ToSlash(path), RawQuery: pragmas.Encode()}).String()
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := migrate(context.Background(), db); err != nil {
		db.Close()
		return nil, fmt.Errorf("community database %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("schema version %d is newer than this program knows (%d)", version, len(migrations))
	}
	for i := version; i < len(migrations); i++ {
		if _, err := tx.ExecContext(ctx, migrations[i]); err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", len(migrations))); err != nil {
		return err
	}
	return tx.Commit()
}
