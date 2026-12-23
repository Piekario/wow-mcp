// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package questroute_test

import (
	"slices"
	"testing"

	"wowmcp/internal/game/questroute"
	"wowmcp/internal/snapshot"
)

func quest(header string) any {
	return map[string]any{"title": "synthetic", "zone": header, "level": int64(44)}
}

// A synthetic ruRU dump: the names come from the dump itself, no English table can match them.
func ruSnapshot(current string, headers ...string) snapshot.Snapshot {
	var quests []any
	for _, h := range headers {
		quests = append(quests, quest(h))
	}
	activity := func(name string, category int64) any {
		return map[string]any{"name": name, "categoryID": category}
	}
	return snapshot.Snapshot{
		"character":   map[string]any{"level": int64(44), "zone": current},
		"professions": []any{map[string]any{"name": "Кузнечное дело"}},
		"dungeons": map[string]any{"activities": []any{
			activity("Зул'Фаррак", 2), activity("Монастырь Алого ордена: собор", 2),
			activity("Логово Ониксии", 114), activity("Пустоши", 116),
		}},
		"quests": quests,
	}
}

func groups(s snapshot.Snapshot) (names []string, instances []string) {
	for _, z := range questroute.Analyse(s).Zones {
		names = append(names, z.Name)
		if z.Instance {
			instances = append(instances, z.Name)
		}
	}
	return names, instances
}

func TestProfessionHeaderIsNotAZone(t *testing.T) {
	names, _ := groups(ruSnapshot("", "Кузнечное дело", "Кузнечное дело"))
	if !slices.Equal(names, []string{"(profession quests)"}) {
		t.Errorf("groups = %v", names)
	}
}

func TestInstancesComeAfterOpenWorldZones(t *testing.T) {
	names, instances := groups(ruSnapshot("",
		"Зул'Фаррак", "Зул'Фаррак", "Монастырь Алого ордена", "Монастырь Алого ордена", "Логово Ониксии", "Пустоши"))
	want := []string{"Пустоши", "Зул'Фаррак", "Монастырь Алого ордена", "Логово Ониксии"}
	if !slices.Equal(names, want) || !slices.Equal(instances, want[1:]) {
		t.Errorf("groups = %v, instances = %v", names, instances)
	}
}

func TestHeaderWithMapIDStaysAZone(t *testing.T) {
	s := ruSnapshot("")
	s["quests"] = []any{map[string]any{"title": "synthetic", "zone": "Зул'Фаррак", "zoneMapID": int64(1), "level": int64(44)}}
	if _, instances := groups(s); instances != nil {
		t.Errorf("instances = %v", instances)
	}
}

func TestCurrentInstanceIsStillFirst(t *testing.T) {
	names, _ := groups(ruSnapshot("Зул'Фаррак", "Зул'Фаррак", "Пустоши"))
	if !slices.Equal(names, []string{"Зул'Фаррак", "Пустоши"}) {
		t.Errorf("groups = %v", names)
	}
}
