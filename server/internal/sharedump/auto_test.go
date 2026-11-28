// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package sharedump

import (
	"testing"
	"time"
)

func TestDueOnlyForSomethingNewOrAfterAWeek(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	s := Shared{Identity: Identity{Class: "WARLOCK", ClientBuild: "71037", Locale: "enUS", AddonVersion: "0.22.0"}, Report: Report{Sections: []string{"bags", "character"}}}
	sent := Sent{Fingerprint: Fingerprint(s), At: now.Add(-time.Hour).Unix()}

	newer := s
	newer.Identity.AddonVersion = "0.23.0"
	moreSections := s
	moreSections.Report.Sections = []string{"bags", "character", "mail"}
	for name, c := range map[string]struct {
		last  Sent
		known bool
		dump  Shared
		want  bool
	}{
		"never sent":         {Sent{}, false, s, true},
		"same, an hour ago":  {sent, true, s, false},
		"same, a week ago":   {Sent{Fingerprint: sent.Fingerprint, At: now.Add(-ResendAfter).Unix()}, true, s, true},
		"new addon version":  {sent, true, newer, true},
		"a section appeared": {sent, true, moreSections, true},
	} {
		if got := Due(c.last, c.known, c.dump, now); got != c.want {
			t.Errorf("%s: Due = %v, want %v", name, got, c.want)
		}
	}
}
