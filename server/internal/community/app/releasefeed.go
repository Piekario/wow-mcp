// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package app

import (
	"context"

	"wowmcp/internal/community/releases"
)

// ReleaseFeed announces new project releases once each and answers /release.
type ReleaseFeed struct {
	Source     ReleaseSource
	Log        AnnouncementLog
	NotesLimit int
}

// Prime marks every existing release as announced on a new installation, so only later ones are posted.
func (f ReleaseFeed) Prime(ctx context.Context) error {
	announced, err := f.Log.AnnouncedTags(ctx)
	if err != nil || len(announced) > 0 {
		return err
	}
	all, err := f.Source.Releases(ctx)
	if err != nil {
		return err
	}
	tags := make([]string, 0, len(all))
	for _, r := range all {
		if !r.Draft {
			tags = append(tags, r.Tag)
		}
	}
	return f.Log.MarkAnnounced(ctx, tags...)
}

// Due returns the announcements still to post, oldest first. It records nothing: call Confirm for each one
// that was posted.
func (f ReleaseFeed) Due(ctx context.Context) ([]releases.Announcement, error) {
	announced, err := f.Log.AnnouncedTags(ctx)
	if err != nil {
		return nil, err
	}
	all, err := f.Source.Releases(ctx)
	if err != nil {
		return nil, err
	}
	var due []releases.Announcement
	for _, r := range releases.Pending(all, announced, len(announced) == 0) {
		due = append(due, releases.Announce(r, f.NotesLimit))
	}
	return due, nil
}

func (f ReleaseFeed) Confirm(ctx context.Context, tag string) error {
	return f.Log.MarkAnnounced(ctx, tag)
}

// Lookup answers /release: the named version, or the newest stable one for an empty version.
func (f ReleaseFeed) Lookup(ctx context.Context, version string) (releases.Announcement, bool, error) {
	all, err := f.Source.Releases(ctx)
	if err != nil {
		return releases.Announcement{}, false, err
	}
	r, found := releases.Find(all, version)
	if !found {
		return releases.Announcement{}, false, nil
	}
	return releases.Announce(r, f.NotesLimit), true, nil
}
