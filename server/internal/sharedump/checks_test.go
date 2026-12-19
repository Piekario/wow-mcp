// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package sharedump

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"wowmcp/internal/fixtures"
)

var update = flag.Bool("update", false, "rewrite the upload endpoint's rules and sample")

// The upload endpoint checks shared dumps with the same rules: rules.json is generated here, and sample.json (a real
// dump shared by this package) is what its own tests check against those rules.
func TestEndpointFilesMatchTheRules(t *testing.T) {
	rules, err := json.MarshalIndent(Rules(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	_, _, sample, err := Export("SampleHero-6842", fixtures.Real0110(t), "test")
	if err != nil {
		t.Fatal(err)
	}
	worker := filepath.Join("..", "..", "..", "worker")
	for file, want := range map[string][]byte{
		filepath.Join(worker, "src", "rules.json"):                           append(rules, '\n'),
		filepath.Join(worker, "test", "sample.json"):                         sample,
		filepath.Join("..", "..", "..", "addon", "WowMcp", "ShareRules.lua"): luaRules(),
	} {
		if *update {
			if err := os.WriteFile(file, want, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		have, err := os.ReadFile(file)
		if err != nil || !bytes.Equal(bytes.ReplaceAll(have, []byte("\r\n"), []byte("\n")), want) {
			t.Errorf("%s is out of date (%v): run go test -run EndpointFiles -update ./internal/sharedump", file, err)
		}
	}
}
