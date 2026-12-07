package middleware

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type ClientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type IPRateLimiter struct {
	limiters map[string]*ClientLimiter
	mu       sync.Mutex
	limit    rate.Limit
	burst    int
}

func NewIPRateLimiter(limit rate.Limit, burst int) *IPRateLimiter {
	return &IPRateLimiter{
		limiters: make(map[string]*ClientLimiter),
		limit:    limit,
		burst:    burst,
	}
}

func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.Lock()
	defer i.mu.Unlock()

	if value, ok := i.limiters[ip]; ok {
		value.lastSeen = time.Now()
		return value.limiter
	}

	limiter := rate.NewLimiter(i.limit, i.burst)
	clientLimiter := ClientLimiter{
		limiter:  limiter,
		lastSeen: time.Now(),
	}
	i.limiters[ip] = &clientLimiter

	return limiter
}

func ConfigRateLimiter(limiter *IPRateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		clientLimiter := limiter.GetLimiter(ip)
		if !clientLimiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"message": "Too many Requests",
			})
			return
		}
		c.Next()
	}
}

func (i *IPRateLimiter) Cleanup() {
	i.mu.Lock()
	defer i.mu.Unlock()

	now := time.Now()
	for ip, value := range i.limiters {
		checkLastSeen := now.Sub(value.lastSeen)
		if checkLastSeen > 10*time.Minute {
			delete(i.limiters, ip)
		}
	}
}

func (i *IPRateLimiter) StartCleanUp(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			i.Cleanup()
		case <-ctx.Done():
			return
		}
	}
}
