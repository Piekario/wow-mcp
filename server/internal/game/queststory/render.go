// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package queststory

import "wowmcp/internal/snapshot"

func Render(story Story) map[string]any {
	entries := make([]map[string]any, len(story.Entries))
	for i, e := range story.Entries {
		entries[i] = renderEntry(e)
	}
	out := map[string]any{
		"questieCharacter": story.AddonKey,
		"completedQuests":  story.CompletedCount,
		"entries":          entries,
		"matching":         story.Matching,
	}
	if story.Matching > len(story.Entries) {
		out["truncatedNote"] = "Only the newest entries are shown; narrow with since or level, or raise limit."
	}
	if story.Unnamed > 0 {
		out["unnamedNote"] = "Entries without a name are quests the dump has no name for: the player can type /mcp quest <id> in game and wow_quest_lookup then knows it. Do not name them from memory."
	}
	return out
}

func renderEntry(e Entry) map[string]any {
	m := map[string]any{"what": string(e.Kind), "level": e.Level, "at": snapshot.FormatTime(e.At)}
	if e.Kind == LevelUp {
		return m
	}
	m["questID"] = e.QuestID
	if e.Name != "" {
		m["quest"] = e.Name
	}
	return m
}

// RenderUnknown is the answer when Questie's file has no entry for the character.
func RenderUnknown(addonKeys []string) map[string]any {
	return map[string]any{
		"found":             false,
		"questieCharacters": addonKeys,
		"note":              "Questie has no journey that can be tied to this character. With several characters of one name the dump must carry the character's surname: update the WowMcp addon and type /mcp reload on that character.",
	}
}
