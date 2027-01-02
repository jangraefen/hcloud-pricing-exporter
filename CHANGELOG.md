# Changelog

## [2.1.1](https://github.com/jangraefen/hcloud-pricing-exporter/compare/v2.1.0...v2.1.1) (2027-01-02)


### Dependencies

* bump the gomod group with 2 updates ([#206](https://github.com/jangraefen/hcloud-pricing-exporter/issues/206)) ([d0025cf](https://github.com/jangraefen/hcloud-pricing-exporter/commit/d0025cf737ffda64f063600019c2031e981cdf2c))
* bump the gomod group with 2 updates ([#207](https://github.com/jangraefen/hcloud-pricing-exporter/issues/207)) ([8e4c01f](https://github.com/jangraefen/hcloud-pricing-exporter/commit/8e4c01fe7d4841050c9fc3c9b040eb42524d56b8))
* Bump the gomod group with 3 updates ([#204](https://github.com/jangraefen/hcloud-pricing-exporter/issues/204)) ([5d83939](https://github.com/jangraefen/hcloud-pricing-exporter/commit/5d8393925829a0afa64df5f0e063aa0777f501d4))

## [2.1.0](https://github.com/jangraefen/hcloud-pricing-exporter/compare/v2.0.0...v2.1.0) (2026-12-15)


### Features

* export inference token costs and usage ([303eede](https://github.com/jangraefen/hcloud-pricing-exporter/commit/303eede59cbeb1063b3f09842bd9a879b3d07eba))

## [2.0.0](https://github.com/jangraefen/hcloud-pricing-exporter/compare/v1.0.0...v2.0.0) (2026-12-14)


### ⚠ BREAKING CHANGES

* **helm:** the ingress.* and rbac.* chart values are removed.
* hcloud_pricing_snapshot_hourly and hcloud_pricing_snapshot_monthly have a new id label.

### Features

* **ci:** switch to release-please ([bf67c44](https://github.com/jangraefen/hcloud-pricing-exporter/commit/bf67c44b6c272c4d489b6b517f7fdfde7366ad4b))


### Bug Fixes

* bill traffic overage in 100 MB blocks ([42686eb](https://github.com/jangraefen/hcloud-pricing-exporter/commit/42686eba15fd7ab4ffbae05137b351f2f6e3127c))
* **ci:** tag docker images as vX.Y.Z again ([1f3fa58](https://github.com/jangraefen/hcloud-pricing-exporter/commit/1f3fa58089febe287f32edc4bb097a3d3993b129))
* export one series per snapshot ([b239d29](https://github.com/jangraefen/hcloud-pricing-exporter/commit/b239d290dcadf1923057c05d28cbec19b98f2435))
* export traffic costs for every server and load balancer ([63bf5ee](https://github.com/jangraefen/hcloud-pricing-exporter/commit/63bf5eef1c794e4a6b234254290c06b665da9fe7))
* **helm:** remove broken ingress and unused RBAC templates ([4b0dc90](https://github.com/jangraefen/hcloud-pricing-exporter/commit/4b0dc904ed7e881864811f446e20f6d9c1504386))
* keep metrics visible while fetching ([f468c44](https://github.com/jangraefen/hcloud-pricing-exporter/commit/f468c4455d7aa0bc0edacb1cd38534646910630c))
* keep running when the HCloud API fails ([490aaa3](https://github.com/jangraefen/hcloud-pricing-exporter/commit/490aaa30596545ef9c6b83fac0b6a49db8fdc035))
* parse prices with float64 precision ([acd0c80](https://github.com/jangraefen/hcloud-pricing-exporter/commit/acd0c80b8303bd0316e851b28545113b482a4ea5))


### Performance Improvements

* list only snapshots instead of all images ([e5dea08](https://github.com/jangraefen/hcloud-pricing-exporter/commit/e5dea0855d391de0bd35e402dde3485db24e491a))
