//nolint:revive
package e2e_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"maps"
	"os"
	"time"

	. "github.com/onsi/gomega"
	"github.com/prometheus/client_golang/prometheus"
	"golang.org/x/crypto/ssh"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/jangraefen/hcloud-pricing-exporter/fetcher"
)

func hcloudAPITokenFromENV() string {
	if token, ok := os.LookupEnv("HCLOUD_API_TOKEN"); ok {
		return token
	}

	panic(fmt.Errorf("environment variable HCLOUD_API_TOKEN not set, but required"))
}

func waitUntilActionSucceeds(ctx context.Context, actionToTrack *hcloud.Action) {
	if actionToTrack != nil {
		Eventually(func() (hcloud.ActionStatus, error) {
			action, _, err := testClient.Action.GetByID(ctx, actionToTrack.ID)
			if err != nil {
				return hcloud.ActionStatusError, err
			}

			return action.Status, nil
		}).
			WithOffset(1).
			Within(1 * time.Minute).
			ProbeEvery(5 * time.Second).
			Should(Equal(hcloud.ActionStatusSuccess))
	}
}

func generatePublicKey() string {
	public, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}

	sshKey, err := ssh.NewPublicKey(public)
	if err != nil {
		panic(err)
	}

	return string(ssh.MarshalAuthorizedKey(sshKey))
}

// gaugeValue gathers the collectors of the fetcher like a scrape does and returns the value of the gauge with the
// given name and exactly these labels. It returns an error if no such gauge exists.
func gaugeValue(sut fetcher.Fetcher, name string, labels map[string]string) (float64, error) {
	registry := prometheus.NewRegistry()
	registry.MustRegister(sut.Collectors()...)

	families, err := registry.Gather()
	if err != nil {
		return 0, err
	}

	for _, family := range families {
		if family.GetName() != name {
			continue
		}

		for _, metric := range family.GetMetric() {
			metricLabels := map[string]string{}
			for _, label := range metric.GetLabel() {
				metricLabels[label.GetName()] = label.GetValue()
			}
			if maps.Equal(metricLabels, labels) {
				return metric.GetGauge().GetValue(), nil
			}
		}
	}

	return 0, fmt.Errorf("no gauge %s with labels %v", name, labels)
}
