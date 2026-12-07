package middleware

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
	"golang.org/x/time/rate"
)

// ipEntry 存储限流器及其最后访问时间，用于过期条目清理。
//
// lastSeen 存纳秒时间戳（UnixNano）。并发请求同一 IP 时会同时写这个字段，
// 而清理协程又会并发读它，所以只能用原子操作访问，不能改成普通 time.Time。
type ipEntry struct {
	limiter  *rate.Limiter
	lastSeen atomic.Int64
}

// touch 记录本次访问时刻。
func (e *ipEntry) touch() {
	e.lastSeen.Store(time.Now().UnixNano())
}

// lastSeenAt 返回上次访问时刻；从未记录过时返回零值时间。
func (e *ipEntry) lastSeenAt() time.Time {
	return time.Unix(0, e.lastSeen.Load())
}

// ipRateLimiter 基于 IP 维护令牌桶限流器。
type ipRateLimiter struct {
	limiters   sync.Map
	rps        rate.Limit
	burst      int
	cleanupInt time.Duration
	ttl        time.Duration
	done       chan struct{}
	stopOnce   sync.Once
}

// allow 从该 IP 的令牌桶里取一个令牌，取不到就拒绝本次请求。
//
// 首次见到某 IP 时惰性建桶，LoadOrStore 竞争失败的一方会用已存在的那只桶。
func (r *ipRateLimiter) allow(ip string) bool {
	if v, ok := r.limiters.Load(ip); ok {
		entry := v.(*ipEntry)
		entry.touch()
		return entry.limiter.Allow()
	}
	entry := &ipEntry{limiter: rate.NewLimiter(r.rps, r.burst)}
	entry.touch()
	actual, _ := r.limiters.LoadOrStore(ip, entry)
	stored := actual.(*ipEntry)
	stored.touch()
	return stored.limiter.Allow()
}

// cleanup 是后台唯一的清扫循环，由 RateLimiter 在构造时启动。
//
// 只删除超过 ttl 没有请求过的 IP 条目，正在被限流的 IP 永远不会被误删。
func (r *ipRateLimiter) cleanup() {
	ticker := time.NewTicker(r.cleanupInt)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			r.limiters.Range(func(key, value interface{}) bool {
				entry := value.(*ipEntry)
				if now.Sub(entry.lastSeenAt()) > r.ttl {
					r.limiters.Delete(key)
				}
				return true
			})
		case <-r.done:
			return
		}
	}
}

// Stop 终止后台清扫协程，可重复调用。
func (r *ipRateLimiter) Stop() {
	r.stopOnce.Do(func() { close(r.done) })
}

// RateLimiter 返回按客户端 IP 做令牌桶限流的中间件。
//
// rps 是每个 IP 的稳态速率（每秒），burst 是允许的突发量；rps <= 0 时直接返回
// 放行中间件，交给外层网关（如 openresty）限流；burst <= 0 时退化成 1。
// 令牌桶按 IP 惰性创建，后台协程每 5 分钟清理一次超过 10 分钟未活动的条目。
// 超限返回 429 "rate limit exceeded"，且不会把请求交给后续 handler。
// 每次调用都会新起一个清理协程（rps <= 0 时不会），因此一个进程内应只构造一次并复用返回值。
func RateLimiter(rps, burst int) gin.HandlerFunc {
	if rps <= 0 {
		return func(c *gin.Context) { c.Next() }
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
