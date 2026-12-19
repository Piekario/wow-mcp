// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package fixtures

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"wowmcp/internal/savedvars"
	"wowmcp/internal/snapshot"
)

// Synthetic historical-format regression samples in the JSON history format in testdata/historical/.
// The helpers turn them into a SavedVariables-style file so tests take exactly the same path
// as the real game file (Lua parser, Store, tools).
const (
	// Historical names are compatibility APIs; all contents are synthetic.
	// RealCharacter is the character key in the synthetic fixture: name-realm with spaces.
	RealCharacter = "HistoricalHero-Synthetic Realm"
	// RealDumpedAt is the time of the synthetic addon 0.7.0 sample (invented fixed clock).
	RealDumpedAt = 1700000000
	// RealUnloadedDumpedAt is the time of the synthetic game-exit sample (addon 0.5.0): the client already had empty data.
	RealUnloadedDumpedAt = 1699996400

	// Real0110DumpedAt is the time of the synthetic addon 0.11.0 sample (synthetic logout 10 s after /mcp reload).
	Real0110DumpedAt = 1700086400
	// Real0110ReloadAt is the time of the /mcp reload save just before it: the dump the server never saw, whose loot
	// and XP the logout dump started from zero again (the reason for the carried periods of addon 0.12.0).
	Real0110ReloadAt = 1700086390

	// realSnapshotFile: /mcp probe (a manual dump and a PLAYER_LOGOUT dump at /reload), addon 0.7.0.
	realSnapshotFile = "historical/synthetic-addon070.json"
	// real0110File: a history snapshot of addon 0.11.0 (without probe); its flight map uses the older schema.
	real0110File = "historical/synthetic-addon0110.json"
	// realUnloadedFile: a PLAYER_LOGOUT dump at the synthetic unloaded-client scenario (empty bags, 0 gold).
	realUnloadedFile = "historical/synthetic-unloaded-addon050.json"
)

// RealLua returns the contents of a WowMcp.lua file with one character: the synthetic addon 0.7.0 sample.
func RealLua(t testing.TB) []byte {
	t.Helper()
	return realLua(t, realSnapshotFile)
}

// Real returns the synthetic addon 0.7.0 sample as the domain sees it (after the Lua parser).
func Real(t testing.TB) snapshot.Snapshot {
	t.Helper()
	return parseReal(t, RealLua(t))
}

// Real0110 returns the synthetic addon 0.11.0 historical-format sample as the domain sees it (after the Lua parser).
func Real0110(t testing.TB) snapshot.Snapshot {
	t.Helper()
	return parseReal(t, realLua(t, real0110File))
}

// RealUnloaded returns the synthetic regression sample from game exit, when the client no longer had character data.
func RealUnloaded(t testing.TB) snapshot.Snapshot {
	t.Helper()
	return parseReal(t, realLua(t, realUnloadedFile))
}

func realLua(t testing.TB, file string) []byte {
	t.Helper()
	return luaFile(RealCharacter, readJSON(t, file))
}

func readJSON(t testing.TB, file string) any {
	t.Helper()
	data, err := os.ReadFile(Testdata(file))
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return raw
}

// luaFile writes a SavedVariables file with one character.
func luaFile(character string, dump any) []byte {
	var b strings.Builder
	b.WriteString("WowMcpDB = ")
	writeLua(&b, map[string]any{
		"last":       character,
		"characters": map[string]any{character: dump},
	})
	b.WriteString("\n")
	return []byte(b.String())
}

func parseReal(t testing.TB, lua []byte) snapshot.Snapshot {
	t.Helper()
	vars, err := savedvars.Parse(lua)
	if err != nil {
		t.Fatal(err)
	}
	return onlyCharacter(vars, RealCharacter)
}

func onlyCharacter(vars map[string]any, key string) snapshot.Snapshot {
	chars := vars["WowMcpDB"].(map[string]any)["characters"].(map[string]any)
	return chars[key].(map[string]any)
}

// writeLua writes a JSON value as a Lua table literal (keys sorted, so the result is stable).
func writeLua(b *strings.Builder, v any) {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("{")
		for _, k := range keys {
			b.WriteString("[" + luaString(k) + "]=")
			writeLua(b, x[k])
			b.WriteString(",")
		}
		b.WriteString("}")
	case []any:
		b.WriteString("{")
		for _, item := range x {
			writeLua(b, item)
			b.WriteString(",")
		}
		b.WriteString("}")
	case string:
		b.WriteString(luaString(x))
	case json.Number:
		b.WriteString(x.String())
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case nil:
		b.WriteString("nil")
	default:
		panic(fmt.Sprintf("fixtures: unsupported type %T", v))
	}
}

// luaString quotes a string the way the parser reads it: \\ \" and \ddd codes for control characters.
func luaString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' || c == '"':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < 32 || c == 127:
			fmt.Fprintf(&b, "\\%03d", c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
