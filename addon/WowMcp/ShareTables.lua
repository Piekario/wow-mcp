-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Table shapes of a shared dump, the way the server reads a saved dump: a table with the keys 1..n is a list,
-- any other is a map with text keys, and an empty table is a list. Data only.

local _, ns = ...

local ShareTables = {}
ns.ShareTables = ShareTables

function ShareTables.isList(value)
    local count = 0
    for _ in pairs(value) do count = count + 1 end
    for index = 1, count do
        if value[index] == nil then return false end
    end
    return true
end

local function keyText(key)
    -- Not %d: the Forever client takes it as a signed 32-bit integer and raises from 2^31.
    if type(key) == "number" and key == math.floor(key) then return ("%.0f"):format(key) end
    return tostring(key)
end

-- A deep copy in which every map has text keys.
function ShareTables.copy(value)
    if type(value) ~= "table" then return value end
    local list, out = ShareTables.isList(value), {}
    for key, item in pairs(value) do
        out[list and key or keyText(key)] = ShareTables.copy(item)
    end
    return out
end

function ShareTables.sortedKeys(map)
    local keys = {}
    for key in pairs(map) do keys[#keys + 1] = key end
    table.sort(keys)
    return keys
end
