<!-- markdownlint-disable MD012 -- release-please writes double blank lines -->

# Changelog

## Unreleased

* Releases are cut by `flai release --pending` as `kluster/vX.Y.Z` tags continuing from v1.4.0; release-please is retired (S-0007).
* `kluster up` brings a chart versions file from 1.3.x forward: it raises unsupported or missing SPIRE pins to `spire` 0.31.1 and `spire-crds` 0.6.1 before creating the cluster, and leaves every other pin (S-0008).
* `kluster status` reports each cluster as `complete`, `incomplete`, or `unknown`, and names what an incomplete one is missing. Running the same `kluster up` again finishes an incomplete cluster instead of refusing it (S-0009).
* The `rabbitmq` addon no longer counts its broker as ready while the image's first-boot setup is about to restart it (S-0009).

## [1.4.0](https://github.com/bytepunx/kluster/compare/v1.3.1...v1.4.0) (2026-12-09)


### Features

* [S-0001] rabbitmq addon installs a plain broker with its credential in a Secret ([82bc69f](https://github.com/bytepunx/kluster/commit/82bc69fc67eefddff4f2d8deb710d23cfe23393b))
* [S-0004] add --postgres-preset and the postgres-preset kluster.yaml key ([795c83d](https://github.com/bytepunx/kluster/commit/795c83df851a9a35148d3bb39ced8db745628936))
* [S-0004] add a Postgres resources preset to ClusterConfig ([5cd91ff](https://github.com/bytepunx/kluster/commit/5cd91ff3db8cffa70c35af082f90c12bc93e3248))
* [S-0004] default the authstar profile's Postgres preset to small ([c25435f](https://github.com/bytepunx/kluster/commit/c25435f37f012484dfb83cf4f601bdba74189655))


### Bug Fixes

* [S-0003] apply kluster-workload in the spire addon so Signet gets its SVID ([2107b42](https://github.com/bytepunx/kluster/commit/2107b425eefd79c68807653420caccc32b5eb076))
* [S-0003] install spire-crds then spire from the hardened charts ([376f6ae](https://github.com/bytepunx/kluster/commit/376f6aece36b0481f3bc3212f0fb87f1afd7533f))
* [S-0003] make the spire profile pass on the hardened SPIRE ([7b40f2d](https://github.com/bytepunx/kluster/commit/7b40f2dcbf79f935e1c05145800b062c9fb25d77))
* [S-0003] pin spire and spire-crds from the hardened chart repository ([3fcef76](https://github.com/bytepunx/kluster/commit/3fcef76db8d5f6f20191265065ced88220658481))

## [1.3.1](https://github.com/bytepunx/kluster/compare/v1.3.0...v1.3.1) (2026-09-02)


### Bug Fixes

* **authstar:** follow ADR 0103's SPIFFE-scoped signet writes, retire admin tokens ([#48](https://github.com/bytepunx/kluster/issues/48)) ([718d4d1](https://github.com/bytepunx/kluster/commit/718d4d1fb2ae812baf8722db959f47e848c3a78b))

## [1.3.0](https://github.com/bytepunx/kluster/compare/v1.2.1...v1.3.0) (2026-09-01)


### Features

* **authstar:** deploy AuthStar's own 8 services as part of the authstar profile ([#46](https://github.com/bytepunx/kluster/issues/46)) ([c766c74](https://github.com/bytepunx/kluster/commit/c766c742cd049ae73a11a9f16171f25080fb6c72))

## [1.2.1](https://github.com/bytepunx/kluster/compare/v1.2.0...v1.2.1) (2026-08-31)


### Bug Fixes

* set admin.tls.acknowledgeInsecure for signet addon Helm install ([#42](https://github.com/bytepunx/kluster/issues/42)) ([0522ae5](https://github.com/bytepunx/kluster/commit/0522ae5502cd48b07ae0704c6fb4ee920e12fbce)), closes [#40](https://github.com/bytepunx/kluster/issues/40)

## [1.2.0](https://github.com/bytepunx/kluster/compare/v1.1.0...v1.2.0) (2026-08-11)


### Features

* **rabbitmq-provisioner:** use signet-clients' native plaintext-dial and default retry ([#21](https://github.com/bytepunx/kluster/issues/21)) ([ff25d2d](https://github.com/bytepunx/kluster/commit/ff25d2deebe00984c6e2cfa8824e281df4bb977a))


### Bug Fixes

* **rabbitmq-provisioner:** use published signet-client 0.4.1; add missing src/lib.js ([#23](https://github.com/bytepunx/kluster/issues/23)) ([acd3981](https://github.com/bytepunx/kluster/commit/acd39815a2bc44678aa09423281c01dbff056860))

## [1.1.0](https://github.com/bytepunx/kluster/compare/v1.0.2...v1.1.0) (2026-07-18)


### Features

* add signet addon and profile ([7701aea](https://github.com/bytepunx/kluster/commit/7701aea22be10e8067e106cf67011465e80debfe))


### Bug Fixes

* address security and documentation-gap review ([38cc943](https://github.com/bytepunx/kluster/commit/38cc943422d0c60cdf674847a250f15448edf6da))
* correct lint tooling and outstanding format and lint issues ([d803cf0](https://github.com/bytepunx/kluster/commit/d803cf033725136cf1efd6ede8dd10a4742a7fe0))

## [1.0.2](https://github.com/bytepunx/kluster/compare/v1.0.1...v1.0.2) (2026-06-30)


### Bug Fixes

* trigger release build on published release instead of tag push ([9b866e8](https://github.com/bytepunx/kluster/commit/9b866e8317c13299a9f16375beb13e8f62cecad6))

## [1.0.1](https://github.com/bytepunx/kluster/compare/v1.0.0...v1.0.1) (2026-06-30)


### Bug Fixes

* correct argocd addon routing and readiness checks ([1b056f0](https://github.com/bytepunx/kluster/commit/1b056f052ae37a0cfbd4aac125cb133869dd1e0d))

## 1.0.0 (2026-06-25)


### Features

* initial release ([cc4854e](https://github.com/bytepunx/kluster/commit/cc4854e87b5235bf29847e1780579fc448e0727b))
