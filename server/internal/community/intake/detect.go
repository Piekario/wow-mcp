// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package intake

import (
	"regexp"

	"wowmcp/internal/sharedump"
)

// savedVariablesAssignment finds the addon's saved variable anywhere in the file, so a SavedVariables file that was
// cut short (and no longer parses) is still recognized. ClaudeBridgeDB is the variable's name before the rename.
var savedVariablesAssignment = regexp.MustCompile(`(?m)^[\x{FEFF} \t]*(WowMcpDB|ClaudeBridgeDB)[ \t]*=[ \t\r\n]*\{`)

// formatClaim finds the shared format marker in the bytes even when the file is not valid JSON any more.
var formatClaim = regexp.MustCompile(`"format"\s*:\s*"` + regexp.QuoteMeta(sharedump.Format) + `"`)

// typicalSections are sections nearly every dump has; two of them make a JSON object look like a dump.
var typicalSections = []string{
	"equipment", "bags", "bank", "talents", "spells", "professions", "quests", "reputation",
	"completedQuests", "actionBars", "currencies", "dumpedAt", "addonVersion",
}

func isSavedVariables(file []byte) bool { return savedVariablesAssignment.Match(file) }

func claimsSharedFormat(file []byte, root map[string]any) bool {
	if format, _ := root["format"].(string); format == sharedump.Format {
		return true
	}
	return formatClaim.Match(file)
}

// looksLikeDump says whether a JSON object holds a dump: directly, under "snapshot" (a history entry, or a shared
// file whose marker was removed), or as a whole saved variable with its characters.
func looksLikeDump(root map[string]any) bool {
	if dumpShaped(root) {
		return true
	}
	for _, key := range []string{"snapshot", "WowMcpDB", "ClaudeBridgeDB"} {
		if child, ok := root[key].(map[string]any); ok && (dumpShaped(child) || holdsCharacters(child)) {
			return true
		}
	}
	return holdsCharacters(root)
}

func holdsCharacters(m map[string]any) bool {
	characters, _ := m["characters"].(map[string]any)
	for _, value := range characters {
		if dump, ok := value.(map[string]any); ok && dumpShaped(dump) {
			return true
		}
	}
	return false
}

func dumpShaped(m map[string]any) bool {
	if _, ok := m["character"].(map[string]any); ok {
		return true
	}
	found := 0
	for _, section := range typicalSections {
		if _, ok := m[section]; ok {
			found++
		}
	}
	return found >= 2
}
