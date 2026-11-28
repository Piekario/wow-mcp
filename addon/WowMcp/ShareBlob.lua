-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- The anonymized dump as one line of text the player can copy out of the game and hand to the sharing page:
-- the same JSON file the server's wow_share_dump writes, compressed by the client and written in base64 between
-- a start and an end mark, so a paste that lost its end can be told from a whole one. It only builds text: the
-- addon sends nothing anywhere. Data only.

local _, ns = ...
local Rules, Store, ShareAnonymize, ShareJson = ns.ShareRules, ns.Store, ns.ShareAnonymize, ns.ShareJson

local ShareBlob = {}
ns.ShareBlob = ShareBlob

ShareBlob.PAGE_URL = "https://share.piekasz.tv"
ShareBlob.PREFIX, ShareBlob.SUFFIX = "WowMcpDump1!", "!"

local ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

local function symbol(index)
    return ALPHABET:sub(index + 1, index + 1)
end

local function encodeTriple(chunk)
    local a, b, c = chunk:byte(1, 3)
    local n = a * 65536 + (b or 0) * 256 + (c or 0)
    local first, second = symbol(math.floor(n / 262144)), symbol(math.floor(n / 4096) % 64)
    if not b then return first .. second .. "==" end
    if not c then return first .. second .. symbol(math.floor(n / 64) % 64) .. "=" end
    return first .. second .. symbol(math.floor(n / 64) % 64) .. symbol(n % 64)
end

function ShareBlob.base64(data)
    return (data:gsub("..?.?", encodeTriple))
end

local function identity(snapshot)
    local c = snapshot.character
    return {
        class = c.classToken or c.class, race = c.raceToken or c.race, faction = c.faction, level = c.level,
        locale = c.locale, clientVersion = c.clientVersion, clientBuild = c.clientBuild,
        addonVersion = snapshot.addonVersion,
    }
end

-- The shared file as JSON text, or nil and "noDump" when the character has no saved dump to share.
function ShareBlob.json()
    local dump = Store.savedCurrentCharacter()
    if type(dump) ~= "table" or type(dump.character) ~= "table" then return nil, "noDump" end
    local snapshot, sections, leftOut = ShareAnonymize.run(ns.CharacterKey.current(), dump)
    if not snapshot then return nil, "noDump" end
    return ShareJson.encode({
        format = Rules.format, formatVersion = Rules.formatVersion, source = "addon " .. ns.ADDON_VERSION,
        character = identity(snapshot),
        report = { sections = sections, sectionsLeftOut = #leftOut > 0 and leftOut or nil },
        snapshot = snapshot,
    })
end

local function compress(text)
    local encoding, methods = _G.C_EncodingUtil, _G.Enum and _G.Enum.CompressionMethod
    if type(encoding) ~= "table" or type(encoding.CompressString) ~= "function" or type(methods) ~= "table" then return nil end
    local ok, packed = pcall(encoding.CompressString, text, methods.Deflate)
    if ok and type(packed) == "string" and packed ~= "" then return packed end
    return nil
end

-- The text to paste into the sharing page. Without it: nil and "noDump", "noCompression" (the client cannot
-- compress) or "failed" (building the copy raised an error).
function ShareBlob.text()
    local ok, json, reason = pcall(ShareBlob.json)
    if not ok then return nil, "failed" end
    if not json then return nil, reason end
    local packed = compress(json)
    if not packed then return nil, "noCompression" end
    return ShareBlob.PREFIX .. ShareBlob.base64(packed) .. ShareBlob.SUFFIX
end

-- The page address with that text after the #: one thing to copy. A browser keeps that part of an address to
-- itself, so the dump reaches the endpoint only when the player presses Share on the page.
function ShareBlob.address()
    local text, reason = ShareBlob.text()
    if not text then return nil, reason end
    return ShareBlob.PAGE_URL .. "/#" .. text
end
