package middleware

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
	"golang.org/x/time/rate"
)

// ipRateLimiter 基于 IP 维护令牌桶限流器。
type ipRateLimiter struct {
	limiters sync.Map
	rps      rate.Limit
	burst    int
}

// allow 判断指定 IP 是否允许通过当前请求。
func (r *ipRateLimiter) allow(ip string) bool {
	if v, ok := r.limiters.Load(ip); ok {
		return v.(*rate.Limiter).Allow()
	}
	lim := rate.NewLimiter(r.rps, r.burst)
	actual, _ := r.limiters.LoadOrStore(ip, lim)
	return actual.(*rate.Limiter).Allow()
}

// RateLimiter 返回基于客户端 IP 的令牌桶限流中间件。
// rps 为每秒允许的请求数，burst 为突发容量。
func RateLimiter(rps, burst int) gin.HandlerFunc {
	if rps <= 0 {
		rps = 1
	}
	if burst <= 0 {
		burst = 1
	}
	rl := &ipRateLimiter{rps: rate.Limit(rps), burst: burst}
	return func(c *gin.Context) {
		if !rl.allow(c.ClientIP()) {
			response.Error(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}
		c.Next()
	}
}
