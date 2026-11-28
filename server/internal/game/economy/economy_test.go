// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package economy

import (
	"strings"
	"testing"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/savedvars"
	"wowmcp/internal/snapshot"
)

const fixture = `
ProfiteerDB = {
["sessions"] = 27,
["vendor"] = { [2318] = 7 },
["names"] = { [2318] = "Light Leather", [15347] = "Dark Hide", [99] = "Mystery" },
["sets"] = {
[""] = {
["lastScan"] = 1795622739,
["prices"] = { [15347] = { ["min"] = 1997 } },
["ledger"] = {
["2026-11-25"] = { ["vendorSales"] = 5080, ["repairs"] = -186 },
["2026-11-24"] = { ["quests"] = 600 },
["2026-10-01"] = { ["loot"] = 999999 },
["not a day"] = { ["loot"] = 5 },
},
["worth"] = {
["2026-11-25"] = { ["Ana Tv-"] = { ["s"] = 22237, ["e"] = 3282 }, ["Ana Bank-"] = { ["s"] = 1, ["e"] = 1 } },
["2026-10-01"] = { ["Ana Tv-"] = { ["s"] = 1, ["e"] = 2 } },
},
["myAuctions"] = { ["Ana Tv-"] = { ["t"] = 1795600000, ["items"] = {
{ ["name"] = "Fine Leather Belt", ["n"] = 1, ["ask"] = 299, ["sold"] = true },
{ ["name"] = "Dark Hide", ["n"] = 3, ["ask"] = 2100 },
} } },
["inventory"] = { ["Ana Tv-"] = { ["time"] = 1795630802,
["bags"] = { [2318] = 5, [15347] = 2, [99] = 4 }, ["bank"] = { [15347] = 3 } } },
["unlearned"] = { ["Ana Tv-"] = { ["Leatherworking"] = { { ["name"] = "Chromatic Cloak", ["id"] = 227869 } } } },
},
},
}
`

