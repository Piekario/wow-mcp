// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package intake

import (
	"bytes"
	"testing"

	"wowmcp/internal/fixtures"
)

// FuzzAssess calls assess without the recover in Assess, so a crash in the rules shows up here. Whatever is
// accepted must be accepted again in its canonical form.
func FuzzAssess(f *testing.F) {
	for _, file := range fixtures.SharedFiles(f) {
		data := readTestdata(f, file)
		f.Add(data)
		f.Add(data[:len(data)/3])
		f.Add(bytes.Replace(data, []byte(`"name": "Player"`), []byte(`"name": "Thrall"`), 1))
		f.Add(bytes.Replace(data, []byte(`"level": 22`), []byte(`"level": "x"`), -1))
		f.Add(bytes.Replace(data, []byte(`"bags": [`), []byte(`"bags": [[[[[`), 1))
		f.Add(bytes.Replace(data, []byte(`"snapshot": {`), []byte(`"snapshot": {"inspect": {"Jaina": {"guild": 5}},`), 1))
	}
	f.Add([]byte(`{"format":"wow-mcp-shared-dump","formatVersion":1,"snapshot":{"character":"x"}}`))
	f.Add([]byte("WowMcpDB = {"))
	f.Add([]byte("\xff\xfe\x00"))
	f.Fuzz(func(t *testing.T, file []byte) {
		got := assess(file)
		if got.Reason == "" {
			t.Fatal("no reason")
		}
		if got.Verdict != Accepted {
			return
		}
		if again := assess(got.Canonical); again.Verdict != Accepted {
			t.Fatalf("canonical form not accepted: %s", again.Reason)
		}
	})
}
