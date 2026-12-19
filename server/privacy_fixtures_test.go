package main

import (
	"os"
	"path/filepath"
	"strings"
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

func TestGeneratedFixturesExcludeRecordedIdentity(t *testing.T) {
	identity := fixtures.RealCharacter
	name, _, _ := strings.Cut(identity, "-")
	roots := []string{"testdata/golden", "testdata/ingame"}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			text := string(data)
			if strings.Contains(text, identity) || strings.Contains(text, `"`+name+`"`) {
				t.Errorf("recorded identity remains in generated fixture: %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
