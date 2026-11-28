// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"wowmcp/internal/savedvars"
	"wowmcp/internal/snapshot"
)

// AddonFiles reads the SavedVariables files other addons keep next to the dump. It only reads, and never the
// .lua.bak copies the game leaves beside them.
type AddonFiles struct {
	Store *Store
}

// Account reads <account>/SavedVariables/<file>, the directory the dump is in.
func (a AddonFiles) Account(file string) (snapshot.AddonFile, error) {
	dir, err := a.savedVariablesDir()
	if err != nil {
		return snapshot.AddonFile{}, err
	}
	return a.read(dir, file)
}

// Character reads <account>/<realm>/<character>/SavedVariables/<file> for the first of the given character
// directory names that exists under any realm directory; names are compared without case.
func (a AddonFiles) Character(directories []string, file string) (snapshot.AddonFile, error) {
	dir, err := a.savedVariablesDir()
	if err != nil {
		return snapshot.AddonFile{}, err
	}
	character, err := characterDir(filepath.Dir(dir), directories)
	if err != nil || character == "" {
		return snapshot.AddonFile{}, err
	}
	return a.read(filepath.Join(character, "SavedVariables"), file)
}

func (a AddonFiles) savedVariablesDir() (string, error) {
	loc, err := a.Store.locate()
	if err != nil {
		return "", err
	}
	return filepath.Dir(loc.path), nil
}

func characterDir(accountDir string, names []string) (string, error) {
	realms, err := os.ReadDir(accountDir)
	if err != nil {
		return "", fmt.Errorf("cannot list the account directory %q: %w", accountDir, err)
	}
	for _, name := range names {
		for _, realm := range realms {
			if !realm.IsDir() || strings.EqualFold(realm.Name(), "SavedVariables") {
				continue
			}
			if dir := childDir(filepath.Join(accountDir, realm.Name()), name); dir != "" {
				return dir, nil
			}
		}
	}
	return "", nil
}

func childDir(parent, name string) string {
	children, err := os.ReadDir(parent)
	if err != nil {
		return ""
	}
	for _, child := range children {
		if child.IsDir() && strings.EqualFold(child.Name(), name) {
			return filepath.Join(parent, child.Name())
		}
	}
	return ""
}

func checkAddonFileName(file string) error {
	if file == "" || filepath.Base(file) != file || strings.ContainsAny(file, `/\`) {
		return fmt.Errorf("addon file name %q must be a bare file name", file)
	}
	if !strings.HasSuffix(strings.ToLower(file), ".lua") {
		return fmt.Errorf("addon file name %q must end in .lua", file)
	}
	return nil
}

func (a AddonFiles) read(dir, file string) (snapshot.AddonFile, error) {
	if err := checkAddonFileName(file); err != nil {
		return snapshot.AddonFile{}, err
	}
	path := filepath.Join(dir, file)
	globals, err := parseGlobals(path)
	for _, delay := range retryDelays {
		if err == nil || errors.Is(err, os.ErrNotExist) {
			break
		}
		a.Store.sleep(delay)
		globals, err = parseGlobals(path)
	}
	if errors.Is(err, os.ErrNotExist) {
		return snapshot.AddonFile{}, nil
	}
	if err != nil {
		return snapshot.AddonFile{}, fmt.Errorf("%w (after %d attempts; the game may be writing the file right now, try again in a moment)",
			err, len(retryDelays)+1)
	}
	return snapshot.AddonFile{Globals: globals, Modified: modTime(path), Found: true}, nil
}

func parseGlobals(path string) (map[string]any, error) {
	src, err := readLimited(path, MaxDumpBytes)
	if err != nil {
		return nil, err
	}
	globals, err := savedvars.Parse(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return globals, nil
}
