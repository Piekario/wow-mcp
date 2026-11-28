// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package pricecheck

import (
	"testing"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/savedvars"
	"wowmcp/internal/snapshot"
)

const fixture = `
ProfiteerDB = {
["vendor"] = { [2318] = 7, [4234] = 100 },
["names"] = { [2318] = "Light Leather", [15347] = "Dark Hide", [2319] = "Medium Leather", [4234] = "Heavy Leather" },
["sets"] = { [""] = {
["prices"] = { [15347] = { ["min"] = 1997, ["ref"] = 2196, ["qty"] = 7, ["n"] = 7, ["time"] = 1795622739 },
[4234] = { ["ref"] = 90, ["time"] = 1795622739 } },
["history"] = { [15347] = {
{ ["min"] = 1800, ["qty"] = 9, ["n"] = 9, ["t"] = 1795500000 },
{ ["min"] = 1997, ["qty"] = 7, ["n"] = 7, ["t"] = 1795622739, ["sold"] = 4.5, ["dt"] = 43200 },
{ ["min"] = 1000, ["t"] = 1700000000 },
} },
["myAuctions"] = { ["Ana Tv-"] = { ["t"] = 1795600000, ["items"] = {
{ ["name"] = "Dark Hide", ["n"] = 3, ["ask"] = 2100 },
{ ["name"] = "Other", ["n"] = 1, ["ask"] = 5 },
} } },
} },
}
`

var ana = charkey.Identity{Name: "Ana", Surname: "Tv"}

func load(t *testing.T, who charkey.Identity) Data {
	t.Helper()
	vars, err := savedvars.Parse([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	return Read(snapshot.AsMap(vars[Global]), who)
}

func TestResolve(t *testing.T) {
	d := load(t, ana)
	if k, _ := Resolve(d.Items, "15347"); k.ID != 15347 || k.Name != "Dark Hide" {
		t.Errorf("id: %+v", k)
	}
	if k, _ := Resolve(d.Items, "dark hide"); k.ID != 15347 {
		t.Errorf("exact name: %+v", k)
	}
	if k, _ := Resolve(d.Items, "dark"); k.ID != 15347 {
		t.Errorf("single fragment hit: %+v", k)
	}
	k, matches := Resolve(d.Items, "leather")
	if k.ID != 0 || len(matches) != 3 || matches[0].Name != "Heavy Leather" {
		t.Errorf("ambiguous: %+v %v", k, matches)
	}
	if k, m := Resolve(d.Items, "zzz"); k.ID != 0 || len(m) != 0 {
		t.Errorf("nothing: %+v %v", k, m)
	}
}

func TestCheckPriceTrendAndRate(t *testing.T) {
	a := Check(load(t, ana), Query{Item: "Dark Hide"})
	if len(a.Realms) != 1 {
		t.Fatalf("realms: %+v", a.Realms)
	}
	p := a.Realms[0]
	if p.Current.Min != 1997 || len(p.History) != 2 || p.History[0].Time < p.History[1].Time {
		t.Errorf("window drops the old snapshot, newest first: %+v", p.History)
	}
	if p.Trend != Rising || p.SoldPerDay != 9 || !p.HasSoldRate {
		t.Errorf("trend %v rate %v", p.Trend, p.SoldPerDay)
	}
	if p.Verdict != VerdictNoVendorPrice || p.AfterCut != 1897 {
		t.Errorf("verdict %v cut %d", p.Verdict, p.AfterCut)
	}
	if len(p.Own) != 1 || p.Own[0].Count != 3 {
		t.Errorf("own auctions: %+v", p.Own)
	}
}

func TestUnknownPriceIsNotZero(t *testing.T) {
	a := Check(load(t, ana), Query{Item: "Heavy Leather"})
	p := a.Realms[0]
	if p.Verdict != VerdictUnknown || p.Trend != TrendUnknown || p.HasSoldRate {
		t.Errorf("no minimum, no verdict: %+v", p)
	}
	out := renderRealm(p)
	if _, has := snapshot.AsMap(out["current"])["min"]; has {
		t.Errorf("an unknown minimum must be absent: %v", out["current"])
	}
	none := Check(load(t, ana), Query{Item: "Light Leather"})
	if len(none.Realms) != 0 || none.Vendor != 7 {
		t.Errorf("only a vendor price: %+v", none)
	}
	if Render(none)["note"] == nil {
		t.Error("an item without scans needs a note")
	}
}

func TestVerdicts(t *testing.T) {
	for _, c := range []struct {
		min, vendor int64
		want        Verdict
	}{{100, 90, VerdictAuction}, {100, 96, VerdictVendor}, {100, 0, VerdictNoVendorPrice}, {0, 50, VerdictUnknown}} {
		if got, _ := verdict(&Scan{Min: c.min}, c.vendor); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
	if got, _ := verdict(nil, 5); got != VerdictUnknown {
		t.Errorf("no scan: %v", got)
	}
}

func TestOwnAuctionsOnlyForTheCharacter(t *testing.T) {
	a := Check(load(t, charkey.Identity{Name: "Ana", Surname: "Other"}), Query{Item: "Dark Hide"})
	if len(a.Realms[0].Own) != 0 {
		t.Errorf("a namesake sees no auctions: %+v", a.Realms[0].Own)
	}
}

func TestRenderAmbiguousAndMissing(t *testing.T) {
	d := load(t, ana)
	out := Render(Check(d, Query{Item: "leather"}))
	if len(out["matches"].([]any)) != 3 || out["sourceNote"] != SourceNote {
		t.Errorf("ambiguous: %v", out)
	}
	if Render(Check(d, Query{Item: "zzz"}))["found"] != false {
		t.Error("missing item must say not found")
	}
}
