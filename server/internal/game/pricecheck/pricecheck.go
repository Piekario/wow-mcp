// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// Package pricecheck answers what an item is worth from the Profiteer addon's own records: the vendor price, the
// last scanned auction price per realm, the price history and an estimated sales rate. It is not the dump's data.
// The idea and the file format come from Alfredo Enrione's fork of this project.
package pricecheck

import (
	"sort"
	"strconv"
	"strings"

	"wowmcp/internal/game/auctions"
)

const (
	DefaultDays = 14
	MaxMatches  = 10
	// MaxHistory bounds the history rows per realm; the addon itself keeps about 30.
	MaxHistory = 30

	// minSoldSpan is the least observed time before a sales rate is given: the 6 hours Profiteer itself uses.
	minSoldSpan = 6 * 3600
	// flatBand is the price change in percent that still counts as no trend.
	flatBand = 5.0
)

// SourceNote tells the assistant these numbers are not wow_auctions numbers.
const SourceNote = "Numbers come from Profiteer's own records (its auction scans), not from the WowMcp dump: they can differ from wow_auctions and are as old as the last scan."

type Query struct {
	Character string `json:"character,omitempty" jsonschema:"character name; empty = most recently dumped character; only used to show the character's own auctions of the item"`
	Item      string `json:"item" jsonschema:"item name, name fragment or numeric item id"`
	Days      int    `json:"days,omitempty" jsonschema:"price history window in days, counted back from the newest scan (default 14)"`
}

type Trend string

const (
	TrendUnknown Trend = "unknown"
	Rising       Trend = "rising"
	Falling      Trend = "falling"
	Flat         Trend = "flat"
)

// Verdict says where the item sells for more, from the last scanned minimum after the auction cut against the
// vendor price. It is unknown without an auction price.
type Verdict string

const (
	VerdictUnknown       Verdict = "unknown"
	VerdictNoVendorPrice Verdict = "noVendorPrice"
	VerdictAuction       Verdict = "auction"
	VerdictVendor        Verdict = "vendor"
)

type Answer struct {
	Query string
	// Matches lists the candidates when the query names more than one item; Item is then empty.
	Matches []Known
	Item    Known
	// Vendor is the vendor price per unit; 0 = Profiteer never saw one.
	Vendor int64
	Realms []RealmPrice
}

// RealmPrice is what is known about the item on one realm set. Min of the scan and of a snapshot is 0 when
// unknown.
type RealmPrice struct {
	Realm   string
	Current *Scan
	History []Snapshot
	Trend   Trend
	// ChangePercent is the price change over the history, meaningful only when Trend is not unknown.
	ChangePercent float64
	SoldPerDay    float64
	HasSoldRate   bool
	Verdict       Verdict
	AfterCut      int64
	Own           []Own
}

// Resolve finds the item the query means: a numeric ID, an exact name (any case) or the only name that contains
// the text. Several candidates come back as matches, shortest name first and bounded.
func Resolve(items []Known, query string) (Known, []Known) {
	q := strings.TrimSpace(query)
	if id, err := strconv.ParseInt(q, 10, 64); err == nil && id > 0 {
		for _, k := range items {
			if k.ID == id {
				return k, nil
			}
		}
		return Known{ID: id}, nil
	}
	low := strings.ToLower(q)
	if low == "" {
		return Known{}, nil
	}
	var matches []Known
	for _, k := range items {
		switch {
		case strings.EqualFold(k.Name, q):
			return k, nil
		case strings.Contains(strings.ToLower(k.Name), low):
			matches = append(matches, k)
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if len(matches[i].Name) != len(matches[j].Name) {
			return len(matches[i].Name) < len(matches[j].Name)
		}
		return matches[i].Name < matches[j].Name
	})
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > MaxMatches {
		matches = matches[:MaxMatches]
	}
	return Known{}, matches
}

// Check resolves the item in the data and prices it on every realm that knows something about it.
func Check(d Data, q Query) Answer {
	a := Answer{Query: q.Item}
	item, matches := Resolve(d.Items, q.Item)
	if item.ID == 0 {
		a.Matches = matches
		return a
	}
	days := q.Days
	if days <= 0 {
		days = DefaultDays
	}
	a.Item, a.Vendor = item, d.Vendor[item.ID]
	for _, realm := range d.Realms {
		if p, ok := priceOn(realm, item, a.Vendor, days); ok {
			a.Realms = append(a.Realms, p)
		}
	}
	return a
}

func priceOn(realm Realm, item Known, vendor int64, days int) (RealmPrice, bool) {
	p := RealmPrice{Realm: realm.Name}
	if scan, ok := realm.Scans[item.ID]; ok {
		p.Current = &scan
	}
	p.History = windowed(realm.History[item.ID], p.Current, days)
	for _, own := range realm.Own {
		if own.Name != "" && strings.EqualFold(own.Name, item.Name) {
			p.Own = append(p.Own, own)
		}
	}
	if p.Current == nil && len(p.History) == 0 && len(p.Own) == 0 {
		return p, false
	}
	p.Trend, p.ChangePercent = trend(p.History, p.Current)
	p.SoldPerDay, p.HasSoldRate = soldPerDay(p.History)
	p.Verdict, p.AfterCut = verdict(p.Current, vendor)
	return p, true
}

// windowed keeps the snapshots inside the window ending at the newest scan or snapshot, newest first.
func windowed(history []Snapshot, current *Scan, days int) []Snapshot {
	var newest int64
	if current != nil {
		newest = current.Time
	}
	for _, s := range history {
		newest = max(newest, s.Time)
	}
	from := newest - int64(days)*86400
	var out []Snapshot
	for _, s := range history {
		if s.Time >= from {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	if len(out) > MaxHistory {
		out = out[:MaxHistory]
	}
	return out
}

// trend compares the oldest and the newest known minimum; the current scan counts as the newest when it is
// newer than the history. Snapshots without a minimum are skipped.
func trend(history []Snapshot, current *Scan) (Trend, float64) {
	var mins []int64
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Min > 0 {
			mins = append(mins, history[i].Min)
		}
	}
	if current != nil && current.Min > 0 && (len(history) == 0 || current.Time > history[0].Time) {
		mins = append(mins, current.Min)
	}
	if len(mins) < 2 {
		return TrendUnknown, 0
	}
	change := float64(mins[len(mins)-1]-mins[0]) / float64(mins[0]) * 100
	switch {
	case change > flatBand:
		return Rising, change
	case change < -flatBand:
		return Falling, change
	}
	return Flat, change
}

// soldPerDay is the summed estimated sales over the summed observed time, given only with at least minSoldSpan of
// it. Sales cannot be told from cancelled auctions, so it runs high.
func soldPerDay(history []Snapshot) (float64, bool) {
	var sold float64
	var span int64
	for _, s := range history {
		if s.HasSold && s.Dt > 0 {
			sold += s.Sold
			span += s.Dt
		}
	}
	if span < minSoldSpan {
		return 0, false
	}
	return sold / float64(span) * 86400, true
}

func verdict(current *Scan, vendor int64) (Verdict, int64) {
	if current == nil || current.Min <= 0 {
		return VerdictUnknown, 0
	}
	net := int64(float64(current.Min) * (1 - auctions.AuctionCut))
	switch {
	case vendor <= 0:
		return VerdictNoVendorPrice, net
	case net > vendor:
		return VerdictAuction, net
	}
	return VerdictVendor, net
}
