// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package shareupload sends an anonymized dump the player has read and agreed to share to the project's upload
// endpoint (worker/ in the repository), which checks it again and opens a public issue with it. It is the only
// network connection the server makes, and only on the player's explicit request.
package shareupload

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultEndpoint is the project's upload endpoint; --share-endpoint "" turns sending off.
const DefaultEndpoint = "https://wow-mcp-share.jakub-wachowiak.workers.dev/dumps"

// Receipt is where the shared dump was published.
type Receipt struct {
	Issue string
	// Duplicate means the same dump was sent before and Issue is the earlier one.
	Duplicate bool
}

// Client posts dumps to one endpoint.
type Client struct {
	Endpoint  string
	UserAgent string
	HTTP      *http.Client
}

// New returns a client with a timeout fit for a dump of a few megabytes.
func New(endpoint, userAgent string) Client {
	return Client{Endpoint: endpoint, UserAgent: userAgent, HTTP: &http.Client{Timeout: 60 * time.Second}}
}

// Send posts the file exactly as it was written and read by the player, with their optional note.
func (c Client) Send(ctx context.Context, dump []byte, note string) (Receipt, error) {
	if !json.Valid(dump) {
		return Receipt{}, fmt.Errorf("the file is not valid JSON")
	}
	body, err := json.Marshal(struct {
		Dump json.RawMessage `json:"dump"`
		Note string          `json:"note,omitempty"`
	}{dump, note})
	if err != nil {
		return Receipt{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return Receipt{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Receipt{}, fmt.Errorf("the upload endpoint cannot be reached: %w", err)
	}
	defer resp.Body.Close()
	return readAnswer(resp)
}

type answer struct {
	Issue     string   `json:"issue"`
	Duplicate bool     `json:"duplicate"`
	Error     string   `json:"error"`
	Problems  []string `json:"problems"`
}

func readAnswer(resp *http.Response) (Receipt, error) {
	var a answer
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&a); err != nil {
		return Receipt{}, fmt.Errorf("the upload endpoint answered %s without a readable reason", resp.Status)
	}
	if resp.StatusCode/100 != 2 || a.Issue == "" {
		reason := a.Error
		if len(a.Problems) > 0 {
			reason += ": " + strings.Join(a.Problems, "; ")
		}
		return Receipt{}, fmt.Errorf("the upload endpoint refused the dump (%s): %s", resp.Status, reason)
	}
	return Receipt{Issue: a.Issue, Duplicate: a.Duplicate}, nil
}
