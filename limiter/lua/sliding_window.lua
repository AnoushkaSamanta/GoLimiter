-- Approximate Sliding Window Algorithm (O(1) Memory)
-- KEYS[1]: The base rate limit key
-- ARGV[1]: Capacity (max requests allowed in the window)
-- ARGV[2]: Window size in seconds
-- ARGV[3]: Requested tokens

local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local window_size = tonumber(ARGV[2])
local requested = tonumber(ARGV[3])

-- Get the single source of truth clock from Redis
local redis_time = redis.call('TIME')
local now = tonumber(redis_time[1])

-- Calculate the current window's start timestamp (e.g. 12:00:00)
local current_window_start = math.floor(now / window_size) * window_size
local previous_window_start = current_window_start - window_size

-- Construct exact keys for the two windows
local current_key = key .. ':' .. current_window_start
local previous_key = key .. ':' .. previous_window_start

-- Fetch counts
local current_count = tonumber(redis.call('GET', current_key) or '0')
local previous_count = tonumber(redis.call('GET', previous_key) or '0')

-- Calculate weighted count
local time_passed = now - current_window_start
local time_remaining_percentage = (window_size - time_passed) / window_size

-- Estimated total requests in the sliding window
local estimated_count = math.floor(previous_count * time_remaining_percentage) + current_count

local allowed = 0
-- Calculate the true remaining capacity ignoring this specific request's size
local remaining = math.max(0, capacity - estimated_count)
local reset_time = current_window_start + window_size

if estimated_count + requested <= capacity then
    allowed = 1
    remaining = remaining - requested
    
    -- Increment the current window counter
    redis.call('INCRBY', current_key, requested)
    
    -- Set TTLs so Redis automatically cleans up old windows (lives for 2 windows)
    redis.call('EXPIRE', current_key, window_size * 2)
end

return {allowed, remaining, reset_time}
