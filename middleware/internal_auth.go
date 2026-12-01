package middleware

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/QuantumNous/new-api/internal/internalauth"
	"github.com/gin-gonic/gin"
)

// InternalPlaneAuth enforces HMAC-SHA256 request authentication for
// control-plane to data-plane internal endpoints.
func InternalPlaneAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body []byte
		if c.Request.Body != nil {
			limited := io.LimitReader(c.Request.Body, internalauth.MaxBodyBytes+1)
			raw, err := io.ReadAll(limited)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
					"success": false,
					"message": "failed to read request body",
				})
				return
			}
			if len(raw) > internalauth.MaxBodyBytes {
				c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
					"success": false,
					"message": "request body too large",
				})
				return
			}
			body = raw
			c.Request.Body = io.NopCloser(bytes.NewReader(body))
		}

		err := internalauth.VerifyRequest(c.Request, body, time.Now())
		if errors.Is(err, internalauth.ErrInternalAuthUnconfigured) {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"message": "internal plane authentication is not configured",
			})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "unauthorized internal request",
			})
			return
		}
		c.Next()
	}
}
