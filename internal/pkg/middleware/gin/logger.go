package gin

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hiidy/cloudra/internal/pkg/log"
)

// Logger returns a gin middleware that logs requests using zap.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method

		if query != "" {
			path = path + "?" + query
		}

		log.Info("http request",
			log.Int("status", status),
			log.String("method", method),
			log.String("path", path),
			log.String("ip", clientIP),
			log.Duration("latency", latency),
		)
	}
}
