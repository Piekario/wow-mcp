// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package intake

import (
	"encoding/json"
	"regexp"
	"sync"

	"wowmcp/internal/sharedump"
	"wowmcp/internal/snapshot"
)

// envelope is what a file written by sharedump.Encode carries besides the report, which is rebuilt anyway.
type envelope struct {
	snapshot      snapshot.Snapshot
	serverVersion string
}

// The posted file stays visible in the channel, so even the parts Assess does not keep must not be able to carry
// text that sharedump.Encode would never write: only the fields Encode writes, with values of the kind it writes.
var (
	envelopeFields = map[string]bool{
		"format": true, "formatVersion": true, "serverVersion": true, "about": true, "source": true,
		"character": true, "report": true, "snapshot": true,
	}
	identityFields = map[string]bool{
		"level": true, "class": true, "race": true, "faction": true, "locale": true,
		"clientVersion": true, "clientBuild": true, "addonVersion": true,
	}
	reportCounts = map[string]bool{
		"textsRemoved": true, "fieldsDropped": true, "namesFoundInText": true, "tooltipTagsRemoved": true,
	}
	aliasCounts = map[string]bool{
		"players": true, "guilds": true, "mailSendersAndAuctionOwners": true, "pets": true, "macrosAndEquipmentSets": true,
	}
)

const maxIdentityText = 64

var (
	plainVersion = regexp.MustCompile(`^[0-9A-Za-z.+_-]{1,32}$`)
	sectionName  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
	// addonSource is the "source" of a dump the addon built inside the game (/mcp share): "addon <version>".
	addonSource = regexp.MustCompile(`^addon [0-9A-Za-z.+_-]{1,32}$`)
)

// encodedAbout is the "about" text sharedump.Encode writes; a file with any other text there was edited.
var encodedAbout = sync.OnceValue(func() string {
	data, err := sharedump.Encode(sharedump.Shared{}, "")
	if err != nil {
		return ""
	}
	var written struct {
		About string `json:"about"`
	}
	if json.Unmarshal(data, &written) != nil {
		return ""
	}
	return written.About
})

// readEnvelope checks the envelope of a file that claims the shared format. On failure it returns the reason for
// the poster; the verdict is then Tampered.
func readEnvelope(root map[string]any) (envelope, string) {
	for key := range root {
		if !envelopeFields[key] {
			return envelope{}, reasonExtraFields
		}
	}
	if format, _ := root["format"].(string); format != sharedump.Format {
		return envelope{}, reasonUnreadable
	}
	if version, ok := root["formatVersion"].(int64); !ok || version != sharedump.FormatVersion {
		return envelope{}, reasonVersion
	}
	if !aboutOK(root) {
		return envelope{}, reasonExtraFields
	}
	if !identityBlockOK(root["character"]) || !reportOK(root["report"]) {
		return envelope{}, reasonExtraFields
	}
	snap, ok := root["snapshot"].(map[string]any)
	if !ok || len(snap) == 0 {
		return envelope{}, reasonUnreadable
	}
	return envelope{snapshot: snap, serverVersion: serverVersion(root["serverVersion"])}, ""
}

// aboutOK accepts the two envelopes there are: the server's, with its "about" text and no source, and the addon's,
// which names itself in "source" and has no "about".
func aboutOK(root map[string]any) bool {
	about, hasAbout := root["about"]
	source, hasSource := root["source"]
	if hasSource {
		text, _ := source.(string)
		return !hasAbout && addonSource.MatchString(text)
	}
	text, _ := about.(string)
	return text != "" && text == encodedAbout()
}

func serverVersion(value any) string {
	if text, ok := value.(string); ok && plainVersion.MatchString(text) {
		return text
	}
	return "unknown"
}

// identityBlockOK accepts edited values (the identity is read from the snapshot), but no field Encode never writes.
func identityBlockOK(value any) bool {
	block, ok := value.(map[string]any)
	if !ok {
		return false
	}
	for key, item := range block {
		if !identityFields[key] {
			return false
		}
		switch v := item.(type) {
		case int64, float64:
		case string:
			if len(v) > maxIdentityText {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func reportOK(value any) bool {
	report, ok := value.(map[string]any)
	if !ok {
		return false
	}
	for key, item := range report {
		var valid bool
		switch {
		case reportCounts[key]:
			valid = isCount(item)
		case key == "replacedWithAliases":
			valid = aliasCountsOK(item)
		case key == "sections":
			valid = namesOK(item, sharedump.KnownSection)
		case key == "sectionsLeftOut":
			valid = namesOK(item, sectionName.MatchString)
		}
		if !valid {
			return false
		}
	}
	return true
}

func aliasCountsOK(value any) bool {
	counts, ok := value.(map[string]any)
	if !ok {
		return false
	}
	for key, item := range counts {
		if !aliasCounts[key] || !isCount(item) {
			return false
		}
	}
	return true
}

func isCount(value any) bool {
	n, ok := value.(int64)
	return ok && n >= 0
}

func namesOK(value any, valid func(string) bool) bool {
	list, ok := value.([]any)
	if !ok {
		return false
	}
	for _, item := range list {
		if name, ok := item.(string); !ok || !valid(name) {
			return false
		}
	}
	return true
}
