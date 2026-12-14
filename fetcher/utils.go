package fetcher

import (
	"math"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	sizeTB = 1 << (10 * 4)
)

func daysInMonth() int {
	now := time.Now()

	switch now.Month() {
	case time.April, time.June, time.September, time.November:
		return 30
	case time.February:
		year := now.Year()
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	default:
		return 31
	}
}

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
	return monthlyPrice / float64(daysInMonth()) / 24
}

func parseToGauge(gauge prometheus.Gauge, value string) {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		panic(err)
	}
	gauge.Set(parsed)
}

func parseAdditionalLabels(additionalLabels []string, labels map[string]string) (result []string) {
	for _, al := range additionalLabels {
		result = append(result, findLabel(labels, al))
	}
	return result
}

func findLabel(labels map[string]string, label string) string {
	for k, v := range labels {
		if k == label {
			return v
		}
	}
	return ""
}
