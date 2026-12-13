package main

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type healthTestCollector struct {
	values  []float64
	invalid bool
}

func (c *healthTestCollector) Describe(descs chan<- *prometheus.Desc) {
	descs <- promDescHealthy
}

func (c *healthTestCollector) Collect(metrics chan<- prometheus.Metric) {
	for i, value := range c.values {
		metrics <- prometheus.MustNewConstMetric(promDescHealthy, prometheus.GaugeValue, value,
			"127.0.0.1", strconv.Itoa(25565+i), string(JavaEdition), "test")
	}
	if c.invalid {
		metrics <- prometheus.NewInvalidMetric(promDescHealthy, errors.New("internal gather failure"))
	}
}

func TestHealthHandler(t *testing.T) {
	for _, tt := range []struct {
		name    string
		values  []float64
		invalid bool
		status  int
	}{
		{"healthy", []float64{1}, false, http.StatusOK},
		{"all healthy", []float64{1, 1}, false, http.StatusOK},
		{"unhealthy", []float64{0}, false, http.StatusInternalServerError},
		{"one unhealthy", []float64{1, 0}, false, http.StatusInternalServerError},
		{"first unhealthy", []float64{0, 1}, false, http.StatusInternalServerError},
		{"unexpected value", []float64{2}, false, http.StatusInternalServerError},
		{"missing metric", nil, false, http.StatusInternalServerError},
		{"gather error", []float64{1}, true, http.StatusInternalServerError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			registry := prometheus.NewRegistry()
			collector := &healthTestCollector{values: tt.values, invalid: tt.invalid}
			if tt.values != nil || tt.invalid {
				require.NoError(t, registry.Register(collector))
			}
			handler := healthHandler(registry) // this is the method under-test
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
			require.Equal(t, tt.status, w.Code)
			require.Equal(t, "text/plain; charset=utf-8", w.Header().Get("Content-Type"))
			if tt.status == http.StatusOK {
				require.Equal(t, "ok\n", w.Body.String())
				collector.values[0] = 0
				w = httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
				require.Equal(t, http.StatusInternalServerError, w.Code)
			} else {
				require.Equal(t, "unhealthy\n", w.Body.String())
			}
		})
	}
}

func TestHealthHandlerEmptyFamily(t *testing.T) {
	gatherer := prometheus.GathererFunc(func() ([]*dto.MetricFamily, error) {
		name := "minecraft_status_healthy"
		return []*dto.MetricFamily{{Name: &name}}, nil
	})
	w := httptest.NewRecorder()
	healthHandler(gatherer).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil)) // this is the method under-test
	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestExportMuxJavaHealth(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	closedAddress := listener.Addr().String()
	require.NoError(t, listener.Close())
	host, port := startLegacyServer(t, "§1\x0078\x001.6.4\x00A Minecraft Server\x003\x0020")
	for _, tt := range []struct {
		name    string
		address string
		legacy  bool
		status  int
	}{
		{"closed port", closedAddress, false, http.StatusInternalServerError},
		{"healthy legacy server", net.JoinHostPort(host, strconv.Itoa(int(port))), true, http.StatusOK},
	} {
		t.Run(tt.name, func(t *testing.T) {
			collectors, err := newPromCollectors([]string{tt.address}, BedrockOptions{}, false, 1, zap.NewNop())
			require.NoError(t, err)
			collectors[0].SetTimeout(time.Second)
			require.NoError(t, collectors.useLegacyPing(tt.legacy, false))
			registry := prometheus.NewRegistry()
			require.NoError(t, registry.Register(collectors))
			mux := newExportMux(registry, promhttp.HandlerFor(registry, promhttp.HandlerOpts{})) // this is the method under-test
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
			require.Equal(t, tt.status, w.Code)
			w = httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
			require.Equal(t, http.StatusOK, w.Code)
			require.Contains(t, w.Body.String(), "# TYPE minecraft_status_healthy gauge\n")
			require.Contains(t, w.Body.String(), `server_host="127.0.0.1"`)
		})
	}
}
