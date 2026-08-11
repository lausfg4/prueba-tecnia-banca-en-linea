package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestStrictRateLimitMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Reset the limiter before testing
	loginLimiter.mu.Lock()
	loginLimiter.failures = make(map[string]int)
	loginLimiter.timeouts = make(map[string]time.Time)
	loginLimiter.mu.Unlock()

	router := gin.New()
	
	// Create a dummy login route
	router.POST("/login", StrictRateLimitMiddleware(), func(c *gin.Context) {
		// Simulate failed login for the first 5 attempts
		c.Status(http.StatusUnauthorized)
	})

	// Make 5 requests, which should all be 401 Unauthorized (failed logins)
	for i := 1; i <= 5; i++ {
		req, _ := http.NewRequest("POST", "/login", nil)
		req.RemoteAddr = "192.168.1.1:12345" // Mock IP
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("Request %d expected 401 Unauthorized, got %d", i, w.Code)
		}
	}

	// The 6th request should be blocked by the rate limiter (429 Too Many Requests)
	req, _ := http.NewRequest("POST", "/login", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("Request 6 expected 429 Too Many Requests (Rate Limited), got %d", w.Code)
	}
}

func TestSuccessfulLoginResetsLimiter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Reset the limiter before testing
	loginLimiter.mu.Lock()
	loginLimiter.failures = make(map[string]int)
	loginLimiter.timeouts = make(map[string]time.Time)
	loginLimiter.mu.Unlock()

	router := gin.New()
	
	router.POST("/login_fail", StrictRateLimitMiddleware(), func(c *gin.Context) {
		c.Status(http.StatusUnauthorized)
	})
	router.POST("/login_success", StrictRateLimitMiddleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// 1 failed login
	req1, _ := http.NewRequest("POST", "/login_fail", nil)
	req1.RemoteAddr = "10.0.0.1:12345"
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	// 1 successful login (should reset)
	req2, _ := http.NewRequest("POST", "/login_success", nil)
	req2.RemoteAddr = "10.0.0.1:12345"
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	// Now we should have 5 attempts remaining again
	loginLimiter.mu.Lock()
	failures := loginLimiter.failures["10.0.0.1"]
	loginLimiter.mu.Unlock()

	if failures != 0 {
		t.Fatalf("Expected failures to be 0 after successful login, got %d", failures)
	}
}
