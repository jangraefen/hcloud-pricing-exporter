//nolint:revive
package e2e_test

import (
	"context"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/jangraefen/hcloud-pricing-exporter/fetcher"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("For volumes", Ordered, Label("volumes"), func() {
	sut := fetcher.NewVolume(testPricing, "suite")

	BeforeAll(func(ctx context.Context) {
		location, _, err := testClient.Location.GetByName(ctx, "fsn1")
		Expect(err).NotTo(HaveOccurred())

		res, _, err := testClient.Volume.Create(ctx, hcloud.VolumeCreateOpts{
			Name:     ("test-volume"),
			Labels:   testLabels,
			Location: location,
			Size:     10,
		})
		Expect(err).ShouldNot(HaveOccurred())
		DeferCleanup(testClient.Volume.Delete, res.Volume)

		waitUntilActionSucceeds(ctx, res.Action)
	})

	//nolint:dupl
	When("getting prices", func() {
		It("should fetch them", func() {
			Expect(sut.Run(testClient)).To(Succeed())
		})

		It("should get prices for correct values", func() {
			Expect(gaugeValue(sut, "hcloud_pricing_volume_hourly", map[string]string{"name": "test-volume", "location": "fsn1", "bytes": "10", "suite": "e2e_suite_test"})).Should(BeNumerically(">", 0.0))
			Expect(gaugeValue(sut, "hcloud_pricing_volume_monthly", map[string]string{"name": "test-volume", "location": "fsn1", "bytes": "10", "suite": "e2e_suite_test"})).Should(BeNumerically(">", 0.0))
		})
	})
})
