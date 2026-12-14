package fetcher

import (
	"fmt"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var _ Fetcher = &storageBox{}

// NewStorageBox creates a new fetcher that will collect pricing information on storage boxes.
func NewStorageBox(pricing *PriceProvider, additionalLabels ...string) Fetcher {
	return &storageBox{newBase(pricing, "storage_box", []string{"location", "type"}, additionalLabels...)}
}

type storageBox struct {
	*baseFetcher
}

func (sb storageBox) Run(client *hcloud.Client) error {
	storageBoxes, err := client.StorageBox.All(ctx)
	if err != nil {
		return err
	}

	sb.reset()

	for _, s := range storageBoxes {
		location := s.Location.Name

		labels := append([]string{
			s.Name,
			location,
			s.StorageBoxType.Name,
		},
			parseAdditionalLabels(sb.additionalLabels, s.Labels)...,
		)

		pricing, err := findStorageBoxPricing(location, s.StorageBoxType)
		if err != nil {
			return err
		}

		sb.hourly.WithLabelValues(labels...).Set(parsePrice(pricing.PriceHourly.Gross))
		sb.monthly.WithLabelValues(labels...).Set(parsePrice(pricing.PriceMonthly.Gross))
	}

	return nil
}

func findStorageBoxPricing(location string, sbType *hcloud.StorageBoxType) (*hcloud.StorageBoxTypeLocationPricing, error) {
	for _, pricing := range sbType.Pricings {
		if pricing.Location == location {
			return &pricing, nil
		}
	}

	return nil, fmt.Errorf("no pricing found for storage box type %s and location %s", sbType.Name, location)
}
