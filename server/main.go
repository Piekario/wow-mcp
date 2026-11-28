// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

// wow-mcp: a local MCP server that reads the character state saved by the
// WowMcp addon in WoW SavedVariables and exposes it as tools.
//
// The server never touches the game process and only reads one text file from
// the WTF directory of the game. The only thing it writes is the snapshot history
// in its own directory (by default "history" next to wow-mcp.exe, or in <user config>/wow-mcp
// when the exe directory is not writable), from which it computes changes between snapshots, the goals file and,
// when the player asks for one, an anonymized copy of a dump to share. Its only network connection sends such a copy
// to the project's upload endpoint, and only after the player agreed (wow_send_shared_dump, --share-dump --send).
//
// Launch (done by the MCP client, e.g. your MCP client):
//
//	wow-mcp.exe --wow-dir "<path to World of Warcraft>"
//
// This file is only the composition root: flags, wiring dependencies, --check, --share-dump and --version.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"wowmcp/internal/ledger"
	"wowmcp/internal/mcpserver"
	"wowmcp/internal/sharedump"
	"wowmcp/internal/shareupload"
	"wowmcp/internal/snapshot"
	"wowmcp/internal/storage"
)

const (
	serverName    = "wow-mcp"
	serverVersion = "0.23.0"
	watchInterval = 5 * time.Second
)

