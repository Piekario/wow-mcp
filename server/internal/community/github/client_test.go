// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const body = `[
 {"tag_name":"v0.22.0","name":"Quests","body":"notes","html_url":"https://github.com/x/y/releases/tag/v0.22.0","published_at":"2026-05-05T10:00:00Z","prerelease":false,"draft":false},
 {"tag_name":"v0.21.0","name":"Old","body":"","html_url":"u2","published_at":"2026-05-01T10:00:00Z","prerelease":true,"draft":true}
]`

func newClient(srv *httptest.Server, token string) *Client {
	c := New("Piekario/wow-mcp", token)
	c.BaseURL = srv.URL
	return c
}

func TestReleasesMapsAndKeepsOrder(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		for k, want := range map[string]string{
			"Accept": "application/vnd.github+json", "X-Github-Api-Version": "2022-11-28", "User-Agent": "wow-mcp-community-bot",
		} {
			if r.Header.Get(k) != want {
				t.Errorf("header %s = %q", k, r.Header.Get(k))
			}
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	got, err := newClient(srv, "").Releases(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/repos/Piekario/wow-mcp/releases" || gotQuery != "per_page=30" {
		t.Fatalf("request %s?%s", gotPath, gotQuery)
	}
	if len(got) != 2 || got[0].Tag != "v0.22.0" || got[1].Tag != "v0.21.0" {
		t.Fatalf("order: %+v", got)
	}
	r := got[0]
	if r.Name != "Quests" || r.Notes != "notes" || r.URL != "https://github.com/x/y/releases/tag/v0.22.0" ||
		r.PublishedAt.Year() != 2026 || r.PublishedAt.Day() != 5 || r.Prerelease || r.Draft {
		t.Fatalf("mapping: %+v", r)
	}
	if !got[1].Prerelease || !got[1].Draft {
		t.Fatalf("flags: %+v", got[1])
	}
}

func TestNotModifiedReturnsRemembered(t *testing.T) {
	var calls atomic.Int32
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		seen = append(seen, r.Header.Get("If-None-Match"))
		if r.Header.Get("If-None-Match") == `"abc"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"abc"`)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	c := newClient(srv, "")
	for i := 0; i < 2; i++ {
		got, err := c.Releases(context.Background())
		if err != nil || len(got) != 2 || got[0].Tag != "v0.22.0" {
			t.Fatalf("call %d: %v %+v", i, err, got)
		}
	}
	if calls.Load() != 2 || seen[0] != "" || seen[1] != `"abc"` {
		t.Fatalf("calls %d, If-None-Match %q", calls.Load(), seen)
	}
}

func TestAuthorizationOnlyWithToken(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()
	for token, want := range map[string]string{"": "", "s3cret": "Bearer s3cret"} {
		if _, err := newClient(srv, token).Releases(context.Background()); err != nil {
			t.Fatal(err)
		}
		if auth != want {
			t.Fatalf("token %q: Authorization %q, want %q", token, auth, want)
		}
	}
}

func TestErrorStatusHasNoToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer srv.Close()
	_, err := newClient(srv, "s3cret").Releases(context.Background())
	if err == nil || !strings.Contains(err.Error(), "403") || strings.Contains(err.Error(), "s3cret") {
		t.Fatalf("error: %v", err)
	}
}

func TestBadJSONAndCanceledContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{"))
	}))
	defer srv.Close()
	if _, err := newClient(srv, "").Releases(context.Background()); err == nil {
		t.Fatal("want decode error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := newClient(srv, "").Releases(ctx); err == nil {
		t.Fatal("want context error")
	}
}
