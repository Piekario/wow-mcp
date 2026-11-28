// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateIssue(t *testing.T) {
	var sent struct {
		Title, Body string
		Labels      []string
	}
	status := http.StatusCreated
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/repos/Piekario/wow-mcp/issues" || r.Header.Get("Authorization") != "Bearer s3cret" {
			t.Errorf("request %s %s auth=%q", r.Method, r.URL.Path, r.Header.Get("Authorization"))
		}
		_ = json.NewDecoder(r.Body).Decode(&sent)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"html_url":"https://github.com/Piekario/wow-mcp/issues/40"}`))
	}))
	defer srv.Close()
	c := newClient(srv, "s3cret")

	url, err := c.CreateIssue(context.Background(), "Title", "Body", []string{"from-discord"})
	if err != nil || url != "https://github.com/Piekario/wow-mcp/issues/40" {
		t.Fatalf("url=%q err=%v", url, err)
	}
	if sent.Title != "Title" || sent.Body != "Body" || len(sent.Labels) != 1 || sent.Labels[0] != "from-discord" {
		t.Errorf("sent %+v", sent)
	}

	status = http.StatusForbidden
	if _, err := c.CreateIssue(context.Background(), "t", "b", nil); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("refused request: %v", err)
	}
}
