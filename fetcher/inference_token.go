package fetcher

import (
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/prometheus/client_golang/prometheus"
)

var _ Fetcher = &inferenceToken{}

// NewInferenceToken creates a new fetcher that will collect pricing and usage information on inference tokens.
func NewInferenceToken(pricing *PriceProvider, additionalLabels ...string) Fetcher {
	tokenLabels := append([]string{"name", "type"}, additionalLabels...)
	modelLabels := append([]string{"name", "type", "model", "mode", "unit"}, additionalLabels...)

	return &inferenceToken{
		baseFetcher: newBase(pricing, "inference_token", []string{"type"}, additionalLabels...),
		usage:       newInferenceGauge("inference_token_usage", "The cost of the usage of the inference token in the current UTC month", tokenLabels),
		costCap:     newInferenceGauge("inference_token_cost_cap", "The monthly cost cap of the inference token", tokenLabels),
		modelUsage:  newInferenceGauge("inference_token_model_usage", "The cost of the usage of a model by the inference token in the current UTC month", modelLabels),
		modelAmount: newInferenceGauge("inference_token_model_amount", "The tokens (input, cached, output) or hours of a model used by the inference token in the current UTC month", modelLabels),
	}
}

func newInferenceGauge(name, help string, labels []string) *prometheus.GaugeVec {
	return prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "hcloud",
		Subsystem: "pricing",
		Name:      name,
		Help:      help,
	}, labels)
}

type inferenceToken struct {
	*baseFetcher
	usage       *prometheus.GaugeVec
	costCap     *prometheus.GaugeVec
	modelUsage  *prometheus.GaugeVec
	modelAmount *prometheus.GaugeVec
}

func (token inferenceToken) Collectors() []prometheus.Collector {
	return append(token.collectors(), token.usage, token.costCap, token.modelUsage, token.modelAmount)
}

func (token inferenceToken) Run(client *hcloud.Client) error {
	tokens, err := client.InferenceToken.All(ctx)
	if err != nil {
		return err
	}

	models := make(map[int64][]*hcloud.InferenceTokenModel, len(tokens))
	for _, t := range tokens {
		if models[t.ID], err = client.InferenceToken.AllModels(ctx, t); err != nil {
			return err
		}
	}

	token.reset()
	token.usage.Reset()
	token.costCap.Reset()
	token.modelUsage.Reset()
	token.modelAmount.Reset()

	for _, t := range tokens {
		additionalLabels := parseAdditionalLabels(token.additionalLabels, t.Labels)
		labels := append([]string{t.Name, t.InferenceTokenType.Name}, additionalLabels...)

		// Subscription tokens pay the fee of their type, usage-based tokens have a fee of 0.
		var hourly, monthly float64
		if prices := t.InferenceTokenType.Prices; prices != nil {
			hourly, monthly = parsePrice(prices.Hourly.Gross), parsePrice(prices.Monthly.Gross)
		}
		token.set(labels, hourly, monthly)
		token.usage.WithLabelValues(labels...).Set(parsePrice(t.Usage.Gross))
		// The API only gives the cap without VAT, so add it to match the other gross prices.
		if t.CostCap != nil {
			net := parsePrice(t.CostCap.Net)
			token.costCap.WithLabelValues(labels...).Set(net + net*token.pricing.VATRate()/100)
		}

		for _, m := range models[t.ID] {
			usages := []struct {
				mode, unit string
				usage      *hcloud.InferenceTokenModelUsage
			}{
				{"batched", "input", m.Usages.Batched.Input},
				{"batched", "cached", m.Usages.Batched.Cached},
				{"batched", "output", m.Usages.Batched.Output},
				{"batched", "hours", m.Usages.Batched.Hours},
				{"unbatched", "input", m.Usages.Unbatched.Input},
				{"unbatched", "cached", m.Usages.Unbatched.Cached},
				{"unbatched", "output", m.Usages.Unbatched.Output},
				{"unbatched", "hours", m.Usages.Unbatched.Hours},
			}
			for _, u := range usages {
				if u.usage == nil {
					continue
				}
				modelLabels := append([]string{t.Name, t.InferenceTokenType.Name, m.Name, u.mode, u.unit}, additionalLabels...)
				token.modelUsage.WithLabelValues(modelLabels...).Set(parsePrice(u.usage.Usage.Gross))
				token.modelAmount.WithLabelValues(modelLabels...).Set(parsePrice(u.usage.Amount))
			}
		}
	}

	return nil
}
