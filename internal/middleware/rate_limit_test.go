package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimitMiddleware_BlocksAfterLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	currentTime := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)
	limiter := newFixedWindowRateLimiter(2, time.Minute, func() time.Time {
		return currentTime
	})

	router := gin.New()
	router.POST("/v1/login", limiter.middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	request := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/login", nil)
		req.RemoteAddr = "1.2.3.4:1234"
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	assert.Equal(t, http.StatusOK, request().Code)
	assert.Equal(t, http.StatusOK, request().Code)

	third := request()
	assert.Equal(t, http.StatusTooManyRequests, third.Code)
	assert.Contains(t, third.Body.String(), "Too many requests")
	retryAfter := third.Header().Get("Retry-After")
	require.NotEmpty(t, retryAfter)
}

func TestRateLimitMiddleware_ResetsAfterWindow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	currentTime := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)
	limiter := newFixedWindowRateLimiter(1, time.Minute, func() time.Time {
		return currentTime
	})

	router := gin.New()
	router.POST("/v1/login", limiter.middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req1 := httptest.NewRequest(http.MethodPost, "/v1/login", nil)
	req1.RemoteAddr = "1.2.3.4:1234"
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusOK, w1.Code)

	req2 := httptest.NewRequest(http.MethodPost, "/v1/login", nil)
	req2.RemoteAddr = "1.2.3.4:1234"
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusTooManyRequests, w2.Code)

	currentTime = currentTime.Add(time.Minute + time.Second)

	req3 := httptest.NewRequest(http.MethodPost, "/v1/login", nil)
	req3.RemoteAddr = "1.2.3.4:1234"
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)
	assert.Equal(t, http.StatusOK, w3.Code)
}

func TestRateLimitMiddleware_SeparatesByPath(t *testing.T) {
	gin.SetMode(gin.TestMode)

	currentTime := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)
	limiter := newFixedWindowRateLimiter(1, time.Minute, func() time.Time {
		return currentTime
	})

	router := gin.New()
	router.POST("/v1/login", limiter.middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	router.POST("/v1/register", limiter.middleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	reqLogin := httptest.NewRequest(http.MethodPost, "/v1/login", nil)
	reqLogin.RemoteAddr = "1.2.3.4:1234"
	wLogin := httptest.NewRecorder()
	router.ServeHTTP(wLogin, reqLogin)
	assert.Equal(t, http.StatusOK, wLogin.Code)

	reqRegister := httptest.NewRequest(http.MethodPost, "/v1/register", nil)
	reqRegister.RemoteAddr = "1.2.3.4:1234"
	wRegister := httptest.NewRecorder()
	router.ServeHTTP(wRegister, reqRegister)
	assert.Equal(t, http.StatusOK, wRegister.Code)
}
