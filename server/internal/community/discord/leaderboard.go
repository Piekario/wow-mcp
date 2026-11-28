// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package discord

import "context"

func (b *Bot) handleLeaderboard(ctx context.Context, r *reply, by string) {
	r.send(message{Content: "Not available yet.", Private: true})
}
