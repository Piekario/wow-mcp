// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mcpserver

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wowmcp/internal/game/charkey"
	"wowmcp/internal/game/economy"
	"wowmcp/internal/game/pricecheck"
	"wowmcp/internal/snapshot"
)

// Exports keeps the tables the player asked to export, in the server's own directory.
type Exports interface {
	Save(name string, data []byte) (path string, err error)
}

const profiteerNote = " The numbers are Profiteer's own records, read from its SavedVariables file (source says which file and how old; the game writes it on /reload and logout); the server only reads it. Needs the Profiteer addon."

// profiteerFile reads Profiteer's table; found is false when the addon has no file yet.
func (s *service) profiteerFile() (db map[string]any, source map[string]any, found bool, err error) {
	file, source, err := s.accountAddonFile(economy.File)
	if err != nil {
		return nil, nil, false, err
	}
	return snapshot.AsMap(file.Globals[economy.Global]), source, file.Found, nil
}

func (s *service) economy(character string, snap snapshot.Snapshot, args economy.Query) (map[string]any, error) {
	db, source, found, err := s.profiteerFile()
	if err != nil {
		return nil, err
	}
	out := map[string]any{"found": false}
	if found {
		report, err := economy.Apply(economy.Read(db, charkey.Of(character, snap)), args)
		if err != nil {
			return nil, err
		}
		out = economy.Render(report)
	}
	out["source"] = source
	return out, nil
}

func (s *service) price(character string, snap snapshot.Snapshot, args pricecheck.Query) (map[string]any, error) {
	db, source, found, err := s.profiteerFile()
	if err != nil {
		return nil, err
	}
	out := map[string]any{"found": false}
	if found {
		out = pricecheck.Render(pricecheck.Check(pricecheck.Read(db, charkey.Of(character, snap)), args))
	}
	out["source"] = source
	return out, nil
}

func (s *service) exportCSV(args economy.Query) (map[string]any, error) {
	if s.Exports == nil {
		return nil, errors.New("exporting is disabled: the server has no directory for exports (--export-dir)")
	}
	character, snap, err := s.load(args.Character)
	if err != nil {
		return nil, err
	}
	db, source, found, err := s.profiteerFile()
	if err != nil {
		return nil, err
	}
	if !found {
		return map[string]any{"found": false, "source": source}, nil
	}
	table, err := economy.ExportTable(economy.Read(db, charkey.Of(character, snap)), args)
	if err != nil {
		return nil, err
	}
	data, err := encodeCSV(table)
	if err != nil {
		return nil, err
	}
	path, err := s.Exports.Save(table.Name+".csv", data)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"file": path, "rows": len(table.Rows), "columns": table.Header, "source": source,
		"note": "Written in the server's own directory; an earlier export of the same view is replaced. Nothing is sent anywhere.",
	}, nil
}

func encodeCSV(table economy.Table) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(table.Header); err != nil {
		return nil, err
	}
	if err := w.WriteAll(table.Rows); err != nil {
		return nil, err
	}
	return buf.Bytes(), w.Error()
}

func (s *service) profiteerTools() []tool {
	return []tool{
		characterTool(s, "wow_economy", "Gold ledger and trade records (Profiteer)",
			"What the Profiteer addon recorded about the player's economy. view: ledger (default; gold earned and spent by day and category, for all characters of the realm), curve (the character's gold per day), auctions (the character's own auctions), inventory (scanned bags and bank with values) or recipes (recipes the character has not learned). days and limit narrow the answer. For prices of the last auction house visit seen by WowMcp itself use wow_auctions, and for the gold history from WowMcp dumps wow_gold_history; this tool is the longer record Profiteer keeps."+profiteerNote+freshness,
			func(a economy.Query) string { return a.Character },
			func(character string, snap snapshot.Snapshot, args economy.Query) (map[string]any, error) {
				return s.economy(character, snap, args)
			}),
		characterTool(s, "wow_price", "Item price check (Profiteer)",
			"The price of one item (name, name fragment or item ID) in Profiteer's auction scans: the lowest price, the vendor price, the price history of the last days with its trend, an estimated sales rate when enough was observed, and whether selling at auction beats the vendor after the auction cut. A price that was never scanned is unknown, never zero."+profiteerNote+freshness,
			func(a pricecheck.Query) string { return a.Character },
			func(character string, snap snapshot.Snapshot, args pricecheck.Query) (map[string]any, error) {
				return s.price(character, snap, args)
			}),
		{
			name: "wow_export_csv", title: "Export Profiteer records as CSV", writes: true, annotate: ownFileAdder, args: argNames[economy.Query](),
			description: "Writes one view of wow_economy (ledger, curve, auctions, inventory or recipes) as a CSV file in the server's own export directory and answers with the file path, so the player can open it in a spreadsheet. Call it only when the player asks for a file. It sends nothing anywhere and changes nothing in the game or in the game directory; an earlier export of the same view is replaced." + profiteerNote,
			add: func(server *mcp.Server, def *mcp.Tool) {
				mcp.AddTool(server, def, func(ctx context.Context, req *mcp.CallToolRequest, a economy.Query) (*mcp.CallToolResult, any, error) {
					out, err := s.exportCSV(a)
					if err != nil {
						return nil, nil, err
					}
					return textResult(out)
				})
			},
		},
	}
}
