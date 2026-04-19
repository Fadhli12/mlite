// Package middleware provides HTTP middleware for mLITE API
package middleware

import (
	"fmt"
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// RecoveryConfig holds recovery configuration
type RecoveryConfig struct {
	// PrintStack prints stack trace
	PrintStack bool
	// StackSize represents maximum stack size
	StackSize int
	// DisableStackAll disables stack trace for all goroutines
	DisableStackAll bool
}

// DefaultRecoveryConfig returns default recovery configuration
func DefaultRecoveryConfig() RecoveryConfig {
	return RecoveryConfig{
		PrintStack:      true,
		StackSize:       4096,
		DisableStackAll: false,
	}
}

// Recovery creates a panic recovery middleware
func Recovery(config ...RecoveryConfig) gin.HandlerFunc {
	var cfg RecoveryConfig
	if len(config) > 0 {
		cfg = config[0]
	} else {
		cfg = DefaultRecoveryConfig()
	}

	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Check for broken connection
				if ne, ok := err.(*netErrorWrapper); ok {
					if isBrokenPipe(ne.error) {
						c.Abort()
						return
					}
				}

				// Get stack trace
				var stack []byte
				if cfg.PrintStack {
					stack = getStack(cfg.StackSize, cfg.DisableStackAll)
				}

				// Log the panic
				log.Error().
					Interface("error", err).
					Str("method", c.Request.Method).
					Str("path", c.Request.URL.Path).
					Bytes("stack", stack).
					Msg("Panic recovered")

				// Return error response
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error":   "internal_server_error",
					"message": "An unexpected error occurred",
				})
			}
		}()
		c.Next()
	}
}

// netErrorWrapper wraps net error
type netErrorWrapper struct {
	error
}

// isBrokenPipe checks if the error is a broken pipe error
func isBrokenPipe(err error) bool {
	// Simple check for common broken pipe error messages
	if err == nil {
		return false
	}

	errStr := err.Error()
	return containsStr(errStr, "broken pipe") ||
		containsStr(errStr, "connection reset by peer") ||
		containsStr(errStr, "connection reset")
}

// containsStr checks if a string contains a substring
func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsAt(s, substr))
}

// containsAt checks substring existence
func containsAt(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// getStack retrieves the stack trace
func getStack(stackSize int, disableStackAll bool) []byte {
	buf := make([]byte, stackSize)
	n := runtime.Stack(buf, !disableStackAll)
	return buf[:n]
}

// formatError formats the error message
func formatError(err interface{}) string {
	switch v := err.(type) {
	case error:
		return v.Error()
	case string:
		return v
	default:
		return fmt.Sprintf("%v", v)
	}
}
