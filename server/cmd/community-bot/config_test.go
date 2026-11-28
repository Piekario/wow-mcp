// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package main

import (
	"testing"
	"time"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestReadSettings(t *testing.T) {
	base := map[string]string{"DISCORD_BOT_TOKEN": "t", "DISCORD_GUILD_ID": "1"}
	s, err := readSettings(env(base))
	if err != nil {
		t.Fatal(err)
	}
	if s.githubRepo != "Piekario/wow-mcp" || s.pollInterval != 5*time.Minute || s.healthAddr != ":8080" {
		t.Errorf("defaults = %+v", s)
	}
	for _, missing := range []string{"DISCORD_BOT_TOKEN", "DISCORD_GUILD_ID"} {
		values := map[string]string{"DISCORD_BOT_TOKEN": "t", "DISCORD_GUILD_ID": "1"}
		delete(values, missing)
		if _, err := readSettings(env(values)); err == nil {
			t.Errorf("no error without %s", missing)
		}
	}
	base["RELEASE_POLL_INTERVAL"] = "5s"
	if s, _ := readSettings(env(base)); s.pollInterval != time.Minute {
		t.Errorf("interval floor = %v", s.pollInterval)
	}
	base["RELEASE_POLL_INTERVAL"] = "soon"
	if _, err := readSettings(env(base)); err == nil {
		t.Error("no error for a bad interval")
	}
}
