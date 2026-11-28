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
func Assess(file []byte) (result Assessment) {
	defer func() {
		// A crash inside the anonymizer must not take the bot down, and it must never end in Accepted.
		if recover() != nil {
			result = Assessment{Verdict: Tampered, Reason: reasonUnreadable}
		}
	}()
	return assess(file)
}

func assess(file []byte) Assessment {
	if len(file) > MaxFileBytes {
		return verdict(TooLarge, reasonTooLarge)
	}
	if isSavedVariables(file) {
		return verdict(RawDump, reasonSavedVariables)
	}
	decoded, err := decodeJSON(file)
	root, isObject := decoded.(map[string]any)
	if claimsSharedFormat(file, root) {
		if err != nil || !isObject {
			return verdict(Tampered, reasonUnreadable)
		}
		return assessShared(root)
	}
	if err == nil && isObject && looksLikeDump(root) {
		return verdict(RawDump, reasonRawJSON)
	}
	return verdict(NotADump, reasonNotADump)
}

func assessShared(root map[string]any) Assessment {
	env, reason := readEnvelope(root)
	if reason != "" {
		return verdict(Tampered, reason)
	}
	shared, reason := reanonymize(env.snapshot)
	if reason != "" {
		return verdict(Tampered, reason)
	}
	canonical, err := sharedump.Encode(shared, env.serverVersion)
	if err != nil {
		return verdict(Tampered, reasonUnreadable)
	}
	return Assessment{Verdict: Accepted, Reason: reasonAccepted, Dump: shared, Canonical: canonical}
}

func verdict(v Verdict, reason string) Assessment { return Assessment{Verdict: v, Reason: reason} }
