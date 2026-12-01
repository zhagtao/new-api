package bootstrap

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// NewPlaygroundProxy returns a reverse-proxy handler that forwards /pg/*
// requests arriving on the control plane directly to the data plane with
// SSE-compatible immediate flushing.
func NewPlaygroundProxy(dataPlaneURL string) gin.HandlerFunc {
	trimmed := strings.TrimRight(strings.TrimSpace(dataPlaneURL), "/")
	target, parseErr := url.Parse(trimmed)
	if trimmed == "" || parseErr != nil || target.Scheme == "" || target.Host == "" {
		return func(c *gin.Context) {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": gin.H{
					"message": "DATA_PLANE_URL is not configured on control plane; route /pg/* to the data plane",
					"type":    "server_error",
				},
			})
		}
	}

	proxy := &httputil.ReverseProxy{
		FlushInterval: -1,
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.SetXForwarded()
			pr.Out.Host = target.Host
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":{"message":"failed to reach data plane for playground request","type":"server_error"}}`))
		},
	}

	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
