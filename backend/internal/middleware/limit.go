package middleware

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"
)

func getClientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func getLuaTokenScript() string {

	script := `
		
		-- Configuration
		local capacity = tonumber(ARGV[1])
		local refill_rate = tonumber(ARGV[2])
		local buffer = 10
		local allowed = 0

		local ttl = (capacity / refill_rate) + buffer

		-- Get current Redis time (microseconds)
		local time = redis.call("TIME")
		local now = tonumber(time[1]) + (tonumber(time[2]) / 1000000)

		-- Retrieve bucket data
		local bucket = redis.call(
			"HMGET",
			KEYS[1],
			"tokens",
			"last_refill"
		)

		local tokens = tonumber(bucket[1])
		local last_refill = tonumber(bucket[2])

		-- Initialize bucket if it doesn't exist
		if not tokens or not last_refill then
			tokens = capacity
			last_refill = now
		end

		-- Calculate elapsed time
		local elapsed = math.max(0, now - last_refill)

		-- Replenish tokens
		tokens = math.min(
			capacity,
			tokens + (elapsed * refill_rate)
		)

		-- Update timestamp
		last_refill = now

		-- Check token availability
		if tokens >= 1 then
			tokens = tokens - 1
			allowed = 1
		else
			allowed = 0
		end

		redis.call(
			"HSET",
			KEYS[1],
			"tokens", tokens,
			"last_refill", last_refill
		)
		
		redis.call("EXPIRE", KEYS[1], ttl)

		return allowed
	`

	return script
}

func runTokenLimitingScript(
	ctx context.Context,
	keyValue string,
	redisClient *redis.Client,
) (int, error) {
	script := getLuaTokenScript()

	key := fmt.Sprintf("rate_limit:user:%v", keyValue)

	result, err := redisClient.Eval(
		ctx,
		script,
		[]string{key},
		os.Getenv("RATE_LIMIT_CAPACITY"),
		os.Getenv("RATE_LIMIT_REFILL_RATE"),
	).Int()

	if err != nil {
		return 0, err
	}

	return result, nil
}

func TokenRateLimtingUserId(next http.Handler, redisClient *redis.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		userID, ok := GetUserID(r.Context())

		if !ok {
			http.Error(w, "user id is required", http.StatusNotFound)
			return
		}

		res, err := runTokenLimitingScript(r.Context(), strconv.FormatInt(userID, 10), redisClient)

		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if res == 0 {
			w.Header().Set("Retry-After", "5")
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func TokenRateLimtingUserIp(next http.Handler, redisClient *redis.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ip := getClientIP(r)

		res, err := runTokenLimitingScript(r.Context(), ip, redisClient)

		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		if res == 0 {
			w.Header().Set("Retry-After", "5")
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
