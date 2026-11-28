// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package intake

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"wowmcp/internal/fixtures"
	"wowmcp/internal/snapshot"
)

func readTestdata(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(fixtures.Testdata(name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// edit decodes a shared file, lets change edit it and encodes it again; numbers keep their exact text.
func edit(t testing.TB, file []byte, change func(envelope map[string]any)) []byte {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(file))
	dec.UseNumber()
	var envelope map[string]any
	if err := dec.Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	change(envelope)
	out, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func inSnapshot(change func(snap map[string]any)) func(map[string]any) {
	return func(envelope map[string]any) { change(envelope["snapshot"].(map[string]any)) }
}

func inCharacter(change func(character map[string]any)) func(map[string]any) {
	return inSnapshot(func(snap map[string]any) { change(snap["character"].(map[string]any)) })
}

func TestSharedFilesAreAccepted(t *testing.T) {
	for _, file := range fixtures.SharedFiles(t) {
		t.Run(filepath.Base(file), func(t *testing.T) {
			got := Assess(readTestdata(t, file))
			if got.Verdict != Accepted {
				t.Fatalf("verdict %v (%s), want Accepted", got.Verdict, got.Reason)
			}
			// The domain reads the dump after the Lua parser; the accepted dump must have exactly those types.
			if want := fixtures.Shared(t, file); !reflect.DeepEqual(got.Dump.Snapshot, want) {
				t.Error("the accepted snapshot differs from the one the Lua parser gives")
			}
			if at, ok := got.Dump.Snapshot.DumpedAt(); !ok || at != got.Dump.Identity.DumpedAt || at == 0 {
				t.Errorf("dumpedAt not read as a number: %v %v", at, ok)
			}
			again := Assess(got.Canonical)
			if again.Verdict != Accepted {
				t.Fatalf("canonical file: verdict %v (%s), want Accepted", again.Verdict, again.Reason)
			}
			if !bytes.Equal(again.Canonical, got.Canonical) {
				t.Error("encoding the canonical file again changes it")
			}
		})
	}
}

func TestEditedCharacterBlockDoesNotSetIdentity(t *testing.T) {
	file := readTestdata(t, fixtures.SharedFiles(t)[0])
	edited := edit(t, file, func(envelope map[string]any) {
		envelope["character"] = map[string]any{"class": "MAGE", "level": 60, "race": "Gnome"}
	})
	got := Assess(edited)
	if got.Verdict != Accepted {
		t.Fatalf("verdict %v (%s), want Accepted", got.Verdict, got.Reason)
	}
	class, race := snapshot.Snapshot(got.Dump.Snapshot).ClassAndRace()
	level, _ := got.Dump.Snapshot.LevelAndMoney()
	if id := got.Dump.Identity; id.Class != class || id.Race != race || id.Level != level || id.Class == "MAGE" {
		t.Errorf("identity %+v does not come from the snapshot (%s %s %d)", id, class, race, level)
	}
	if bytes.Contains(got.Canonical, []byte("MAGE")) {
		t.Error("the canonical file repeats the edited character block")
	}
}

func TestAssessVerdicts(t *testing.T) {
	shared := fixtures.SharedFiles(t)
	first, second := readTestdata(t, shared[0]), readTestdata(t, shared[1])
	luaFiles, err := filepath.Glob(fixtures.Testdata("*.lua"))
	if err != nil || len(luaFiles) == 0 {
		t.Fatalf("no Lua test data: %v", err)
	}
	cases := []struct {
		name string
		file []byte
		want Verdict
	}{
		{"name in character name", edit(t, first, inCharacter(func(c map[string]any) { c["name"] = "Thrall" })), Tampered},
		{"name in title", edit(t, second, inCharacter(func(c map[string]any) { c["title"] = "Thrall the Brave" })), Tampered},
		{"guild name", edit(t, second, inCharacter(func(c map[string]any) { c["guild"] = "Knights of Azeroth" })), Tampered},
		{"realm field", edit(t, first, inCharacter(func(c map[string]any) { c["realm"] = "Nightslayer" })), Tampered},
		{"player GUID in a text", edit(t, first, inCharacter(func(c map[string]any) { c["zone"] = "Player-4395-0A1B2C3D" })), Tampered},
		{"guild member", edit(t, second, inSnapshot(func(s map[string]any) {
			s["guild"] = map[string]any{"members": []any{map[string]any{"name": "Jaina", "note": "officer"}}}
		})), Tampered},
		{"unknown section", edit(t, first, inSnapshot(func(s map[string]any) { s["secretNotes"] = map[string]any{"text": "x"} })), Tampered},
		{"extra envelope field", edit(t, first, func(e map[string]any) { e["postedBy"] = "Thrall" }), Tampered},
		{"name in character block", edit(t, first, func(e map[string]any) { e["character"].(map[string]any)["name"] = "Thrall" }), Tampered},
		{"name in report", edit(t, first, func(e map[string]any) { e["report"].(map[string]any)["sectionsLeftOut"] = []any{"Thrall Bob"} }), Tampered},
		{"unknown section in report", edit(t, first, func(e map[string]any) { e["report"].(map[string]any)["sections"] = []any{"Thrall"} }), Tampered},
		{"about edited", edit(t, first, func(e map[string]any) { e["about"] = "Dump of Thrall" }), Tampered},
		{"newer format version", edit(t, first, func(e map[string]any) { e["formatVersion"] = 2 }), Tampered},
		{"format version as text", edit(t, first, func(e map[string]any) { e["formatVersion"] = "1" }), Tampered},
		{"snapshot not an object", edit(t, first, func(e map[string]any) { e["snapshot"] = []any{} }), Tampered},
		{"truncated shared file", first[:len(first)/2], Tampered},
		{"trailing data", append(append([]byte{}, first...), []byte("{}")...), Tampered},
		{"format marker removed", edit(t, first, func(e map[string]any) { delete(e, "format") }), RawDump},
		{"other format marker", edit(t, first, func(e map[string]any) { e["format"] = "something-else" }), RawDump},
		{"raw JSON dump", readTestdata(t, "real/snapshot_2026-11-16_addon0110.json"), RawDump},
		{"raw JSON dump at logout", readTestdata(t, "real/logout_at_exit_2026-11-15_addon050.json"), RawDump},
		{"raw saved variable as JSON", []byte(`{"WowMcpDB":{"characters":{"Bob":{"equipment":[],"bags":[]}}}}`), RawDump},
		{"old saved variable name", []byte("ClaudeBridgeDB = {\n[\"last\"] = \"Bob\",\n}\n"), RawDump},
		{"truncated Lua", readTestdata(t, "WowMcp.lua")[:200], RawDump},
		{"Lua with BOM", append([]byte("\xEF\xBB\xBF"), readTestdata(t, "WowMcp_legacy.lua")...), RawDump},
		{"other addon's Lua", []byte("OtherAddonDB = {\n[\"x\"] = 1,\n}\n"), NotADump},
		{"PNG", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), NotADump},
		{"text", []byte("my character is level 22, how do I get to Ashenvale?"), NotADump},
		{"empty", nil, NotADump},
		{"random JSON", []byte(`{"name":"Bob","items":[1,2,3]}`), NotADump},
		{"JSON array", []byte(`[{"character":{"name":"Bob"}}]`), NotADump},
		{"invalid UTF-8", []byte("{\"a\":\"\xff\xfe\"}"), NotADump},
		{"deep nesting", []byte(strings.Repeat("[", 100000)), NotADump},
		{"deep nesting claiming the format", []byte(`{"format":"wow-mcp-shared-dump","snapshot":` + strings.Repeat(`{"a":`, 150) + "1" + strings.Repeat("}", 151)), Tampered},
		{"oversize", bytes.Repeat([]byte(" "), MaxFileBytes+1), TooLarge},
	}
	for _, path := range luaFiles {
		cases = append(cases, struct {
			name string
			file []byte
			want Verdict
		}{filepath.Base(path), readTestdata(t, filepath.Base(path)), RawDump})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Assess(c.file)
			if got.Verdict != c.want {
				t.Fatalf("verdict %v (%s), want %v", got.Verdict, got.Reason, c.want)
			}
			if got.Reason == "" || strings.Contains(got.Reason, "Thrall") {
				t.Errorf("reason %q", got.Reason)
			}
			if c.want != Accepted && (got.Canonical != nil || got.Dump.Snapshot != nil) {
				t.Error("a dump that was not accepted is returned")
			}
		})
	}
}

