package otel

import (
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

var (
	meter = otel.GetMeterProvider().Meter("minecraft")
)

func newInt64ObservableGauge(name string, description string) metric.Int64ObservableGauge {
	gauge, err := meter.Int64ObservableGauge(
		name,
		metric.WithDescription(description),
		metric.WithUnit("1"),
	)
	handleError(fmt.Sprintf("Error creating %s metric", name), err)
	return gauge
}

func newFloat64ObservableGauge(name string, description string) metric.Float64ObservableGauge {
	gauge, err := meter.Float64ObservableGauge(
		name,
		metric.WithDescription(description),
		metric.WithUnit("ms"),
	)
	handleError(fmt.Sprintf("Error creating %s metric", name), err)
	return gauge
}

func handleError(msg string, err error) {
	if err != nil {
		panic(msg + ": " + err.Error())
	}
}
