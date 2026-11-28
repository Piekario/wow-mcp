// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package intake

import "fmt"

// Reasons are shown to the poster. They never quote the file, which may hold the very names being protected.
var (
	reasonAccepted       = "This anonymized dump passed the privacy check and can be kept."
	reasonTooLarge       = fmt.Sprintf("The file is larger than %d MB, so it was not checked.", MaxFileBytes>>20)
	reasonNotADump       = "This file is not a wow-mcp dump."
	reasonSavedVariables = "This is a raw SavedVariables file that can contain character, guild and friend names; share it with wow_share_dump instead."
	reasonRawJSON        = "This looks like a dump that was never anonymized and can contain names; share it with wow_share_dump instead."
	reasonUnreadable     = "This file claims to be a shared dump, but it could not be read as a complete one."
	reasonVersion        = "This shared dump has a format version this bot cannot check, so it cannot be kept."
	reasonExtraFields    = "This shared dump has fields that wow_share_dump never writes, so it was edited after it was written."
	reasonUnknownSection = "This shared dump has a section without privacy rules, so it was edited after it was written."
	reasonChanged        = "Anonymizing this shared dump again changes it, so it was edited or written by an older version; share it again with wow_share_dump."
)
