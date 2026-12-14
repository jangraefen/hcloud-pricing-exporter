package fetcher

import (
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var _ Fetcher = &snapshot{}

// NewSnapshot creates a new fetcher that will collect pricing information on server snapshots.
func NewSnapshot(pricing *PriceProvider, additionalLabels ...string) Fetcher {
	return &snapshot{newBase(pricing, "snapshot", []string{"id"}, additionalLabels...)}
}

type snapshot struct {
	*baseFetcher
}

func (snapshot snapshot) Run(client *hcloud.Client) error {
	images, err := client.Image.AllWithOpts(ctx, hcloud.ImageListOpts{Type: []hcloud.ImageType{hcloud.ImageTypeSnapshot}})
	if err != nil {
		return err
	}

	snapshot.reset()

	for _, i := range images {
		monthlyPrice := float64(i.ImageSize) * snapshot.pricing.Image()
		hourlyPrice := pricingPerHour(monthlyPrice)

		labels := append([]string{
			i.Description,
			strconv.FormatInt(i.ID, 10),
		},
			parseAdditionalLabels(snapshot.additionalLabels, i.Labels)...,
		)

		snapshot.hourly.WithLabelValues(labels...).Set(hourlyPrice)
		snapshot.monthly.WithLabelValues(labels...).Set(monthlyPrice)
	}

	return nil
}
