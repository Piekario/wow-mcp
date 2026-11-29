-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- The saved auction prices of the auctions section: prices accumulate between visits (the latest observation wins),
-- seen keeps several last minimums to judge the trend, and the longest-unseen items fall off.

local _, ns = ...
local AuctionItems = ns.AuctionItems

local AuctionPrices = {}
ns.AuctionPrices = AuctionPrices

local AUCTION_MAX_ITEMS = 400
local AUCTION_MAX_SEEN = 5
local SAME_VISIT_SECONDS = 600

function AuctionPrices.section()
    local current = ns.Snapshot.current()
    if type(current.auctions) ~= "table" then current.auctions = {} end
    local auctions = current.auctions
    if type(auctions.prices) ~= "table" then auctions.prices = {} end
    return auctions
end

-- Removes the longest-unseen prices when there are too many.
local function pruneAuctionPrices(prices)
    local names = {}
    for name in pairs(prices) do names[#names + 1] = name end
    if #names <= AUCTION_MAX_ITEMS then return end
    table.sort(names, function(a, b) return (prices[a].seenAt or 0) > (prices[b].seenAt or 0) end)
    for i = AUCTION_MAX_ITEMS + 1, #names do prices[names[i]] = nil end
end

-- Appends a minimum to the history; the same visit overwrites the last point instead of adding a new one.
local function recordSeenMinimum(entry, minBuyout, now)
    entry.seen = type(entry.seen) == "table" and entry.seen or {}
    local last = entry.seen[#entry.seen]
    if last and now - (last.at or 0) < SAME_VISIT_SECONDS then
        last.at, last.minBuyout = now, minBuyout
    else
        entry.seen[#entry.seen + 1] = { at = now, minBuyout = minBuyout }
        while #entry.seen > AUCTION_MAX_SEEN do table.remove(entry.seen, 1) end
    end
end

-- Item details that stay on a price entry; a later visit with uncached data keeps what an earlier one saved.
local function addItemDetails(entry, details)
    if not details then
        local _
        _, details = AuctionItems.describeKey({ itemID = entry.id })
    end
    for key, value in pairs(details) do entry[key] = value end
end

-- Stores the results gathered from one screen: observations[name] = {id, unitBuyout, unitBid, quantity, listings, details}.
function AuctionPrices.store(observations, source)
    local auctions = AuctionPrices.section()
    local now = time()
    auctions.capturedAt = now
    for name, o in pairs(observations) do
        local entry = auctions.prices[name] or { name = name }
        entry.id = o.id or entry.id
        pcall(addItemDetails, entry, o.details)
        entry.minBuyout = o.unitBuyout
        entry.minBid = o.unitBid
        entry.quantity = o.quantity
        entry.listings = o.listings
        entry.seenAt = now
        entry.source = source
        if o.unitBuyout then recordSeenMinimum(entry, o.unitBuyout, now) end
        auctions.prices[name] = entry
    end
    pruneAuctionPrices(auctions.prices)
    ns.Snapshot.windowCaptured("auctions")
end
