// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"wowmcp/internal/community/intake"
)

func TestSharedIssuesMapsAndSkipsPullRequests(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		_, _ = w.Write([]byte(`[
 {"number":31,"html_url":"https://github.com/Piekario/wow-mcp/issues/31","user":{"login":"Piekario"},"body":"**The dump:** https://gist.github.com/Piekario/82e2d3c9da0ec1bffcbe4a73ba8121d2"},
 {"number":30,"html_url":"pr","user":{"login":"x"},"body":"","pull_request":{"url":"u"}}
]`))
	}))
	defer srv.Close()

	got, err := newClient(srv, "").SharedIssues(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/repos/Piekario/wow-mcp/issues" {
		t.Errorf("path = %s", gotPath)
	}
	q, _ := url.ParseQuery(gotQuery)
	if q.Get("labels") != "shared-dump" || q.Get("state") != "all" || q.Get("per_page") != "100" ||
		q.Get("sort") != "created" || q.Get("direction") != "desc" {
		t.Errorf("query = %s", gotQuery)
	}
	if len(got) != 1 || got[0].Number != 31 || got[0].Author != "Piekario" ||
		got[0].URL != "https://github.com/Piekario/wow-mcp/issues/31" || !strings.Contains(got[0].Body, "gist.github.com") {
		t.Fatalf("issues = %+v", got)
	}
}

func TestGistFileReadsTheFirstFile(t *testing.T) {
	var gotPath, auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, auth = r.URL.Path, r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"files":{"dump.json":{"content":"{\"a\":1}","truncated":false}}}`))
	}))
	defer srv.Close()

	got, err := newClient(srv, "s3cret").GistFile(context.Background(), "abc123")
	if err != nil || string(got) != `{"a":1}` {
		t.Fatalf("got %q, %v", got, err)
	}
	if gotPath != "/gists/abc123" || auth != "Bearer s3cret" {
		t.Errorf("path %s auth %q", gotPath, auth)
	}
}

func TestGistFileFollowsTruncatedOnlyToTheRawHost(t *testing.T) {
	var rawAuth string
	raw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("whole file"))
	}))
	defer raw.Close()
	rawURL, _ := url.Parse(raw.URL)

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := raw.URL + "/x"
		if r.URL.Path == "/gists/evil" {
			target = "http://127.0.0.1:1/x"
		}
		_, _ = w.Write([]byte(`{"files":{"d.json":{"content":"cut","truncated":true,"raw_url":"` + target + `"}}}`))
	}))
	defer api.Close()
	c := newClient(api, "s3cret")
	c.rawHost = rawURL.Host

	got, err := c.GistFile(context.Background(), "good")
	if err != nil || string(got) != "whole file" || rawAuth != "" {
		t.Fatalf("got %q, %v, raw auth %q", got, err, rawAuth)
	}
	if _, err := c.GistFile(context.Background(), "evil"); err == nil {
		t.Fatal("a raw address on another host was followed")
	}
}

func TestGistFileSizeCapAndErrors(t *testing.T) {
	big := strings.Repeat("a", intake.MaxFileBytes+1)
	raw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(big)) }))
	defer raw.Close()
	rawURL, _ := url.Parse(raw.URL)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/gists/inline":
			_, _ = w.Write([]byte(`{"files":{"d":{"content":"` + big + `"}}}`))
		case "/gists/raw":
			_, _ = w.Write([]byte(`{"files":{"d":{"truncated":true,"raw_url":"` + raw.URL + `/x"}}}`))
		case "/gists/empty":
			_, _ = w.Write([]byte(`{"files":{}}`))
		default:
			http.Error(w, "rate limited", http.StatusForbidden)
		}
	}))
	defer srv.Close()
	c := newClient(srv, "s3cret")
	c.rawHost = rawURL.Host
	for _, id := range []string{"inline", "raw", "empty", "other"} {
		_, err := c.GistFile(context.Background(), id)
		if err == nil || strings.Contains(err.Error(), "s3cret") {
			t.Errorf("gist %s: error %v", id, err)
		}
	}
	if _, err := c.SharedIssues(context.Background()); err == nil || !strings.Contains(err.Error(), "403") || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("issues error: %v", err)
	}
}
