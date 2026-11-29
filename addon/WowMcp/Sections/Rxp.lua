-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Section rxp: where the player is in their RestedXP (RXPGuides) leveling guide, so the assistant can answer
-- "what is my next step" from the guide the player actually follows.
--
-- RXPGuides keeps its parsed guide private. Its classic guide window keeps a reference on every step frame
-- (GuideWindow.lua: RXPFrame.ScrollChild.framePool[n].guide); the V2 window does not, and then only the progress
-- from the per-character SavedVariables RXPCData and RXPCTrackingData (an AceDB table) is recorded.
-- The guide is a paid product: this section is never part of a shared dump (server/internal/sharedump).
--
-- Only reads. Nothing here calls into RXPGuides or changes its data.

local _, ns = ...
local plain, stripMarkup = ns.Compat.plain, ns.Compat.stripMarkup

local MAX_PROGRESS = 40
local MAX_OBJECTIVE_QUESTS = 30
local MAX_OBJECTIVES_PER_QUEST = 8
local MAX_LEVELS = 5
local MAX_STEPS = 15
local MAX_ELEMENTS = 12
local MAX_TEXT = 300

local function clean(value)
    local text = plain(value)
    if type(text) ~= "string" then return nil end
    -- RXP_*_ colour placeholders stay in the text until the window draws it.
    text = stripMarkup(text):gsub("|cRXP_[A-Z]+_", ""):gsub("|H.-|h(.-)|h", "%1")
    if #text > MAX_TEXT then text = text:sub(1, MAX_TEXT) end
    if text:find("%S") then return text end
    return nil
end

local function field(tbl, key)
    if type(tbl) ~= "table" then return nil end
    return tbl[key]
end

local function listOf(value)
    if type(value) == "table" then return value end
    return {}
end

local function currentGuideTable()
    local first = field(field(field(_G.RXPFrame, "ScrollChild"), "framePool"), 1)
    local guide = field(first, "guide")
    if type(field(guide, "steps")) == "table" then return guide end
    return nil
end

local function elementSummary(element)
    if type(element) ~= "table" then return nil end
    local out = {
        tag = plain(element.tag),
        text = clean(element.text) or clean(element.rawtext),
        questId = plain(element.questId),
        zone = plain(element.zone),
        x = plain(element.x),
        y = plain(element.y),
    }
    if next(out) == nil then return nil end
    return out
end

