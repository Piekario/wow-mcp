// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func addonFilesFixture(t *testing.T) (AddonFiles, string) {
	t.Helper()
	account := filepath.Join(t.TempDir(), "WTF", "Account", "ACC")
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dump := filepath.Join(account, "SavedVariables", SavedVariablesFile)
	write(dump, "WowMcpDB = {}\n")
	write(filepath.Join(account, "SavedVariables", "Questie.lua"), "QuestieConfig = {\n[\"char\"] = {},\n}\n")
	write(filepath.Join(account, "SavedVariables", "Questie.lua.bak"), "QuestieConfig = nil\n")
	write(filepath.Join(account, "SavedVariables", "Broken.lua"), "Broken = {")
	write(filepath.Join(account, "93", "Ana-Tv", "SavedVariables", "RXPGuides.lua"), "RXPCData = {\n[\"guide\"] = 1,\n}\n")
	return AddonFiles{Store: &Store{File: dump, Sleep: func(time.Duration) {}}}, account
}

func TestAddonFilesAccount(t *testing.T) {
	files, _ := addonFilesFixture(t)

	got, err := files.Account("Questie.lua")
	if err != nil || !got.Found || got.Modified.IsZero() {
		t.Fatalf("found file: %+v %v", got, err)
	}
	if _, ok := got.Globals["QuestieConfig"].(map[string]any); !ok {
		t.Errorf("globals: %+v", got.Globals)
	}
	if got, err := files.Account("TomTom.lua"); err != nil || got.Found {
		t.Errorf("a missing file is a state, not an error: %+v %v", got, err)
	}
	if _, err := files.Account("Broken.lua"); err == nil {
		t.Error("no error for a file that does not parse")
	}
}

func TestAddonFilesRefusesOtherNames(t *testing.T) {
	files, _ := addonFilesFixture(t)
	for _, name := range []string{"", "Questie.lua.bak", "../Questie.lua", `93\Ana-Tv\x.lua`, "sub/Questie.lua", "Questie"} {
		if got, err := files.Account(name); err == nil {
			t.Errorf("%q was read: %+v", name, got)
		}
	}
}

func TestAddonFilesCharacter(t *testing.T) {
	files, _ := addonFilesFixture(t)

	got, err := files.Character([]string{"Ana-Bank", "ana-tv"}, "RXPGuides.lua")
	if err != nil || !got.Found || got.Globals["RXPCData"] == nil {
		t.Fatalf("character file: %+v %v", got, err)
	}
	for _, names := range [][]string{{"Nobody"}, nil, {"SavedVariables"}} {
		if got, err := files.Character(names, "RXPGuides.lua"); err != nil || got.Found {
			t.Errorf("%v: %+v %v", names, got, err)
		}
	}
	if got, err := files.Character([]string{"Ana-Tv"}, "Questie.lua"); err != nil || got.Found {
		t.Errorf("a file the character does not have: %+v %v", got, err)
	}
}

func TestAddonFilesNeverWrite(t *testing.T) {
	files, account := addonFilesFixture(t)
	before := snapshotTree(t, account)
	_, _ = files.Account("Questie.lua")
	_, _ = files.Account("TomTom.lua")
	_, _ = files.Character([]string{"Ana-Tv"}, "RXPGuides.lua")
	if after := snapshotTree(t, account); after != before {
		t.Errorf("the account directory changed:\n%s\n%s", before, after)
	}
}

func snapshotTree(t *testing.T, root string) string {
	t.Helper()
	var out string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		out += path + "|" + info.ModTime().String() + "|" + info.Mode().String() + "\n"
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
