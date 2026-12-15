package fetcher

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestInferenceTokenRun(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/inference_tokens", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"inference_tokens": [
			{"id": 1, "name": "metered", "labels": {"team": "ai"},
			 "inference_token_type": {"name": "usage_based", "kind": "usage_based", "prices": {"hourly": {"gross": "0.0000"}, "monthly": {"gross": "0.0000"}}},
			 "cost_cap": {"net": "10.00", "gross": "11.90"}, "usage": {"net": "3.1000", "gross": "3.6890"}},
			{"id": 2, "name": "flat", "labels": {},
			 "inference_token_type": {"name": "subscription", "kind": "subscription", "prices": {"hourly": {"gross": "0.0500"}, "monthly": {"gross": "30.0000"}}},
			 "cost_cap": null, "usage": {"net": "0.0000", "gross": "0.0000"}}
		]}`))
	})
	mux.HandleFunc("/inference_tokens/1/models", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"models": [{"id": 7, "name": "model1", "usages": {
			"unbatched": {"input": {"amount": "12400000.000", "usage": {"net": "3.1000", "gross": "3.6890"}}},
			"batched": {}
		}}]}`))
	})
	mux.HandleFunc("/inference_tokens/2/models", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"models": []}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	sut := NewInferenceToken(&PriceProvider{pricing: &hcloud.Pricing{VATRate: "19.00"}}, "team").(*inferenceToken)
	if err := sut.Run(hcloud.NewClient(hcloud.WithHetznerEndpoint(server.URL), hcloud.WithToken("test"))); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		got  float64
		want float64
	}{
		{"subscription monthly", testutil.ToFloat64(sut.monthly.WithLabelValues("flat", "subscription", "")), 30},
		{"subscription hourly", testutil.ToFloat64(sut.hourly.WithLabelValues("flat", "subscription", "")), 0.05},
		{"usage", testutil.ToFloat64(sut.usage.WithLabelValues("metered", "usage_based", "ai")), 3.689},
		{"cost cap", testutil.ToFloat64(sut.costCap.WithLabelValues("metered", "usage_based", "ai")), 11.9},
		{"model usage", testutil.ToFloat64(sut.modelUsage.WithLabelValues("metered", "usage_based", "model1", "unbatched", "input", "ai")), 3.689},
		{"model amount", testutil.ToFloat64(sut.modelAmount.WithLabelValues("metered", "usage_based", "model1", "unbatched", "input", "ai")), 12400000},
		{"no cap series for subscription", float64(testutil.CollectAndCount(sut.costCap)), 1},
		{"only used units get a series", float64(testutil.CollectAndCount(sut.modelAmount)), 1},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}
