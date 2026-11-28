// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package card

// Sample is what one shared dump covers.
type Sample struct {
	Class, Locale, ClientBuild string
	Level                      int64
}

// ClassCoverage counts the dumps of one class; Dumps is 0 for a class nobody has shared yet.
type ClassCoverage struct {
	Class    string
	Dumps    int
	MaxLevel int64
}

// Coverage lists every playable class (covered or not), and the languages and client builds seen, sorted.
type Coverage struct {
	Classes []ClassCoverage
	Locales []string
	Builds  []string
	Total   int
}

// Missing returns the classes without a dump.
func (c Coverage) Missing() []string {
	panic("not implemented")
}

// Cover summarizes the samples. Class tokens are compared case-insensitively.
func Cover(samples []Sample) Coverage {
	panic("not implemented")
}
