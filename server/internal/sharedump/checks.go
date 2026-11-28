// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package sharedump

import (
	"sort"

	"wowmcp/internal/snapshot"
)

// CheckRules is the part of the privacy rules a receiver needs to check a shared dump again before it publishes it:
// the upload endpoint (worker/src/rules.json) is generated from it, so both sides apply the same rules.
type CheckRules struct {
	Format        string            `json:"format"`
	FormatVersion int               `json:"formatVersion"`
	RemovedText   string            `json:"removedText"`
	AliasPattern  string            `json:"aliasPattern"`
	KnownSections []string          `json:"knownSections"`
	MetaFields    []string          `json:"metaFields"`
	PathRules     []CheckPathRule   `json:"pathRules"`
	KeyRules      map[string]string `json:"keyRules"`
	PlayerKeyed   []string          `json:"playerKeyed"`
}

// CheckPathRule is one path rule with its treatment named in words.
type CheckPathRule struct {
	Path         string `json:"path"`
	Treat        string `json:"treat"`
	Unless       string `json:"unless,omitempty"`
	NeedsSibling bool   `json:"needsSibling,omitempty"`
}

var treatmentNames = map[treatment]string{
	playerName: "playerName", guildName: "guildName", correspondent: "correspondent", petName: "petName",
	label: "label", freeText: "freeText", drop: "drop",
}

// Rules returns the rules for a receiver.
func Rules() CheckRules {
	r := CheckRules{
		Format: Format, FormatVersion: FormatVersion, RemovedText: removedText, AliasPattern: aliasForm.String(),
		MetaFields: snapshot.MetaFieldNames(), KeyRules: map[string]string{},
	}
	for name := range knownSections {
		r.KnownSections = append(r.KnownSections, name)
	}
	sort.Strings(r.KnownSections)
	for _, p := range pathRules {
		r.PathRules = append(r.PathRules, CheckPathRule{Path: p.path, Treat: treatmentNames[p.treat], Unless: p.unless, NeedsSibling: p.needsSibling})
	}
	for key, treat := range keyRules {
		r.KeyRules[key] = treatmentNames[treat]
	}
	for path := range playerKeyed {
		r.PlayerKeyed = append(r.PlayerKeyed, path)
	}
	sort.Strings(r.PlayerKeyed)
	return r
}
