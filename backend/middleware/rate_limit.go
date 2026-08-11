package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// rateLimiter struct to hold limiters per IP
type rateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.Mutex
	rate     rate.Limit
	burst    int
}

func newRateLimiter(r rate.Limit, b int) *rateLimiter {
	return &rateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     r,
		burst:    b,
	}
}

func (rl *rateLimiter) getLimiter(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[ip]
	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.limiters[ip] = limiter
	}

	return limiter
}

var (
	// Default API Limiter: 100 requests per minute
	apiLimiter = newRateLimiter(rate.Every(time.Minute/100), 100)
)

// RateLimitMiddleware applies a general rate limit per IP
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := apiLimiter.getLimiter(ip)

		if !limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Demasiadas peticiones. Por favor, inténtalo más tarde.",
			})
			return
		}
		c.Next()
	}
}

// Custom strict limiter for authentication
type strictAuthLimiter struct {
	failures map[string]int
	timeouts map[string]time.Time
	mu       sync.Mutex
}

var loginLimiter = &strictAuthLimiter{
	failures: make(map[string]int),
	timeouts: make(map[string]time.Time),
}

func (s *strictAuthLimiter) Check(ip string) (bool, int, time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	if timeoutEnd, exists := s.timeouts[ip]; exists {
		if now.Before(timeoutEnd) {
			return false, 0, timeoutEnd.Sub(now)
		}
		// Timeout expired
		delete(s.timeouts, ip)
		s.failures[ip] = 0
	}

	return true, 5 - s.failures[ip], 0
}

func (s *strictAuthLimiter) RecordFailure(ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures[ip]++
	if s.failures[ip] >= 5 {
		s.timeouts[ip] = time.Now().Add(time.Minute)
	}
}

func (s *strictAuthLimiter) Reset(ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures[ip] = 0
	delete(s.timeouts, ip)
}

// StrictRateLimitMiddleware applies a strict rate limit for sensitive endpoints like login
func StrictRateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		allowed, remaining, waitTime := loginLimiter.Check(ip)

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Demasiados intentos (5/5). Por seguridad, tu cuenta ha sido bloqueada temporalmente. Inténtalo de nuevo en " + waitTime.Round(time.Second).String() + ".",
			})
			return
		}
		
		// Set remaining attempts in context to use in controllers
		c.Set("remaining_attempts", remaining)
		
		c.Next()

		// After request is processed, check if it was a failed login
		status := c.Writer.Status()
		if status == http.StatusUnauthorized {
			loginLimiter.RecordFailure(ip)
		} else if status == http.StatusOK || status == http.StatusCreated {
			loginLimiter.Reset(ip)
		}
	}
}

