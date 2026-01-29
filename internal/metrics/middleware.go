package metrics

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

func CreateMetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		requestStart := time.Now()
		wrappedWriter := middleware.NewWrapResponseWriter(responseWriter, request.ProtoMajor)

		next.ServeHTTP(wrappedWriter, request)

		responseStatus := fmt.Sprintf("%d", wrappedWriter.Status())
		requestDuration := time.Since(requestStart).Seconds()

		Collector.HTTPRequestsTotal.WithLabelValues(request.Method, request.URL.Path, responseStatus).Inc()
		Collector.HTTPRequestDuration.WithLabelValues(request.Method, request.URL.Path, responseStatus).Observe(requestDuration)
	})
}
