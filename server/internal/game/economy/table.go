// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package economy

import (
	"sort"
	"strconv"
)

// ExportLimit is the row cap of an export when the query sets none.
const ExportLimit = 100000

// Table is a view as rows of text for a CSV file. Money is copper; a value that is not known is an empty cell.
type Table struct {
	Name   string
	Header []string
	Rows   [][]string
}

// ExportTable builds the rows of the query's view. Nothing is written here.
func ExportTable(d Data, q Query) (Table, error) {
	if q.Limit <= 0 {
		q.Limit = ExportLimit
	}
	r, err := Apply(d, q)
	if err != nil {
		return Table{}, err
	}
	t := Table{Name: "economy_" + r.View}
	switch r.View {
	case ViewLedger:
		t.Header = []string{"date", "category", "copper"}
		t.Rows = ledgerRows(r)
	case ViewCurve:
		t.Header = []string{"realm", "day", "startCopper", "endCopper"}
		t.Rows = curveRows(r)
	case ViewAuctions:
		t.Header = []string{"realm", "item", "count", "askCopper", "sold"}
		t.Rows = auctionRows(r)
	case ViewInventory:
		t.Header = []string{"realm", "itemId", "name", "bags", "bank", "unitPriceCopper", "priceSource", "valueCopper"}
		t.Rows = inventoryRows(r)
	case ViewRecipes:
		t.Header = []string{"realm", "profession", "recipeId", "name"}
		t.Rows = recipeRows(r)
	}
	return t, nil
}

func num(n int64) string { return strconv.FormatInt(n, 10) }

func ledgerRows(r Report) [][]string {
	var rows [][]string
	for _, day := range r.Ledger {
		categories := make([]string, 0, len(day.Categories))
		for category := range day.Categories {
			categories = append(categories, category)
		}
		sort.Strings(categories)
		for _, category := range categories {
			rows = append(rows, []string{day.Date, category, num(day.Categories[category])})
		}
	}
	return rows
}

func curveRows(r Report) [][]string {
	var rows [][]string
	for _, curve := range r.Curves {
		for _, p := range curve.Points {
			rows = append(rows, []string{curve.Realm, p.Day, num(p.Start), num(p.End)})
		}
	}
	return rows
}

func auctionRows(r Report) [][]string {
	var rows [][]string
	for _, list := range r.Auctions {
		for _, a := range list.Items {
			rows = append(rows, []string{list.Realm, a.Name, num(a.Count), num(a.Ask), strconv.FormatBool(a.Sold)})
		}
	}
	return rows
}

func inventoryRows(r Report) [][]string {
	var rows [][]string
	for _, inv := range r.Inventories {
		for _, h := range inv.Items {
			unit, value := "", ""
			if h.Source != NoPrice {
				unit, value = num(h.UnitPrice), num(h.Value)
			}
			rows = append(rows, []string{inv.Realm, num(h.ID), h.Name, num(h.Bags), num(h.Bank), unit, string(h.Source), value})
		}
	}
	return rows
}

func recipeRows(r Report) [][]string {
	var rows [][]string
	for _, recipe := range r.Recipes {
		rows = append(rows, []string{recipe.Realm, recipe.Profession, num(recipe.ID), recipe.Name})
	}
	return rows
}
