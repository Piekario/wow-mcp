// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package releases

import "strings"

const (
	curseForgeURL = "https://www.curseforge.com/projects/1824883"
	npmURL        = "https://www.npmjs.com/package/@piekasz/wow-mcp"
	ellipsis      = "…"
)

// Announce shapes one release: notes cut at a line boundary to at most limit runes, download links
// (GitHub release, CurseForge, npm), and MentionTester for a prerelease.
func Announce(r Release, limit int) Announcement {
	notes, truncated := cutNotes(stripTitle(r.Notes, r), limit)
	return Announcement{
		Release:   r,
		Notes:     notes,
		Truncated: truncated,
		Links: []Link{
			{Label: "GitHub release", URL: r.URL},
			{Label: "CurseForge", URL: curseForgeURL},
			{Label: "npm", URL: npmURL},
		},
		MentionTester: r.Prerelease,
	}
}

// stripTitle drops a leading heading that only repeats the release tag or name.
func stripTitle(notes string, r Release) string {
	notes = strings.TrimSpace(strings.ReplaceAll(notes, "\r\n", "\n"))
	first, rest, _ := strings.Cut(notes, "\n")
	if !strings.HasPrefix(first, "#") {
		return notes
	}
	title := strings.TrimSpace(strings.TrimLeft(first, "#"))
	for _, name := range []string{r.Tag, r.Name} {
		if name != "" && (strings.EqualFold(title, name) || normalizeVersion(title) == normalizeVersion(name)) {
			return strings.TrimSpace(rest)
		}
	}
	return notes
}

func cutNotes(notes string, limit int) (string, bool) {
	if limit < 0 {
		limit = 0
	}
	if runeLen(notes) <= limit {
		return notes, false
	}
	var kept []string
	used := 0
	for _, line := range strings.Split(notes, "\n") {
		n := runeLen(line)
		if len(kept) > 0 {
			n++
		}
		if used+n > limit {
			break
		}
		kept = append(kept, line)
		used += n
	}
	if cut := strings.TrimRight(strings.Join(kept, "\n"), " \t\n"); cut != "" {
		return cut, true
	}
	first, _, _ := strings.Cut(notes, "\n")
	return cutWords(first, limit), true
}

// cutWords shortens one over-long line at a word boundary and appends an ellipsis, all within limit runes.
func cutWords(line string, limit int) string {
	if limit < 1 {
		return ""
	}
	runes := []rune(line)
	runes = runes[:limit-1]
	if i := lastSpace(runes); i > 0 {
		runes = runes[:i]
	}
	return strings.TrimRight(string(runes), " \t") + ellipsis
}

func lastSpace(runes []rune) int {
	for i := len(runes) - 1; i >= 0; i-- {
		if runes[i] == ' ' || runes[i] == '\t' {
			return i
		}
	}
	return -1
}

func runeLen(s string) int { return len([]rune(s)) }
