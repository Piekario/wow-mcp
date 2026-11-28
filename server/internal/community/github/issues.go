// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"wowmcp/internal/community/app"
)

var _ app.IssueTracker = (*Client)(nil)

// CreateIssue opens an issue in the repository and returns its page address. It needs a token that may write issues.
func (c *Client) CreateIssue(ctx context.Context, title, body string, labels []string) (string, error) {
	payload, err := json.Marshal(map[string]any{"title": title, "body": body, "labels": labels})
	if err != nil {
		return "", fmt.Errorf("github create issue: %w", err)
	}
	target := fmt.Sprintf("%s/repos/%s/issues", c.BaseURL, c.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("github create issue: %w", err)
	}
	c.setHeaders(req)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("github create issue: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return "", fmt.Errorf("github create issue: unexpected status %d", resp.StatusCode)
	}
	var created struct {
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&created); err != nil {
		return "", fmt.Errorf("github create issue: decode: %w", err)
	}
	return created.HTMLURL, nil
}
