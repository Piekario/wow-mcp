// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package items

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode"

	"wowmcp/internal/snapshot"
)

// Player stat weights for wow_compare_item. The server has no built-in class builds (the trees and
// items of Forever differ from the classic ones): weights come from the weights argument or from the
// weights.json file next to the goals file, which the player writes themselves.

// Weights is the weight of each stat: name -> multiplier. Names are compared ignoring case, spaces
// and special characters, so "attackPower" and "Attack Power" are the same stat.
type Weights map[string]float64

// WeightsStore is the port to the weights file (implemented by storage.OwnFile); read-only.
type WeightsStore interface {
	// Read returns the file content; (nil, nil) when it does not exist.
	Read() ([]byte, error)
	// Where gives the file path (for messages).
	Where() string
}

// weightsFile is the shape of the weights.json file:
//
//	{"characters": {"SampleHero": {"agility": 1, "attackPower": 0.5}}, "classes": {"HUNTER": {"agility": 1}}}
type weightsFile struct {
	Characters map[string]Weights `json:"characters"`
	Classes    map[string]Weights `json:"classes"`
}

// ResolveWeights picks the weights for a character from the file: the entry under its full character key, then the
// entry under its name (or name and realm), then the class entry. A name several characters of the dump share (Forever
// shows every character of an account under one name) names nobody, so that entry is skipped and note says how to
// key it. Returns the source description; no weights and an empty source when the file has none for this character.
func ResolveWeights(store WeightsStore, sc Scoring, s snapshot.Snapshot) (w Weights, source, note string, err error) {
	if store == nil {
		return nil, "", "", nil
	}
	data, err := store.Read()
	if err != nil {
		return nil, "", "", fmt.Errorf("cannot read the weights file %q: %w", store.Where(), err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil, "", "", nil
	}
	var file weightsFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, "", "", fmt.Errorf("the weights file %q is corrupt (%v)", store.Where(), err)
	}
	who := readIdentity(s)
	if w, _, ok := lookupFold(file.Characters, sc.Key); ok {
		return w, fmt.Sprintf("%s (character)", store.Where()), "", nil
	}
	if w, entry, ok := lookupFold(file.Characters, nameForms(sc.Key, who.Name)...); ok {
		if !sc.Namesakes {
			return w, fmt.Sprintf("%s (character)", store.Where()), "", nil
		}
		note = fmt.Sprintf("the %q entry of %s is not used: several characters share that name. Rename the entry to the full character key %q to give it to this character",
			entry, store.Where(), sc.Key)
	}
	if w, _, ok := lookupFold(file.Classes, who.ClassToken, who.Class); ok {
		return w, fmt.Sprintf("%s (class)", store.Where()), note, nil
	}
	return nil, "", note, nil
}

// nameForms are the ways a weights file names a character short of its full key: "Name-Realm" and "Name".
func nameForms(key, dumpName string) []string {
	k := snapshot.ParseKey(key)
	forms := []string{k.Name, dumpName}
	if k.Realm != "" {
		forms = append([]string{k.Name + "-" + k.Realm}, forms...)
	}
	return forms
}

// lookupFold looks for a key from a list of candidates, case-insensitive, and says which entry matched.
func lookupFold(m map[string]Weights, candidates ...string) (Weights, string, bool) {
	for _, cand := range candidates {
		if cand == "" {
			continue
		}
		for k, w := range m {
			if strings.EqualFold(k, cand) {
				return w, k, true
			}
		}
	}
	return nil, "", false
}

// normStat reduces a stat name to a comparable form: lowercase without spaces and special characters.
func normStat(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// validate rejects weights that are not finite numbers.
func (w Weights) validate() error {
	for stat, v := range w {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("the weight of stat %q is not a finite number", stat)
		}
	}
	return nil
}

// score computes the sum of delta[stat] * weight for stats that have a weight; the rest go to unweighted.
func (w Weights) score(delta map[string]float64) (score float64, unweighted []string) {
	norm := map[string]float64{}
	for stat, v := range w {
		norm[normStat(stat)] = v
	}
	for stat, d := range delta {
		if weight, ok := norm[normStat(stat)]; ok {
			score += d * weight
		} else {
			unweighted = append(unweighted, stat)
		}
	}
	return math.Round(score*10) / 10, unweighted
}

// ChooseWeights picks the stat weights: from the query argument, or from weights.json when it is absent.
// An error is returned only when the argument weights are bad; a file problem (corrupt, unreadable)
// goes into note, because it should not break the comparison; so does a skipped entry, which can come with class
// weights. Empty weights mean "no weights".
func ChooseWeights(arg map[string]float64, sc Scoring, s snapshot.Snapshot) (w Weights, source, note string, err error) {
	if len(arg) > 0 {
		w = Weights(arg)
		if err := w.validate(); err != nil {
			return nil, "", "", err
		}
		return w, "argument weights", "", nil
	}
	w, source, note, ferr := ResolveWeights(sc.Store, sc, s)
	if ferr != nil {
		return nil, "", ferr.Error(), nil
	}
	if err := w.validate(); err != nil {
		return nil, "", err.Error(), nil
	}
	return w, source, note, nil
}
