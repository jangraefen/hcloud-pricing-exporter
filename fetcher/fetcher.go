// Package fetcher contains the components that are responsible for scanning hcloud for components and getting their
// prices for the exporter.
package fetcher

import (
	"context"
	"fmt"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/prometheus/client_golang/prometheus"
)

var ctx = context.Background()

// Fetcher defines a common interface for types that fetch pricing data from the HCloud API.
type Fetcher interface {
	// Collectors returns the prometheus collectors that hold the fetched pricing data.
	Collectors() []prometheus.Collector
	// Run executes a new data fetching cycle and updates the prometheus exposed collectors.
	Run(*hcloud.Client) error
}

// costGauges holds the hourly and monthly cost of one kind of resource.
type costGauges struct {
	hourly  *prometheus.GaugeVec
	monthly *prometheus.GaugeVec
}

func newCostGauges(resource string, baselabels []string, additionalLabels []string) costGauges {
	labels := append([]string{"name"}, baselabels...)
	labels = append(labels, additionalLabels...)

	hourlyGaugeOpts := prometheus.GaugeOpts{
		Namespace: "hcloud",
		Subsystem: "pricing",
		Name:      fmt.Sprintf("%s_hourly", resource),
		Help:      fmt.Sprintf("The cost of the resource %s per hour", resource),
	}
	monthlyGaugeOpts := prometheus.GaugeOpts{
		Namespace: "hcloud",
		Subsystem: "pricing",
		Name:      fmt.Sprintf("%s_monthly", resource),
		Help:      fmt.Sprintf("The cost of the resource %s per month", resource),
	}

	return costGauges{
		hourly:  prometheus.NewGaugeVec(hourlyGaugeOpts, labels),
		monthly: prometheus.NewGaugeVec(monthlyGaugeOpts, labels),
	}
}

func (gauges costGauges) set(labels []string, hourly, monthly float64) {
	gauges.hourly.WithLabelValues(labels...).Set(hourly)
	gauges.monthly.WithLabelValues(labels...).Set(monthly)
}

// reset drops all values. Fetchers call it after their API call, so scrapes during the call still see the old values.
func (gauges costGauges) reset() {
	gauges.hourly.Reset()
	gauges.monthly.Reset()
}

func (gauges costGauges) collectors() []prometheus.Collector {
	return []prometheus.Collector{gauges.hourly, gauges.monthly}
}

// baseFetcher is embedded by all fetchers. Its gauges hold the cost of the fetched resource itself.
type baseFetcher struct {
	costGauges
	pricing          *PriceProvider
	additionalLabels []string
}

func (fetcher baseFetcher) Collectors() []prometheus.Collector {
	return fetcher.collectors()
}

func newBase(pricing *PriceProvider, resource string, baselabels []string, additionalLabels ...string) *baseFetcher {
	return &baseFetcher{
		costGauges:       newCostGauges(resource, baselabels, additionalLabels),
		pricing:          pricing,
		additionalLabels: additionalLabels,
	}
}

// Fetchers defines a type for a slice of fetchers that should be handled together.
type Fetchers []Fetcher

// RegisterCollectors registers all collectors of the contained fetchers into the passed registry.
func (fetchers Fetchers) RegisterCollectors(registry *prometheus.Registry) {
	for _, fetcher := range fetchers {
		registry.MustRegister(fetcher.Collectors()...)
	}
}

// Run executes all contained fetchers and returns a single error, even when multiple failures occurred.
func (fetchers Fetchers) Run(client *hcloud.Client) error {
	errors := prometheus.MultiError{}
	for _, fetcher := range fetchers {
		if err := fetcher.Run(client); err != nil {
			errors.Append(err)
		}
	}

	if len(errors) > 0 {
		return errors
	}
	return nil
}

// MustRun executes all contained fetchers and panics if any of them threw an error.
func (fetchers Fetchers) MustRun(client *hcloud.Client) {
	if err := fetchers.Run(client); err != nil {
		panic(err)
	}
}
