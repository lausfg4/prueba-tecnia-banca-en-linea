package middleware

import (
	"github.com/gin-gonic/gin"
)

// SecurityHeadersMiddleware injects secure HTTP headers into all responses
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Protects against Clickjacking attacks
		c.Writer.Header().Set("X-Frame-Options", "DENY")
		// Prevents MIME-sniffing
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
		// Enables Cross-Site Scripting (XSS) filter built into most recent web browsers
		c.Writer.Header().Set("X-XSS-Protection", "1; mode=block")
		// HTTP Strict Transport Security (HSTS)
		c.Writer.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		// Content Security Policy
		c.Writer.Header().Set("Content-Security-Policy", "default-src 'self' http://localhost:* ws://localhost:*; img-src 'self' data: https:; style-src 'self' 'unsafe-inline' https:; font-src 'self' data: https:;")

		c.Next()
	}
}
