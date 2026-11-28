// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package sharedump

import (
	"strings"
	"time"
)

// ResendAfter is how long automatic sharing waits before it sends a character's dump again when nothing new appeared.
const ResendAfter = 7 * 24 * time.Hour

// Sent is what automatic sharing remembers about the last dump it sent for one character.
type Sent struct {
	Fingerprint string `json:"fingerprint"`
	At          int64  `json:"at"`
	File        string `json:"file"`
	Issue       string `json:"issue"`
}

// Fingerprint names what a shared dump adds to the project's test data: class, client, language, addon and the
// sections it covers. A change in any of them makes the dump worth sending again at once.
func Fingerprint(s Shared) string {
	id := s.Identity
	return strings.Join([]string{id.Class, id.ClientBuild, id.ClientVersion, id.Locale, id.AddonVersion, strings.Join(s.Report.Sections, ",")}, "|")
}

// Due says whether automatic sharing should send this dump: never sent, something new, or ResendAfter passed.
func Due(last Sent, known bool, s Shared, now time.Time) bool {
	return !known || last.Fingerprint != Fingerprint(s) || now.Sub(time.Unix(last.At, 0)) >= ResendAfter
}
