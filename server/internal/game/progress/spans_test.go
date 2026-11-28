// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package progress

import (
	"math"
	"reflect"
	"testing"
)

func TestSpansOf(t *testing.T) {
	times := []int64{10, 20, 30, 40, 50}
	owned := func(mine ...int64) func(int64) bool {
		return func(at int64) bool {
			for _, m := range mine {
				if m == at {
					return true
				}
			}
			return false
		}
	}
	lo, hi := int64(math.MinInt64), int64(math.MaxInt64)
	for name, c := range map[string]struct {
		mine []int64
		want []Span
	}{
		"all":            {times, []Span{{lo, hi}}},
		"none":           {nil, nil},
		"oldest two":     {[]int64{10, 20}, []Span{{lo, 20}}},
		"newest":         {[]int64{50}, []Span{{40, hi}}},
		"interleaved":    {[]int64{10, 30, 40}, []Span{{lo, 10}, {20, 40}}},
		"middle and end": {[]int64{20, 50}, []Span{{10, 20}, {40, hi}}},
	} {
		if got := SpansOf(times, owned(c.mine...)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	if s := (Span{10, 20}); s.Contains(10) || !s.Contains(11) || !s.Contains(20) || s.Contains(21) {
		t.Error("a span is open at After and closed at Until")
	}
}
