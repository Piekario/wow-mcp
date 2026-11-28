// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package economy

import (
	"fmt"

	"wowmcp/internal/snapshot"
)

func money(copper int64) string { return snapshot.Money(copper).String() }

func Render(r Report) map[string]any {
	out := map[string]any{"view": r.View, "sourceNote": SourceNote, "sessions": r.Sessions, "realms": renderRealms(r.Realms)}
	if len(r.Realms) == 0 {
		out["note"] = "ProfiteerDB has no realm data: Profiteer has never saved for this account."
		return out
	}
	if !r.Found && r.View != ViewLedger {
		out["found"] = false
		out["note"] = "Profiteer has no entry that can be tied to this character; the realm-wide ledger view does not need one."
		return out
	}
	switch r.View {
	case ViewLedger:
		renderLedger(out, r)
	case ViewCurve:
		out["curve"] = renderCurves(r.Curves)
	case ViewAuctions:
		out["auctions"] = renderAuctions(r.Auctions)
	case ViewInventory:
		out["inventory"] = renderInventories(r.Inventories)
	case ViewRecipes:
		out["recipes"] = renderRecipes(r)
	}
	return out
}

func renderRealms(realms []RealmSummary) []any {
	out := []any{}
	for _, realm := range realms {
		entry := map[string]any{"realm": realm.Name, "pricesKnown": realm.PricesKnown}
		if realm.LastScan > 0 {
			entry["lastScan"] = snapshot.FormatTime(realm.LastScan)
		}
		out = append(out, entry)
	}
	return out
}

func renderLedger(out map[string]any, r Report) {
	days := []any{}
	for _, day := range r.Ledger {
		categories := map[string]any{}
		for category, copper := range day.Categories {
			categories[category] = money(copper)
		}
		days = append(days, map[string]any{"date": day.Date, "categories": categories, "net": money(day.Net())})
	}
	totals := map[string]any{}
	for _, t := range r.Totals {
		totals[t.Category] = money(t.Copper)
	}
	out["ledger"] = map[string]any{
		"days": days, "windowDays": r.WindowDays, "newestDay": r.Anchor, "totals": totals, "net": money(r.Net),
		"scope": "The ledger covers every character of the realm set, not only this one.",
	}
}

func renderCurves(curves []Curve) []any {
	out := []any{}
	for _, curve := range curves {
		points := []any{}
		for _, p := range curve.Points {
			points = append(points, map[string]any{"day": p.Day, "start": money(p.Start), "end": money(p.End)})
		}
		out = append(out, map[string]any{"realm": curve.Realm, "points": points})
	}
	return out
}

func renderAuctions(lists []RealmAuctions) []any {
	out := []any{}
	for _, list := range lists {
		items := []any{}
		for _, a := range list.Items {
			items = append(items, map[string]any{"name": a.Name, "count": a.Count, "ask": money(a.Ask), "sold": a.Sold})
		}
		entry := map[string]any{"realm": list.Realm, "items": items, "total": list.Total, "sold": list.Sold}
		if list.Time > 0 {
			entry["seen"] = snapshot.FormatTime(list.Time)
		}
		out = append(out, entry)
	}
	return out
}

func renderInventories(inventories []RealmInventory) []any {
	out := []any{}
	for _, inv := range inventories {
		items := []any{}
		for _, h := range inv.Items {
			items = append(items, renderHolding(h))
		}
		entry := map[string]any{
			"realm": inv.Realm, "topItems": items, "itemsTotal": inv.ItemsTotal,
			"totalValue": money(inv.TotalValue), "unpricedItems": inv.Unpriced,
		}
		if inv.Unpriced > 0 {
			entry["valueNote"] = "totalValue counts only the items with a price; the unpriced ones have an unknown value."
		}
		if inv.Time > 0 {
			entry["scanned"] = snapshot.FormatTime(inv.Time)
		}
		out = append(out, entry)
	}
	return out
}

func renderHolding(h Holding) map[string]any {
	name := h.Name
	if name == "" {
		name = fmt.Sprintf("item %d", h.ID)
	}
	m := map[string]any{"id": h.ID, "name": name, "bags": h.Bags, "bank": h.Bank, "priceSource": string(h.Source)}
	if h.Source != NoPrice {
		m["unitPrice"] = money(h.UnitPrice)
		m["value"] = money(h.Value)
	}
	return m
}

func renderRecipes(r Report) map[string]any {
	list := []any{}
	for _, recipe := range r.Recipes {
		list = append(list, map[string]any{"realm": recipe.Realm, "profession": recipe.Profession, "name": recipe.Name, "id": recipe.ID})
	}
	return map[string]any{"recipes": list, "shown": len(r.Recipes), "total": r.RecipeTotal}
}
