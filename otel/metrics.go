package otel

import (
	"context"
	"strconv"
	"sync"

	"github.com/itzg/mc-monitor/utils"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.uber.org/zap"
)

const (
	serverHostAttribute    = "server_host"
	serverPortAttribute    = "server_port"
	serverEditionAttribute = "server_edition"
	serverVersionAttribute = "server_version"
)

// ServerMetrics holds the latest status of one server and reports it at each collection
type ServerMetrics struct {
	mu                 sync.Mutex
	attributes         []attribute.KeyValue // nil until the first ping has finished
	healthy            bool
	responseTime       float64
	playersOnlineCount int64
	playersMaxCount    int64
	logger             *zap.Logger
}

func NewServerMetrics(logger *zap.Logger) *ServerMetrics {
	m := &ServerMetrics{logger: logger}

	healthy := newInt64ObservableGauge(
		"minecraft_status_healthy",
		"Indicates if the server is healthy (1) or not (0)",
	)
	responseTime := newFloat64ObservableGauge(
		"minecraft_status_response_time",
		"The response time of the server",
	)
	playersOnlineCount := newInt64ObservableGauge(
		"minecraft_status_players_online_count",
		"The number of players currently online on the server",
	)
	playersMaxCount := newInt64ObservableGauge(
		"minecraft_status_players_max_count",
		"The maximum number of players that can be online on the server",
	)

	// The SDK ignores the callbacks of an instrument that was already created, so each server
	// needs to register its own callback for the shared instruments.
	_, err := meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		m.mu.Lock()
		defer m.mu.Unlock()

		if m.attributes == nil {
			return nil
		}
		attributes := metric.WithAttributes(m.attributes...)
		if !m.healthy {
			observer.ObserveInt64(healthy, 0, attributes)
			return nil
		}
		observer.ObserveInt64(healthy, 1, attributes)
		observer.ObserveFloat64(responseTime, m.responseTime, attributes)
		observer.ObserveInt64(playersOnlineCount, m.playersOnlineCount, attributes)
		observer.ObserveInt64(playersMaxCount, m.playersMaxCount, attributes)
		return nil
	}, healthy, responseTime, playersOnlineCount, playersMaxCount)
	handleError("Error registering metrics callback", err)

	return m
}

// RecordUnhealthy stores that the server could not be reached or is not ready
func (m *ServerMetrics) RecordUnhealthy(attributes []attribute.KeyValue) {
	m.logger.Debug("Server is not healthy")
	m.mu.Lock()
	defer m.mu.Unlock()
	m.healthy = false
	m.attributes = attributes
}

// RecordHealthy stores the values of a successful ping
func (m *ServerMetrics) RecordHealthy(responseTime float64, playersOnlineCount int32, playersMaxCount int32, attributes []attribute.KeyValue) {
	m.logger.Debug("Server is healthy",
		zap.Float64("responseTime", responseTime),
		zap.Int32("playersOnlineCount", playersOnlineCount),
		zap.Int32("playersMaxCount", playersMaxCount))
	m.mu.Lock()
	defer m.mu.Unlock()
	m.healthy = true
	m.responseTime = responseTime
	m.playersOnlineCount = int64(playersOnlineCount)
	m.playersMaxCount = int64(playersMaxCount)
	m.attributes = attributes
}

func buildMetricAttributes(host string, port uint16, edition utils.ServerEdition, version string) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String(serverHostAttribute, host),
		attribute.String(serverPortAttribute, strconv.Itoa(int(port))),
		attribute.String(serverEditionAttribute, string(edition)),
		attribute.String(serverVersionAttribute, version),
	}
}
