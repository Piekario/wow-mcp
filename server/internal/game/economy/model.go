// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package economy

// Data is what Profiteer saved, narrowed to one character: one Realm per realm set.
type Data struct {
	Sessions int64
	// Vendor maps an item ID to its vendor price per unit; Profiteer shares it across the account.
	Vendor map[int64]int64
	Realms []Realm
}

type Realm struct {
	Name     string
	LastScan int64
	// CharKey is how Profiteer names the character on this realm set; "" when it has no entry for it.
	CharKey string
	// AuctionMin maps an item ID to the last scanned minimum buyout per unit.
	AuctionMin map[int64]int64
	// Ledger covers every character of the realm set, not only CharKey.
	Ledger    []LedgerDay
	Curve     []WorthPoint
	Auctions  *AuctionList
	Inventory *Inventory
	Unlearned []Recipe
}

// LedgerDay is one day of the gold ledger: category -> copper, negative when spent.
type LedgerDay struct {
	Date       string
	Categories map[string]int64
}

func (d LedgerDay) Net() int64 {
	var net int64
	for _, copper := range d.Categories {
		net += copper
	}
	return net
}

// WorthPoint is the character's copper on one day: at first sight and at the latest.
type WorthPoint struct {
	Day        string
	Start, End int64
}

type Auction struct {
	Name       string
	Count, Ask int64
	Sold       bool
}

type AuctionList struct {
	Time  int64
	Items []Auction
}

// Stack is one item of a scanned inventory, in the bags and in the bank.
type Stack struct {
	ID         int64
	Name       string // "" when Profiteer has no name for the item
	Bags, Bank int64
}

type Inventory struct {
	Time   int64
	Stacks []Stack
}

type Recipe struct {
	Realm, Profession, Name string
	ID                      int64
}
