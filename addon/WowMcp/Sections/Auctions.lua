-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Section auctions (from the window): prices from search results that the player opened
-- in the auction window, and the player's own auctions. The addon searches and posts nothing;
-- it only reads what the client has already shown. Prices accumulate between visits
-- (the latest observation wins), and seen keeps several last minimums to judge the trend. A gear entry also has
-- the item's details and tooltip (AuctionItems), so the server can compare it. A random suffix makes its own entry.

local _, ns = ...
local plain, callFirst, firstValue = ns.Compat.plain, ns.Compat.callFirst, ns.Compat.firstValue
local Items, AuctionItems, pick = ns.Items, ns.AuctionItems, ns.Compat.pick
local BrowseQueue, auctionsSection, storeAuctionPrices = ns.AuctionBrowseQueue, ns.AuctionPrices.section, ns.AuctionPrices.store

local AUCTION_STATUS_SOLD = 1
local BROWSE_RETRY_SECONDS = 0.5
local BROWSE_MAX_RETRIES = 8
local SEARCH_SETTLE_SECONDS = 0.2

-- Browse rows whose item data the client had not loaded yet are read again when the data arrives.
local browse = { waiting = {}, observations = {}, counted = {}, scheduled = false, retries = 0 }

local function unitPrice(total, count)
    return math.floor(total / count + 0.5)
end

-- Adds one auction to an item's observation: totals of items and auctions, minimum per-unit prices.
local function observe(observations, name, id, count, buyout, bid)
    if type(name) ~= "string" or name == "" then return end
    count = (type(count) == "number" and count > 0) and count or 1
    local o = observations[name] or { id = id, quantity = 0, listings = 0 }
    o.id = o.id or id
    o.quantity = o.quantity + count
    o.listings = o.listings + 1
    if type(buyout) == "number" and buyout > 0 then
        local unit = unitPrice(buyout, count)
        if not o.unitBuyout or unit < o.unitBuyout then o.unitBuyout = unit end
    end
    if type(bid) == "number" and bid > 0 then
        local unit = unitPrice(bid, count)
        if not o.unitBid or unit < o.unitBid then o.unitBid = unit end
    end
    observations[name] = o
end

-- Item name by ID for the new API, which provides only the ID.
local function itemNameByID(itemID)
    if not itemID then return nil end
    return firstValue({ "C_Item.GetItemNameByID", "GetItemInfo" }, itemID)
end

-- Row of the classic auction list. Returns name, count, minBid, buyout, owner, saleStatus, itemID.
local function classicAuctionRow(kind, index)
    local r = callFirst({ "GetAuctionItemInfo" }, kind, index)
    if not r or not plain(r[1]) then return nil end
    -- Newer clients have a levelColHeader string after the level (r[6]) and later fields shifted by one.
    local o = (type(r[7]) == "string" or r[7] == nil and type(r[8]) == "number") and 1 or 0
    local minBid, buyout = plain(r[7 + o]), plain(r[9 + o])
    local owner = plain(pick(o == 1, r[14], r[12]))
    local saleStatus = pick(o == 1, plain(r[16]), nil)
    local itemID = pick(o == 1, plain(r[17]), nil)
    local link = firstValue({ "GetAuctionItemLink" }, kind, index)
    return r[1], plain(r[3]), minBid, buyout, owner, saleStatus, itemID or Items.idFromLink(link)
end

local function captureClassicAuctionList()
    local counts = callFirst({ "GetNumAuctionItems" }, "list")
    local batch = counts and plain(counts[1])
    if type(batch) ~= "number" or batch <= 0 then return end
    local observations = {}
    for index = 1, batch do
        local name, count, minBid, buyout, _, _, itemID = classicAuctionRow("list", index)
        observe(observations, name, itemID, count, buyout, minBid)
    end
    storeAuctionPrices(observations, "list")
    local total = plain(counts[2])
    if type(total) == "number" and total > batch then
        auctionsSection().lastSearchPartial = { shown = batch, total = total }
    else
        auctionsSection().lastSearchPartial = nil
    end
end

local function classicOwnedAuctions()
    local counts = callFirst({ "GetNumAuctionItems" }, "owner")
    local batch = counts and plain(counts[1])
    if type(batch) ~= "number" then return nil end
    local owned = {}
    for index = 1, batch do
        local name, count, minBid, buyout, _, saleStatus, itemID = classicAuctionRow("owner", index)
        if name then
            owned[#owned + 1] = {
                name = name, id = itemID, count = count, buyout = buyout, bid = minBid,
                sold = (saleStatus == AUCTION_STATUS_SOLD) or nil,
            }
        end
    end
    return owned
