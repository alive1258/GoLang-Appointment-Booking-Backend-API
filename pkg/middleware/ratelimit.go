package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/response"
)

type visitor struct {
    lastSeen time.Time
    count    int
}

type RateLimiter struct {
    mu       sync.Mutex
    visitors map[string]*visitor
    limit    int
    window   time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
    rl := &RateLimiter{
        visitors: make(map[string]*visitor),
        limit:    limit,
        window:   window,
    }
    go rl.cleanup()
    return rl
}

func (rl *RateLimiter) cleanup() {
    for {
        time.Sleep(time.Minute)
        rl.mu.Lock()
        for ip, v := range rl.visitors {
            if time.Since(v.lastSeen) > rl.window {
                delete(rl.visitors, ip)
            }
        }
        rl.mu.Unlock()
    }
}

func (rl *RateLimiter) Middleware() echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            ip := c.RealIP()
            rl.mu.Lock()
            v, ok := rl.visitors[ip]
            if !ok {
                v = &visitor{}
                rl.visitors[ip] = v
            }
            if time.Since(v.lastSeen) > rl.window {
                v.count = 0
            }
            v.lastSeen = time.Now()
            v.count++
            if v.count > rl.limit {
                rl.mu.Unlock()
                c.Response().Header().Set("Retry-After", "60")
                return response.Custom(c, http.StatusTooManyRequests, "rate limit exceeded", nil)
            }
            rl.mu.Unlock()
            return next(c)
        }
    }
}