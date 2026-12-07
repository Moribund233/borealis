package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/molder/borealis/pkg/response"
	"github.com/stretchr/testify/assert"
)

func TestRateLimiter_WithinBurst_OK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimiter(100, 2))
	r.GET("/test", func(c *gin.Context) {
		response.OK(c, nil)
	})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}
}

func TestRateLimiter_ExceedsBurst_Returns429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimiter(100, 1))
	r.GET("/test", func(c *gin.Context) {
		response.OK(c, nil)
	})

	// 第一个请求通过
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusOK, w1.Code)

	// 第二个请求应被限流
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusTooManyRequests, w2.Code)
	assert.Contains(t, w2.Body.String(), "rate limit exceeded")
}

// rps <= 0 表示关闭应用层限流：生产由 openresty 网关处理时，app 不应再用进程内
// 令牌桶兜一层，否则两道限流叠加会让排障时看到的限流来源难以判断。
func TestRateLimiter_NonPositiveRPS_DisablesLimiting(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimiter(0, 0))
	r.GET("/test", func(c *gin.Context) {
		response.OK(c, nil)
	})

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equalf(t, http.StatusOK, w.Code, "第 %d 个请求不应被应用层限流", i+1)
	}
}
