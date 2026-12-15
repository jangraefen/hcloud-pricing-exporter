//nolint:revive
package e2e_test

import (
	"context"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/jangraefen/hcloud-pricing-exporter/fetcher"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The token is usage-based and never used, so it costs nothing.
var _ = Describe("For inference tokens", Ordered, Label("inferencetokens"), func() {
	sut := fetcher.NewInferenceToken(testPricing, "suite")

	var tokenType *hcloud.InferenceTokenType

	BeforeAll(func(ctx context.Context) {
		tokenTypes, err := testClient.InferenceTokenType.All(ctx)
		Expect(err).NotTo(HaveOccurred())
		for _, t := range tokenTypes {
			if t.Kind == hcloud.InferenceTokenKindUsageBased && t.Available {
				tokenType = t
				break
			}
		}
		Expect(tokenType).NotTo(BeNil(), "no available usage-based inference token type")

		res, _, err := testClient.InferenceToken.Create(ctx, hcloud.InferenceTokenCreateOpts{
			Name:               "test-inferencetoken",
			Labels:             testLabels,
			InferenceTokenType: tokenType,
			CostCap:            &hcloud.InferenceTokenOptsCostCap{Net: "1.00"},
		})
		Expect(err).ShouldNot(HaveOccurred())
		DeferCleanup(testClient.InferenceToken.Delete, res.InferenceToken)
	})

	When("getting prices", func() {
		It("should fetch them", func() {
			Expect(sut.Run(testClient)).To(Succeed())
		})

		It("should get prices for correct values", func() {
			labels := map[string]string{"name": "test-inferencetoken", "type": tokenType.Name, "suite": "e2e_suite_test"}
			Expect(gaugeValue(sut, "hcloud_pricing_inference_token_hourly", labels)).Should(BeZero())
			Expect(gaugeValue(sut, "hcloud_pricing_inference_token_monthly", labels)).Should(BeZero())
			Expect(gaugeValue(sut, "hcloud_pricing_inference_token_usage", labels)).Should(BeZero())
			Expect(gaugeValue(sut, "hcloud_pricing_inference_token_cost_cap", labels)).Should(BeNumerically("~", 1+testPricing.VATRate()/100))
		})
	})
})
