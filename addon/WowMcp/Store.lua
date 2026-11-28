-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- SavedVariables (WowMcpDB): character dumps, settings and the beasts observed on the account.
-- The game replaces WowMcpDB after the addon files load, so every
-- function reads the global at call time and never caches it.

local _, ns = ...

WowMcpDB = WowMcpDB or {}

local Store = {}
ns.Store = Store

-- Dump of the character being played; creates an empty one if none exists yet.
function Store.currentCharacter()
    local key = ns.CharacterKey.current()
    WowMcpDB.characters = WowMcpDB.characters or {}
    WowMcpDB.characters[key] = WowMcpDB.characters[key] or {}
    return WowMcpDB.characters[key]
end

-- Prepares WowMcpDB for a new dump; returns the character key -> dump map.
function Store.openCharacters()
    WowMcpDB.schema = ns.SCHEMA_VERSION
    WowMcpDB.characters = WowMcpDB.characters or {}
    return WowMcpDB.characters
end

function Store.saveCharacter(key, snapshot)
    WowMcpDB.characters[key] = snapshot
    WowMcpDB.last = key
end

-- Saved dump of the character being played, or nil; creates nothing.
function Store.savedCurrentCharacter()
    return WowMcpDB.characters and WowMcpDB.characters[ns.CharacterKey.current()]
end

-- Key and dump of the character from the last dump on this account.
function Store.lastSaved()
    local key = WowMcpDB.last
    return key, key and WowMcpDB.characters and WowMcpDB.characters[key]
end

-- Settings for the panel, played time and disabled sections (panelHidden, panelPoint, played, disabledSections).
function Store.settings()
    if type(WowMcpDB.settings) ~= "table" then WowMcpDB.settings = {} end
    return WowMcpDB.settings
end

-- Whether the section is disabled by /mcp off. Creates nothing in settings.
function Store.isSectionDisabled(name)
    local disabled = Store.settings().disabledSections
    return type(disabled) == "table" and disabled[name] == true
end

function Store.setSectionDisabled(name, disabled)
    local settings = Store.settings()
    if disabled then
        if type(settings.disabledSections) ~= "table" then settings.disabledSections = {} end
        settings.disabledSections[name] = true
    elseif type(settings.disabledSections) == "table" then
        settings.disabledSections[name] = nil
        if next(settings.disabledSections) == nil then settings.disabledSections = nil end
    end
end

-- Beasts the account's Hunters tamed or examined with Beast Lore (Beasts.lua): creature ID -> observation. Account-wide,
-- because a beast is the same for every character; each Hunter's dump carries a copy (section beasts).
function Store.beasts()
    if type(WowMcpDB.beasts) ~= "table" then WowMcpDB.beasts = {} end
    return WowMcpDB.beasts
end