func profiteer(t *testing.T, who charkey.Identity) Data {
	t.Helper()
	vars, err := savedvars.Parse([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	return Read(snapshot.AsMap(vars[Global]), who)
}

var ana = charkey.Identity{Name: "Ana", Surname: "Tv"}

func TestLedgerWindowAndNet(t *testing.T) {
	r, err := Apply(profiteer(t, ana), Query{Days: 14})
	if err != nil {
		t.Fatal(err)
	}
	if r.Anchor != "2026-11-25" || len(r.Ledger) != 2 {
		t.Fatalf("anchor %q days %+v", r.Anchor, r.Ledger)
	}
	if r.Ledger[0].Date != "2026-11-25" || r.Ledger[0].Net() != 5080-186 || r.Net != 5080-186+600 {
		t.Errorf("newest first, net: %+v net %d", r.Ledger[0], r.Net)
	}
	if len(r.Totals) != 3 || r.Totals[0].Category != "quests" {
		t.Errorf("totals sorted by category: %+v", r.Totals)
	}
	if one, _ := Apply(profiteer(t, ana), Query{Limit: 1}); len(one.Ledger) != 1 || one.Ledger[0].Date != "2026-11-25" {
		t.Errorf("limit keeps the newest day: %+v", one.Ledger)
	}
}

func TestCurveOnlyForTheCharacter(t *testing.T) {
	r, _ := Apply(profiteer(t, ana), Query{View: ViewCurve})
	if len(r.Curves) != 1 || len(r.Curves[0].Points) != 1 || r.Curves[0].Points[0].End != 3282 {
		t.Errorf("curve: %+v", r.Curves)
	}
}

func TestInventoryPricesNeverZeroForUnknown(t *testing.T) {
	r, _ := Apply(profiteer(t, ana), Query{View: ViewInventory})
	inv := r.Inventories[0]
	if inv.ItemsTotal != 3 || inv.Unpriced != 1 || inv.TotalValue != 5*1997+5*7 {
		t.Fatalf("inventory: %+v", inv)
	}
	top := inv.Items[0]
	if top.Name != "Dark Hide" || top.Value != 5*1997 || top.Source != FromAuction {
		t.Errorf("top: %+v", top)
	}
	last := inv.Items[2]
	if last.Name != "Mystery" || last.Source != NoPrice {
		t.Errorf("unpriced item goes last: %+v", last)
	}
	m := renderHolding(last)
	if _, has := m["value"]; has {
		t.Errorf("an unknown value must be absent, not zero: %v", m)
	}
}

func TestAuctionsAndRecipes(t *testing.T) {
	d := profiteer(t, ana)
	a, _ := Apply(d, Query{View: ViewAuctions, Limit: 1})
	if len(a.Auctions) != 1 || a.Auctions[0].Total != 2 || a.Auctions[0].Sold != 1 || len(a.Auctions[0].Items) != 1 {
		t.Errorf("auctions: %+v", a.Auctions)
	}
	r, _ := Apply(d, Query{View: ViewRecipes})
	if len(r.Recipes) != 1 || r.Recipes[0].Realm != "" || r.Recipes[0].Profession != "Leatherworking" || r.RecipeTotal != 1 {
		t.Errorf("recipes: %+v", r.Recipes)
	}
}

func TestNamesakeGetsNothing(t *testing.T) {
	for _, who := range []charkey.Identity{{Name: "Ana", Surname: "Other"}, {Name: "Nobody"}} {
		d := profiteer(t, who)
		r, _ := Apply(d, Query{View: ViewInventory})
		if r.Found || len(r.Inventories) != 0 {
			t.Errorf("%+v got data: %+v", who, r)
		}
		out := Render(r)
		if out["found"] != false {
			t.Errorf("answer must say not found: %v", out)
		}
	}
	d := profiteer(t, charkey.Identity{Name: "Nobody"})
	if r, _ := Apply(d, Query{}); len(r.Ledger) != 2 {
		t.Errorf("the realm-wide ledger needs no character: %+v", r.Ledger)
	}
}

func TestUnknownViewAndEmptyFile(t *testing.T) {
	if _, err := Apply(profiteer(t, ana), Query{View: "bogus"}); err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("unknown view: %v", err)
	}
	out := Render(mustApply(t, Read(map[string]any{}, ana), Query{}))
	if out["note"] == nil || out["sourceNote"] != SourceNote {
		t.Errorf("empty file: %v", out)
	}
}

func mustApply(t *testing.T, d Data, q Query) Report {
	t.Helper()
	r, err := Apply(d, q)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRenderLedgerMoney(t *testing.T) {
	out := Render(mustApply(t, profiteer(t, ana), Query{}))
	ledger := snapshot.AsMap(out["ledger"])
	if ledger["net"] != "54s 94c" || out["sourceNote"] != SourceNote {
		t.Errorf("ledger: %v", out)
	}
}

func TestExportTable(t *testing.T) {
	d := profiteer(t, ana)
	ledger, err := ExportTable(d, Query{View: ViewLedger, Days: 30})
	if err != nil || ledger.Name != "economy_ledger" || len(ledger.Rows) != 3 || ledger.Rows[0][0] != "2026-11-25" {
		t.Errorf("ledger table: %+v %v", ledger, err)
	}
	inv, _ := ExportTable(d, Query{View: ViewInventory})
	if len(inv.Rows) != 3 || len(inv.Rows[0]) != len(inv.Header) {
		t.Fatalf("inventory table: %+v", inv)
	}
	if row := inv.Rows[2]; row[2] != "Mystery" || row[5] != "" || row[7] != "" {
		t.Errorf("unknown price is an empty cell: %v", row)
	}
	if _, err := ExportTable(d, Query{View: "bogus"}); err == nil {
		t.Error("unknown view should fail")
	}
}

func TestCutoff(t *testing.T) {
	if got := cutoff("2026-11-25", 14); got != "2026-11-12" {
		t.Errorf("cutoff %q", got)
	}
	if got := cutoff("", 14); got != "" {
		t.Errorf("no anchor, no cut: %q", got)
	}
}
