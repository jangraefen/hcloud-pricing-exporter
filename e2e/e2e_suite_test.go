//nolint:revive
package e2e_test

import (
	"testing"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/jangraefen/hcloud-pricing-exporter/fetcher"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/format"
)

var (
	testClient  = hcloud.NewClient(hcloud.WithToken(hcloudAPITokenFromENV()))
	testPricing = &fetcher.PriceProvider{Client: testClient}
	testLabels  = map[string]string{
		"test":  "github.com_jangraefen_hcloud-pricing-exporter",
		"suite": "e2e_suite_test",
	}
)

var _ = BeforeSuite(func() {
	// Failure output then shows the API error message, but not the response, whose request carries the API token.
	format.MaxDepth = 1
	Expect(testPricing.Sync()).To(Succeed())
})

func TestFetcher(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "E2E Suite")
}
