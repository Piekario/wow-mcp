// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package queststory

import (
	"sort"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/snapshot"
)

const (
	// File and Global are where Questie keeps the journey: an account file with one table for all characters.
	File   = "Questie.lua"
	Global = "QuestieConfig"
)

var kinds = map[string]Kind{"Accept": Accepted, "Complete": Completed, "Abandon": Abandoned}

// Read finds the character in QuestieConfig. The journey is not found when Questie has no entry for the
// character; AddonKeys then lists the names it does have.
func Read(config map[string]any, who charkey.Identity, s snapshot.Snapshot) (j Journey, addonKeys []string, found bool) {
	chars := snapshot.AsMap(config["char"])
	for key := range chars {
		addonKeys = append(addonKeys, key)
	}
	sort.Strings(addonKeys)
	key, found := who.Find(addonKeys)
	if !found {
		return Journey{}, addonKeys, false
	}
	entry := snapshot.AsMap(chars[key])
	j = Journey{AddonKey: key, Entries: readEntries(entry["journey"], questNames(s))}
	for _, done := range snapshot.AsMap(entry["complete"]) {
		if done == true {
			j.CompletedCount++
		}
	}
	return j, addonKeys, true
}

func readEntries(raw any, names map[int64]string) []Entry {
	var out []Entry
	for _, item := range snapshot.AsList(raw) {
		if e, ok := readEntry(snapshot.AsMap(item), names); ok {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At < out[j].At })
	return out
}

func readEntry(row map[string]any, names map[int64]string) (Entry, bool) {
	e := Entry{}
	e.At, _ = snapshot.AsInt(row["Timestamp"])
	switch row["Event"] {
	case "Level":
		e.Kind = LevelUp
		e.Level, _ = snapshot.AsInt(row["NewLevel"])
		return e, e.Level > 0
	case "Quest":
		subType, _ := row["SubType"].(string)
		e.Kind = kinds[subType]
		e.QuestID, _ = snapshot.AsInt(row["Quest"])
		e.Level, _ = snapshot.AsInt(row["Level"])
		e.Name = names[e.QuestID]
		return e, e.Kind != "" && e.QuestID > 0
	}
	return Entry{}, false
}

// questNames collects the quest names the dump knows: the log, the quest database sections and the event log.
func questNames(s snapshot.Snapshot) map[int64]string {
	names := map[int64]string{}
	add := func(list any, idField, nameField string) {
		for _, raw := range snapshot.AsList(list) {
			m := snapshot.AsMap(raw)
			id, _ := snapshot.AsInt(m[idField])
			if name, _ := m[nameField].(string); id > 0 && name != "" {
				names[id] = name
			}
		}
	}
	add(s["quests"], "id", "title")
	add(s.Map("questDb")["quests"], "id", "name")
	add(s.Map("eventLog")["entries"], "questID", "title")
	for _, zone := range snapshot.AsList(s.Map("zoneQuests")["zones"]) {
		add(snapshot.AsMap(zone)["quests"], "id", "name")
	}
	for _, lookup := range s.List("questLookups") {
		add(snapshot.AsMap(lookup)["quests"], "id", "name")
	}
	return names
}
