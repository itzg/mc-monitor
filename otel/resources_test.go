package otel

import (
	"context"
	"errors"
	"fmt"
	"testing"

	mcpinger "github.com/Raqbit/mc-pinger"
	"github.com/itzg/mc-monitor/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.uber.org/zap"
)

type fakePinger struct {
	version string
	online  int32
	err     error
}

func (p *fakePinger) Ping() (*mcpinger.ServerInfo, error) {
	if p.err != nil {
		return nil, p.err
	}
	var info mcpinger.ServerInfo
	info.Version.Name = p.version
	info.Players.Online = p.online
	info.Players.Max = 20
	return &info, nil
}

// collectInt64 returns the exported values of all int64 gauges as "metric host version" -> value
func collectInt64(t *testing.T, reader metric.Reader) map[string]int64 {
	t.Helper()
	var data metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(context.Background(), &data))

	values := make(map[string]int64)
	for _, scope := range data.ScopeMetrics {
		for _, m := range scope.Metrics {
			gauge, ok := m.Data.(metricdata.Gauge[int64])
			if !ok {
				continue
			}
			for _, point := range gauge.DataPoints {
				host, _ := point.Attributes.Value(attribute.Key(serverHostAttribute))
				version, _ := point.Attributes.Value(attribute.Key(serverVersionAttribute))
				values[fmt.Sprintf("%s %s %s", m.Name, host.AsString(), version.AsString())] = point.Value
			}
		}
	}
	return values
}

func TestExecuteReportsEachServer(t *testing.T) {
	reader := metric.NewManualReader()
	otel.SetMeterProvider(metric.NewMeterProvider(metric.WithReader(reader)))

	alpha := &fakePinger{version: "1.21", online: 3}
	beta := &fakePinger{err: errors.New("still starting")}
	pingers := map[string]*fakePinger{"alpha": alpha, "beta": beta}

	var resources []*OpenTelemetryMetricResource
	for _, host := range []string{"alpha", "beta"} {
		r, err := newOpenTelemetryMetricResource(host, utils.DefaultJavaPort,
			withServerEdition(utils.JavaEdition), withServerMetrics(zap.NewNop()), withLogger(zap.NewNop()))
		require.NoError(t, err)
		r.pinger = pingers[host]
		resources = append(resources, r)
	}
	pingAll := func() {
		for _, r := range resources {
			r.Execute()
		}
	}

	pingAll()
	assert.Equal(t, map[string]int64{
		"minecraft_status_healthy alpha 1.21":              1,
		"minecraft_status_players_online_count alpha 1.21": 3,
		"minecraft_status_players_max_count alpha 1.21":    20,
		"minecraft_status_healthy beta ":                   0,
	}, collectInt64(t, reader))

	// alpha goes down and beta has finished starting
	alpha.err = errors.New("connection refused")
	*beta = fakePinger{version: "1.20", online: 5}

	pingAll()
	assert.Equal(t, map[string]int64{
		"minecraft_status_healthy alpha ":                 0,
		"minecraft_status_healthy beta 1.20":              1,
		"minecraft_status_players_online_count beta 1.20": 5,
		"minecraft_status_players_max_count beta 1.20":    20,
	}, collectInt64(t, reader))
}
