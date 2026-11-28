// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package economy tells what the Profiteer addon recorded about the player's money: the gold ledger by day and
// category, the gold curve of the character, its own auctions, the inventories it scanned and the recipes it has
// not learned. Everything comes from Profiteer's own SavedVariables (ProfiteerDB); it is not the dump's data. The
// idea and the file format come from Alfredo Enrione's fork of this project.
package economy

import (
	"fmt"
	"sort"
	"time"
)

const (
	ViewLedger    = "ledger"
	ViewCurve     = "curve"
	ViewAuctions  = "auctions"
	ViewInventory = "inventory"
	ViewRecipes   = "recipes"

	DefaultDays = 14
)

// SourceNote tells the assistant these numbers are not wow_auctions or wow_gold_history numbers.
const SourceNote = "Numbers come from Profiteer's own records (its auction scans and ledger), not from the WowMcp dump: they can differ from wow_auctions and wow_gold_history and are as old as Profiteer's last save."

type Query struct {
	Character string `json:"character,omitempty" jsonschema:"character name; empty = most recently dumped character"`
	View      string `json:"view,omitempty" jsonschema:"ledger (default: gold by day and category), curve (the character's gold per day), auctions (own auctions), inventory (scanned bags and bank with values) or recipes (unlearned recipes)"`
	Days      int    `json:"days,omitempty" jsonschema:"ledger and curve window in days, counted back from the newest ledger day (default 14)"`
	Limit     int    `json:"limit,omitempty" jsonschema:"most rows to return (default depends on the view)"`
}

// Report is the answer to one query: only the part for the chosen view is filled.
type Report struct {
	View     string
	Sessions int64
	Realms   []RealmSummary
	// Found is false when Profiteer has no entry that can be tied to the character; the ledger needs none.
	Found bool

	Anchor      string
	WindowDays  int
	Ledger      []LedgerDay
	Totals      []Total
	Net         int64
	Curves      []Curve
	Auctions    []RealmAuctions
	Inventories []RealmInventory
	Recipes     []Recipe
	RecipeTotal int
}

type RealmSummary struct {
	Name        string
	PricesKnown int
	LastScan    int64
}

type Total struct {
	Category string
	Copper   int64
}

type Curve struct {
	Realm  string
	Points []WorthPoint
}

type RealmAuctions struct {
	Realm string
	Time  int64
	Items []Auction
	// Total counts every listed auction, also the ones cut by the limit.
	Total, Sold int
}

type PriceSource string

const (
	FromAuction PriceSource = "auction"
	FromVendor  PriceSource = "vendor"
	NoPrice     PriceSource = "none"
)

// Holding is one item stack with its unit value. Without a price (NoPrice) the value is unknown, not zero.
type Holding struct {
	Stack
	UnitPrice int64
	Source    PriceSource
	Value     int64
}

type RealmInventory struct {
	Realm      string
	Time       int64
	Items      []Holding
	ItemsTotal int
	Unpriced   int
	// TotalValue sums the priced items only.
	TotalValue int64
}

func defaultLimit(view string) int {
	switch view {
	case ViewInventory:
		return 20
	case ViewRecipes, ViewAuctions:
		return 50
	}
	return 60
}

// Apply answers the query from what Read found.
func Apply(d Data, q Query) (Report, error) {
	view := q.View
	if view == "" {
		view = ViewLedger
	}
	if q.Limit <= 0 {
		q.Limit = defaultLimit(view)
	}
	if q.Days <= 0 {
		q.Days = DefaultDays
	}
	r := Report{View: view, Sessions: d.Sessions, WindowDays: q.Days}
	for _, realm := range d.Realms {
		r.Realms = append(r.Realms, RealmSummary{Name: realm.Name, PricesKnown: len(realm.AuctionMin), LastScan: realm.LastScan})
		r.Found = r.Found || realm.CharKey != ""
	}
	r.Anchor = newestDay(d.Realms)
	since := cutoff(r.Anchor, q.Days)
	switch view {
	case ViewLedger:
		applyLedger(&r, d, since, q.Limit)
	case ViewCurve:
		applyCurve(&r, d, since, q.Limit)
	case ViewAuctions:
		applyAuctions(&r, d, q.Limit)
	case ViewInventory:
		applyInventory(&r, d, q.Limit)
	case ViewRecipes:
		applyRecipes(&r, d, q.Limit)
	default:
		return Report{}, fmt.Errorf("unknown view %q: use ledger, curve, auctions, inventory or recipes", view)
	}
	return r, nil
}

