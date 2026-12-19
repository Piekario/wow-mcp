// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package fixtures

import (
	"bytes"
	"encoding/json"
	"testing"
)

// SyntheticHistoricalLua exercises old-addon diagnostics using only API-stub data.
// It never reads the recorded player snapshots in testdata/real.
func SyntheticHistoricalLua(t *testing.T) []byte {
	t.Helper()
	s := Modern(t)
	s["addonVersion"] = "0.7.0"
	s.Character()["addonVersion"] = "0.7.0"
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var dump any
	if err := decoder.Decode(&dump); err != nil {
		t.Fatal(err)
	}
	return luaFile("SampleHero", dump)
}
