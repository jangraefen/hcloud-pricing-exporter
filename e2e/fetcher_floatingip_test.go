//nolint:revive
package e2e_test

import (
	"context"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/jangraefen/hcloud-pricing-exporter/fetcher"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("For floating IPs", Ordered, Label("floatingips"), func() {
	sut := fetcher.NewFloatingIP(testPricing, "suite")

	BeforeAll(func(ctx context.Context) {
		location, _, err := testClient.Location.GetByName(ctx, "fsn1")
		Expect(err).NotTo(HaveOccurred())

		res, _, err := testClient.FloatingIP.Create(ctx, hcloud.FloatingIPCreateOpts{
			Name:         new("test-floatingip"),
			Labels:       testLabels,
			HomeLocation: location,
			Type:         hcloud.FloatingIPTypeIPv6,
		})
		Expect(err).ShouldNot(HaveOccurred())
		DeferCleanup(testClient.FloatingIP.Delete, res.FloatingIP)

		waitUntilActionSucceeds(ctx, res.Action)
	})

	//nolint:dupl
	When("getting prices", func() {
		It("should fetch them", func() {
			Expect(sut.Run(testClient)).To(Succeed())
		})

		It("should get prices for correct values", func() {
			Expect(gaugeValue(sut, "hcloud_pricing_floatingip_hourly", map[string]string{"name": "test-floatingip", "location": "fsn1", "type": "ipv6", "suite": "e2e_suite_test"})).Should(BeNumerically(">", 0.0))
			Expect(gaugeValue(sut, "hcloud_pricing_floatingip_monthly", map[string]string{"name": "test-floatingip", "location": "fsn1", "type": "ipv6", "suite": "e2e_suite_test"})).Should(BeNumerically(">", 0.0))
		})
	})
})