func TestServerVersionPassedThrough(t *testing.T) {
	file := readTestdata(t, fixtures.SharedFiles(t)[0])
	for version, want := range map[string]string{"0.21.3": `"serverVersion": "0.21.3"`, "<b>Thrall</b> was here": `"serverVersion": "unknown"`} {
		got := Assess(edit(t, file, func(e map[string]any) { e["serverVersion"] = version }))
		if got.Verdict != Accepted || !bytes.Contains(got.Canonical, []byte(want)) {
			t.Errorf("%q: verdict %v, canonical without %s", version, got.Verdict, want)
		}
	}
}

func TestUnsafe(t *testing.T) {
	for v, want := range map[Verdict]bool{NotADump: false, Accepted: false, RawDump: true, Tampered: true, TooLarge: false} {
		if v.Unsafe() != want {
			t.Errorf("%v.Unsafe() = %v", v, !want)
		}
	}
}

// A dump the addon built inside the game (/mcp share) has its own envelope: "source" instead of "about".
func TestDumpsMadeInTheGameAreAccepted(t *testing.T) {
	for _, name := range []string{"WowMcp.json", "WowMcp_legacy.json", "WowMcp_forever.json", "WowMcp_dede.json"} {
		file := readTestdata(t, filepath.Join("ingame", name))
		if a := Assess(file); a.Verdict != Accepted {
			t.Errorf("%s: verdict %v (%s)", name, a.Verdict, a.Reason)
		}
		for what, change := range map[string]func(map[string]any){
			"another source":   func(e map[string]any) { e["source"] = "call me at home" },
			"source and about": func(e map[string]any) { e["about"] = encodedAbout() },
			"a name put back": func(e map[string]any) {
				e["snapshot"].(map[string]any)["character"].(map[string]any)["name"] = "Realname"
			},
		} {
			if a := Assess(edit(t, file, change)); a.Verdict != Tampered {
				t.Errorf("%s with %s: verdict %v, want Tampered", name, what, a.Verdict)
			}
		}
	}
}
