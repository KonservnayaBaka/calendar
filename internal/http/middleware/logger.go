package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		log.Info("request handled",
			slog.String("method", c.Request.Method),
			slog.String("url", c.Request.URL.String()),
			slog.Duration("duration", duration),
		)
	}
}
