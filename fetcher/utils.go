package fetcher

import (
	"math"
	"time"
)

const (
	sizeTB = 1 << (10 * 4)
)

// trafficPrice returns the monthly price of outgoing traffic beyond the included traffic.
// Hetzner bills it in blocks of 100 MB (0.0001 TB), rounded up.
func trafficPrice(outgoing, included uint64, pricePerTB float64) float64 {
	if outgoing <= included {
		return 0
	}

	blocks := math.Ceil(float64(outgoing-included) * 10000 / sizeTB)
	return blocks / 10000 * pricePerTB
}

func pricingPerHour(monthlyPrice float64) float64 {
	now := time.Now()
	// Day 0 of the next month is the last day of this month.
	daysInMonth := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return monthlyPrice / float64(daysInMonth) / 24
}

func parseAdditionalLabels(additionalLabels []string, labels map[string]string) (result []string) {
	for _, al := range additionalLabels {
		result = append(result, labels[al])
	}
	return result
}
