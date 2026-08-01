-- Leaky Bucket Algorithm
-- KEYS[1]: The rate limit key
-- ARGV[1]: Capacity (bucket size, max requests allowed in the queue)
-- ARGV[2]: Leak Rate (requests drained/processed per second)
-- ARGV[3]: Requested (water drops to add, usually 1)

local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local leak_rate = tonumber(ARGV[2])
local requested = tonumber(ARGV[3])

-- 1. Get the single source of truth clock from Redis
local redis_time = redis.call('TIME')
local now = tonumber(redis_time[1])

-- 2. Retrieve current water level
local state = redis.call('HMGET', key, 'water', 'last_leak')
local current_water = tonumber(state[1])
local last_leak = tonumber(state[2])

if current_water == nil then
    current_water = 0
    last_leak = now
else
    -- Calculate how much water leaked out since last request
    local time_passed = math.max(0, now - last_leak)
    local leaked_water = math.floor(time_passed * leak_rate)
    
    current_water = math.max(0, current_water - leaked_water)
    
    if leaked_water > 0 then
        last_leak = now
    end
end

local allowed = 0
local remaining = math.max(0, capacity - current_water)
local reset_time = now + math.ceil(current_water / leak_rate)

-- 3. Check if the bucket has enough room for the new request
if current_water + requested <= capacity then
    allowed = 1
    current_water = current_water + requested
    remaining = capacity - current_water
    
    redis.call('HSET', key, 'water', current_water, 'last_leak', last_leak)
    
    -- Set TTL (time until bucket is completely empty + buffer)
    local ttl = math.ceil(current_water / leak_rate) + 5
    redis.call('EXPIRE', key, ttl)
else
    remaining = 0
end

return {allowed, remaining, reset_time}
