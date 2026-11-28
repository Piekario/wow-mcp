// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"time"

	"wowmcp/internal/sharedump"
	"wowmcp/internal/snapshot"
)

// autoShareState is the file in the shared dumps directory that remembers what --auto-share sent, per character key.
const autoShareState = "auto-share.json"

// autoShare sends, for every character of the account, the anonymized dump when sharedump.Due says it adds something
// (--auto-share, the player's standing consent). It runs only in the save watcher, never in a tool call. Each sent file
// stays in the shared dumps directory and the state file records its issue.
func autoShare(ctx context.Context, cfg Config, db *snapshot.Database, now time.Time) error {
	sent, err := readAutoShareState(cfg.Shares)
	if err != nil {
		return err
	}
	changed := false
	for _, key := range sortedCharacters(db) {
		snap := db.Characters[key]
		if snap.IsUnloadedDump() {
			continue
		}
		shared, name, data, err := sharedump.Export(key, snap, cfg.Version)
		if err != nil {
			log.Printf("auto-share: %s: %v", key, err)
			continue
		}
		last, known := sent[key]
		if !sharedump.Due(last, known, shared, now) {
			continue
		}
		if _, err := cfg.Shares.Save(name, data); err != nil {
			return fmt.Errorf("auto-share: cannot write %s: %w", name, err)
		}
		receipt, err := cfg.Sender.Send(ctx, data, "")
		if err != nil {
			log.Printf("auto-share: %s: %v", key, err)
			continue
		}
		log.Printf("auto-share: sent %s: %s", name, receipt.Issue)
		sent[key] = sharedump.Sent{Fingerprint: sharedump.Fingerprint(shared), At: now.Unix(), File: name, Issue: receipt.Issue}
		changed = true
	}
	if !changed {
		return nil
	}
	data, err := json.MarshalIndent(sent, "", "  ")
	if err != nil {
		return err
	}
	_, err = cfg.Shares.Save(autoShareState, data)
	return err
}

func readAutoShareState(shares Shares) (map[string]sharedump.Sent, error) {
	sent := map[string]sharedump.Sent{}
	data, err := shares.Read(autoShareState)
	if errors.Is(err, fs.ErrNotExist) {
		return sent, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &sent); err != nil {
		return nil, fmt.Errorf("auto-share: %s is corrupt: %w", autoShareState, err)
	}
	return sent, nil
}

func sortedCharacters(db *snapshot.Database) []string {
	keys := make([]string, 0, len(db.Characters))
	for key := range db.Characters {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
