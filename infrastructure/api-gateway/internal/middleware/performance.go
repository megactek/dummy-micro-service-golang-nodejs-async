package middleware

import (
	"runtime"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

// Performance returns a performance monitoring middleware
func Performance() echo.MiddlewareFunc {
	return echo.MiddlewareFunc(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Get memory stats before request
			var m1 runtime.MemStats
			runtime.ReadMemStats(&m1)

			err := next(c)

			// Calculate performance metrics
			latency := time.Since(start)

			// Get memory stats after request
			var m2 runtime.MemStats
			runtime.ReadMemStats(&m2)

			// Only log if request is slow or uses significant memory
			if latency > 5*time.Millisecond || (m2.Alloc-m1.Alloc) > 1024*1024 { // 1MB
				logrus.WithFields(logrus.Fields{
					"latency_ms":   float64(latency.Nanoseconds()) / 1e6,
					"memory_delta": m2.Alloc - m1.Alloc,
					"goroutines":   runtime.NumGoroutine(),
					"method":       c.Request().Method,
					"uri":          c.Request().RequestURI,
				}).Warn("Performance alert")
			}

			return err
		}
	})
}
