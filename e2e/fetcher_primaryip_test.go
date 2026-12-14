//nolint:revive
package e2e_test

import (
	"context"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/jangraefen/hcloud-pricing-exporter/fetcher"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("For primary IPs", Ordered, Label("primaryips"), func() {
	sut := fetcher.NewPrimaryIP(testPricing, "suite")

	BeforeAll(func(ctx context.Context) {
		By("Creating a IPv4 address")
		resv4, _, err := testClient.PrimaryIP.Create(ctx, hcloud.PrimaryIPCreateOpts{
			Name:         "test-primaryipv4",
			Labels:       testLabels,
			Location:     "fsn1",
			Type:         hcloud.PrimaryIPTypeIPv4,
			AssigneeType: "server",
		})
		Expect(err).ShouldNot(HaveOccurred())
		DeferCleanup(testClient.PrimaryIP.Delete, resv4.PrimaryIP)

		waitUntilActionSucceeds(ctx, resv4.Action)

		By("Creating a IPv6 address")
		resv6, _, err := testClient.PrimaryIP.Create(ctx, hcloud.PrimaryIPCreateOpts{
			Name:         "test-primaryipv6",
			Labels:       testLabels,
			Location:     "fsn1",
			Type:         hcloud.PrimaryIPTypeIPv6,
			AssigneeType: "server",
		})
		Expect(err).ShouldNot(HaveOccurred())
		DeferCleanup(testClient.PrimaryIP.Delete, resv6.PrimaryIP)

		waitUntilActionSucceeds(ctx, resv6.Action)
	})

	//nolint:dupl
	When("getting prices", func() {
		It("should fetch them", func() {
			By("Running the price collection")
			Expect(sut.Run(testClient)).To(Succeed())
		})

		It("should get prices for correct values for v4", func() {
			By("Checking IPv4 prices")

			Expect(gaugeValue(sut, "hcloud_pricing_primaryip_hourly", map[string]string{"name": "test-primaryipv4", "location": "fsn1", "type": "ipv4", "suite": "e2e_suite_test"})).Should(BeNumerically(">", 0.0))
			Expect(gaugeValue(sut, "hcloud_pricing_primaryip_monthly", map[string]string{"name": "test-primaryipv4", "location": "fsn1", "type": "ipv4", "suite": "e2e_suite_test"})).Should(BeNumerically(">", 0.0))
		})

		It("should get prices for correct values for v6", func() {
			By("Checking IPv6 prices")
			Expect(gaugeValue(sut, "hcloud_pricing_primaryip_hourly", map[string]string{"name": "test-primaryipv6", "location": "fsn1", "type": "ipv6", "suite": "e2e_suite_test"})).Should(BeNumerically("==", 0.0))
			Expect(gaugeValue(sut, "hcloud_pricing_primaryip_monthly", map[string]string{"name": "test-primaryipv6", "location": "fsn1", "type": "ipv6", "suite": "e2e_suite_test"})).Should(BeNumerically("==", 0.0))
		})
	})
})
