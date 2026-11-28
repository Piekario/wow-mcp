// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package pricecheck

import (
	"sort"
	"strconv"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/game/economy"
	"wowmcp/internal/snapshot"
)

// The Profiteer format is NOT verified against a real file (the addon is not installed here); it was taken from
// the tests of Alfredo Enrione's fork and is read only in this file. Besides what package economy documents:
// sets[realm].prices[itemID] = {min, ref, qty, n, time} and sets[realm].history[itemID] = a list of {min, ref,
// qty, n, t, sold, dt}; a sold count is a float and comes with dt, the seconds since the previous scan.

// Read turns ProfiteerDB into typed data. The character only selects its own auctions; prices are the realm's.
func Read(db map[string]any, who charkey.Identity) Data {
	d := Data{Vendor: map[int64]int64{}}
	for key, raw := range snapshot.AsMap(db["vendor"]) {
		id, err := strconv.ParseInt(key, 10, 64)
		copper, ok := snapshot.AsInt(raw)
		if err == nil && ok {
			d.Vendor[id] = copper
		}
	}
	for key, raw := range snapshot.AsMap(db["names"]) {
		id, err := strconv.ParseInt(key, 10, 64)
		if name, _ := raw.(string); err == nil && name != "" {
			d.Items = append(d.Items, Known{ID: id, Name: name})
		}
	}
	sort.Slice(d.Items, func(i, j int) bool { return d.Items[i].ID < d.Items[j].ID })
	sets := snapshot.AsMap(db["sets"])
	realms := make([]string, 0, len(sets))
	for name := range sets {
		realms = append(realms, name)
	}
	sort.Strings(realms)
	for _, name := range realms {
		if set := snapshot.AsMap(sets[name]); set != nil {
			d.Realms = append(d.Realms, readRealm(name, set, who))
		}
	}
	return d
}

func readRealm(name string, set map[string]any, who charkey.Identity) Realm {
	r := Realm{Name: name, Scans: map[int64]Scan{}, History: map[int64][]Snapshot{}}
	for key, raw := range snapshot.AsMap(set["prices"]) {
		if id, err := strconv.ParseInt(key, 10, 64); err == nil {
			e := snapshot.AsMap(raw)
			r.Scans[id] = Scan{Min: intOf(e["min"]), Ref: intOf(e["ref"]), Qty: intOf(e["qty"]), Listings: intOf(e["n"]), Time: intOf(e["time"])}
		}
	}
	for key, raw := range snapshot.AsMap(set["history"]) {
		if id, err := strconv.ParseInt(key, 10, 64); err == nil {
			for _, row := range snapshot.AsList(raw) {
				r.History[id] = append(r.History[id], readSnapshot(snapshot.AsMap(row)))
			}
		}
	}
	r.Own = readOwn(set, who)
	return r
}

func readSnapshot(e map[string]any) Snapshot {
	s := Snapshot{Min: intOf(e["min"]), Ref: intOf(e["ref"]), Qty: intOf(e["qty"]), Listings: intOf(e["n"]), Time: intOf(e["t"])}
	if sold, ok := snapshot.AsFloat(e["sold"]); ok {
		s.Sold, s.HasSold = sold, true
		s.Dt = intOf(e["dt"])
	}
	return s
}

func readOwn(set map[string]any, who charkey.Identity) []Own {
	table := snapshot.AsMap(set["myAuctions"])
	keys := make([]string, 0, len(table))
	for key := range table {
		keys = append(keys, key)
	}
	key, ok := who.Find(keys)
	if !ok {
		return nil
	}
	entry := snapshot.AsMap(table[key])
	var out []Own
	for _, raw := range snapshot.AsList(entry["items"]) {
		item := snapshot.AsMap(raw)
		o := Own{Count: intOf(item["n"]), Ask: intOf(item["ask"]), Time: intOf(entry["t"])}
		o.Name, _ = item["name"].(string)
		o.Sold, _ = item["sold"].(bool)
		out = append(out, o)
	}
	return out
}

func intOf(v any) int64 {
	n, _ := snapshot.AsInt(v)
	return n
}

// File and Global are the same file as package economy reads.
const (
	File   = economy.File
	Global = economy.Global
)
