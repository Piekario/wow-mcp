// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package sharedump

import (
	"fmt"
	"sort"
	"strings"

	"wowmcp/internal/snapshot"
)

// luaRules renders the privacy rules as the addon's ShareRules.lua, so the copy made inside the game is
// anonymized by the same tables as the one the server writes.
func luaRules() []byte {
	var b strings.Builder
	b.WriteString("-- SPDX-License-Identifier: GPL-3.0-or-later\n")
	b.WriteString("-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.\n\n")
	b.WriteString("-- The privacy rules of a shared dump. Generated from server/internal/sharedump, do not edit:\n")
	b.WriteString("-- cd server && go test ./internal/sharedump -run EndpointFiles -update\n\n")
	b.WriteString("local _, ns = ...\n\nns.ShareRules = {\n")
	for _, field := range [][2]string{
		{"format", Format}, {"removedText", removedText}, {"selfAlias", selfAlias}, {"realmAlias", realmAlias},
		{"guidAlias", guidAlias}, {"removedTag", removedTag},
	} {
		fmt.Fprintf(&b, "    %s = %q,\n", field[0], field[1])
	}
	fmt.Fprintf(&b, "    formatVersion = %d,\n", FormatVersion)
	luaList(&b, "aliasPrefixes", aliasPrefixes)
	luaList(&b, "leftOutInGame", leftOutInGame)
	luaSet(&b, "knownSections", keysOf(knownSections))
	luaSet(&b, "metaFields", snapshot.MetaFieldNames())
	luaSet(&b, "playerKeyed", keysOf(playerKeyed))
	luaSet(&b, "aliasWords", keysOf(aliasWords))
	luaSet(&b, "harmlessTags", keysOf(harmlessTags))
	luaKeyRules(&b)
	luaPathRules(&b)
	b.WriteString("}\n")
	return []byte(b.String())
}

func keysOf(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func luaList(b *strings.Builder, name string, items []string) {
	fmt.Fprintf(b, "    %s = {\n", name)
	for _, item := range items {
		fmt.Fprintf(b, "        %q,\n", item)
	}
	b.WriteString("    },\n")
}

func luaSet(b *strings.Builder, name string, keys []string) {
	fmt.Fprintf(b, "    %s = {\n", name)
	for _, key := range keys {
		fmt.Fprintf(b, "        [%q] = true,\n", key)
	}
	b.WriteString("    },\n")
}

func luaKeyRules(b *strings.Builder) {
	keys := make([]string, 0, len(keyRules))
	for key := range keyRules {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	b.WriteString("    keyRules = {\n")
	for _, key := range keys {
		fmt.Fprintf(b, "        [%q] = { treat = %q },\n", key, treatmentNames[keyRules[key]])
	}
	b.WriteString("    },\n")
}

func luaPathRules(b *strings.Builder) {
	b.WriteString("    pathRules = {\n")
	for _, r := range pathRules {
		fmt.Fprintf(b, "        { path = %q, treat = %q", r.path, treatmentNames[r.treat])
		if r.unless != "" {
			fmt.Fprintf(b, ", unless = %q", r.unless)
		}
		if r.needsSibling {
			b.WriteString(", needsSibling = true")
		}
		if r.alias != "" {
			fmt.Fprintf(b, ", alias = %q", r.alias)
		}
		b.WriteString(" },\n")
	}
	b.WriteString("    },\n")
}
