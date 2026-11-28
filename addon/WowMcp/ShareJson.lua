-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Writes a shared dump as JSON text. Maps are written in key order, so the same dump always gives the same
-- text. Data only.

local _, ns = ...
local Tables = ns.ShareTables

local ShareJson = {}
ns.ShareJson = ShareJson

local ESCAPES = { ['"'] = '\\"', ["\\"] = "\\\\", ["\n"] = "\\n", ["\r"] = "\\r", ["\t"] = "\\t" }

local function escape(char)
    return ESCAPES[char] or ("\\u%04x"):format(char:byte())
end

local function quote(text)
    return '"' .. text:gsub('[%z\1-\31"\\]', escape) .. '"'
end

local function number(value)
    if value ~= value or value == math.huge or value == -math.huge then return "null" end
    -- A process locale with a decimal comma would otherwise break the JSON.
    return (tostring(value):gsub(",", "."))
end

local write

local function writeList(list, out)
    out[#out + 1] = "["
    for index, item in ipairs(list) do
        if index > 1 then out[#out + 1] = "," end
        write(item, out)
    end
    out[#out + 1] = "]"
end

local function writeMap(map, out)
    out[#out + 1] = "{"
    for index, key in ipairs(Tables.sortedKeys(map)) do
        if index > 1 then out[#out + 1] = "," end
        out[#out + 1] = quote(key)
        out[#out + 1] = ":"
        write(map[key], out)
    end
    out[#out + 1] = "}"
end

write = function(value, out)
    local kind = type(value)
    if kind == "table" then
        if Tables.isList(value) then writeList(value, out) else writeMap(value, out) end
    elseif kind == "string" then
        out[#out + 1] = quote(value)
    elseif kind == "number" then
        out[#out + 1] = number(value)
    elseif kind == "boolean" then
        out[#out + 1] = tostring(value)
    else
        out[#out + 1] = "null"
    end
end

-- value: plain data whose maps have text keys (see ShareTables.copy).
function ShareJson.encode(value)
    local out = {}
    write(value, out)
    return table.concat(out)
end
