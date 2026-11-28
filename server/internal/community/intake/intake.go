// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package intake decides what a file posted for sharing is: an anonymized dump that is safe to keep and show,
// a raw dump that must not stay public, or something else. It only transforms bytes; it opens nothing.
package intake

import "wowmcp/internal/sharedump"

// MaxFileBytes is the largest file Assess looks at.
const MaxFileBytes = 5 << 20

type Verdict int

const (
	// NotADump: the file is not a wow-mcp dump of any kind; leave it alone.
	NotADump Verdict = iota
	// Accepted: a file written by wow_share_dump that anonymizing again does not change.
	Accepted
	// RawDump: a SavedVariables file or another dump that was never anonymized. It may hold names.
	RawDump
	// Tampered: it claims the shared format, but anonymizing again changes it or finds a section without rules.
	Tampered
	// TooLarge: over MaxFileBytes; not parsed.
	TooLarge
)

// Unsafe reports whether the file may expose personal data and should be removed from a public channel.
func (v Verdict) Unsafe() bool { return v == RawDump || v == Tampered }

// Assessment is the result for one file. Dump is set only when the verdict is Accepted; Canonical is then the
// file re-encoded by sharedump.Encode, which is what gets stored. Reason is one English sentence for the poster.
type Assessment struct {
	Verdict   Verdict
	Reason    string
	Dump      sharedump.Shared
	Canonical []byte
}

// Assess classifies the bytes of one posted file.
func Assess(file []byte) Assessment {
	panic("not implemented")
}
