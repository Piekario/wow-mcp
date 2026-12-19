// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"wowmcp/internal/fixtures"
	"wowmcp/internal/savedvars"
)

func TestHistoricalGoldenSourceIsSynthetic(t *testing.T) {
	vars, err := savedvars.Parse(fixtures.SyntheticHistoricalLua(t))
	if err != nil {
		t.Fatal(err)
	}
	db := vars["WowMcpDB"].(map[string]any)
	if db["last"] != "SampleHero" {
		t.Fatal("historical diagnostic source must use the invented identity")
	}
	chars := db["characters"].(map[string]any)
	dump := chars["SampleHero"].(map[string]any)
	if dump["addonVersion"] != "0.7.0" {
		t.Fatal("historical diagnostic source must exercise old-addon warnings")
	}
}

// Regeneration is checked against standalone synthetic constructors, not a
// denylist of private values that would itself publish those values.
func TestHistoricalAndSharedFixturesHaveSyntheticSources(t *testing.T) {
	py, err := exec.LookPath("python3")
	if err != nil {
		py, err = exec.LookPath("python")
	}
	if err != nil {
		t.Fatal("Python 3 is required to verify synthetic fixture provenance")
	}
	for _, script := range []string{"build_historical_fixtures.py", "build_shared_fixtures.py", "check_scrub_fixture.py"} {
		cmd := exec.Command(py, filepath.Join("..", "addon", "tests", script), "--check")
		if err := cmd.Run(); err != nil {
			t.Errorf("synthetic fixture regeneration check failed for %s: %v", script, err)
		}
	}
	entries, err := os.ReadDir("testdata/real")
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Error("recorded fixture directory must not contain files")
	}
}
