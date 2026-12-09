package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/google/subcommands"
	"github.com/itzg/go-flagsfiller"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

const (
	promExportPath = "/metrics"
	healthPath     = "/health"
)

type exportPrometheusCmd struct {
	Servers      []string `aliases:"java-servers" usage:"one or more [host:port] addresses of Java servers to monitor, when port is omitted 25565 is used"`
	Bedrock      BedrockOptions
	Port         int           `usage:"HTTP port where Prometheus metrics are exported" default:"8080"`
	Timeout      time.Duration `usage:"timeout when checking each servers" default:"60s" env:"TIMEOUT"`
	UseProxy     bool          `usage:"supports contacting servers when proxy_protocol is enabled"`
	ProxyVersion uint          `usage:"version of PROXY protocol to use" default:"1"`

	UseServerListPing    bool `usage:"indicates the legacy, server list ping should be used for Java servers, such as 1.4 to 1.6"`
	UseOldServerListPing bool `usage:"indicates older legacy, old server list ping should be used for Java servers, such as b1.8 to 1.3"`

	logger *zap.Logger
}

type BedrockOptions struct {
	Servers       []string `usage:"one or more [host:port] addresses of Bedrock servers to monitor, when port is omitted 19132 is used"`
	Protocol      string   `usage:"protocol to use: auto, nethernet, or raknet" default:"auto"`
	NethernetMode string   `usage:"nethernet mode to use: auto, http, or https" default:"auto"`
}

func (c *exportPrometheusCmd) Name() string {
	return "export-for-prometheus"
}

func (c *exportPrometheusCmd) Synopsis() string {
	return "Registers an HTTP metrics endpoints for Prometheus export"
}

func (c *exportPrometheusCmd) Usage() string {
	return ""
}

func (c *exportPrometheusCmd) SetFlags(f *flag.FlagSet) {
	filler := flagsfiller.New(flagsfiller.WithEnv("Export"))
	err := filler.Fill(f, c)
	if err != nil {
		log.Fatal(err)
	}
}

func (c *exportPrometheusCmd) Execute(ctx context.Context, _ *flag.FlagSet, args ...interface{}) subcommands.ExitStatus {
	if (len(c.Servers) + len(c.Bedrock.Servers)) == 0 {
		printUsageError("requires at least one server")
		return subcommands.ExitUsageError
	}

	logger := args[0].(*zap.Logger)

	collectors, err := newPromCollectors(c.Servers, BedrockOptions{
		Servers:       c.Bedrock.Servers,
		Protocol:      c.Bedrock.Protocol,
		NethernetMode: c.Bedrock.NethernetMode,
	}, c.UseProxy, c.ProxyVersion, logger)
	if err != nil {
		log.Fatal(err)
	}

	for i := range collectors {
		collectors[i].SetTimeout(c.Timeout)
	}

	err = collectors.useLegacyPing(c.UseServerListPing, c.UseOldServerListPing)
	if err != nil {
		log.Fatal(err)
	}

	err = prometheus.Register(collectors)
	if err != nil {
		log.Fatal(err)
	}

	exportAddress := ":" + strconv.Itoa(c.Port)

	logger.Info("exporting metrics for prometheus",
		zap.String("address", exportAddress),
		zap.String("path", promExportPath),
	)

	server := &http.Server{
		Addr:        exportAddress,
		Handler:     newExportMux(prometheus.DefaultGatherer, promhttp.Handler()),
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	context.AfterFunc(ctx, func() {
		_ = server.Shutdown(ctx)
	})

	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}

	return subcommands.ExitSuccess
}

func newExportMux(gatherer prometheus.Gatherer, metricsHandler http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle(promExportPath, metricsHandler)
	mux.Handle(healthPath, healthHandler(gatherer))
	return mux
}

func healthHandler(g prometheus.Gatherer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		families, err := g.Gather()
		healthy := false
		if err == nil {
			for _, family := range families {
				if family.GetName() != "minecraft_status_healthy" {
					continue
				}
				healthy = len(family.GetMetric()) > 0
				for _, metric := range family.GetMetric() {
					if metric.GetGauge().GetValue() != 1 {
						healthy = false
						break
					}
				}
				break
			}
		}
		if !healthy {
			http.Error(w, "unhealthy", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
}
