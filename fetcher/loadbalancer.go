package fetcher

import (
	"fmt"
	"slices"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/prometheus/client_golang/prometheus"
)

var _ Fetcher = &loadBalancer{}

// NewLoadbalancer creates a new fetcher that will collect pricing information on load balancers and their traffic.
func NewLoadbalancer(pricing *PriceProvider, additionalLabels ...string) Fetcher {
	baseLabels := []string{"location", "type"}
	return &loadBalancer{
		baseFetcher: newBase(pricing, "loadbalancer", baseLabels, additionalLabels...),
		traffic:     newCostGauges("loadbalancer_traffic", baseLabels, additionalLabels),
	}
}

type loadBalancer struct {
	*baseFetcher
	traffic costGauges
}

func (loadBalancer loadBalancer) Collectors() []prometheus.Collector {
	return slices.Concat(loadBalancer.collectors(), loadBalancer.traffic.collectors())
}

func (loadBalancer loadBalancer) Run(client *hcloud.Client) error {
	loadBalancers, err := client.LoadBalancer.All(ctx)
	if err != nil {
		return err
	}

	loadBalancer.reset()
	loadBalancer.traffic.reset()

	for _, lb := range loadBalancers {
		location := lb.Location

		labels := append([]string{
			lb.Name,
			location.Name,
			lb.LoadBalancerType.Name,
		},
			parseAdditionalLabels(loadBalancer.additionalLabels, lb.Labels)...,
		)

		pricing, err := findLBPricing(location, lb.LoadBalancerType.Pricings)
		if err != nil {
			return err
		}

		loadBalancer.set(labels, parsePrice(pricing.Hourly.Gross), parsePrice(pricing.Monthly.Gross))

		monthlyTrafficPrice := trafficPrice(lb.OutgoingTraffic, lb.IncludedTraffic, parsePrice(pricing.PerTBTraffic.Gross))
		loadBalancer.traffic.set(labels, pricingPerHour(monthlyTrafficPrice), monthlyTrafficPrice)
	}

	return nil
}

func findLBPricing(location *hcloud.Location, pricings []hcloud.LoadBalancerTypeLocationPricing) (*hcloud.LoadBalancerTypeLocationPricing, error) {
	for _, pricing := range pricings {
		if pricing.Location.Name == location.Name {
			return &pricing, nil
		}
	}

	return nil, fmt.Errorf("no load balancer pricing found for location %s", location.Name)
}
