// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package help holds the canned answers of /faq, /install and /tool. The texts are Markdown files embedded
// in the binary (topics/*.md and tools/*.md), so editing an answer is editing a file.
package help

import (
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// Entry is one answer. ID is the file name without ".md"; Title is the first "# " line; Summary is the
// optional "> " line under it (shown in autocomplete); Body is the rest.
type Entry struct {
	ID, Title, Summary, Body string
}

// Library is the loaded set of answers.
type Library struct {
	topics, tools []Entry
}

// Load reads topics/*.md and tools/*.md from fsys. A file without a title line is an error.
func Load(fsys fs.FS) (Library, error) {
	topics, err := loadDir(fsys, "topics")
	if err != nil {
		return Library{}, err
	}
	tools, err := loadDir(fsys, "tools")
	if err != nil {
		return Library{}, err
	}
	return Library{topics: topics, tools: tools}, nil
}

// Default loads the answers embedded in the binary.
func Default() (Library, error) {
	return Load(answers)
}

// Topic returns the topic with the given ID (case-insensitive, surrounding spaces ignored).
func (l Library) Topic(id string) (Entry, bool) {
	return find(l.topics, id)
}

// Tool returns the tool answer with the given name (case-insensitive, surrounding spaces ignored).
func (l Library) Tool(name string) (Entry, bool) {
	return find(l.tools, name)
}

// SuggestTopics and SuggestTools return up to limit entries whose ID or title contains the typed text
// (case-insensitive), in ID order; an empty text returns the first limit entries.
func (l Library) SuggestTopics(typed string, limit int) []Entry {
	return suggest(l.topics, typed, limit)
}

// SuggestTools is the tool counterpart of SuggestTopics.
func (l Library) SuggestTools(typed string, limit int) []Entry {
	return suggest(l.tools, typed, limit)
}

func loadDir(fsys fs.FS, dir string) ([]Entry, error) {
	names, err := fs.Glob(fsys, dir+"/*.md")
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(names))
	for _, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("help: read %s: %w", name, err)
		}
		entry, err := parseEntry(name, data)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return entries, nil
}

func parseEntry(name string, data []byte) (Entry, error) {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	i := nextNonEmpty(lines, 0)
	if i == len(lines) || !strings.HasPrefix(lines[i], "# ") || strings.TrimSpace(lines[i][2:]) == "" {
		return Entry{}, fmt.Errorf("help: %s: first line must be \"# Title\"", name)
	}
	entry := Entry{
		ID:    strings.TrimSuffix(path.Base(name), ".md"),
		Title: strings.TrimSpace(lines[i][2:]),
	}
	rest := i + 1
	if j := nextNonEmpty(lines, rest); j < len(lines) && strings.HasPrefix(lines[j], "> ") {
		entry.Summary = strings.TrimSpace(lines[j][2:])
		rest = j + 1
	}
	entry.Body = strings.TrimSpace(strings.Join(lines[rest:], "\n"))
	return entry, nil
}

func nextNonEmpty(lines []string, from int) int {
	for i := from; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) != "" {
			return i
		}
	}
	return len(lines)
}

func find(entries []Entry, name string) (Entry, bool) {
	name = strings.TrimSpace(name)
	for _, e := range entries {
		if strings.EqualFold(e.ID, name) {
			return e, true
		}
	}
	return Entry{}, false
}

func suggest(entries []Entry, typed string, limit int) []Entry {
	typed = strings.ToLower(strings.TrimSpace(typed))
	var out []Entry
	for _, e := range entries {
		if len(out) >= limit {
			break
		}
		if strings.Contains(strings.ToLower(e.ID), typed) || strings.Contains(strings.ToLower(e.Title), typed) {
			out = append(out, e)
		}
	}
	return out
}