end

-- Adds a browse row to the search's observation. Several item keys (e.g. different levels) may share a name: we take
-- the lowest per-unit price and sum the quantities, as in observe. A row read again only brings its details.
local function observeBrowseRow(row, name, details)
    local result = row.result
    local o = browse.observations[name]
    if not o then
        o = { id = plain(result.itemKey and result.itemKey.itemID) }
        browse.observations[name] = o
    end
    if browse.counted[row.id] == name then
        o.details = details
        return o
    end
    o.details = o.details or details
    browse.counted[row.id] = name
    local unitBuyout, quantity = plain(result.minPrice), plain(result.totalQuantity)
    if unitBuyout and (not o.unitBuyout or unitBuyout < o.unitBuyout) then o.unitBuyout = unitBuyout end
    if quantity then o.quantity = (o.quantity or 0) + quantity end
    return o
end

-- Reads one slice of browse rows (minimum per-unit price for each item) and stores the items it touched.
local function readBrowseRows(rows)
    local touched = {}
    for _, row in ipairs(rows) do
        local key = type(row.result.itemKey) == "table" and row.result.itemKey or {}
        local name, details, complete = AuctionItems.describeKey(key)
        if not complete then
            browse.waiting[#browse.waiting + 1] = row
            AuctionItems.requestData(key)
        end
        if name then touched[name] = observeBrowseRow(row, name, details) end
    end
    storeAuctionPrices(touched, "browse")
end

local function notePartialSearch()
    local offered, taken = BrowseQueue.counts()
    auctionsSection().lastSearchPartial = offered > taken and { shown = taken, total = offered } or nil
end

local function resetBrowse()
    BrowseQueue.clear()
    browse.waiting, browse.observations, browse.counted, browse.retries = {}, {}, {}, 0
end

local function captureNewBrowseResults()
    local r = callFirst({ "C_AuctionHouse.GetBrowseResults" })
    if not r or type(r[1]) ~= "table" then return end
    resetBrowse()
    BrowseQueue.offer(r[1])
    notePartialSearch()
end

-- The event carries only the rows that were added, so the whole list is not read again for every page.
local function captureAddedBrowseResults(added)
    if type(added) ~= "table" then return end
    BrowseQueue.offer(added)
    notePartialSearch()
end

local function retryBrowse()
    browse.scheduled = false
    if #browse.waiting == 0 then return end
    browse.retries = browse.retries + 1
    local rows = browse.waiting
    browse.waiting = {}
    BrowseQueue.again(rows)
end

-- Item data arrives one item at a time, so one delayed read covers a whole page of rows.
local function onItemDataLoaded()
    if #browse.waiting == 0 or browse.scheduled or browse.retries >= BROWSE_MAX_RETRIES then return end
    browse.scheduled = true
    local after = ns.Compat.resolve("C_Timer.After")
    if after then
        after(BROWSE_RETRY_SECONDS, retryBrowse)
    else
        retryBrowse()
    end
end

-- Commodity details after clicking a result.
local function captureCommodityResults(itemID)
    local n = firstValue({ "C_AuctionHouse.GetNumCommoditySearchResults" }, itemID)
    if type(n) ~= "number" or n <= 0 then return end
    local name = itemNameByID(itemID)
    if not name then return end
    local observations = {}
    for index = 1, n do
        local r = callFirst({ "C_AuctionHouse.GetCommoditySearchResultInfo" }, itemID, index)
        local info = r and r[1]
        if type(info) == "table" then
            local qty = plain(info.quantity) or 1
            observe(observations, name, itemID, qty, (plain(info.unitPrice) or 0) * qty, nil)
        end
    end
    storeAuctionPrices(observations, "commodity")
end

-- Item (non-commodity) details after clicking a result.
local function captureItemResults(itemKey)
    if type(itemKey) ~= "table" then return end
    local n = firstValue({ "C_AuctionHouse.GetNumItemSearchResults" }, itemKey)
    if type(n) ~= "number" or n <= 0 then return end
    local id = plain(itemKey.itemID)
    local keyName, keyDetails = AuctionItems.describeKey(itemKey)
    local observations = {}
    for index = 1, n do
        local r = callFirst({ "C_AuctionHouse.GetItemSearchResultInfo" }, itemKey, index)
        local info = r and r[1]
        if type(info) == "table" then
            local link = plain(info.itemLink)
            local name = Items.nameFromLink(link) or keyName
            observe(observations, name, id, plain(info.quantity) or 1, plain(info.buyoutAmount), plain(info.bidAmount))
            local o = name and observations[name]
            if o and not o.details then
                local _
                if link then _, o.details = AuctionItems.describeLink(link) else o.details = keyDetails end
            end
        end
    end
    storeAuctionPrices(observations, "item")
end

local function modernOwnedAuctions(count)
    local owned = {}
    for index = 1, count do
        local r = callFirst({ "C_AuctionHouse.GetOwnedAuctionInfo" }, index)
        local info = r and r[1]
        if type(info) == "table" then
            local key = type(info.itemKey) == "table" and info.itemKey or {}
            local id = plain(key.itemID)
            owned[#owned + 1] = {
                name = Items.nameFromLink(plain(info.itemLink)) or itemNameByID(id), id = id,
                count = plain(info.quantity), buyout = plain(info.buyoutAmount), bid = plain(info.bidAmount),
                sold = (info.status == AUCTION_STATUS_SOLD) or nil, timeLeftSeconds = plain(info.timeLeftSeconds),
            }
        end
    end
    return owned
end

-- The player's own auctions (the Auctions tab in the auction window), from the new or classic API.
local function captureOwnedAuctions()
    local owned
    local n = firstValue({ "C_AuctionHouse.GetNumOwnedAuctions" })
    if type(n) == "number" then
        owned = modernOwnedAuctions(n)
    else
        owned = classicOwnedAuctions()
        if not owned then return end
    end
    local auctions = auctionsSection()
    auctions.owned = owned
    auctions.ownedAt = time()
    ns.Snapshot.windowCaptured("auctions")
end

local function captureAuctionVisit()
    local auctions = auctionsSection()
    auctions.capturedAt = time()
    auctions.lastVisitAt = time()
    auctions.npc = plain(UnitName("npc"))
    ns.Snapshot.windowCaptured("auctions")
end

local function onAuctionHouseShow()
    pcall(captureAuctionVisit)
    pcall(captureClassicAuctionList)
end

-- Event handler: does nothing when the section is disabled; a read error does not escape.
local function guarded(capture)
    return ns.Snapshot.whenEnabled("auctions", function(...) pcall(capture, ...) end)
end

-- A scan by another addon opens one item after another: only the latest one within SEARCH_SETTLE_SECONDS is read.
local function latestOnly(capture)
    local latest, waiting
    return function(subject)
        latest = subject
        local after = ns.Compat.resolve("C_Timer.After")
        if not after then return capture(subject) end
        if waiting then return end
        waiting = true
        after(SEARCH_SETTLE_SECONDS, function()
            waiting = false
            pcall(capture, latest)
        end)
    end
end

-- Events: the classic window (older clients) and the new C_AuctionHouse. Forever 1.60.1 (per /mcp probe)
-- knows only the new ones: AUCTION_HOUSE_BROWSE_RESULTS_*, ITEM_SEARCH_RESULTS_UPDATED,
-- COMMODITY_SEARCH_RESULTS_UPDATED and OWNED_AUCTIONS_UPDATED; the client harmlessly rejects unknown events.
ns.Snapshot.addWindowSection("auctions")
ns.Events.on("AUCTION_HOUSE_SHOW", ns.Snapshot.whenEnabled("auctions", onAuctionHouseShow))
ns.Events.on("AUCTION_ITEM_LIST_UPDATE", guarded(captureClassicAuctionList))
ns.Events.on("AUCTION_OWNED_LIST_UPDATE", guarded(captureOwnedAuctions))
ns.Events.on("AUCTION_HOUSE_BROWSE_RESULTS_UPDATED", guarded(captureNewBrowseResults))
ns.Events.on("AUCTION_HOUSE_BROWSE_RESULTS_ADDED", guarded(captureAddedBrowseResults))
ns.Events.on("COMMODITY_SEARCH_RESULTS_UPDATED", guarded(latestOnly(captureCommodityResults)))
ns.Events.on("ITEM_SEARCH_RESULTS_UPDATED", guarded(latestOnly(captureItemResults)))
ns.Events.on("OWNED_AUCTIONS_UPDATED", guarded(captureOwnedAuctions))
BrowseQueue.setReader(readBrowseRows)
ns.Events.on("AUCTION_HOUSE_CLOSED", resetBrowse)
for _, event in ipairs({ "GET_ITEM_INFO_RECEIVED", "ITEM_DATA_LOAD_RESULT", "ITEM_KEY_ITEM_INFO_RECEIVED" }) do
    ns.Events.on(event, guarded(onItemDataLoaded))
end
