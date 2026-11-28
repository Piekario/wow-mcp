// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"time"

	"wowmcp/internal/community/intake"
)

const downloadTimeout = 20 * time.Second

var (
	errAttachmentTooLarge = errors.New("attachment is too large")
	errAttachmentURL      = errors.New("attachment url is not allowed")
)

var attachmentHosts = []string{"cdn.discordapp.com", "media.discordapp.net"}

// attachmentRef is what Discord says about an attachment: where it is and how big it claims to be.
type attachmentRef struct {
	URL  string
	Size int
}

type fetchFunc func(ctx context.Context, ref attachmentRef) ([]byte, error)

type fetcher struct {
	client *http.Client
	hosts  []string
}

func newFetcher() fetcher {
	f := fetcher{hosts: attachmentHosts}
	f.client = &http.Client{Timeout: downloadTimeout, CheckRedirect: f.checkRedirect}
	return f
}

func (f fetcher) allowed(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.User == nil && slices.Contains(f.hosts, u.Hostname())
}

func (f fetcher) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 3 || !f.allowed(req.URL.String()) {
		return errAttachmentURL
	}
	return nil
}

// fetch downloads one attachment, refusing foreign hosts and anything over intake.MaxFileBytes.
func (f fetcher) fetch(ctx context.Context, ref attachmentRef) ([]byte, error) {
	if !f.allowed(ref.URL) {
		return nil, errAttachmentURL
	}
	if ref.Size > intake.MaxFileBytes {
		return nil, errAttachmentTooLarge
	}
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ref.URL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download: status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, intake.MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > intake.MaxFileBytes {
		return nil, errAttachmentTooLarge
	}
	return data, nil
}
