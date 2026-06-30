package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
	"golang.org/x/time/rate"
)

// ipEntry 存储限流器及其最后访问时间，用于过期条目清理。
type ipEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// ipRateLimiter 基于 IP 维护令牌桶限流器。
type ipRateLimiter struct {
	limiters   sync.Map
	rps        rate.Limit
	burst      int
	cleanupInt time.Duration
	ttl        time.Duration
	done       chan struct{}
}

// allow 判断指定 IP 是否允许通过当前请求。
func (r *ipRateLimiter) allow(ip string) bool {
	v, ok := r.limiters.Load(ip)
	if ok {
		entry := v.(*ipEntry)
		entry.lastSeen = time.Now()
		return entry.limiter.Allow()
	}
	lim := rate.NewLimiter(r.rps, r.burst)
	entry := &ipEntry{limiter: lim, lastSeen: time.Now()}
	actual, _ := r.limiters.LoadOrStore(ip, entry)
	return actual.(*ipEntry).limiter.Allow()
}

// cleanup 定期清理超过 TTL 未活动的 IP 条目，防止内存泄漏。
func (r *ipRateLimiter) cleanup() {
	ticker := time.NewTicker(r.cleanupInt)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			r.limiters.Range(func(key, value interface{}) bool {
				entry := value.(*ipEntry)
				if now.Sub(entry.lastSeen) > r.ttl {
					r.limiters.Delete(key)
				}
				return true
			})
		case <-r.done:
			return
		}
	}
}

// Stop 停止后台清理协程。
func (r *ipRateLimiter) Stop() {
	close(r.done)
}

// RateLimiter 返回基于客户端 IP 的令牌桶限流中间件。
// rps 为每秒允许的请求数，burst 为突发容量。
// 启动后台协程定期清理超过 10 分钟未活动的 IP 条目。
func RateLimiter(rps, burst int) gin.HandlerFunc {
	if rps <= 0 {
		rps = 1
	}
	if burst <= 0 {
		burst = 1
	}
	rl := &ipRateLimiter{
		rps:        rate.Limit(rps),
		burst:      burst,
		cleanupInt: 5 * time.Minute,
		ttl:        10 * time.Minute,
		done:       make(chan struct{}),
	}
	go rl.cleanup()
	return func(c *gin.Context) {
		if !rl.allow(c.ClientIP()) {
			response.Error(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}
		c.Next()
	}
}
