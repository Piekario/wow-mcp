-- SPDX-License-Identifier: GPL-3.0-or-later
-- Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

-- Browse rows waiting to be read. Reading a row builds its tooltip, and a full scan by another addon delivers tens of
-- thousands of rows in a stream of events, so the rows are read a few at a time and only the first ones of a search:
-- the auctions section keeps a bounded number of prices anyway. A client without timers reads everything at once.

local _, ns = ...
local plain = ns.Compat.plain

local Queue = {}
ns.AuctionBrowseQueue = Queue

Queue.MAX_ROWS = 400
local ROWS_PER_SLICE = 10
local SLICE_SECONDS = 0.1

local pending, head = {}, 1
local taken, takenCount, offered = {}, 0, 0
local scheduled = false
local reader = function() end

function Queue.rowID(key)
    return tostring(plain(key.itemID)) .. ":" .. tostring(plain(key.itemLevel)) .. ":" .. tostring(plain(key.itemSuffix))
end

local function nextSlice(size)
    local last = math.min(#pending, head + size - 1)
    local slice = {}
    for index = head, last do slice[#slice + 1] = pending[index] end
    head = last + 1
    if head > #pending then pending, head = {}, 1 end
    return slice
end

local drain

local function schedule()
    if scheduled or head > #pending then return end
    local after = ns.Compat.resolve("C_Timer.After")
    if not after then return drain(#pending) end
    scheduled = true
    after(SLICE_SECONDS, function() drain(ROWS_PER_SLICE) end)
end

function drain(size)
    scheduled = false
    local slice = nextSlice(size)
    if #slice > 0 then pcall(reader, slice) end
    schedule()
end

-- reader(rows) gets each slice: a list of { id = row ID, result = the client's browse result }.
function Queue.setReader(read)
    reader = read
end

function Queue.clear()
    pending, head = {}, 1
    taken, takenCount, offered = {}, 0, 0
end

-- Rows of the current search; those past MAX_ROWS are counted and left unread.
function Queue.offer(results)
    for _, result in ipairs(results) do
        local id = Queue.rowID(type(result.itemKey) == "table" and result.itemKey or {})
        if not taken[id] then
            offered = offered + 1
            if takenCount < Queue.MAX_ROWS then
                taken[id], takenCount = true, takenCount + 1
                pending[#pending + 1] = { id = id, result = result }
            end
        end
    end
    schedule()
end

-- Rows already taken that have to be read once more (their item data has arrived).
function Queue.again(rows)
    for _, row in ipairs(rows) do pending[#pending + 1] = row end
    schedule()
end

-- How many rows the current search had and how many of them are read.
function Queue.counts()
    return offered, takenCount
end
