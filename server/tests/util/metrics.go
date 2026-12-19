package util_test

import (
	"context"

	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

// Metrics reads the metrics recorded since the suite started. Compare readings from before and after: they add up.
type Metrics struct {
	reader *sdkmetric.ManualReader
}

// InstallMetrics sets the global meter provider. Call it once per suite, in a BeforeSuite: an instrument keeps
// the first provider it is given.
func InstallMetrics() *Metrics {
	reader := sdkmetric.NewManualReader()
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))

	return &Metrics{reader: reader}
}

// Sum returns the value of a counter, over every series that has all the given attributes.
func (m *Metrics) Sum(ctx context.Context, name string, attributes ...attribute.KeyValue) int64 {
	ginkgo.GinkgoHelper()

	var total int64
	if sum, ok := m.find(ctx, name).(metricdata.Sum[int64]); ok {
		for _, point := range sum.DataPoints {
			if hasAll(point.Attributes, attributes) {
				total += point.Value
			}
		}
	}

	return total
}

// Count returns how many values a histogram recorded, over every series that has all the given attributes.
func (m *Metrics) Count(ctx context.Context, name string, attributes ...attribute.KeyValue) uint64 {
	ginkgo.GinkgoHelper()

	var total uint64
	if histogram, ok := m.find(ctx, name).(metricdata.Histogram[float64]); ok {
		for _, point := range histogram.DataPoints {
			if hasAll(point.Attributes, attributes) {
				total += point.Count
			}
		}
	}

	return total
}

// find returns the data of the metric, nil when nothing was recorded for it yet.
func (m *Metrics) find(ctx context.Context, name string) metricdata.Aggregation {
	ginkgo.GinkgoHelper()

	var data metricdata.ResourceMetrics
	gomega.Expect(m.reader.Collect(ctx, &data)).To(gomega.Succeed())

	for _, scope := range data.ScopeMetrics {
		for _, found := range scope.Metrics {
			if found.Name == name {
				return found.Data
			}
		}
	}

	return nil
}

func hasAll(set attribute.Set, attributes []attribute.KeyValue) bool {
	for _, want := range attributes {
		if got, ok := set.Value(want.Key); !ok || got != want.Value {
			return false
		}
	}

	return true
}
