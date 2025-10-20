package middleware

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

// Logger returns a logger middleware
func Logger() echo.MiddlewareFunc {
	return echo.MiddlewareFunc(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			err := next(c)

			// Only log errors or slow requests to reduce overhead
			latency := time.Since(start)
			if err != nil || latency > 10*time.Millisecond {
				req := c.Request()
				res := c.Response()

				fields := logrus.Fields{
					"method":    req.Method,
					"uri":       req.RequestURI,
					"status":    res.Status,
					"latency":   latency,
					"remote_ip": c.RealIP(),
				}

				if err != nil {
					fields["error"] = err.Error()
					logrus.WithFields(fields).Error("Request failed")
				} else {
					logrus.WithFields(fields).Warn("Slow request")
				}
			}

			return err
		}
	})
}
