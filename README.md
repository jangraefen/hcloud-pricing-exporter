# hcloud-pricing-exporter

[![Build Status](https://img.shields.io/github/actions/workflow/status/jangraefen/hcloud-pricing-exporter/build.yaml?branch=main&logo=GitHub)](https://github.com/jangraefen/hcloud-pricing-exporter/actions?query=workflow:Build)
[![PkgGoDev](https://pkg.go.dev/badge/mod/github.com/jangraefen/hcloud-pricing-exporter)](https://pkg.go.dev/mod/github.com/jangraefen/hcloud-pricing-exporter)
[![Go Report Card](https://goreportcard.com/badge/github.com/jangraefen/hcloud-pricing-exporter)](https://goreportcard.com/report/github.com/jangraefen/hcloud-pricing-exporter)
[![Docker Pulls](https://img.shields.io/docker/pulls/jangraefen/hcloud-pricing-exporter)](https://hub.docker.com/r/jangraefen/hcloud-pricing-exporter)
[![Artifact HUB](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/hcloud-pricing-exporter)](https://artifacthub.io/packages/search?repo=hcloud-pricing-exporter)

A Prometheus exporter that connects to your HCloud account and collects data on your current expenses. The aim is to
make cost of cloud infrastructure more transparent and manageable, especially for private projects.

Please note that no guarantees on correctness are made and any financial decisions should be always be based on the
billing and cost functions provided by HCloud itself. Some hourly costs are estimations based on monthly costs, if the
HCloud API does not provide an hourly expense.

## Deployment

To run the exporter from the CLI you need to run the following commands:

```shell
# Just run it with the default settings
./hcloud-pricing-exporter -hcloud-token <TOKEN>

# Get the token from an ENV variable
export HCLOUD_TOKEN=<TOKEN>
./hcloud-pricing-exporter

# Run the exporter on a different port with another fetch interval
./hcloud-pricing-exporter -port 1234 -fetch-interval 45m
```

Alternatively, the exporter can be run by using the provided docker image:

```shell
docker run -e HCLOUD_TOKEN=<TOKEN> -p 8080:8080 jangraefen/hcloud-pricing-exporter:latest
```

If you want to deploy the exporter to a Kubernetes environment, you can use the provided helm chart. Just perform the
following commands:

```shell
helm repo add hcloud-pricing-exporter https://jangraefen.github.io/hcloud-pricing-exporter
helm repo update
helm upgrade --install hcloud-pricing-exporter hcloud-pricing-exporter/hcloud-pricing-exporter --version {VERSION}
```

## Exported metrics

- `hcloud_pricing_floatingip_hourly{name, location, type}` _(Estimated based on the monthly price)_
- `hcloud_pricing_floatingip_monthly{name, location, type}`
- `hcloud_pricing_inference_token_hourly{name, type}`
- `hcloud_pricing_inference_token_monthly{name, type}`
- `hcloud_pricing_inference_token_usage{name, type}` _(Cost so far in the current UTC month)_
- `hcloud_pricing_inference_token_cost_cap{name, type}` _(Usage-based tokens only)_
- `hcloud_pricing_inference_token_model_usage{name, type, model, mode, unit}` _(Cost so far in the current UTC month)_
- `hcloud_pricing_inference_token_model_amount{name, type, model, mode, unit}` _(Tokens, or hours for audio, so far in the current UTC month)_
- `hcloud_pricing_loadbalancer_hourly{name, location, type}`
- `hcloud_pricing_loadbalancer_monthly{name, location, type}`
- `hcloud_pricing_loadbalancer_traffic_hourly{name, location, type}` _(Estimated based on the monthly price)_
- `hcloud_pricing_loadbalancer_traffic_monthly{name, location, type}`
- `hcloud_pricing_primaryip_hourly{name, location, type}`
- `hcloud_pricing_primaryip_monthly{name, location, type}`
- `hcloud_pricing_server_hourly{name, location, type}`
- `hcloud_pricing_server_monthly{name, location, type}`
- `hcloud_pricing_server_backup_hourly{name, location, type}`
- `hcloud_pricing_server_backup_monthly{name, location, type}`
- `hcloud_pricing_server_traffic_hourly{name, location, type}` _(Estimated based on the monthly price)_
- `hcloud_pricing_server_traffic_monthly{name, location, type}`
- `hcloud_pricing_snapshot_hourly{name, id}` _(Estimated based on the monthly price)_
- `hcloud_pricing_snapshot_monthly{name, id}`
- `hcloud_pricing_storage_box_hourly{name, location, type}`
- `hcloud_pricing_storage_box_monthly{name, location, type}`
- `hcloud_pricing_volume_hourly{name, location, bytes}` _(Estimated based on the monthly price)_
- `hcloud_pricing_volume_monthly{name, location, bytes}`

Each exported metric can also be enriched with additional labels, coming from the actual labels on the Hetzner resource.
To expose additional labels, use the `-additional-labels label1,label2,...` command line parameter.