func main() {
	wowDir := flag.String("wow-dir", os.Getenv("WOW_DIR"),
		`game directory, e.g. "<path to World of Warcraft>" (can also be set with the WOW_DIR environment variable); every client folder in it (_retail_, _classic_era_, _forever_...) is searched and the newest dump wins`)
	client := flag.String("client", os.Getenv("WOW_CLIENT"),
		`read only this client folder of the game directory, e.g. "_classic_era_" or "forever" (can also be set with WOW_CLIENT); empty = all`)
	account := flag.String("account", os.Getenv("WOW_ACCOUNT"),
		`pin one account folder under WTF/Account (e.g. "MYACCOUNT"; can also be set with WOW_ACCOUNT); empty = the account whose dump was modified most recently, and wow_status / wow_doctor name it and the others`)
	file := flag.String("file", "",
		"full path to WowMcp.lua; skips searching the game directory")
	check := flag.Bool("check", false,
		"check that the dump file can be found and read, print a summary and exit")
	historyDir := flag.String("history-dir", defaultHistoryDir(),
		`snapshot history directory (server-only, never inside the game directory; by default next to the exe, or in <user config>/wow-mcp when the exe directory is not writable; a relative path is resolved from that server directory); "" disables history`)
	historyKeep := flag.Int("history-keep", 50, "how many of the latest snapshots to keep per character")
	historyMaxMB := flag.Int("history-max-mb", 200,
		"size limit of one character's history in MB (oldest snapshots go first, the newest stays); 0 = no limit")
	historyCompressDays := flag.Int("history-compress-days", storage.DefaultCompressDays,
		"snapshots older than this many days are gzip-compressed (reading works as before); a negative value disables compression")
	logPath := flag.String("log", "",
		"file the server appends errors and startup information to (a relative path is resolved from the server directory: the exe directory, or <user config>/wow-mcp when it is not writable; never inside the game directory)")
	goalsFile := flag.String("goals-file", "",
		"goals file (wow_goal_set); defaults to goals.json next to the history directory (a relative path is resolved from the server directory; never inside the game directory). The server also reads an optional weights.json next to it")
	share := defineShareFlags()
	maxResponseKB := flag.Int("max-response-kb", mcpserver.DefaultMaxResponseKB,
		"limit of one tool answer in KB: a bigger answer is replaced by a compact envelope with a hint on how to ask for less; 0 = no limit")
	staleMinutes := flag.Int("stale-minutes", 120, "after how many minutes tools warn that the snapshot is stale; 0 disables")
	version := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *version {
		fmt.Println(serverName, serverVersion)
		return
	}

	*historyDir = storage.ResolveBeside(*historyDir, ownDir())
	goalsPath := resolveGoalsFile(*goalsFile, *historyDir)
	// The server writes nothing in the game directory: the one given with --wow-dir and the one --file points into.
	gameDirs := []string{*wowDir, storage.GameDirOf(*file)}
	closeLog, err := setupLogging(*logPath, *historyDir, gameDirs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
	defer closeLog()

	fresh := snapshot.Freshness{Now: time.Now, StaleAfter: time.Duration(*staleMinutes) * time.Minute}
	store := &storage.Store{WowDir: *wowDir, Client: *client, File: *file, Account: *account}
	history := newHistory(*historyDir, *historyKeep, *historyMaxMB, *historyCompressDays)

	sharePath := resolveShareDir(*share.dir, *historyDir)
	exportPath := resolveOwnDir(*share.exportDir, *historyDir, "exports")
	err = requireOutsideGame(gameDirs, map[string]string{
		"goals file (--goals-file)": goalsPath, "directory for shared dumps (--share-dir)": sharePath,
		"directory for exports (--export-dir)": exportPath,
	})
	switch {
	case err != nil:
	case *check:
		err = runCheck(store, history, fresh)
	case *share.dump:
		err = share.run(store, sharePath)
	default:
		log.Printf("start: version %s, game directory %q, client %q, history %q", serverVersion, *wowDir, *client, *historyDir)
		if *share.auto {
			log.Printf("auto-share is on: new anonymized dumps go to %s and are published without being read first", *share.endpoint)
		}
		err = serve(store, history, fresh, goalsPath, func(c *mcpserver.Config) {
			c.MaxResponseKB = *maxResponseKB
			withShares(sharePath)(c)
			withExports(exportPath)(c)
			c.Sender = newSender(*share.endpoint)
			c.AutoShare = *share.auto
		})
	}
	if err != nil {
		log.Print("ERROR: ", err)
		closeLog()
		os.Exit(1)
	}
}

// newHistory is the dump history in the given directory; nil when history is disabled ("").
func newHistory(dir string, keep, maxMB, compressDays int) *storage.History {
	if dir == "" {
		return nil
	}
	return storage.NewHistory(dir, keep, storage.WithMaxMB(maxMB), storage.WithCompressDays(compressDays))
}

// requireOutsideGame checks the paths the server will write to: none may lie inside the game directory.
func requireOutsideGame(gameDirs []string, paths map[string]string) error {
	for what, path := range paths {
		if err := storage.RequireOutside(what, path, gameDirs...); err != nil {
			return err
		}
	}
	return nil
}

// serve runs the MCP server on stdio. With history it also opens the long history database and starts the watcher
// that records every save of the dump file between tool calls.
func serve(store *storage.Store, history *storage.History, fresh snapshot.Freshness, goalsPath string, settings func(*mcpserver.Config)) error {
	options := []func(*mcpserver.Config){settings}
	if history != nil {
		long, closeLedger := withLedger(history.Dir)
		defer closeLedger()
		options = append(options, long)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	if history != nil {
		go mcpserver.Watch(ctx, serverConfig(store, history, fresh, goalsPath, options...), watchInterval)
	}
	return newServer(store, history, fresh, goalsPath, options...).Run(ctx, &mcp.StdioTransport{})
}

// setupLogging sends the standard log to stderr (stdout belongs to the MCP protocol) and, when
// --log is given, to a file as well. It rejects paths inside the game directory: the server writes nothing there.
// The same rule applies to the history directory. It returns a function that closes the log file.
func setupLogging(logPath, historyDir string, gameDirs []string) (closeLog func(), err error) {
	log.SetPrefix(serverName + ": ")
	log.SetOutput(os.Stderr)
	closeLog = func() {}

	if err := storage.RequireOutside("history directory (--history-dir)", historyDir, gameDirs...); err != nil {
		return closeLog, err
	}
	if logPath == "" {
		return closeLog, nil
	}
	logPath = storage.ResolveBeside(logPath, ownDir())
	if err := storage.RequireOutside("log file (--log)", logPath, gameDirs...); err != nil {
		return closeLog, err
	}
	f, err := storage.OpenAppend(logPath)
	if err != nil {
		return closeLog, fmt.Errorf("cannot open log file %q: %w", logPath, err)
	}
	log.SetOutput(io.MultiWriter(os.Stderr, f))
	return func() { f.Close() }, nil
}

// resolveGoalsFile picks the goals file: the given one (a relative path is resolved from the exe directory) or goals.json next to
// the history directory, or next to the exe when there is no history. The weights.json file lives in the same directory.
func resolveGoalsFile(flagValue, historyDir string) string {
	if flagValue != "" {
		return storage.ResolveBeside(flagValue, ownDir())
	}
	dir := ownDir()
	if historyDir != "" {
		dir = filepath.Dir(historyDir)
	}
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "goals.json")
}

// resolveShareDir picks the directory for shared dumps: the given one (a relative path is resolved from the server
// directory) or "shared" next to the history directory, or in the server directory when there is no history.
func resolveShareDir(flagValue, historyDir string) string {
	return resolveOwnDir(flagValue, historyDir, "shared")
}

// resolveOwnDir is a directory the server writes to: the given one, or name next to the history directory.
func resolveOwnDir(flagValue, historyDir, name string) string {
	if flagValue != "" {
		return storage.ResolveBeside(flagValue, ownDir())
	}
	dir := ownDir()
	if historyDir != "" {
		dir = filepath.Dir(historyDir)
	}
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, name)
}

