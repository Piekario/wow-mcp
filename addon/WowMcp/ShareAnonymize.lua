-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Builds the copy of a dump a player can publish from inside the game: names of players, guilds and pets become
-- aliases, text people wrote is removed, the realm is dropped, and a section without privacy rules is left out.
-- It follows the server's sharedump package step by step (a test requires the same result from both), with the
-- rules generated from it (ShareRules.lua). The saved dump is not changed. Data only.

local _, ns = ...
local Rules, Tables, Aliases, Scrub = ns.ShareRules, ns.ShareTables, ns.ShareAliases, ns.ShareScrub

local ShareAnonymize = {}
ns.ShareAnonymize = ShareAnonymize

local function split(path)
    local parts = {}
    for part in path:gmatch("[^.]+") do parts[#parts + 1] = part end
    return parts
end

-- Path rules by their last key, which is never a wildcard: most fields of a dump have no rule, and finding
-- that out must not cost a walk over every rule.
local PATH_RULES = {}
for _, rule in ipairs(Rules.pathRules) do
    local parts = split(rule.path)
    local last = parts[#parts]
    PATH_RULES[last] = PATH_RULES[last] or {}
    table.insert(PATH_RULES[last], { rule = rule, parts = parts })
end

local function matches(want, have)
    if #want ~= #have then return false end
    for index, part in ipairs(want) do
        if part ~= "*" and part ~= have[index] then return false end
    end
    return true
end

local function findRule(path, key)
    local candidates = PATH_RULES[key]
    if candidates then
        local have = split(path)
        for _, candidate in ipairs(candidates) do
            if matches(candidate.parts, have) then return candidate.rule end
        end
    end
    return Rules.keyRules[key] or false
end

-- Cached by path: list items repeat the same paths thousands of times.
local function ruleFor(self, path, key)
    local rule = self.rules[path]
    if rule == nil then
        rule = findRule(path, key)
        self.rules[path] = rule
    end
    return rule
end

-- The value is not a name the player chose: it equals the sibling field the rule names.
local function keepsDefault(rule, node, text)
    if not rule.unless then return false end
    local sibling = node[rule.unless]
    if type(sibling) ~= "string" then return rule.needsSibling == true end
    return Aliases.fold(sibling) == Aliases.fold(text)
end

local function replacement(self, rule, text)
    local aliases = self.aliases
    if rule.treat == "playerName" then return aliases:player(text) end
    if rule.treat == "guildName" then return aliases:guild(text) end
    if rule.treat == "correspondent" then return aliases:correspondent(text) end
    if rule.treat == "freeText" then return Rules.removedText end
    return aliases:named(rule.alias, text)
end

-- Applies the rule to node[key]; false means the field is not text and is walked into as usual.
local function treat(self, node, key, rule)
    if rule.treat == "drop" then
        node[key] = nil
        return true
    end
    local text = node[key]
    if type(text) ~= "string" then return false end
    if text ~= "" and not Aliases.isAlias(text) and not keepsDefault(rule, node, text) then
        node[key] = replacement(self, rule, text)
    end
    return true
end

local function renamePlayerKeys(self, node)
    for _, key in ipairs(Tables.sortedKeys(node)) do
        if not Aliases.isAlias(key) then
            local value = node[key]
            node[key] = nil
            node[self.aliases:player(key)] = value
        end
    end
end

local applyRules

local function descend(self, path, value)
    if type(value) ~= "table" then return end
    if not Tables.isList(value) then return applyRules(self, path, value) end
    for _, item in ipairs(value) do descend(self, path .. "[]", item) end
end

-- Walks a map in key order, so aliases are numbered the same way every time.
applyRules = function(self, path, node)
    for _, key in ipairs(Tables.sortedKeys(node)) do
        local childPath = path == "" and key or (path .. "." .. key)
        local rule = ruleFor(self, childPath, key)
        if not (rule and treat(self, node, key, rule)) then descend(self, childPath, node[key]) end
    end
    if Rules.playerKeyed[path] then renamePlayerKeys(self, node) end
end

-- Removes the known names from every text and key left in the dump; returns the cleaned copy.
local function scrub(scrubber, value, inTooltip)
    if type(value) == "string" then
        if inTooltip then value = Scrub.cleanTooltip(value) end
        return scrubber:clean(value)
    end
    if type(value) ~= "table" then return value end
    local list, out = Tables.isList(value), {}
    for key, item in pairs(value) do
        if list then
            out[key] = scrub(scrubber, item, inTooltip)
        else
            out[scrubber:clean(key)] = scrub(scrubber, item, inTooltip or key == "tooltip")
        end
    end
    return out
end

local function remove(node, path)
    local parts = split(path)
    for index = 1, #parts - 1 do
        node = node[parts[index]]
        if type(node) ~= "table" then return end
    end
    node[parts[#parts]] = nil
end

-- Copies the sections the rules cover and the fields that describe the dump itself.
local function knownSections(dump)
    local out, leftOut = {}, {}
    for name, value in pairs(dump) do
        name = tostring(name)
        if Rules.metaFields[name] or Rules.knownSections[name] then
            out[name] = Tables.copy(value)
        else
            leftOut[#leftOut + 1] = name
        end
    end
    for _, path in ipairs(Rules.leftOutInGame) do remove(out, path) end
    table.sort(leftOut)
    return out, leftOut
end

local function sectionNames(snapshot)
    local names = {}
    for _, name in ipairs(Tables.sortedKeys(snapshot)) do
        if Rules.knownSections[name] then names[#names + 1] = name end
    end
    return names
end

local function isNumber(text)
    return text:find("^%d+$") ~= nil
end

-- The character's name and every form of the realm name the dump knows.
local function owner(characterKey, dump)
    local character = type(dump.character) == "table" and dump.character or {}
    local name, realms = character.name, {}
    if type(name) ~= "string" or name == "" then name = Aliases.baseName(characterKey) end
    local prefix = name .. "-"
    local suffix = characterKey:sub(1, #prefix) == prefix and characterKey:sub(#prefix + 1)
    -- "<realm number>-<character id>" is no realm name either.
    if suffix and not isNumber(suffix) and not suffix:match("^%d+%-%x%x%x%x+$") then
        realms[#realms + 1] = suffix
    end
    for _, field in ipairs({ "realm", "realmName" }) do
        local realm = character[field]
        if type(realm) == "string" and realm ~= "" then realms[#realms + 1] = realm end
    end
    return name, realms
end

-- characterKey is the key the dump is saved under ("Name", "Name-Realm", "Name-<realm number>" or "Name-<realm number>-<character id>").
-- Returns the anonymized snapshot, the names of its sections and the names of the sections left out for
-- having no privacy rules; nil when the dump has nothing that can be shared.
function ShareAnonymize.run(characterKey, dump)
    local snapshot, leftOut = knownSections(dump)
    local sections = sectionNames(snapshot)
    if #sections == 0 then return nil end
    local self = { aliases = Aliases.new(), rules = {} }
    local name, realms = owner(characterKey, dump)
    self.aliases:own(name)
    applyRules(self, "", snapshot)
    return scrub(Scrub.new(self.aliases:secrets(), realms), snapshot, false), sections, leftOut
end
