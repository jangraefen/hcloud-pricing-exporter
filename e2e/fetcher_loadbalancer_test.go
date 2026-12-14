//nolint:revive
package e2e_test

import (
	"context"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/jangraefen/hcloud-pricing-exporter/fetcher"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("For loadbalancers", Ordered, Label("loadbalancers"), func() {
	sut := fetcher.NewLoadbalancer(testPricing, "suite")

	BeforeAll(func(ctx context.Context) {
		location, _, err := testClient.Location.GetByName(ctx, "fsn1")
		Expect(err).NotTo(HaveOccurred())

		lbType, _, err := testClient.LoadBalancerType.GetByName(ctx, "lb11")
		Expect(err).NotTo(HaveOccurred())

		res, _, err := testClient.LoadBalancer.Create(ctx, hcloud.LoadBalancerCreateOpts{
			Name:             "test-loadbalancer",
			Labels:           testLabels,
			Location:         location,
			LoadBalancerType: lbType,
		})
		Expect(err).ShouldNot(HaveOccurred())
		DeferCleanup(testClient.LoadBalancer.DeleteWithResult, res.LoadBalancer)

		waitUntilActionSucceeds(ctx, res.Action)
	})

	//nolint:dupl
	When("getting prices", func() {
		It("should fetch them", func() {
			Expect(sut.Run(testClient)).To(Succeed())
		})

		It("should get prices for correct values", func() {
			Expect(gaugeValue(sut, "hcloud_pricing_loadbalancer_hourly", map[string]string{"name": "test-loadbalancer", "location": "fsn1", "type": "lb11", "suite": "e2e_suite_test"})).Should(BeNumerically(">", 0.0))
			Expect(gaugeValue(sut, "hcloud_pricing_loadbalancer_monthly", map[string]string{"name": "test-loadbalancer", "location": "fsn1", "type": "lb11", "suite": "e2e_suite_test"})).Should(BeNumerically(">", 0.0))
		})
	})
})
