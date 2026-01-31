package middleware

import (
	"bytes"
	"fmt"
	"io"
	"time"

	"itk-task/internal/logger"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
)

func RequestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		queryParams := c.Request.URL.Query()
		path := c.Request.URL.Path

		var requestBody []byte
		if c.Request.Body != nil {
			var err error
			requestBody, err = io.ReadAll(c.Request.Body)
			if err == nil {
				c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
			}
		}

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		message := fmt.Sprintf(
			"%s::%s %d %s",
			c.Request.Method,
			path,
			c.Writer.Status(),
			latency,
		)

		logArgs := []any{
			"request_uuid", requestid.Get(c),
		}

		if len(requestBody) != 0 {
			logArgs = append(logArgs, "request_body", requestBody)
		}

		if len(queryParams) != 0 {
			logArgs = append(logArgs, "request_params", queryParams)
		}

		logger.Info(message, logArgs...)
	}
}
