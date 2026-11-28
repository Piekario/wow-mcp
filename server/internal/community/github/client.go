// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package github reads the project's releases, shared-dump issues and their gists from the GitHub REST API.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/releases"
)

var _ app.ReleaseSource = (*Client)(nil)

const (
	defaultBaseURL = "https://api.github.com"
	userAgent      = "wow-mcp-community-bot"
)

// Client lists releases with conditional requests, so polling every few minutes stays inside the
// unauthenticated rate limit. It is safe for concurrent use.
type Client struct {
	HTTP    *http.Client
	BaseURL string
	Repo    string
	Token   string
	// rawHost replaces GitHub's raw-file host in tests.
	rawHost string

	mu   sync.Mutex
	etag string
	last []releases.Release
}

func New(repo, token string) *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 15 * time.Second},
		BaseURL: defaultBaseURL,
		Repo:    repo,
		Token:   token,
	}
}

type apiRelease struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt time.Time `json:"published_at"`
	Prerelease  bool      `json:"prerelease"`
	Draft       bool      `json:"draft"`
}

// Releases returns the releases in the order GitHub gives them, newest first.
func (c *Client) Releases(ctx context.Context) ([]releases.Release, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	req, err := c.newRequest(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github releases: %w", err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotModified && c.last != nil:
		return append([]releases.Release(nil), c.last...), nil
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return nil, fmt.Errorf("github releases: unexpected status %d", resp.StatusCode)
	}
	list, err := decode(resp.Body)
	if err != nil {
		return nil, err
	}
	c.etag, c.last = resp.Header.Get("ETag"), list
	return append([]releases.Release(nil), list...), nil
}

func (c *Client) newRequest(ctx context.Context) (*http.Request, error) {
	url := fmt.Sprintf("%s/repos/%s/releases?per_page=30", c.BaseURL, c.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("github releases: %w", err)
	}
	c.setHeaders(req)
	if c.etag != "" && c.last != nil {
		req.Header.Set("If-None-Match", c.etag)
	}
	return req, nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", userAgent)
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
}

func decode(body io.Reader) ([]releases.Release, error) {
	var raw []apiRelease
	if err := json.NewDecoder(body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("github releases: decode: %w", err)
	}
	out := make([]releases.Release, 0, len(raw))
	for _, r := range raw {
		out = append(out, releases.Release{
			Tag: r.TagName, Name: r.Name, Notes: r.Body, URL: r.HTMLURL,
			PublishedAt: r.PublishedAt, Prerelease: r.Prerelease, Draft: r.Draft,
		})
	}
	return out, nil
}
