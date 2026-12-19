// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package sharedump

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"wowmcp/internal/fixtures"
	"wowmcp/internal/snapshot"
)

// The addon anonymizes a dump inside the game (/mcp share) with its own Lua code. testdata/ingame holds what that
// code made of each test dump (written by addon/tests/run_addon.py, kept current by scripts/check-addon-fixtures.sh);
// the server's anonymizer must make the same of the same dump, so the two cannot drift apart.
func TestInGameCopyMatchesTheServer(t *testing.T) {
	for file, load := range map[string]func(*testing.T) snapshot.Snapshot{
		"WowMcp.json": fixtures.Modern, "WowMcp_legacy.json": fixtures.Legacy,
		"WowMcp_forever.json": fixtures.Forever, "WowMcp_dede.json": fixtures.Dede,
	} {
		t.Run(file, func(t *testing.T) {
			inGame := readInGame(t, file)
			shared, err := Anonymize("SampleHero", withoutInGameLeftOut(load(t)))
			if err != nil {
				t.Fatal(err)
			}
			server := throughJSON(t, map[string]any{"character": shared.Identity.render(), "snapshot": map[string]any(shared.Snapshot)})
			for _, part := range []string{"character", "snapshot"} {
				for _, d := range differences(part, server[part], inGame[part], nil) {
					t.Error(d)
				}
			}
			if !reflect.DeepEqual(inGame["report"].(map[string]any)["sections"], throughJSON(t, map[string]any{"s": shared.Report.Sections})["s"]) {
				t.Errorf("sections: the game lists %v, the server %v", inGame["report"], shared.Report.Sections)
			}
		})
	}
}

func readInGame(t *testing.T, file string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(fixtures.Testdata(filepath.Join("ingame", file)))
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func throughJSON(t *testing.T, value map[string]any) map[string]any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func withoutInGameLeftOut(snap snapshot.Snapshot) snapshot.Snapshot {
	for _, path := range leftOutInGame {
		node, parts := map[string]any(snap), strings.Split(path, ".")
		for _, part := range parts[:len(parts)-1] {
			node, _ = node[part].(map[string]any)
		}
		delete(node, parts[len(parts)-1])
	}
	return snap
}

// differences lists where two decoded JSON values differ, at most ten. A table emptied by the rules is a list in
// the game and may be a map on the server; both mean "nothing".
func differences(path string, server, inGame any, found []string) []string {
	if len(found) >= 10 || reflect.DeepEqual(server, inGame) || (isEmpty(server) && isEmpty(inGame)) {
		return found
	}
	a, aMap := server.(map[string]any)
	b, bMap := inGame.(map[string]any)
	if aMap && bMap {
		for key := range a {
			if _, present := b[key]; !present {
				found = append(found, path+"."+key+": only on the server")
			}
		}
		for key, value := range b {
			if _, present := a[key]; !present {
				found = append(found, path+"."+key+": only in the game")
				continue
			}
			found = differences(path+"."+key, a[key], value, found)
		}
		return found
	}
	c, cList := server.([]any)
	d, dList := inGame.([]any)
	if cList && dList && len(c) == len(d) {
		for i := range c {
			found = differences(path+"[]", c[i], d[i], found)
		}
		return found
	}
	return append(found, path+": the server has "+short(server)+", the game "+short(inGame))
}

func isEmpty(value any) bool {
	switch v := value.(type) {
	case map[string]any:
		return len(v) == 0
	case []any:
		return len(v) == 0
	}
	return false
}

func short(value any) string {
	data, _ := json.Marshal(value)
	if len(data) > 120 {
		return string(data[:120]) + "..."
	}
	return string(data)
}

// The same for text scrubbing on its own: the test dumps hold few names inside running text, so scrub_cases.json
// lists texts with the names, realms and punctuation that matter and what the addon's scrubber made of them.
func TestInGameScrubberMatchesTheServer(t *testing.T) {
	data, err := os.ReadFile(fixtures.Testdata(filepath.Join("ingame", "scrub_cases.json")))
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Secrets         map[string]string
		Realms          []string
		Texts, Tooltips []struct{ Text, Clean string }
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	scrub := newScrubber(cases.Secrets, cases.Realms)
	for _, c := range cases.Texts {
		if have, _ := scrub.clean(c.Text); have != c.Clean {
			t.Errorf("%q\n the server: %q\n the game:   %q", c.Text, have, c.Clean)
		}
	}
	for _, c := range cases.Tooltips {
		if have, _ := cleanTooltip(c.Text); have != c.Clean {
			t.Errorf("tooltip %q\n the server: %q\n the game:   %q", c.Text, have, c.Clean)
		}
	}
}
