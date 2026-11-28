-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Stable replacements for names in a shared dump: the same name always gets the same alias within one dump.
-- The server's sharedump package hands out the same aliases in the same order. Data only.

local _, ns = ...
local Rules = ns.ShareRules

local ShareAliases = {}
ShareAliases.__index = ShareAliases
ns.ShareAliases = ShareAliases

local PREFIXES = {}
for _, prefix in ipairs(Rules.aliasPrefixes) do PREFIXES[prefix] = true end

-- A value that is already an alias ("Player", "Guild 2"), so a shared dump can be shared again unchanged.
function ShareAliases.isAlias(name)
    local prefix, number = name:match("^([A-Za-z]+)(.*)$")
    return PREFIXES[prefix] == true and (number == "" or number:find("^ %d+$") ~= nil)
end

local function lowerLetter(letter)
    return string.char(letter:byte() + 32)
end

-- Lower case for ASCII letters only. string.lower and the %a, %w, %s and %c classes follow the locale of the
-- process, which may change the bytes of UTF-8 text, so the sharing code never uses them on dump text.
-- shortcut: letters outside ASCII are not folded (the client's Lua has no Unicode tables), so "Ærion" and
-- "ærion" are two names; upgrade if a dump ever spells one name in two cases.
function ShareAliases.lower(text)
    return (text:gsub("[A-Z]", lowerLetter))
end

function ShareAliases.fold(name)
    return ShareAliases.lower(name:match("^[ \t\r\n]*(.-)[ \t\r\n]*$"))
end

-- Cuts the realm from "Name-Realm", the form some clients use for other players.
function ShareAliases.baseName(name)
    local cut = name:find("-", 1, true)
    return cut and cut > 1 and name:sub(1, cut - 1) or name
end

function ShareAliases.new()
    return setmetatable({ players = {}, playerCount = 0, guilds = {}, guildCount = 0, lists = {} }, ShareAliases)
end

function ShareAliases:own(name)
    local key = ShareAliases.fold(ShareAliases.baseName(name))
    if key == "" or ShareAliases.isAlias(name) then return end
    self.players[key] = Rules.selfAlias
    self.playerCount = 1
end

function ShareAliases:player(name)
    local key = ShareAliases.fold(ShareAliases.baseName(name))
    if key == "" then return name end
    if not self.players[key] then
        self.playerCount = self.playerCount + 1
        self.players[key] = Rules.selfAlias .. " " .. self.playerCount
    end
    return self.players[key]
end

function ShareAliases:guild(name)
    local key = ShareAliases.fold(name)
    if key == "" then return name end
    if not self.guilds[key] then
        self.guildCount = self.guildCount + 1
        self.guilds[key] = "Guild " .. self.guildCount
    end
    return self.guilds[key]
end

-- An alias that holds only in fields of the same kind (prefix), e.g. "Macro 2".
function ShareAliases:named(prefix, name)
    local list = self.lists[prefix]
    if not list then
        list = { known = {}, count = 0 }
        self.lists[prefix] = list
    end
    local key = ShareAliases.fold(name)
    if not list.known[key] then
        list.count = list.count + 1
        list.known[key] = prefix .. " " .. list.count
    end
    return list.known[key]
end

-- A mail sender or auction owner: the player alias when the name is a known player, otherwise a "Sender" alias.
function ShareAliases:correspondent(name)
    return self.players[ShareAliases.fold(ShareAliases.baseName(name))] or self:named("Sender", name)
end

-- The names that must not survive anywhere, folded, with their aliases: players and guilds.
function ShareAliases:secrets()
    local out = {}
    for name, alias in pairs(self.players) do out[name] = alias end
    for name, alias in pairs(self.guilds) do out[name] = alias end
    return out
end
