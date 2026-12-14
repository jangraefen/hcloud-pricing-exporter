package fetcher

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// PriceProvider provides easy access to current HCloud prices.
type PriceProvider struct {
	Client          *hcloud.Client
	pricing         *hcloud.Pricing
	storageBoxTypes []*hcloud.StorageBoxType
	pricingLock     sync.RWMutex
}

// FloatingIP returns the current price for a floating IP per month.
func (provider *PriceProvider) FloatingIP(ipType hcloud.FloatingIPType, location string) float64 {
	provider.pricingLock.RLock()
	defer provider.pricingLock.RUnlock()

	for _, byType := range provider.pricing.FloatingIPs {
		if byType.Type == ipType {
			for _, pricing := range byType.Pricings {
				if pricing.Location.Name == location {
					return parsePrice(pricing.Monthly.Gross)
				}
			}
		}
	}

	// If the pricing can not be determined by the type and location, we just return 0.00
	return 0.0
}

// PrimaryIP returns the current price for a primary IP per hour and month.
func (provider *PriceProvider) PrimaryIP(ipType hcloud.PrimaryIPType, location string) (hourly, monthly float64, err error) {
	provider.pricingLock.RLock()
	defer provider.pricingLock.RUnlock()

	// v6 pricing is not defined by the API
	if string(ipType) == "ipv6" {
		return 0, 0, nil
	}

	for _, byType := range provider.pricing.PrimaryIPs {
		for _, pricing := range byType.Pricings {
			if pricing.Location == location {
				return parsePrice(pricing.Hourly.Gross), parsePrice(pricing.Monthly.Gross), nil
			}
		}
	}

	return 0, 0, fmt.Errorf("no primary IP pricing found for location %s", location)
}

// Image returns the current price for an image per GB per month.
func (provider *PriceProvider) Image() float64 {
	provider.pricingLock.RLock()
	defer provider.pricingLock.RUnlock()

	return parsePrice(provider.pricing.Image.PerGBMonth.Gross)
}

// ServerTraffic returns the current price for a TB of extra traffic per month.
func (provider *PriceProvider) ServerTraffic(serverType *hcloud.ServerType, location string) (gross float64, err error) {
	provider.pricingLock.RLock()
	defer provider.pricingLock.RUnlock()

	for _, byType := range provider.pricing.ServerTypes {
		if byType.ServerType.ID == serverType.ID {
			for _, price := range byType.Pricings {
				if price.Location.Name == location {
					return parsePrice(price.PerTBTraffic.Gross), nil
				}
			}
		}
	}

	return 0, fmt.Errorf("no traffic pricing found for server type %s and location %s", serverType.Name, location)
}

// LoadBalancerTraffic returns the current price for a TB of extra traffic per month.
func (provider *PriceProvider) LoadBalancerTraffic(loadBalancerType *hcloud.LoadBalancerType, location string) (gross float64, err error) {
	provider.pricingLock.RLock()
	defer provider.pricingLock.RUnlock()

	for _, byType := range provider.pricing.LoadBalancerTypes {
		if byType.LoadBalancerType.ID == loadBalancerType.ID {
			for _, price := range byType.Pricings {
				if price.Location.Name == location {
					return parsePrice(price.PerTBTraffic.Gross), nil
				}
			}
		}
	}

	return 0, fmt.Errorf("no traffic pricing found for load balancer type %s and location %s", loadBalancerType.Name, location)
}

// ServerBackup returns the percentage of base price increase for server backups per month.
func (provider *PriceProvider) ServerBackup() float64 {
	provider.pricingLock.RLock()
	defer provider.pricingLock.RUnlock()

	return parsePrice(provider.pricing.ServerBackup.Percentage)
}

// Volume returns the current price for a volume per GB per month.
func (provider *PriceProvider) Volume() float64 {
	provider.pricingLock.RLock()
	defer provider.pricingLock.RUnlock()

	return parsePrice(provider.pricing.Volume.PerGBMonthly.Gross)
}

// StorageBox returns the current price for a storage box per hour and month.
func (provider *PriceProvider) StorageBox(sbType *hcloud.StorageBoxType, location string) (hourly, monthly float64, err error) {
	provider.pricingLock.RLock()
	defer provider.pricingLock.RUnlock()

	for _, t := range provider.storageBoxTypes {
		if t.ID == sbType.ID {
			for _, pricing := range t.Pricings {
				if pricing.Location == location {
					return parsePrice(pricing.PriceHourly.Gross), parsePrice(pricing.PriceMonthly.Gross), nil
				}
			}
		}
	}

	return 0, 0, fmt.Errorf("no pricing found for storage box type %s and location %s", sbType.Name, location)
}

// Sync fetches current prices from the HCloud API. On error, the previous prices stay in use.
func (provider *PriceProvider) Sync() error {
	pricing, _, err := provider.Client.Pricing.Get(ctx)
	if err != nil {
		return err
	}

	storageBoxTypes, err := provider.Client.StorageBoxType.All(ctx)
	if err != nil {
		return err
	}

	provider.pricingLock.Lock()
	defer provider.pricingLock.Unlock()

	provider.pricing = &pricing
	provider.storageBoxTypes = storageBoxTypes
	return nil
}

func parsePrice(rawPrice string) float64 {
	if price, err := strconv.ParseFloat(rawPrice, 64); err == nil {
		return price
	}

	return 0
}
