package fetcher

import (
	"fmt"
	"slices"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/prometheus/client_golang/prometheus"
)

var _ Fetcher = &server{}

// NewServer creates a new fetcher that will collect pricing information on servers, their backups and their traffic.
func NewServer(pricing *PriceProvider, additionalLabels ...string) Fetcher {
	baseLabels := []string{"location", "type"}
	return &server{
		baseFetcher: newBase(pricing, "server", baseLabels, additionalLabels...),
		backup:      newCostGauges("server_backup", baseLabels, additionalLabels),
		traffic:     newCostGauges("server_traffic", baseLabels, additionalLabels),
	}
}

type server struct {
	*baseFetcher
	backup  costGauges
	traffic costGauges
}

func (server server) Collectors() []prometheus.Collector {
	return slices.Concat(server.collectors(), server.backup.collectors(), server.traffic.collectors())
}

func (server server) Run(client *hcloud.Client) error {
	servers, err := client.Server.All(ctx)
	if err != nil {
		return err
	}

	server.reset()
	server.backup.reset()
	server.traffic.reset()

	for _, s := range servers {
		location := s.Location

		labels := append([]string{
			s.Name,
			location.Name,
			s.ServerType.Name,
		},
			parseAdditionalLabels(server.additionalLabels, s.Labels)...,
		)

		pricing, err := findServerPricing(location, s.ServerType.Pricings)
		if err != nil {
			return err
		}

		hourlyPrice := parsePrice(pricing.Hourly.Gross)
		monthlyPrice := parsePrice(pricing.Monthly.Gross)
		server.set(labels, hourlyPrice, monthlyPrice)

		if s.BackupWindow != "" {
			// Backups cost a percentage of the server price.
			backupShare := server.pricing.ServerBackup() / 100
			server.backup.set(labels, hourlyPrice*backupShare, monthlyPrice*backupShare)
		} else {
			server.backup.set(labels, 0, 0)
		}

		monthlyTrafficPrice := trafficPrice(s.OutgoingTraffic, s.IncludedTraffic, parsePrice(pricing.PerTBTraffic.Gross))
		server.traffic.set(labels, pricingPerHour(monthlyTrafficPrice), monthlyTrafficPrice)
	}

	return nil
}

func findServerPricing(location *hcloud.Location, pricings []hcloud.ServerTypeLocationPricing) (*hcloud.ServerTypeLocationPricing, error) {
	for _, pricing := range pricings {
		if pricing.Location.Name == location.Name {
			return &pricing, nil
		}
	}

	return nil, fmt.Errorf("no server pricing found for location %s", location.Name)
}