// withExports gives the server the directory wow_export_csv writes to; "" leaves exporting off.
func withExports(dir string) func(*mcpserver.Config) {
	return func(c *mcpserver.Config) {
		if dir != "" {
			c.Exports = storage.ShareDir{Dir: dir}
		}
	}
}

// withShares gives the server the directory wow_share_dump writes to; "" leaves sharing off.
func withShares(dir string) func(*mcpserver.Config) {
	return func(c *mcpserver.Config) {
		if dir != "" {
			c.Shares, c.ShareDir = storage.ShareDir{Dir: dir}, dir
		}
	}
}

// runShareDump writes the anonymized dump and prints where it is, what was removed and how to share it (--share-dump).
// It returns the file name.
func runShareDump(w io.Writer, store *storage.Store, character, dir string) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("no directory for shared dumps: give one with --share-dir")
	}
	db, err := store.Load()
	if err != nil {
		return "", err
	}
	answer, err := mcpserver.ShareDump(db, character, serverVersion, storage.ShareDir{Dir: dir})
	if err != nil {
		return "", err
	}
	path, _ := answer["file"].(string)
	fmt.Fprintln(w, "Anonymized dump written to:", path)
	printList(w, "Removed or replaced:", sharedump.Removed)
	printList(w, "Kept:", sharedump.Kept)
	fmt.Fprintln(w, "Nothing was sent anywhere. Read the file, and if you want to share it, attach it to a new issue:")
	fmt.Fprintln(w, " ", sharedump.IssueURL)
	return filepath.Base(path), nil
}

// shareFlags are the flags of --share-dump and of sending a shared dump.
type shareFlags struct {
	dir, character, endpoint, exportDir *string
	dump, send, auto                    *bool
}

func defineShareFlags() shareFlags {
	return shareFlags{
		exportDir: flag.String("export-dir", "", "directory for CSV exports (wow_export_csv); defaults to exports next to the history directory (a relative path is resolved from the server directory; never inside the game directory)"),
		dir: flag.String("share-dir", "",
			"directory for anonymized dumps (wow_share_dump, --share-dump); defaults to shared next to the history directory (a relative path is resolved from the server directory; never inside the game directory)"),
		dump: flag.Bool("share-dump", false,
			"write an anonymized copy of the latest dump into --share-dir, print what was removed and exit; nothing is uploaded unless --send is given and you type yes"),
		character: flag.String("share-character", "",
			"character for --share-dump; empty = the most recently dumped character"),
		send: flag.Bool("send", false,
			"with --share-dump: after writing the file, ask whether to send it to the project's upload endpoint, which publishes it in a public GitHub issue; nothing is sent without typing yes"),
		auto: flag.Bool("auto-share", false,
			"send a new anonymized dump to the project by itself (from the save watcher) when it adds something new or once a week per character; off by default, nothing is read by a person before it is published"),
		endpoint: flag.String("share-endpoint", shareupload.DefaultEndpoint,
			"upload endpoint for --send and wow_send_shared_dump; empty turns sending off"),
	}
}

// run writes the anonymized dump and, with --send, offers to send it (--share-dump).
func (f shareFlags) run(store *storage.Store, dir string) error {
	name, err := runShareDump(os.Stdout, store, *f.character, dir)
	if err != nil || !*f.send {
		return err
	}
	return offerToSend(os.Stdin, os.Stdout, storage.ShareDir{Dir: dir}, newSender(*f.endpoint), name)
}

// newSender is the upload client for the endpoint; nil when sending is off.
func newSender(endpoint string) mcpserver.Sender {
	if endpoint == "" {
		return nil
	}
	return shareupload.New(endpoint, serverName+"/"+serverVersion)
}

