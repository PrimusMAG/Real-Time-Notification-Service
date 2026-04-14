package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	WSActiveConnections = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "ws_active_connections",
		Help: "Active websocket connections",
	})
	NotificationPublishedTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "notification_published_total",
		Help: "Total notifications published",
	})
	NotificationDeliveryLatency = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "notification_delivery_latency_seconds",
		Help:    "Notification delivery latency",
		Buckets: prometheus.DefBuckets,
	})
	DLQMessagesTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "dlq_messages_total",
		Help: "Total messages entering dead letter queue",
	})
)

func Register() {
	prometheus.MustRegister(
		WSActiveConnections,
		NotificationPublishedTotal,
		NotificationDeliveryLatency,
		DLQMessagesTotal,
	)
}
