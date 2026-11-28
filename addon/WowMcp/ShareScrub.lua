-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Removes known names from free-running text of a shared dump (quest texts greet the character, a tooltip names
-- the crafter): player GUIDs, the realm name, and player and guild names as whole words in any letter case.
-- The server's sharedump package does the same to the file it writes. Data only.

local _, ns = ...
local Rules, lower = ns.ShareRules, ns.ShareAliases.lower

local ShareScrub = {}
ShareScrub.__index = ShareScrub
ns.ShareScrub = ShareScrub

local GUID = "Player%-%d+%-%x%x%x%x%x%x+"
local WORD = "[0-9A-Za-z\128-\255]+"
local MIN_NAME, MIN_REALM = 2, 3

local function letters(text)
    return #(text:gsub("[\128-\191]", ""))
end

-- The text in lower case with the punctuation outside ASCII blanked (no-break space, typographic quotes and
-- dashes, CJK punctuation), byte for byte as long as the text, so a name next to « or “ still counts as a word.
local function shadow(text)
    local low = lower(text)
    if not low:find("[\194\226\227]") then return low end
    low = low:gsub("\194[\160-\191]", "  ")
    low = low:gsub("\226[\128\129][\128-\191]", "   ")
    return (low:gsub("\227\128[\128-\191]", "   "))
end

local function isWordAt(low, index)
    return index >= 1 and index <= #low and low:find("^" .. WORD, index) ~= nil
end

-- Replaces every occurrence of a lower-case phrase that is not part of a longer word.
local function replacePhrase(text, phrase, alias, wholeWord)
    local low = shadow(text)
    local parts, copied, from = nil, 1, 1
    while true do
        local first, last = low:find(phrase, from, true)
        if not first then break end
        if wholeWord and (isWordAt(low, first - 1) or isWordAt(low, last + 1)) then
            from = first + 1
        else
            parts = parts or {}
            parts[#parts + 1] = text:sub(copied, first - 1)
            parts[#parts + 1] = alias
            copied, from = last + 1, last + 1
        end
    end
    if not parts then return text end
    parts[#parts + 1] = text:sub(copied)
    return table.concat(parts)
end

-- Replaces every word that is a known one-word name: one pass, however many names there are.
local function replaceWords(text, words)
    local low = shadow(text)
    local parts, copied, from = nil, 1, 1
    while true do
        local first, last = low:find(WORD, from)
        if not first then break end
        local alias = words[low:sub(first, last)]
        if alias then
            parts = parts or {}
            parts[#parts + 1] = text:sub(copied, first - 1)
            parts[#parts + 1] = alias
            copied = last + 1
        end
        from = last + 1
    end
    if not parts then return text end
    parts[#parts + 1] = text:sub(copied)
    return table.concat(parts)
end

local function longestFirst(a, b)
    local la, lb = letters(a.name), letters(b.name)
    if la ~= lb then return la > lb end
    return a.name < b.name
end

-- secrets: folded name -> alias; realms: every form of the realm name the dump knows.
function ShareScrub.new(secrets, realms)
    local self = setmetatable({ words = {}, phrases = {}, firstWords = {}, realms = {} }, ShareScrub)
    for name, alias in pairs(secrets) do
        if letters(name) >= MIN_NAME and not Rules.aliasWords[name] then
            local low = shadow(name)
            if low:find("^" .. WORD .. "$") then
                self.words[low] = alias
            else
                self.phrases[#self.phrases + 1] = { name = low, alias = alias }
                self.firstWords[low:match(WORD) or ""] = true
            end
        end
    end
    table.sort(self.phrases, longestFirst)
    for _, realm in ipairs(realms) do
        if letters(realm) >= MIN_REALM then self.realms[#self.realms + 1] = lower(realm) end
    end
    return self
end

-- Whether the text holds the first word of any name of several words. A guild roster brings hundreds of such
-- names, and trying each of them on every text of the dump would freeze the game for seconds.
local function mayHoldPhrase(self, text)
    if self.firstWords[""] then return true end
    for word in shadow(text):gmatch(WORD) do
        if self.firstWords[word] then return true end
    end
    return false
end

function ShareScrub:clean(text)
    text = text:gsub(GUID, Rules.guidAlias)
    for _, realm in ipairs(self.realms) do text = replacePhrase(text, realm, Rules.realmAlias, false) end
    if mayHoldPhrase(self, text) then
        for _, phrase in ipairs(self.phrases) do text = replacePhrase(text, phrase.name, phrase.alias, true) end
    end
    return replaceWords(text, self.words)
end

-- A tooltip line in angle brackets may be "<Made by Name>" in the client's language: only known instructions stay.
function ShareScrub.cleanTooltip(text)
    return (text:gsub("<[^<>\n]*>", function(tag)
        if Rules.harmlessTags[lower(tag)] or tag == Rules.removedTag then return tag end
        return Rules.removedTag
    end))
end
