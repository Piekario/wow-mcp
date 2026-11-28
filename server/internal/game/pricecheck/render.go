// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package pricecheck

import "wowmcp/internal/snapshot"

func money(copper int64) string { return snapshot.Money(copper).String() }

// put leaves an unknown price (0) out of the answer instead of showing it as free.
func put(m map[string]any, key string, copper int64) {
	if copper > 0 {
		m[key] = money(copper)
	}
}

func Render(a Answer) map[string]any {
	out := map[string]any{"query": a.Query, "sourceNote": SourceNote}
	switch {
	case a.Item.ID == 0 && len(a.Matches) == 0:
		out["found"] = false
		out["note"] = "Profiteer knows no item matching the query; its prices appear after scanning the auction house in game."
	case a.Item.ID == 0:
		list := []any{}
		for _, k := range a.Matches {
			list = append(list, map[string]any{"id": k.ID, "name": k.Name})
		}
		out["matches"] = list
		out["note"] = "Several items match; ask again with one of these names or IDs."
	default:
		renderItem(out, a)
	}
	return out
}

func renderItem(out map[string]any, a Answer) {
	out["itemId"] = a.Item.ID
	if a.Item.Name != "" {
		out["name"] = a.Item.Name
	}
	put(out, "vendorPrice", a.Vendor)
	realms := []any{}
	for _, p := range a.Realms {
		realms = append(realms, renderRealm(p))
	}
	out["realms"] = realms
	if len(a.Realms) == 0 {
		out["note"] = "Profiteer saved no auction price for this item: the price is unknown until the auction house is scanned in game."
	}
}

func renderRealm(p RealmPrice) map[string]any {
	m := map[string]any{"realm": p.Realm, "verdict": string(p.Verdict), "trend": string(p.Trend)}
	if p.Current != nil {
		m["current"] = renderScan(*p.Current)
	}
	put(m, "afterCut", p.AfterCut)
	if p.Trend != TrendUnknown {
		m["changePercent"] = snapshot.Round1(p.ChangePercent)
	}
	history := []any{}
	for _, s := range p.History {
		history = append(history, renderSnapshot(s))
	}
	m["history"] = history
	if p.HasSoldRate {
		m["estimatedSoldPerDay"] = snapshot.Round1(p.SoldPerDay)
		m["soldNote"] = "Sales cannot be told apart from cancelled auctions, so this is a rough, slightly high estimate."
	} else if len(p.History) > 0 {
		m["soldNote"] = "Not enough observed time between scans to estimate sales per day."
	}
	if len(p.Own) > 0 {
		own := []any{}
		for _, o := range p.Own {
			own = append(own, map[string]any{"count": o.Count, "ask": money(o.Ask), "sold": o.Sold, "seen": snapshot.FormatTime(o.Time)})
		}
		m["ownAuctions"] = own
	}
	return m
}

func renderScan(s Scan) map[string]any {
	m := map[string]any{"quantity": s.Qty, "listings": s.Listings}
	put(m, "min", s.Min)
	put(m, "reference", s.Ref)
	if s.Time > 0 {
		m["scanned"] = snapshot.FormatTime(s.Time)
	}
	return m
}

func renderSnapshot(s Snapshot) map[string]any {
	m := map[string]any{"quantity": s.Qty, "listings": s.Listings}
	put(m, "min", s.Min)
	put(m, "reference", s.Ref)
	if s.Time > 0 {
		m["time"] = snapshot.FormatTime(s.Time)
	}
	if s.HasSold {
		m["sold"] = snapshot.Round1(s.Sold)
		m["intervalSeconds"] = s.Dt
	}
	return m
}
