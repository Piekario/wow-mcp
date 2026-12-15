// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package legacy

// challengeIDs are the achievements of the Legacy challenges (the ones that reward a Legacy Point), as the client of
// 1.60.1 numbers them. The IDs are the same in every client language, so they find the challenges where the reward
// text does not. Keep in sync with CHALLENGE_IDS in addon/WowMcp/AchievementCategories.lua.
var challengeIDs = map[int64]bool{
	684: true, 61499: true, 61500: true, 61501: true, 61502: true, 61503: true, 61504: true, 61989: true,
	61992: true, 61993: true, 61994: true, 61995: true, 61996: true, 61997: true, 61998: true, 61999: true,
	62000: true, 62001: true, 62002: true, 62003: true, 62004: true, 62005: true, 62006: true, 62007: true,
	62008: true, 62009: true, 62010: true, 62011: true, 62012: true, 62013: true, 62014: true, 62015: true,
	62016: true, 62017: true, 62018: true, 62019: true, 62020: true, 62021: true, 62022: true, 62023: true,
	62024: true, 62025: true, 62026: true, 62028: true, 62029: true, 62030: true, 62031: true, 62032: true,
	62033: true, 62034: true, 62035: true, 62041: true, 62042: true, 62043: true, 62044: true, 62045: true,
	62046: true, 62047: true, 62048: true, 62049: true, 62054: true, 62382: true, 63340: true, 63341: true,
	63342: true,
}
