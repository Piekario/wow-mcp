// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package mcpserver

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wowmcp/internal/sharedump"
	"wowmcp/internal/shareupload"
	"wowmcp/internal/snapshot"
)

// Shares keeps the anonymized dumps the player asked for: one file per call, in the server's own directory.
type Shares interface {
	Save(name string, data []byte) (path string, err error)
	Read(name string) ([]byte, error)
}

// Sender sends a shared dump to the project's upload endpoint and says where it was published.
type Sender interface {
	Send(ctx context.Context, dump []byte, note string) (shareupload.Receipt, error)
}

// shareDumpTool writes an anonymized copy of one character's dump for the player to review and publish themselves.
func (s *service) shareDumpTool() tool {
	return tool{
		name: "wow_share_dump", title: "Share an anonymized dump", writes: true, annotate: ownFileAdder, args: argNames[characterArgs](),
		description: "Writes an anonymized copy of the character's latest dump to a file in the server's own directory, so the player can share it with the wow-mcp project and help it support their class, client version and language. " +
			"Names of the character, realm, guild, guild members, friends, group members and mail senders are replaced or removed, together with the note, macro bodies and mail subjects; class, race, level, client version, language, all game data and the /mcp probe result stay. " +
			"This tool sends NOTHING anywhere. The answer gives the file path, what was removed and kept, and the address of the issue form the player can attach the file to after reading it; after reading it the player may also ask to send it with wow_send_shared_dump. " +
			"Call it only when the player asks to share or export a dump; it changes nothing in the game or in the game directory.",
		add: func(server *mcp.Server, def *mcp.Tool) {
			mcp.AddTool(server, def, func(ctx context.Context, req *mcp.CallToolRequest, a characterArgs) (*mcp.CallToolResult, any, error) {
				db, err := s.loadDatabase()
				if err != nil {
					return nil, nil, err
				}
				out, err := ShareDump(db, a.Character, s.Version, s.Shares)
				if err != nil {
					return nil, nil, err
				}
				return textResult(out)
			})
		},
	}
}

// ShareDump anonymizes the dump of one character (empty name = most recently dumped) and saves it. Shared by the
// tool and the --share-dump command.
func ShareDump(db *snapshot.Database, character, serverVersion string, shares Shares) (map[string]any, error) {
	if shares == nil {
		return nil, fmt.Errorf("sharing is disabled: the server has no directory for shared dumps (--share-dir)")
	}
	key, snap, err := db.Lookup(character)
	if err != nil {
		return nil, err
	}
	shared, name, data, err := sharedump.Export(key, snap, serverVersion)
	if err != nil {
		return nil, err
	}
	path, err := shares.Save(name, data)
	if err != nil {
		return nil, fmt.Errorf("cannot write the shared dump: %w", err)
	}
	return sharedump.Answer(shared, path), nil
}

type sendArgs struct {
	File      string `json:"file" jsonschema:"the file name wow_share_dump wrote (only the name, from its answer), e.g. wow-mcp-dump-warlock-31-enUS-20261124-161500.json"`
	Confirmed bool   `json:"confirmed,omitempty" jsonschema:"true only when the player said in this conversation that they read the file and want it published"`
	Note      string `json:"note,omitempty" jsonschema:"optional words from the player for the issue (what was wrong for their class), published as written; at most 1000 characters"`
}

// sendSharedDumpTool sends a file wow_share_dump wrote, unchanged, after the player agreed.
func (s *service) sendSharedDumpTool() tool {
	return tool{
		name: "wow_send_shared_dump", title: "Send a shared dump to the project", annotate: publisher, args: argNames[sendArgs](),
		description: "Sends an anonymized dump written by wow_share_dump to the wow-mcp project's upload endpoint, which checks the anonymization again and publishes it in a PUBLIC GitHub issue (the file as a linked gist), so nobody needs a GitHub account. " +
			"This is the server's only network connection. Call it ONLY after the player read the file and said they want it published, and pass confirmed=true; never on your own initiative. " +
			"The file is sent exactly as it is on disk. The answer gives the issue address; when the endpoint refuses or cannot be reached, it gives the issue form to attach the file by hand instead.",
		add: func(server *mcp.Server, def *mcp.Tool) {
			mcp.AddTool(server, def, func(ctx context.Context, req *mcp.CallToolRequest, a sendArgs) (*mcp.CallToolResult, any, error) {
				out, err := SendSharedDump(ctx, s.Shares, s.Sender, a.File, a.Note, a.Confirmed)
				if err != nil {
					return nil, nil, err
				}
				return textResult(out)
			})
		},
	}
}

// SendSharedDump sends one file from the shared dumps directory. Shared by the tool and the --share-dump --send command.
func SendSharedDump(ctx context.Context, shares Shares, sender Sender, file, note string, confirmed bool) (map[string]any, error) {
	if !confirmed {
		return nil, fmt.Errorf("nothing was sent: the player has to read the file and agree first (confirmed=true)")
	}
	if shares == nil || sender == nil {
		return nil, fmt.Errorf("sending is disabled (--share-endpoint is empty); attach the file to the issue form instead: %s", sharedump.IssueURL)
	}
	data, err := shares.Read(file)
	if err != nil {
		return nil, fmt.Errorf("cannot read the shared dump %q: %w", file, err)
	}
	receipt, err := sender.Send(ctx, data, note)
	if err != nil {
		return nil, fmt.Errorf("%w; nothing was published, so the file can be attached to the issue form instead: %s", err, sharedump.IssueURL)
	}
	return map[string]any{"issue": receipt.Issue, "alreadySent": receipt.Duplicate, "file": file}, nil
}