local function stepSummary(step, skipped)
    local out = { index = plain(step.index), optional = plain(step.optional), sticky = plain(step.sticky) }
    if skipped == true then out.skipped = true end
    local texts, elements = {}, {}
    for i, element in ipairs(listOf(step.elements)) do
        if i > MAX_ELEMENTS then break end
        local summary = elementSummary(element)
        if summary then
            elements[#elements + 1] = summary
            texts[#texts + 1] = summary.text
        end
    end
    if #texts > 0 then out.text = clean(table.concat(texts, " ")) end
    if #elements > 0 then out.elements = elements end
    return out
end

-- The current step and the ones after it, up to MAX_STEPS. stepSkip is RXPGuides' { [step index] = true }.
local function guideSteps(guide, currentStep, stepSkip)
    local from = math.max(1, tonumber(currentStep) or 1)
    local steps = {}
    for index = from, math.min(from + MAX_STEPS - 1, #guide.steps) do
        local step = guide.steps[index]
        if type(step) == "table" then steps[#steps + 1] = stepSummary(step, field(stepSkip, index)) end
    end
    if #steps > 0 then return steps end
    return nil
end

local function countTrue(tbl)
    local count = 0
    for _, value in pairs(listOf(tbl)) do
        if value == true then count = count + 1 end
    end
    return count
end

-- guideProgress["group|name"] = { step, stepId }, next to a playerGUID string that is no guide.
local function progressSummary(progress)
    local keys = {}
    for key, entry in pairs(listOf(progress)) do
        if type(key) == "string" and type(entry) == "table" then keys[#keys + 1] = key end
    end
    if #keys == 0 then return nil, nil end
    table.sort(keys)
    local out = {}
    for i = 1, math.min(#keys, MAX_PROGRESS) do
        local entry = progress[keys[i]]
        out[#out + 1] = { guide = keys[i], step = plain(entry.step), stepId = plain(entry.stepId) }
    end
    return out, #keys
end

local function objectiveSummary(objective)
    return {
        type = plain(objective.type),
        text = clean(objective.text),
        numRequired = plain(objective.numRequired),
        numFulfilled = plain(objective.numFulfilled),
        finished = plain(objective.finished),
    }
end

-- questObjectivesCache[questID] = objectives, for the quests in the log only (the cache keeps others too,
-- and [0] is its entry counter).
local function objectivesSummary(cache)
    if type(cache) ~= "table" then return nil end
    local logIDs = {}
    for questID in pairs(ns.Guide.logState()) do logIDs[#logIDs + 1] = questID end
    table.sort(logIDs)
    local out = {}
    for _, questID in ipairs(logIDs) do
        if #out >= MAX_OBJECTIVE_QUESTS then break end
        local objectives = cache[questID]
        if type(objectives) == "table" then
            local quest = { questId = questID, objectives = {} }
            for i, objective in ipairs(objectives) do
                if i > MAX_OBJECTIVES_PER_QUEST then break end
                if type(objective) == "table" then quest.objectives[#quest.objectives + 1] = objectiveSummary(objective) end
            end
            out[#out + 1] = quest
        end
    end
    if #out == 0 then return nil end
    return out
end

-- mobs[zone] = { xp, count }; quests[zone][questID] = xp.
local function mobXp(mobs)
    local total = 0
    for _, entry in pairs(listOf(mobs)) do
        local xp = field(entry, "xp")
        if type(xp) == "number" then total = total + xp end
    end
    return total
end

local function questXp(quests)
    local total = 0
    for _, zone in pairs(listOf(quests)) do
        for _, xp in pairs(listOf(zone)) do
            if type(xp) == "number" then total = total + xp end
        end
    end
    return total
end

-- RXPCTrackingData is AceDB: profiles[name].levels, the profile named in profileKeys["<character> - <realm>"].
-- Older layouts kept levels at the top.
local function trackingLevels(tracking)
    if type(field(tracking, "levels")) == "table" then return tracking.levels end
    local profiles = field(tracking, "profiles")
    if type(profiles) ~= "table" then return nil end
    local prefix = tostring(UnitName("player") or "") .. " - "
    for key, profileName in pairs(listOf(tracking.profileKeys)) do
        if type(key) == "string" and key:sub(1, #prefix) == prefix then
            return field(profiles[profileName], "levels")
        end
    end
    local only, count = nil, 0
    for _, profile in pairs(profiles) do only, count = profile, count + 1 end
    if count == 1 then return field(only, "levels") end
    return nil
end

local function levelSummary(tracking)
    local levels = trackingLevels(tracking)
    if type(levels) ~= "table" then return nil end
    local numbers = {}
    for level, data in pairs(levels) do
        if type(level) == "number" and type(data) == "table" then numbers[#numbers + 1] = level end
    end
    table.sort(numbers)
    local out = {}
    for i = math.max(1, #numbers - MAX_LEVELS + 1), #numbers do
        local level = levels[numbers[i]]
        out[#out + 1] = {
            level = numbers[i],
            deaths = plain(level.deaths),
            totalMobXp = mobXp(level.mobs),
            totalQuestXp = questXp(level.quests),
        }
    end
    if #out == 0 then return nil end
    return out
end

-- Each part reads RXPGuides' private layout, which may change: a part that fails is left out, the rest stays.
local function try(fn, ...)
    local ok, a, b = pcall(fn, ...)
    if ok then return a, b end
    return nil
end

local function readGuide(section, stepSkip)
    local guide = currentGuideTable()
    if not guide then return false end
    section.totalSteps = #guide.steps
    section.guideDisplayName = clean(guide.displayname) or clean(guide.name)
    section.steps = guideSteps(guide, section.currentStep, stepSkip)
    return true
end

local function collect()
    local section = { addon = "RXPGuides" }
    local data = _G.RXPCData
    if type(data) == "table" then
        section.currentGuideName = plain(data.currentGuideName)
        section.currentGuideGroup = plain(data.currentGuideGroup)
        section.currentStep = plain(data.currentStep)
        section.currentStepId = plain(data.currentStepId)
        section.skippedSteps = try(countTrue, data.stepSkip)
        section.guideProgress, section.guideProgressTotal = try(progressSummary, data.guideProgress)
        section.questObjectives = try(objectivesSummary, data.questObjectivesCache)
    end
    section.levels = try(levelSummary, _G.RXPCTrackingData)
    if not try(readGuide, section, field(data, "stepSkip")) then section.stepsUnavailable = true end
    return section
end

-- Registered only with RXPGuides installed (## OptionalDeps loads it first), so without it the dump and its
-- timings stay as they were.
if type(_G.RXPGuides) == "table" or type(_G.RXPCData) == "table" then
    ns.Snapshot.addSection("rxp", collect)
end
