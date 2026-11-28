// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package storage

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Keys returns the names of the character directories in the history. A directory name is the character key unless
// the key had characters a file system refuses (characterDirName), which real "Name-Realm" keys do not.
func (h *History) Keys() ([]string, error) {
	if h == nil || h.Dir == "" {
		return nil, nil
	}
	dirs, err := os.ReadDir(h.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var keys []string
	for _, d := range dirs {
		if d.IsDir() {
			keys = append(keys, d.Name())
		}
	}
	return keys, nil
}

// adoptedFile lists, one per line, the keys whose snapshots a character directory has already taken over.
const adoptedFile = "adopted.txt"

// HasAdopted says the key to already took its snapshots from the key from.
func (h *History) HasAdopted(to, from string) bool {
	data, err := os.ReadFile(filepath.Join(h.characterDir(to), adoptedFile))
	return err == nil && slices.Contains(strings.Split(string(data), "\n"), from)
}

// Adopt copies the snapshots of the given times kept under the key from to the key to, skipping the times to already
// has, and remembers that it did (HasAdopted). The from directory is left as it is, so a wrong match loses nothing.
func (h *History) Adopt(from, to string, times []int64) error {
	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	source, err := h.entries(from)
	if err != nil {
		return err
	}
	kept, err := h.entries(to)
	if err != nil {
		return err
	}
	have := map[int64]bool{}
	for _, e := range kept {
		have[e.dumpedAt] = true
	}
	dir := h.characterDir(to)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, e := range source {
		if have[e.dumpedAt] || !slices.Contains(times, e.dumpedAt) {
			continue
		}
		data, err := readLimited(e.path, maxSnapshotBytes)
		if err != nil {
			return err
		}
		if err := writeAtomic(filepath.Join(dir, filepath.Base(e.path)), data); err != nil {
			return err
		}
	}
	return h.markAdopted(dir, from)
}

func (h *History) markAdopted(dir, from string) error {
	path := filepath.Join(dir, adoptedFile)
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if slices.Contains(strings.Split(string(data), "\n"), from) {
		return nil
	}
	return writeAtomic(path, append(data, []byte(from+"\n")...))
}

// Expel removes the snapshots of the given times from the key's directory and forgets what the key adopted, so
// the adoption runs again. Only for snapshots that are copies: the caller checks that another key still has them.
func (h *History) Expel(key string, times []int64) error {
	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	kept, err := h.entries(key)
	if err != nil {
		return err
	}
	for _, e := range kept {
		if slices.Contains(times, e.dumpedAt) {
			if err := os.Remove(e.path); err != nil {
				return err
			}
		}
	}
	err = os.Remove(filepath.Join(h.characterDir(key), adoptedFile))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
