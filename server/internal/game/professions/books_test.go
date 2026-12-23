// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package professions_test

import (
	"slices"
	"testing"

	"wowmcp/internal/game/professions"
	"wowmcp/internal/snapshot"
)

func window(recipes ...string) map[string]any {
	var list []any
	for _, name := range recipes {
		list = append(list, map[string]any{"name": name})
	}
	return map[string]any{"recipes": list}
}

func bookNames(recipes map[string]any) []string {
	var names []string
	for _, b := range professions.AnalyseRecipes(snapshot.Snapshot{"recipes": recipes}, professions.RecipeQuery{}, snapshot.Freshness{}).Books {
		names = append(names, b.Name)
	}
	return names
}

func TestUnnamedCopyOfANamedBookIsDropped(t *testing.T) {
	got := bookNames(map[string]any{"Кожевничество": window("a", "b"), "Unnamed profession": window("b", "a")})
	if !slices.Equal(got, []string{"Кожевничество"}) {
		t.Errorf("books = %v", got)
	}
}

func TestUnnamedBookWithOtherRecipesStays(t *testing.T) {
	got := bookNames(map[string]any{"Кожевничество": window("a"), "Unnamed profession": window("c")})
	if len(got) != 2 {
		t.Errorf("books = %v", got)
	}
}
