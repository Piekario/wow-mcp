// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package pricecheck

type Known struct {
	ID   int64
	Name string // "" when Profiteer has no name for the ID
}

// Data is what Profiteer saved: the item names and vendor prices of the account and one Realm per realm set.
type Data struct {
	Items  []Known
	Vendor map[int64]int64
	Realms []Realm
}

type Realm struct {
	Name    string
	Scans   map[int64]Scan
	History map[int64][]Snapshot
	// Own lists the character's own auctions on this realm set.
	Own []Own
}

// Scan is the last scanned auction price of an item. Min and Ref are 0 when Profiteer did not save them.
type Scan struct {
	Min, Ref, Qty, Listings, Time int64
}

// Snapshot is one history row. Sold and Dt (the seconds since the previous scan) exist only when Profiteer could
// compare with an earlier scan.
type Snapshot struct {
	Min, Ref, Qty, Listings, Time int64
	Sold                          float64
	Dt                            int64
	HasSold                       bool
}

type Own struct {
	Name       string
	Count, Ask int64
	Sold       bool
	Time       int64
}
