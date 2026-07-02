package metrics

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	RequestCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "nexusurl_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)
)

func init() {
	prometheus.MustRegister(RequestCount)
}

func Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		RequestCount.WithLabelValues(c.Request.Method, c.FullPath(), http.StatusText(c.Writer.Status())).Inc()
	}
}

func RegisterMetricsRoute(router *gin.Engine, path string) {
	router.GET(path, gin.WrapH(promhttp.Handler()))
}
