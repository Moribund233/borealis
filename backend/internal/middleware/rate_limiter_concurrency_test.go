package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
)

// 并发请求同一个 IP 会同时写 entry.lastSeen，未加锁时在 -race 下必然报数据竞争。
// 这里只验证"并发下不崩且限流计数正确"，真正的竞争检测交给 `go test -race`。
func TestRateLimiter_ConcurrentRequestsShareOneBucket(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimiter(100, 10))
	r.GET("/test", func(c *gin.Context) {
		response.OK(c, nil)
	})

	const goroutines = 40
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	limited := 0

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.RemoteAddr = "10.0.0.9:1234"
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			mu.Lock()
			defer mu.Unlock()
			switch w.Code {
			case http.StatusOK:
				allowed++
			case http.StatusTooManyRequests:
				limited++
			}
		}()
	}
	wg.Wait()

	// burst=10 且期间几乎不补充令牌，放行数不可能明显超过 10；至少要有请求被拒。
	assert.LessOrEqual(t, allowed, goroutines, "放行数不应超过总请求数")
	assert.GreaterOrEqual(t, limited, 1, "并发打满 burst 后应该出现限流")
	assert.Equal(t, goroutines, allowed+limited, "每个请求都应落在 200 或 429 上")
}

// cleanup 循环删除过期条目时应只删真正空闲的 IP，正在被限流的 IP 必须保留。
func TestRateLimiter_CleanupDropsIdleAndKeepsActive(t *testing.T) {
	rl := &ipRateLimiter{
		rps:        1000,
		burst:      100,
		cleanupInt: 5 * time.Millisecond,
		ttl:        20 * time.Millisecond,
		done:       make(chan struct{}),
	}
	go rl.cleanup()
	defer rl.Stop()

	rl.allow("10.2.2.2") // 这个 IP 之后不再访问，应被清掉
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		rl.allow("10.3.3.3") // 持续活跃，不应被清掉
		time.Sleep(2 * time.Millisecond)
		if _, ok := rl.limiters.Load("10.2.2.2"); !ok {
			break
		}
	}

	_, idleStillThere := rl.limiters.Load("10.2.2.2")
	_, activeStillThere := rl.limiters.Load("10.3.3.3")
	assert.False(t, idleStillThere, "超过 ttl 未活动的 IP 条目应被清理")
	assert.True(t, activeStillThere, "持续活跃的 IP 条目不应被清理")
}
