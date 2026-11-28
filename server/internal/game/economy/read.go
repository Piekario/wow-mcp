// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package economy

import (
	"sort"
	"strconv"
	"time"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/snapshot"
)

const (
	// File and Global are where Profiteer keeps its data: an account file with one table.
	File   = "Profiteer.lua"
	Global = "ProfiteerDB"

	dayLayout = "2006-01-02"
)

// The Profiteer format is NOT verified against a real file (the addon is not installed here); it was taken from
// the tests of Alfredo Enrione's fork and is read only in this file: the table has sessions,
// vendor[itemID] = copper and names[itemID] = text shared by the account, and sets[realm] with lastScan,
// prices[itemID] = {min}, ledger[YYYY-MM-DD][category] = copper, and tables keyed by the character ("Name Surname-"):
// chars, worth[day][char] = {s, e}, myAuctions[char] = {t, items = {{name, n, ask, sold}}}, inventory[char] =
// {time, bags[itemID] = n, bank[itemID] = n}, unlearned[char][profession] = {{name, id}}.

// Read narrows ProfiteerDB to the character. A character Profiteer does not know leaves CharKey empty on every
// realm and the per-character parts empty; the realm-wide ledger is still read.
func Read(db map[string]any, who charkey.Identity) Data {
	d := Data{Vendor: intTable(db["vendor"])}
	d.Sessions, _ = snapshot.AsInt(db["sessions"])
	names := snapshot.AsMap(db["names"])
	sets := snapshot.AsMap(db["sets"])
	realms := make([]string, 0, len(sets))
	for name := range sets {
		realms = append(realms, name)
	}
	sort.Strings(realms)
	for _, name := range realms {
		if set := snapshot.AsMap(sets[name]); set != nil {
			d.Realms = append(d.Realms, readRealm(name, set, names, who))
		}
	}
	return d
}

func readRealm(name string, set, names map[string]any, who charkey.Identity) Realm {
	r := Realm{Name: name, AuctionMin: map[int64]int64{}}
	r.LastScan, _ = snapshot.AsInt(set["lastScan"])
	for key, raw := range snapshot.AsMap(set["prices"]) {
		if id, err := strconv.ParseInt(key, 10, 64); err == nil {
			r.AuctionMin[id], _ = snapshot.AsInt(snapshot.AsMap(raw)["min"])
		}
	}
	r.Ledger = readLedger(snapshot.AsMap(set["ledger"]))
	r.CharKey, _ = who.Find(characterKeys(set))
	if r.CharKey == "" {
		return r
	}
	r.Curve = readCurve(snapshot.AsMap(set["worth"]), r.CharKey)
	r.Auctions = readAuctions(snapshot.AsMap(snapshot.AsMap(set["myAuctions"])[r.CharKey]))
	r.Inventory = readInventory(snapshot.AsMap(snapshot.AsMap(set["inventory"])[r.CharKey]), names)
	r.Unlearned = readUnlearned(snapshot.AsMap(snapshot.AsMap(set["unlearned"])[r.CharKey]))
	return r
}

// characterKeys are the names Profiteer uses for characters in any of the realm set's character tables.
func characterKeys(set map[string]any) []string {
	seen := map[string]bool{}
	for _, table := range []string{"chars", "myAuctions", "inventory", "unlearned"} {
		for key := range snapshot.AsMap(set[table]) {
			seen[key] = true
		}
	}
	for _, day := range snapshot.AsMap(set["worth"]) {
		for key := range snapshot.AsMap(day) {
			seen[key] = true
		}
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func intTable(raw any) map[int64]int64 {
	out := map[int64]int64{}
	for key, value := range snapshot.AsMap(raw) {
		id, err := strconv.ParseInt(key, 10, 64)
		copper, ok := snapshot.AsInt(value)
		if err == nil && ok {
			out[id] = copper
		}
	}
	return out
}

func isDay(key string) bool {
	_, err := time.Parse(dayLayout, key)
	return err == nil
}

func readLedger(table map[string]any) []LedgerDay {
	var out []LedgerDay
	for date, raw := range table {
		if !isDay(date) {
			continue
		}
		day := LedgerDay{Date: date, Categories: map[string]int64{}}
		for category, value := range snapshot.AsMap(raw) {
			if copper, ok := snapshot.AsInt(value); ok {
				day.Categories[category] = copper
			}
		}
		out = append(out, day)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

func readCurve(worth map[string]any, charKey string) []WorthPoint {
	var out []WorthPoint
	for day, raw := range worth {
		entry, ok := snapshot.AsMap(raw)[charKey]
		if !ok || !isDay(day) {
			continue
		}
		point := WorthPoint{Day: day}
		point.Start, _ = snapshot.AsInt(snapshot.AsMap(entry)["s"])
		point.End, _ = snapshot.AsInt(snapshot.AsMap(entry)["e"])
		out = append(out, point)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Day < out[j].Day })
	return out
}

// readAuctions is nil when Profiteer saved no auctions entry for the character.
func readAuctions(entry map[string]any) *AuctionList {
	if entry == nil {
		return nil
	}
	list := &AuctionList{}
	list.Time, _ = snapshot.AsInt(entry["t"])
	for _, raw := range snapshot.AsList(entry["items"]) {
		item := snapshot.AsMap(raw)
		a := Auction{}
		a.Name, _ = item["name"].(string)
		a.Count, _ = snapshot.AsInt(item["n"])
		a.Ask, _ = snapshot.AsInt(item["ask"])
		a.Sold, _ = item["sold"].(bool)
		list.Items = append(list.Items, a)
	}
	return list
}

// readInventory is nil when Profiteer scanned no inventory of the character.
func readInventory(entry, names map[string]any) *Inventory {
	if entry == nil {
		return nil
	}
	inv := &Inventory{}
	inv.Time, _ = snapshot.AsInt(entry["time"])
	byID := map[int64]*Stack{}
	count := func(table map[string]any, bank bool) {
		for key, raw := range table {
			id, err := strconv.ParseInt(key, 10, 64)
			n, ok := snapshot.AsInt(raw)
			if err != nil || !ok {
				continue
			}
			if byID[id] == nil {
				byID[id] = &Stack{ID: id}
				byID[id].Name, _ = names[key].(string)
			}
			if bank {
				byID[id].Bank += n
			} else {
				byID[id].Bags += n
			}
		}
	}
	count(snapshot.AsMap(entry["bags"]), false)
	count(snapshot.AsMap(entry["bank"]), true)
	for _, stack := range byID {
		inv.Stacks = append(inv.Stacks, *stack)
	}
	sort.Slice(inv.Stacks, func(i, j int) bool { return inv.Stacks[i].ID < inv.Stacks[j].ID })
	return inv
}

func readUnlearned(professions map[string]any) []Recipe {
	names := make([]string, 0, len(professions))
	for name := range professions {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []Recipe
	for _, profession := range names {
		for _, raw := range snapshot.AsList(professions[profession]) {
			entry := snapshot.AsMap(raw)
			r := Recipe{Profession: profession}
			r.Name, _ = entry["name"].(string)
			r.ID, _ = snapshot.AsInt(entry["id"])
			out = append(out, r)
		}
	}
	return out
}
