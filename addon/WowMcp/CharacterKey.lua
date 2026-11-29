-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- The key a character's dump is saved under in WowMcpDB.characters, and the move of a dump an older addon saved
-- under another key.

local _, ns = ...

local CharacterKey = {}
ns.CharacterKey = CharacterKey

local sessionKey

local function realmName()
    for _, name in ipairs({ "GetRealmName", "GetNormalizedRealmName" }) do
        local read = _G[name]
        if type(read) == "function" then
            local ok, realm = pcall(read)
            if ok and type(realm) == "string" and realm ~= "" then return realm end
        end
    end
    return nil
end

-- The player's GUID is "Player-<realm number>-<character id>" also in builds that give no realm name.
function CharacterKey.playerGuid()
    local read = _G.UnitGUID
    if type(read) ~= "function" then return nil end
    local ok, guid = pcall(read, "player")
    guid = ok and ns.Compat.plain(guid)
    return type(guid) == "string" and guid:match("^Player%-%d+%-%x+$") and guid or nil
end

local function guidParts()
    local guid = CharacterKey.playerGuid()
    if not guid then return nil end
    return guid:match("^Player%-(%d+)%-(%x+)$")
end

function CharacterKey.realmId()
    return (guidParts())
end

local function playerTokens()
    local _, classToken = UnitClass("player")
    local _, raceToken = UnitRace("player")
    return classToken, raceToken
end

-- Whether a saved dump can be the player's: same class and race, and not the dump of another GUID.
local function isOwnDump(dump)
    local character = type(dump) == "table" and dump.character
    if type(character) ~= "table" then return false end
    local classToken, raceToken = playerTokens()
    if not classToken or character.classToken ~= classToken or character.raceToken ~= raceToken then return false end
    local guid = CharacterKey.playerGuid()
    return not (guid and type(character.guid) == "string" and character.guid ~= guid)
end

-- A client without a realm name and without a readable GUID: the character keeps the key it already has.
-- Returns the one saved "Name-..." key whose dump can be the player's, or nil when there is none or more than one.
local function savedRealmKey(name)
    local characters = WowMcpDB.characters
    if type(characters) ~= "table" then return nil end
    local prefix, found = name .. "-", nil
    for key, dump in pairs(characters) do
        if type(key) == "string" and key:sub(1, #prefix) == prefix and isOwnDump(dump) then
            if found then return nil end
            found = key
        end
    end
    return found
end

-- Forever shows several characters of one account under one name on one realm (UnitName gives "Piekasz" for
-- "Piekasz Forever" and "Piekasz Bank"), so without a realm name the key carries the whole GUID.
-- shortcut: a client that gives the realm name is trusted to keep names unique on it.
local function realmlessKey(name)
    local realmId, characterId = guidParts()
    if realmId then return name .. "-" .. realmId .. "-" .. characterId end
    return savedRealmKey(name)
end

-- Character key in WowMcpDB.characters: "Name-Realm"; when the client gives no realm name,
-- "Name-<realm number>-<character id>" from the GUID, then the saved key of this character (savedRealmKey), and
-- only then just the name.
function CharacterKey.current()
    if sessionKey then return sessionKey end
    local name = UnitName("player") or "unknown"
    local realm = realmName()
    local key = realm and (name .. "-" .. realm) or realmlessKey(name)
    -- Remembered for the session: at logout the client may no longer tell the class, and the key must not change.
    sessionKey = key
    return key or name
end

local function isLegacyDump(dump)
    local character = type(dump) == "table" and dump.character
    return type(character) == "table" and character.guid == nil
end

-- The one "Name-Realm" key an addon before 0.23.0 left for this character, or nil when several dumps fit.
local function loneLegacyKey(name, skip)
    local characters = WowMcpDB.characters
    local prefix, found = name .. "-", nil
    for key, dump in pairs(characters) do
        if type(key) == "string" and key ~= skip and key:sub(1, #prefix) == prefix
            and isLegacyDump(dump) and isOwnDump(dump) then
            if found then return nil end
            found = key
        end
    end
    return found
end

-- Keys this character's dump could have been saved under by an older addon: the bare name (no realm known),
-- "Name-<realm number>" (0.20.0 to 0.22.0, shared by same-named characters of a realm) and a kept "Name-Realm".
local function formerKeys(name)
    local keys = { name }
    local realmId = CharacterKey.realmId()
    local numbered = realmId and (name .. "-" .. realmId)
    keys[#keys + 1] = numbered
    keys[#keys + 1] = loneLegacyKey(name, numbered)
    return keys
end

local function dumpedAt(dump)
    return type(dump) == "table" and type(dump.dumpedAt) == "number" and dump.dumpedAt or 0
end

local function levelsAbove(list, level)
    if type(list) ~= "table" then return false end
    for _, entry in ipairs(list) do
        if type(entry) == "table" and type(entry.level) == "number" and entry.level > level then return true end
    end
    return false
end

-- A dump that remembers a higher level than the player has carried the deaths and events of a same-named
-- character that shared its key, so nothing of it is kept.
local function carriesAnotherCharacter(dump)
    local level = ns.Compat.plain(UnitLevel("player"))
    if type(level) ~= "number" then return false end
    return (type(dump.character.level) == "number" and dump.character.level > level)
        or levelsAbove(type(dump.deaths) == "table" and dump.deaths.recent, level)
        or levelsAbove(type(dump.eventLog) == "table" and dump.eventLog.entries, level)
end

local function adoptFrom(characters, former, key)
    local dump = characters[former]
    if former == key or not isOwnDump(dump) then return false end
    local newer = type(characters[key]) ~= "table" or dumpedAt(dump) > dumpedAt(characters[key])
    if newer and not carriesAnotherCharacter(dump) then characters[key] = dump end
    characters[former] = nil
    local taken = characters[key] == dump
    if WowMcpDB.last == former then WowMcpDB.last = taken and key or nil end
    return taken
end

-- Moves the dump an older addon saved under a former key to the character's key: the newer of the two dumps stays
-- and the former entry is removed. A former dump of another class or race is another character's and stays.
-- Returns the key that received a dump, or nil.
function CharacterKey.adoptFormerDump()
    local characters = WowMcpDB.characters
    local name = UnitName("player")
    if type(characters) ~= "table" or type(name) ~= "string" then return nil end
    local key, adopted = CharacterKey.current(), false
    for _, former in ipairs(formerKeys(name)) do
        adopted = adoptFrom(characters, former, key) or adopted
    end
    return adopted and key or nil
end