// offerToSend asks on the terminal before sending the file just written (--share-dump --send).
func offerToSend(in io.Reader, w io.Writer, shares storage.ShareDir, sender mcpserver.Sender, name string) error {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Read the file first. Sending publishes it in a PUBLIC GitHub issue of the wow-mcp project.")
	fmt.Fprint(w, "Type yes to send it now, anything else to keep it only on your disk: ")
	line, _ := bufio.NewReader(in).ReadString('\n')
	if !strings.EqualFold(strings.TrimSpace(line), "yes") {
		fmt.Fprintln(w, "Not sent.")
		return nil
	}
	answer, err := mcpserver.SendSharedDump(context.Background(), shares, sender, name, "", true)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "Sent. Thank you! The issue:", answer["issue"])
	return nil
}

func printList(w io.Writer, title string, lines []string) {
	fmt.Fprintln(w, title)
	for _, line := range lines {
		fmt.Fprintln(w, "  -", line)
	}
}

// newServer assembles the MCP server from the snapshot store and the freshness policy. Shared by main and tests.
// An empty goalsPath means goals are disabled. Options adjust the configuration (e.g. the response size limit).
func newServer(store *storage.Store, history *storage.History, fresh snapshot.Freshness, goalsPath string, options ...func(*mcpserver.Config)) *mcp.Server {
	return mcpserver.New(serverConfig(store, history, fresh, goalsPath, options...))
}

func serverConfig(store *storage.Store, history *storage.History, fresh snapshot.Freshness, goalsPath string, options ...func(*mcpserver.Config)) mcpserver.Config {
	cfg := mcpserver.Config{Name: serverName, Version: serverVersion, Snapshots: store, Freshness: fresh}
	cfg.AddonFiles = storage.AddonFiles{Store: store}
	if goalsPath != "" {
		cfg.Goals = storage.OwnFile{Path: goalsPath}
		cfg.GoalsFile = goalsPath
		cfg.Weights = storage.OwnFile{Path: filepath.Join(filepath.Dir(goalsPath), "weights.json")}
	}
	if history != nil && history.Dir != "" {
		cfg.History, cfg.HistoryDir = history, history.Dir
	}
	for _, option := range options {
		option(&cfg)
	}
	return cfg
}

// runCheck prints where the snapshot is read from, which characters it contains and how old the data is (--check).
func runCheck(store *storage.Store, history *storage.History, fresh snapshot.Freshness) error {
	db, err := store.Load()
	if err != nil {
		return err
	}
	history.Record(db)
	fmt.Println("File:", db.Path)
	fmt.Println("Modified:", db.ModTime.Format("2006-01-02 15:04:05"))
	if db.Account != "" {
		fmt.Println("Account:", db.Account)
		if len(db.OtherAccounts) > 0 {
			fmt.Println("Other accounts with a dump:", strings.Join(db.OtherAccounts, ", "), "(pin one with --account)")
		}
	}
	for _, name := range db.CharacterNames() {
		meta := fresh.SnapshotMeta(name, db.Characters[name])
		fmt.Printf("Character: %s, snapshot: %v\n", name, meta["dumpedAt"])
		if w, ok := meta["warning"]; ok {
			fmt.Println("  Warning:", w)
		}
	}
	if history != nil {
		fmt.Println("History:", history.Dir)
	}
	return nil
}

// withLedger opens the long history database, history.db inside the history directory (so never in the game
// directory), and returns the option that gives it to the server. When it cannot be opened the server runs without it.
func withLedger(historyDir string) (option func(*mcpserver.Config), closeLedger func()) {
	err := os.MkdirAll(historyDir, 0o755)
	var long *ledger.Ledger
	if err == nil {
		long, err = ledger.Open(filepath.Join(historyDir, "history.db"))
	}
	if err != nil {
		log.Print("the long history is off, the dump history still works: ", err)
		return func(*mcpserver.Config) {}, func() {}
	}
	return func(c *mcpserver.Config) { c.Ledger = long }, func() { long.Close() }
}

// exeDir is the directory of the server executable; "" when it cannot be determined.
func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exe)
}

// ownDir is the server's own directory: next to the executable when it is writable, otherwise <user config>/wow-mcp.
func ownDir() string { return storage.DefaultDir(exeDir(), os.UserConfigDir) }

// defaultHistoryDir is the "history" directory in the server's own directory.
func defaultHistoryDir() string {
	dir := ownDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "history")
}
