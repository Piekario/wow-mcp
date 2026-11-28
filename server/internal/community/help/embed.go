// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package help

import "embed"

//go:embed topics/*.md tools/*.md
var answers embed.FS
