-- Token Bucket Algorithm (Atomic Lua Script)
-- KEYS[1]: The rate limit key (e.g., {ratelimit:127.0.0.1}:/api/v1)
-- ARGV[1]: Capacity (maximum burst of tokens)
-- ARGV[2]: Fill Rate (tokens added per second)
-- ARGV[3]: Requested tokens (usually 1)

local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local rate = tonumber(ARGV[2])
local requested = tonumber(ARGV[3])

-- 1. Get the single source of truth clock from Redis
local redis_time = redis.call('TIME')
local now = tonumber(redis_time[1]) -- Seconds since epoch

-- 2. Retrieve the current bucket state from Redis
local state = redis.call('HMGET', key, 'tokens', 'last_refill')
local current_tokens = tonumber(state[1])
local last_refill = tonumber(state[2])

if current_tokens == nil then
    -- First time seeing this client: start with full capacity
    current_tokens = capacity
    last_refill = now
else
    -- Calculate how many tokens to add based on elapsed time
    local time_passed = math.max(0, now - last_refill)
    local tokens_to_add = math.floor(time_passed * rate)
    
    current_tokens = math.min(capacity, current_tokens + tokens_to_add)
    
    -- Only update last_refill time if we actually added tokens
    if tokens_to_add > 0 then
        last_refill = now
    end
end

local allowed = 0
local remaining = current_tokens
-- Approximate time until bucket is completely full
local reset_time = now + math.ceil(capacity / rate)

-- 3. Check if we have enough tokens to allow the request
if current_tokens >= requested then
    allowed = 1
    current_tokens = current_tokens - requested
    remaining = current_tokens
    
    -- Save the updated state back to Redis
    redis.call('HSET', key, 'tokens', current_tokens, 'last_refill', last_refill)
    
    -- Set a TTL so old inactive keys get cleaned up (Time to refill + 5s buffer)
    local ttl = math.ceil(capacity / rate) + 5
    redis.call('EXPIRE', key, ttl)
end

-- 4. Return [Allowed (1 or 0), Remaining Tokens, Reset Time]
return {allowed, remaining, reset_time}
