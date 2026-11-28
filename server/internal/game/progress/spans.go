// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package progress

import "math"

// Span is a stretch of time: After < t <= Until.
type Span struct{ After, Until int64 }

func (s Span) Contains(t int64) bool { return t > s.After && t <= s.Until }

// SpansOf returns the stretches of a history that belong to the owned dumps when several characters wrote it. A dump
// owns the time since the dump before it, because what happened in between was saved with it; the oldest dump also
// owns everything earlier and the newest everything later. times are sorted, oldest first.
func SpansOf(times []int64, owned func(at int64) bool) []Span {
	var spans []Span
	after := int64(math.MinInt64)
	for i, at := range times {
		until := at
		if i == len(times)-1 {
			until = math.MaxInt64
		}
		if owned(at) {
			if n := len(spans); n > 0 && spans[n-1].Until == after {
				spans[n-1].Until = until
			} else {
				spans = append(spans, Span{After: after, Until: until})
			}
		}
		after = until
	}
	return spans
}
