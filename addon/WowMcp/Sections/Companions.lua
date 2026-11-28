-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Section companions: what the player's other addons already know, read through their public in-game APIs:
-- What's Training (spells not trained yet), Pawn (bag items that are upgrades), Auctionator (auction prices of
-- bag items) and Forever Leveling BiS (stat weights and gains). Each one is optional and read behind pcall: a
-- missing or broken addon leaves its part out, and `sources` names the parts that answered.
--
-- Only reads. Nothing here changes another addon's data or settings.

local _, ns = ...
local plain, stripMarkup = ns.Compat.plain, ns.Compat.stripMarkup

local CALLER = "WowMcp" -- Auctionator's API wants the calling addon's name
local TRAINING_AHEAD = 5
local MAX_TRAINING = 60
local MAX_BAG_ITEMS = 40
local MAX_BIS_GAINS = 20
local EQUIPPED_SLOTS = 19

-- WT_API.Status values of a spell the player has not learned (WhatsTraining/Categories.lua).
local NOT_TRAINED = {
    available = true, nextLevel = true, missingReqs = true, notLevel = true, missingTalent = true,
    weaponAvailable = true, weaponNextLevel = true, weaponNotLevel = true,
}

local function try(fn, ...)
    if type(fn) ~= "function" then return nil end
    local ok, a, b, c = pcall(fn, ...)
    if ok then return a, b, c end
    return nil
end

local function clean(value)
    local text = plain(value)
    if type(text) ~= "string" then return nil end
    text = stripMarkup(text)
    if text:find("%S") then return text end
    return nil
end

local function itemIdOf(link)
    if type(link) ~= "string" then return nil end
    return tonumber(link:match("item:(%d+)"))
end

-- Distinct items in the player's bags, { id, link }, at most MAX_BAG_ITEMS.
local function bagItems()
    local container = _G.C_Container
    if type(container) ~= "table" then return {} end
    local out, seen = {}, {}
    for bag = 0, 4 do
        for slot = 1, try(container.GetContainerNumSlots, bag) or 0 do
            local info = try(container.GetContainerItemInfo, bag, slot)
            local id = plain(type(info) == "table" and info.itemID)
            if type(id) == "number" and not seen[id] then
                seen[id] = true
                out[#out + 1] = { id = id, link = plain(info.hyperlink) }
                if #out >= MAX_BAG_ITEMS then return out end
            end
        end
    end
    return out
end

local function whatsTraining()
    local api = _G.WT_API
    if type(api) ~= "table" or try(api.IsReady) ~= true then return nil end
    local maxLevel = (plain(UnitLevel("player")) or 0) + TRAINING_AHEAD
    local out = {}
    for _, spell in ipairs(try(api.GetSpells) or {}) do
        local level = type(spell) == "table" and plain(spell.level)
        if type(level) == "number" and level <= maxLevel and NOT_TRAINED[plain(spell.status)] then
            out[#out + 1] = {
                id = plain(spell.id), name = clean(spell.name), rank = clean(spell.subText), level = level,
                cost = plain(spell.cost), status = plain(spell.status),
            }
        end
    end
    if #out == 0 then return nil end
    -- GetSpells has no order, so sort before the cap keeps the nearest levels.
    table.sort(out, function(a, b)
        if a.level ~= b.level then return a.level < b.level end
        return (a.name or "") < (b.name or "")
    end)
    for i = #out, MAX_TRAINING + 1, -1 do out[i] = nil end
    return out
end

local function pawnUpgrades(upgrades)
    local out = {}
    for _, upgrade in ipairs(upgrades) do
        local pct = type(upgrade) == "table" and plain(upgrade.PercentUpgrade)
        if type(pct) == "number" and pct == pct then
            out[#out + 1] = {
                scale = clean(upgrade.LocalizedScaleName) or clean(upgrade.ScaleName),
                pct = math.floor(pct * 100 + 0.5),
                replacesId = itemIdOf(plain(upgrade.ExistingItemLink)),
            }
        end
    end
    return out
end

-- PawnIsItemAnUpgrade(item, DoNotRescan = true): without Pawn's best-item data it answers nil rather than
-- running its full scan inside the dump.
local function pawn(items)
    if try(_G.PawnIsReady) ~= true then return nil end
    local out = {}
    for _, item in ipairs(items) do
        local data = item.link and try(_G.PawnGetItemData, item.link)
        local upgrades = type(data) == "table" and try(_G.PawnIsItemAnUpgrade, data, true)
        if type(upgrades) == "table" then
            local list = pawnUpgrades(upgrades)
            if #list > 0 then out[#out + 1] = { id = item.id, upgrades = list } end
        end
    end
    if #out == 0 then return nil end
    return out
end

local function auctionator(items)
    local api = type(_G.Auctionator) == "table" and type(_G.Auctionator.API) == "table" and _G.Auctionator.API.v1
    if type(api) ~= "table" then return nil end
    local out = {}
    for _, item in ipairs(items) do
        local price = plain(try(api.GetAuctionPriceByItemID, CALLER, item.id))
        if type(price) == "number" then
            out[#out + 1] = { id = item.id, price = price, age = plain(try(api.GetAuctionAgeByItemID, CALLER, item.id)) }
        end
    end
    if #out == 0 then return nil end
    return out
end

local function bisGains(api)
    local gains = {}
    for slot = 1, EQUIPPED_SLOTS do
        local link = plain(try(_G.GetInventoryItemLink, "player", slot))
        local gain = link and plain(try(api.GetGain, link))
        if type(gain) == "number" then
            gains[#gains + 1] = { slot = slot, gainPct = gain }
            if #gains >= MAX_BIS_GAINS then break end
        end
    end
    return gains
end

-- Forever Leveling BiS is not confirmed in a real client: its API (version 2) is taken from another fork.
local function foreverBiS()
    local api = _G.ForeverLevelingBiS_API
    if type(api) == "table" and (tonumber(plain(api.version)) or 0) >= 2 then
        local out = { source = "ForeverLevelingBiS", spec = clean(try(api.GetSpec)) }
        local weights = try(api.GetWeights)
        if type(weights) == "table" then
            out.weights = {}
            for stat, weight in pairs(weights) do
                if type(stat) == "string" and type(plain(weight)) == "number" then out.weights[stat] = weight end
            end
        end
        if type(api.GetGain) == "function" then out.equippedGains = bisGains(api) end
        return out
    end
    -- ForeverWoWBiS ships only data tables, no functions: record that it is there.
    local data = _G.ForeverWoW_Data
    if type(data) == "table" then
        return { source = "ForeverWoWBiS", version = plain(data.version), build = plain(data.build), noApi = true }
    end
    return nil
end

local function collect()
    local items = bagItems()
    local parts = {
        { "whatsTraining", whatsTraining },
        { "pawn", pawn },
        { "auctionator", auctionator },
        { "foreverBiS", foreverBiS },
    }
    local section = { sources = {} }
    for _, part in ipairs(parts) do
        local ok, result = pcall(part[2], items)
        if ok and result then
            section[part[1]] = result
            section.sources[#section.sources + 1] = part[1]
        end
    end
    if #section.sources == 0 then return nil end
    return section
end

-- Registered only when at least one of these addons is installed (## OptionalDeps loads them first), so
-- without them the dump and its timings stay as they were.
if type(_G.WT_API) == "table" or type(_G.PawnIsReady) == "function" or type(_G.Auctionator) == "table"
    or type(_G.ForeverLevelingBiS_API) == "table" or type(_G.ForeverWoW_Data) == "table" then
    ns.Snapshot.addSection("companions", collect)
end
