// Package middleware provides HTTP middleware for mLITE API
package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// LoggerConfig holds logging configuration
type LoggerConfig struct {
	SkipPaths []string
	UTC       bool
}

// RequestLogger creates a request logging middleware
func RequestLogger(config ...LoggerConfig) gin.HandlerFunc {
	var cfg LoggerConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	skipPaths := make(map[string]bool)
	for _, path := range cfg.SkipPaths {
		skipPaths[path] = true
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		start := time.Now()

		// Skip logging for specified paths
		if skipPaths[path] {
			c.Next()
			return
		}

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)
		if cfg.UTC {
			latency = latency.Round(time.Millisecond)
		}

		// Log request details
		status := c.Writer.Status()
		method := c.Request.Method
		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()
		requestID := c.GetString("RequestID")

		// Choose log level based on status code
		event := log.Info()
		switch {
		case status >= 500:
			event = log.Error()
		case status >= 400:
			event = log.Warn()
		}

		event.
			Str("request_id", requestID).
			Str("method", method).
			Str("path", path).
			Int("status", status).
			Dur("latency", latency).
			Str("client_ip", clientIP).
			Str("user_agent", userAgent).
			Msg("HTTP Request")
	}
}

// SimpleLogger creates a simple logging middleware
func SimpleLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		log.Info().
			Str("method", method).
			Str("path", path).
			Int("status", status).
			Dur("latency", latency).
			Msg("Request")
	}
}
