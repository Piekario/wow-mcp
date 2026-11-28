// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package help holds the canned answers of /faq, /install and /tool. The texts are Markdown files embedded
// in the binary (topics/*.md and tools/*.md), so editing an answer is editing a file.
package help

import "io/fs"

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
	panic("not implemented")
}

// Default loads the answers embedded in the binary.
func Default() (Library, error) {
	panic("not implemented")
}

func (l Library) Topic(id string) (Entry, bool)  { panic("not implemented") }
func (l Library) Tool(name string) (Entry, bool) { panic("not implemented") }

// SuggestTopics and SuggestTools return up to limit entries whose ID or title contains the typed text
// (case-insensitive), in ID order; an empty text returns the first limit entries.
func (l Library) SuggestTopics(typed string, limit int) []Entry { panic("not implemented") }
func (l Library) SuggestTools(typed string, limit int) []Entry  { panic("not implemented") }
