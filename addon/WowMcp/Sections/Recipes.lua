-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Section recipes (from the window): recipes of the open profession, saved under its name.
-- Each profession overwrites only its own entry; others stay from earlier visits.

local _, ns = ...
local plain, callFirst, firstValue = ns.Compat.plain, ns.Compat.callFirst, ns.Compat.firstValue
local pick = ns.Compat.pick
local Items = ns.Items

-- Recipe color: whether it still gives skill points.
-- optimal = orange (always), medium = yellow, easy = green, trivial = grey (never).
local DIFFICULTY_BY_INDEX = { [0] = "optimal", [1] = "medium", [2] = "easy", [3] = "trivial" }

-- Reagent read shared by the profession window (TradeSkill) and the Craft window (Enchanting, Beast Training).
local function readReagents(countFn, infoFn, index)
    local count = firstValue({ countFn }, index)
    if type(count) ~= "number" or count <= 0 then return nil end
    local reagents = {}
    for j = 1, count do
        local r = callFirst({ infoFn }, index, j)
        if r and plain(r[1]) then
            reagents[#reagents + 1] = { name = r[1], need = plain(r[3]), have = plain(r[4]) }
        end
    end
    return reagents
end

local function positiveNumber(value)
    if type(value) == "number" and value > 0 then return value end
    return nil
end

-- Craft: name, subName, type, numAvailable, isExpanded, trainingPointCost, requiredLevel.
local function addCraftDetails(recipe, info, index)
    local rank = plain(info[2])
    if rank and rank ~= "" then recipe.rank = rank end
    recipe.trainingPoints = positiveNumber(plain(info[6]))
    recipe.levelRequired = positiveNumber(plain(info[7]))
    recipe.reagents = readReagents("GetCraftNumReagents", "GetCraftReagentInfo", index)
end

-- TradeSkill: name, type, numAvailable; item and cooldown from separate functions.
local function addTradeSkillDetails(recipe, index)
    recipe.reagents = readReagents("GetTradeSkillNumReagents", "GetTradeSkillReagentInfo", index)
    local link = firstValue({ "GetTradeSkillItemLink" }, index)
    recipe.itemId = Items.idFromLink(link)
    local cd = firstValue({ "GetTradeSkillCooldown" }, index)
    if type(cd) == "number" and cd > 0 then
        recipe.cooldownSeconds = math.floor(cd)
        recipe.readyAt = time() + math.floor(cd)
    end
end

-- Old-style profession window (GetTradeSkillInfo) or the Craft window (GetCraftInfo).
-- Collapsed headers hide recipes, so it is good to have them expanded on open.
local function collectClassicRecipes(kind)
    local isCraft = kind == "craft"
    local line = callFirst({ isCraft and "GetCraftDisplaySkillLine" or "GetTradeSkillLine" })
    local name = line and plain(line[1])
    if not name or name == "" or name == "UNKNOWN" then return nil end
    local count = firstValue({ isCraft and "GetNumCrafts" or "GetNumTradeSkills" })
    if type(count) ~= "number" or count == 0 then return nil end

    local profession = {
        name = name, rank = plain(line[2]), maxRank = plain(line[3]),
        capturedAt = time(), recipes = {},
    }
    local header
    for index = 1, count do
        local info = callFirst({ isCraft and "GetCraftInfo" or "GetTradeSkillInfo" }, index)
        if info and plain(info[1]) then
            local recipeName = info[1]
            local difficulty = plain(pick(isCraft, info[3], info[2]))
            local available = plain(pick(isCraft, info[4], info[3]))
            if difficulty == "header" then
                header = recipeName
            else
                local recipe = {
                    name = recipeName, difficulty = difficulty, group = header,
                    canCraft = positiveNumber(available),
                }
                if isCraft then
                    addCraftDetails(recipe, info, index)
                else
                    addTradeSkillDetails(recipe, index)
                end
                profession.recipes[#profession.recipes + 1] = recipe
            end
        end
    end
    return profession
end

-- Reagents, item and cooldown of a recipe from the new API (C_TradeSkillUI.GetRecipeSchematic,
-- GetRecipeCooldown). Only reads data of the open window; crafts nothing.
local REAGENT_TYPE_BASIC = 1 -- Enum.CraftingReagentType.Basic; optional extras are skipped

local function modernReagents(schematic)
    local slots = type(schematic.reagentSlotSchematics) == "table" and schematic.reagentSlotSchematics or {}
    local reagents = {}
    for _, slot in ipairs(slots) do
        local kind = plain(slot.reagentType)
        local first = type(slot.reagents) == "table" and slot.reagents[1]
        local id = type(first) == "table" and plain(first.itemID)
        if id and (kind == nil or kind == REAGENT_TYPE_BASIC) then
            reagents[#reagents + 1] = {
                id = id,
                name = firstValue({ "C_Item.GetItemNameByID", "GetItemInfo" }, id),
                need = plain(slot.quantityRequired),
                have = firstValue({ "C_Item.GetItemCount", "GetItemCount" }, id),
            }
        end
    end
    if #reagents == 0 then return nil end
    return reagents
end

local function addModernDetails(recipe, id)
    local schematic = callFirst({ "C_TradeSkillUI.GetRecipeSchematic" }, id, false)
    if schematic and type(schematic[1]) == "table" then
        recipe.itemId = plain(schematic[1].outputItemID)
        recipe.reagents = modernReagents(schematic[1])
    end
    local cd = firstValue({ "C_TradeSkillUI.GetRecipeCooldown" }, id)
    if type(cd) == "number" and cd > 0 then
        recipe.cooldownSeconds = math.floor(cd)
        recipe.readyAt = time() + math.floor(cd)
    end
end

local UNNAMED_PROFESSION = "Unnamed profession"

local function nonEmptyText(value)
    value = plain(value)
    if type(value) == "string" and value:find("%S") and value ~= "UNKNOWN" then return value end
    return nil
end

local function professionInfo(path, ...)
    local result = callFirst({ path }, ...)
    if result and type(result[1]) == "table" then return result[1] end
end

local function professionName(info)
    if not info then return nil end
    return nonEmptyText(info.professionName) or nonEmptyText(info.parentProfessionName)
end

-- When only a skill line ID is available, use the character's localized skill name.
local function skillName(info)
    if not info then return nil end
    local id = positiveNumber(plain(info.professionID))
    local parent = positiveNumber(plain(info.parentProfessionID))
    if not id and not parent then return nil end
    for _, skill in ipairs(ns.Snapshot.current().professions or {}) do
        if skill.group ~= "weapon" and skill.skillID and (skill.skillID == id or skill.skillID == parent) then
            return nonEmptyText(skill.name)
        end
    end
end

-- Forever 1.60.1 can return a blank child name and professionID 0 without raising an error.
-- Query the base separately: callFirst stops at the first call that did not throw.
local function windowProfession()
    local child = professionInfo("C_TradeSkillUI.GetChildProfessionInfo")
    local name = professionName(child)
    if name then return name, child end
    local base = professionInfo("C_TradeSkillUI.GetBaseProfessionInfo")
    name = professionName(base) or skillName(base)
    if name then return name, base end
    return skillName(child), child or base or {}
end

-- Missing metadata is fine, but conflicting professions mean the list is still changing.
local function recipeProfession(recipes)
    if not C_TradeSkillUI.GetProfessionInfoByRecipeID then return nil end
    local name, info
    for _, recipe in ipairs(recipes) do
        local source = professionInfo("C_TradeSkillUI.GetProfessionInfoByRecipeID", recipe.id)
        local candidate = professionName(source) or skillName(source)
        if candidate then
            if name and name ~= candidate then return nil, nil, true end
            name, info = candidate, source
        end
    end
    return name, info
end

-- Profession window in the new API (C_TradeSkillUI).
local function collectModernRecipes()
    if not (C_TradeSkillUI and C_TradeSkillUI.GetAllRecipeIDs and C_TradeSkillUI.GetRecipeInfo) then return nil end
    if firstValue({ "C_TradeSkillUI.IsDataSourceChanging" }) == true
        or firstValue({ "C_TradeSkillUI.IsTradeSkillReady" }) == false then return nil end
    local name, info = windowProfession()
    local profession = { capturedAt = time(), recipes = {} }
    local okIDs, ids = pcall(C_TradeSkillUI.GetAllRecipeIDs)
    for _, id in ipairs(okIDs and ids or {}) do
        local ok, r = pcall(C_TradeSkillUI.GetRecipeInfo, id)
        if ok and type(r) == "table" and plain(r.name) and r.learned ~= false then
            local recipe = {
                id = id, name = r.name,
                difficulty = DIFFICULTY_BY_INDEX[r.relativeDifficulty] or plain(r.relativeDifficulty),
                canCraft = positiveNumber(plain(r.numAvailable)),
            }
            pcall(addModernDetails, recipe, id)
            profession.recipes[#profession.recipes + 1] = recipe
        end
    end
    if #profession.recipes == 0 then return nil end
    -- On a switch, the header can change before GetAllRecipeIDs does. Wait for the list to catch up.
    local recipeName, source, mixed = recipeProfession(profession.recipes)
    if mixed or (name and recipeName and name ~= recipeName) then return nil end
    if not name and recipeName then name, info = recipeName, source end
    profession.name = name or UNNAMED_PROFESSION
    profession.rank, profession.maxRank = plain(info.skillLevel), plain(info.maxSkillLevel)
    if not name then profession.windowInfo = ns.Compat.plainFields(info) end
    return profession
end

local function collectOpenProfession(kind)
    if kind == "craft" then return collectClassicRecipes("craft") end
    return collectClassicRecipes("trade") or collectModernRecipes()
end

local function sameRecipes(previous, recipes)
    if not previous or #previous ~= #recipes then return false end
    local ids = {}
    for _, recipe in ipairs(recipes) do ids[recipe.id] = true end
    for _, recipe in ipairs(previous) do
        if not ids[recipe.id] then return false end
    end
    return true
end

-- Never overwrite an unrelated anonymous list. Reopening the same set in a different order
-- refreshes its existing entry, including the unnumbered one from the original addon.
local function unnamedKey(windows, recipes)
    local key, index = UNNAMED_PROFESSION, 1
    while windows[key] do
        if sameRecipes(windows[key].recipes, recipes) then return key end
        index = index + 1
        key = UNNAMED_PROFESSION .. " #" .. index
    end
    return key
end

local lastTrade
local function captureRecipes(kind)
    local ok, profession = pcall(collectOpenProfession, kind)
    if not ok or not profession then return end
    local current = ns.Snapshot.current()
    current.recipes = (type(current.recipes) == "table" and current.recipes) or {}
    if profession.windowInfo then
        profession.name = unnamedKey(current.recipes, profession.recipes)
    elseif kind == "trade" and profession.recipes[1] and profession.recipes[1].id then
        -- Some clients give no per-recipe profession. Detect an unchanged list across a switch
        -- using only captures from this session, never the potentially mislabelled old export.
        if lastTrade and lastTrade.name ~= profession.name and current.recipes[lastTrade.name] == lastTrade
            and sameRecipes(lastTrade.recipes, profession.recipes) then return end
        lastTrade = profession
    end
    current.recipes[""] = nil -- left by addons up to 0.20.0
    current.recipes[profession.name] = profession
    ns.Snapshot.windowCaptured("recipes")
    return true
end

-- TRADE_SKILL_UPDATE can arrive many times per second; throttle repeated updates.
local lastRecipeScan = {}
local function throttledRecipes(kind)
    local t = GetTime and GetTime() or time()
    if lastRecipeScan[kind] and t - lastRecipeScan[kind] < 1 then return end
    lastRecipeScan[kind] = t
    captureRecipes(kind)
end

local scanCraft = ns.Snapshot.whenEnabled("recipes", function() throttledRecipes("craft") end)

-- Coalesce bursts but keep the trailing update. A token invalidates pending reads on close or switch.
local SCAN_DELAY, MAX_RETRIES = 0.25, 5
local pending, closed
local function queueTradeScan(delay, retries)
    if closed or pending or ns.Snapshot.isDisabled("recipes") then return end
    local after = ns.Compat.resolve("C_Timer.After")
    if not after then return throttledRecipes("trade") end
    local token = {}
    pending = token
    after(delay, function()
        if pending ~= token then return end
        pending = nil
        if ns.Snapshot.isDisabled("recipes") then return end
        local saved = captureRecipes("trade")
        if saved then
            lastRecipeScan.trade = GetTime and GetTime() or time()
        elseif retries > 0 then
            queueTradeScan(SCAN_DELAY, retries - 1)
        end
    end)
end

local function openTrade()
    pending, closed, lastRecipeScan.trade = nil, false, nil
    queueTradeScan(SCAN_DELAY, MAX_RETRIES)
end

local function closeTrade()
    pending, closed = nil, true
end

local function updateTrade()
    local now = GetTime and GetTime() or time()
    local delay = lastRecipeScan.trade and (lastRecipeScan.trade + 1 - now) or 0
    queueTradeScan(math.max(SCAN_DELAY, delay), MAX_RETRIES)
end

ns.Snapshot.addWindowSection("recipes")
ns.Events.on("TRADE_SKILL_SHOW", openTrade)
ns.Events.on("TRADE_SKILL_DATA_SOURCE_CHANGED", openTrade)
ns.Events.on("TRADE_SKILL_DATA_SOURCE_CHANGING", closeTrade)
ns.Events.on("TRADE_SKILL_CLOSE", closeTrade)
for _, event in ipairs({ "TRADE_SKILL_UPDATE", "TRADE_SKILL_LIST_UPDATE" }) do
    ns.Events.on(event, updateTrade)
end
for _, event in ipairs({ "CRAFT_SHOW", "CRAFT_UPDATE" }) do
    ns.Events.on(event, scanCraft)
end