// cutoff is the first day of a window of days ending at anchor; ISO dates compare as text. Without a valid
// anchor nothing is cut.
func cutoff(anchor string, days int) string {
	t, err := time.Parse(dayLayout, anchor)
	if err != nil {
		return ""
	}
	return t.AddDate(0, 0, -(days - 1)).Format(dayLayout)
}

func newestDay(realms []Realm) string {
	newest := ""
	for _, realm := range realms {
		for _, day := range realm.Ledger {
			if day.Date > newest {
				newest = day.Date
			}
		}
	}
	return newest
}

func applyLedger(r *Report, d Data, since string, limit int) {
	merged := map[string]map[string]int64{}
	for _, realm := range d.Realms {
		for _, day := range realm.Ledger {
			if day.Date < since {
				continue
			}
			if merged[day.Date] == nil {
				merged[day.Date] = map[string]int64{}
			}
			for category, copper := range day.Categories {
				merged[day.Date][category] += copper
			}
		}
	}
	for date, categories := range merged {
		r.Ledger = append(r.Ledger, LedgerDay{Date: date, Categories: categories})
	}
	sort.Slice(r.Ledger, func(i, j int) bool { return r.Ledger[i].Date > r.Ledger[j].Date })
	if len(r.Ledger) > limit {
		r.Ledger = r.Ledger[:limit]
	}
	totals := map[string]int64{}
	for _, day := range r.Ledger {
		for category, copper := range day.Categories {
			totals[category] += copper
		}
		r.Net += day.Net()
	}
	for category, copper := range totals {
		r.Totals = append(r.Totals, Total{Category: category, Copper: copper})
	}
	sort.Slice(r.Totals, func(i, j int) bool { return r.Totals[i].Category < r.Totals[j].Category })
}

func applyCurve(r *Report, d Data, since string, limit int) {
	for _, realm := range d.Realms {
		var points []WorthPoint
		for _, p := range realm.Curve {
			if p.Day >= since {
				points = append(points, p)
			}
		}
		if len(points) == 0 {
			continue
		}
		if len(points) > limit {
			points = points[len(points)-limit:]
		}
		r.Curves = append(r.Curves, Curve{Realm: realm.Name, Points: points})
	}
}

func applyAuctions(r *Report, d Data, limit int) {
	for _, realm := range d.Realms {
		if realm.Auctions == nil {
			continue
		}
		list := RealmAuctions{Realm: realm.Name, Time: realm.Auctions.Time, Total: len(realm.Auctions.Items)}
		for _, a := range realm.Auctions.Items {
			if a.Sold {
				list.Sold++
			}
		}
		list.Items = realm.Auctions.Items
		if len(list.Items) > limit {
			list.Items = list.Items[:limit]
		}
		r.Auctions = append(r.Auctions, list)
	}
}

func applyInventory(r *Report, d Data, limit int) {
	for _, realm := range d.Realms {
		if realm.Inventory == nil {
			continue
		}
		inv := RealmInventory{Realm: realm.Name, Time: realm.Inventory.Time, ItemsTotal: len(realm.Inventory.Stacks)}
		for _, stack := range realm.Inventory.Stacks {
			h := price(stack, realm.AuctionMin, d.Vendor)
			if h.Source == NoPrice {
				inv.Unpriced++
			}
			inv.TotalValue += h.Value
			inv.Items = append(inv.Items, h)
		}
		sort.SliceStable(inv.Items, func(i, j int) bool {
			a, b := inv.Items[i], inv.Items[j]
			if a.Value != b.Value {
				return a.Value > b.Value
			}
			return a.Name < b.Name
		})
		if len(inv.Items) > limit {
			inv.Items = inv.Items[:limit]
		}
		r.Inventories = append(r.Inventories, inv)
	}
}

// price values a stack with the realm's last scanned auction minimum, else the vendor price.
func price(s Stack, auction, vendor map[int64]int64) Holding {
	h := Holding{Stack: s, Source: NoPrice}
	if p := auction[s.ID]; p > 0 {
		h.UnitPrice, h.Source = p, FromAuction
	} else if p := vendor[s.ID]; p > 0 {
		h.UnitPrice, h.Source = p, FromVendor
	}
	h.Value = (s.Bags + s.Bank) * h.UnitPrice
	return h
}

func applyRecipes(r *Report, d Data, limit int) {
	for _, realm := range d.Realms {
		for _, recipe := range realm.Unlearned {
			r.RecipeTotal++
			if len(r.Recipes) < limit {
				recipe.Realm = realm.Name
				r.Recipes = append(r.Recipes, recipe)
			}
		}
	}
}
