// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"wowmcp/internal/community/app"
	"wowmcp/internal/community/intake"
)

var _ app.IssueSource = (*Client)(nil)

const (
	sharedLabel = "shared-dump"
	rawHost     = "gist.githubusercontent.com"
	// A gist answer wraps the file in JSON, which can escape every byte of it.
	maxGistResponse = 4 * intake.MaxFileBytes
)

type apiIssue struct {
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
	User    struct {
		Login string `json:"login"`
	} `json:"user"`
	PullRequest json.RawMessage `json:"pull_request"`
}

type apiGist struct {
	Files map[string]struct {
		Content   string `json:"content"`
		Truncated bool   `json:"truncated"`
		RawURL    string `json:"raw_url"`
	} `json:"files"`
}

// SharedIssues lists the issues carrying the shared-dump label, newest first, pull requests left out.
func (c *Client) SharedIssues(ctx context.Context) ([]app.SharedIssue, error) {
	target := fmt.Sprintf("%s/repos/%s/issues?labels=%s&state=all&per_page=100&sort=created&direction=desc", c.BaseURL, c.Repo, sharedLabel)
	var raw []apiIssue
	if err := c.getJSON(ctx, target, &raw); err != nil {
		return nil, fmt.Errorf("github issues: %w", err)
	}
	out := make([]app.SharedIssue, 0, len(raw))
	for _, i := range raw {
		if len(i.PullRequest) == 0 {
			out = append(out, app.SharedIssue{Number: i.Number, URL: i.HTMLURL, Author: i.User.Login, Body: i.Body})
		}
	}
	return out, nil
}

// GistFile returns the first file of a gist, at most intake.MaxFileBytes.
func (c *Client) GistFile(ctx context.Context, gistID string) ([]byte, error) {
	var gist apiGist
	if err := c.getJSON(ctx, c.BaseURL+"/gists/"+url.PathEscape(gistID), &gist); err != nil {
		return nil, fmt.Errorf("github gist: %w", err)
	}
	for _, f := range gist.Files {
		if f.Truncated {
			return c.rawFile(ctx, f.RawURL)
		}
		if len(f.Content) > intake.MaxFileBytes {
			return nil, errors.New("github gist: file too large")
		}
		return []byte(f.Content), nil
	}
	return nil, errors.New("github gist: no files")
}

// rawFile fetches a file the gist API cut short. The raw address comes from the response, so only GitHub's
// own host is followed, and without the token.
func (c *Client) rawFile(ctx context.Context, rawURL string) ([]byte, error) {
	host := rawHost
	if c.rawHost != "" {
		host = c.rawHost
	}
	if u, err := url.Parse(rawURL); err != nil || u.Host != host {
		return nil, errors.New("github gist: unexpected raw file address")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("github gist: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github gist: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github gist: unexpected status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, intake.MaxFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("github gist: %w", err)
	}
	if len(data) > intake.MaxFileBytes {
		return nil, errors.New("github gist: file too large")
	}
	return data, nil
}

func (c *Client) getJSON(ctx context.Context, target string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	c.setHeaders(req)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxGistResponse)).Decode(into)
}
