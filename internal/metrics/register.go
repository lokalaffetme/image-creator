package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var Collector *MetricsCollector

type MetricsCollector struct {
	HTTPRequestsTotal     *prometheus.CounterVec
	HTTPRequestDuration   *prometheus.HistogramVec
	ImagesGeneratedTotal  *prometheus.CounterVec
	ImageGenDuration      *prometheus.HistogramVec
	ImageGenFailuresTotal *prometheus.CounterVec
	ActiveTabs            *prometheus.GaugeVec
	ServiceUp             prometheus.Gauge
}

func InitializeCollector() {
	collector := &MetricsCollector{
		HTTPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "endpoint", "status_code"},
		),
		HTTPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "Duration of HTTP requests in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "endpoint", "status_code"},
		),
		ImagesGeneratedTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "images_generated_total_attempts",
				Help: "Total number of images generated attempts, before generateScreenshot() function",
			},
			[]string{"template"},
		),
		ImageGenDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "image_generation_duration_seconds",
				Help:    "Time spent generating images in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"template"},
		),
		ImageGenFailuresTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "image_generation_failures_total",
				Help: "Total number of failed image generations",
			},
			[]string{"template", "error"},
		),
		ActiveTabs: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "active_tabs",
				Help: "Number of currently active tabs",
			},
			[]string{"template"},
		),
		ServiceUp: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "service_up",
				Help: "Service status (1 = UP, 0 = DOWN)",
			},
		),
	}

	collector.ServiceUp.Set(0)
	Collector = collector
}
