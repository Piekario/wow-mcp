// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package auctions_test

import (
	"testing"

	"wowmcp/internal/game/auctions"
	"wowmcp/internal/snapshot"
)

func TestEndingAuctionOfAnUncachedItemIsNamedByID(t *testing.T) {
	s := snapshot.Snapshot{"auctions": map[string]any{"owned": []any{
		map[string]any{"name": "", "id": int64(123), "count": int64(1), "timeLeftSeconds": int64(60)},
	}}}
	got := auctions.EndingAuctions(s, snapshot.Freshness{}, auctions.EndingSoonWithin)
	if len(got) != 1 || got[0].Name != "item 123" {
		t.Errorf("endings = %+v", got)
	}
}
