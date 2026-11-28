// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package card

import (
	"sort"
	"strings"
)

// Sample is what one shared dump covers.
type Sample struct {
	Class, Locale, ClientBuild string
	Level                      int64
}

// ClassCoverage counts the dumps of one class; Dumps is 0 for a class nobody has shared yet.
type ClassCoverage struct {
	Class    string
	Dumps    int
	MaxLevel int64
}

// Coverage lists every playable class (covered or not), and the languages and client builds seen, sorted.
type Coverage struct {
	Classes []ClassCoverage
	Locales []string
	Builds  []string
	Total   int
}

// playableClasses is the class list of this client, in the order the Discord class roles use.
var playableClasses = []string{"Warrior", "Paladin", "Hunter", "Rogue", "Priest", "Shaman", "Mage", "Warlock", "Druid"}

// Covered is the number of classes with at least one dump.
func (c Coverage) Covered() int { return len(c.Classes) - len(c.Missing()) }

// Missing returns the classes without a dump.
func (c Coverage) Missing() []string {
	var out []string
	for _, class := range c.Classes {
		if class.Dumps == 0 {
			out = append(out, class.Class)
		}
	}
	return out
}

// Cover summarizes the samples. Class tokens are compared case-insensitively.
func Cover(samples []Sample) Coverage {
	cov := Coverage{Total: len(samples)}
	for _, class := range playableClasses {
		cov.Classes = append(cov.Classes, ClassCoverage{Class: class})
	}
	locales, builds := map[string]bool{}, map[string]bool{}
	for _, sample := range samples {
		for i := range cov.Classes {
			if strings.EqualFold(cov.Classes[i].Class, sample.Class) {
				cov.Classes[i].Dumps++
				cov.Classes[i].MaxLevel = max(cov.Classes[i].MaxLevel, sample.Level)
			}
		}
		locales[sample.Locale], builds[sample.ClientBuild] = true, true
	}
	cov.Locales, cov.Builds = sortedValues(locales), sortedValues(builds)
	return cov
}

func sortedValues(set map[string]bool) []string {
	var out []string
	for v := range set {
		if v != "" {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}
