// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"wowmcp/internal/community/intake"
)

func TestAllowedAttachmentURL(t *testing.T) {
	f := newFetcher()
	for raw, want := range map[string]bool{
		"https://cdn.discordapp.com/attachments/1/2/a.json":   true,
		"https://media.discordapp.net/attachments/1/2/a.json": true,
		"http://cdn.discordapp.com/a.json":                    false,
		"https://evil.example/a.json":                         false,
		"https://cdn.discordapp.com.evil.example/a.json":      false,
		"https://user@cdn.discordapp.com/a.json":              false,
		"https://discordapp.com/a.json":                       false,
		"file:///etc/passwd":                                  false,
		"":                                                    false,
	} {
		if got := f.allowed(raw); got != want {
			t.Errorf("allowed(%q) = %v, want %v", raw, got, want)
		}
	}
}

func testFetcher(t *testing.T, handler http.HandlerFunc) (fetcher, string) {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	f := fetcher{client: srv.Client(), hosts: []string{u.Hostname()}}
	return f, srv.URL
}

func TestFetchLimits(t *testing.T) {
	big := strings.Repeat("x", intake.MaxFileBytes+10)
	f, base := testFetcher(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/big" {
			w.Write([]byte(big))
			return
		}
		w.Write([]byte("ok"))
	})
	got, err := f.fetch(t.Context(), attachmentRef{URL: base + "/small", Size: 2})
	if err != nil || string(got) != "ok" {
		t.Fatalf("small: %q %v", got, err)
	}
	if _, err := f.fetch(t.Context(), attachmentRef{URL: base + "/big", Size: 5}); err != errAttachmentTooLarge {
		t.Errorf("understated size: err = %v", err)
	}
	if _, err := f.fetch(t.Context(), attachmentRef{URL: base + "/small", Size: intake.MaxFileBytes + 1}); err != errAttachmentTooLarge {
		t.Errorf("declared size: err = %v", err)
	}
	if _, err := f.fetch(t.Context(), attachmentRef{URL: "https://evil.example/x"}); err != errAttachmentURL {
		t.Errorf("foreign host: err = %v", err)
	}
}
