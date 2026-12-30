# Changelog

## [2.0.6](https://github.com/arisu-archive/go-plana/compare/v2.0.5...v2.0.6) (2026-12-30)


### Miscellaneous Chores

* **release:** enable force-tag-creation for draft releases ([#67](https://github.com/arisu-archive/go-plana/issues/67)) ([f50cf95](https://github.com/arisu-archive/go-plana/commit/f50cf95ba478ab935acf2a662713e796881e806e))

## [2.0.5](https://github.com/arisu-archive/go-plana/compare/v2.0.4...v2.0.5) (2026-12-30)


### Bug Fixes

* **release:** attach linux-amd64 binary to releases ([#64](https://github.com/arisu-archive/go-plana/issues/64)) ([0a28ea3](https://github.com/arisu-archive/go-plana/commit/0a28ea3294cb7e03f31b510f52ef7a34d8c3bcc3))

## [2.0.4](https://github.com/arisu-archive/go-plana/compare/v2.0.3...v2.0.4) (2026-12-30)


### Bug Fixes

* **deps:** bump plana-flatbuffers to v0.22.0, plana-protos to v1.12.0, and protocol-encoder-go to v2.10.0 ([#62](https://github.com/arisu-archive/go-plana/issues/62)) ([48a88cd](https://github.com/arisu-archive/go-plana/commit/48a88cd2d8d7678721d0612154c13d927974401a))

## [2.0.3](https://github.com/arisu-archive/go-plana/compare/v2.0.2...v2.0.3) (2026-12-29)


### Bug Fixes

* **deps:** bump plana-flatbuffers to v0.22.0, plana-protos to v1.12.0, and protocol-encoder-go to v2.9.0 ([#60](https://github.com/arisu-archive/go-plana/issues/60)) ([efc38c6](https://github.com/arisu-archive/go-plana/commit/efc38c6119749530243c5080e25fbb9c44fae378))

## [2.0.2](https://github.com/arisu-archive/go-plana/compare/v2.0.1...v2.0.2) (2026-12-29)


### Bug Fixes

* use the v2 module path for the Plana client and CLI ([#58](https://github.com/arisu-archive/go-plana/issues/58)) ([31b5b17](https://github.com/arisu-archive/go-plana/commit/31b5b178b04f906490e8c05f2849d8cbfb980a68))

## [2.0.1](https://github.com/arisu-archive/go-plana/compare/v2.0.0...v2.0.1) (2026-12-29)


### Bug Fixes

* update generated game defaults ([#55](https://github.com/arisu-archive/go-plana/issues/55)) ([24fdac8](https://github.com/arisu-archive/go-plana/commit/24fdac8d0d6e692e2135c11349a2a7fc0db3b855))


### Continuous Integration

* run checks automatically on bundle update PRs ([#56](https://github.com/arisu-archive/go-plana/issues/56)) ([076363a](https://github.com/arisu-archive/go-plana/commit/076363acde903156020689fa64741585ab0b9fac))

## [2.0.0](https://github.com/arisu-archive/go-plana/compare/v1.5.7...v2.0.0) (2026-12-29)


### ⚠ BREAKING CHANGES

* **search:** Chain search builder calls or assign their return values. Discarding a return value leaves the builder unchanged. EliminateRaid.GetOpponents no longer writes to the caller’s payload.

### Bug Fixes

* **http:** close the original response body on every decode path ([ff40baf](https://github.com/arisu-archive/go-plana/commit/ff40baf5282c298e70ad7442cb1c6113aa7f8982))
* **search:** isolate builder state and apply options before encoding ([3ba13bd](https://github.com/arisu-archive/go-plana/commit/3ba13bd9a292245f1b831a1f4a5365a23c3ea2fb))


### Miscellaneous Chores

* adopt go-foundation 0.2.0 for local checks and CI ([#53](https://github.com/arisu-archive/go-plana/issues/53)) ([692456c](https://github.com/arisu-archive/go-plana/commit/692456cde5143b59a48158f2ffa644a86f13d45f))


### Continuous Integration

* run checks on Ubuntu only and remove vet:cross ([#54](https://github.com/arisu-archive/go-plana/issues/54)) ([2f53ed8](https://github.com/arisu-archive/go-plana/commit/2f53ed80a17a7b1badfcc7445f299f0e7b63e64e))

## [1.5.7](https://github.com/arisu-archive/go-plana/compare/v1.5.6...v1.5.7) (2026-12-25)


### Bug Fixes

* **deps:** bump plana-flatbuffers to v0.21.0, plana-protos to v1.11.0, and protocol-encoder-go to v2.8.0 ([#51](https://github.com/arisu-archive/go-plana/issues/51)) ([fdefb19](https://github.com/arisu-archive/go-plana/commit/fdefb1912147a7b12073eea5a9668cd13972cf19))
* update generated game defaults ([#49](https://github.com/arisu-archive/go-plana/issues/49)) ([cf3a3e4](https://github.com/arisu-archive/go-plana/commit/cf3a3e4902898593cd0ef37cd0bfbf958e0e8a4c))

## [1.5.6](https://github.com/arisu-archive/go-plana/compare/v1.5.5...v1.5.6) (2026-12-14)


### Bug Fixes

* update generated game defaults ([#44](https://github.com/arisu-archive/go-plana/issues/44)) ([359f3e9](https://github.com/arisu-archive/go-plana/commit/359f3e9d9b15339c3eda28e28b63f35cfe4b2204))


### Continuous Integration

* add encoder_version input to bump-deps workflow ([#47](https://github.com/arisu-archive/go-plana/issues/47)) ([82abd85](https://github.com/arisu-archive/go-plana/commit/82abd85aefcf3a3743f848f2de24149f178b5fd9))

## [1.5.5](https://github.com/arisu-archive/go-plana/compare/v1.5.4...v1.5.5) (2026-12-13)


### Continuous Integration

* add bump-deps workflow, App token, and fix release-please package name ([#45](https://github.com/arisu-archive/go-plana/issues/45)) ([cd27c35](https://github.com/arisu-archive/go-plana/commit/cd27c353bf7afa052974e19903fd119dd674a8e8))

## [1.5.4](https://github.com/arisu-archive/go-plana/compare/v1.5.3...v1.5.4) (2026-11-10)


### Bug Fixes

* correct config URL format for game main config ([e6d67ca](https://github.com/arisu-archive/go-plana/commit/e6d67ca56d7096be0f6f83f529a0ea201b814ad2))
* update generated game defaults ([#41](https://github.com/arisu-archive/go-plana/issues/41)) ([fdeed47](https://github.com/arisu-archive/go-plana/commit/fdeed47b31ec2b70e2bdb17aea9fb6dbc5c41e9f))

## [1.5.3](https://github.com/arisu-archive/go-plana/compare/v1.5.2...v1.5.3) (2026-10-22)


### Bug Fixes

* update generated game defaults ([#39](https://github.com/arisu-archive/go-plana/issues/39)) ([56c6edf](https://github.com/arisu-archive/go-plana/commit/56c6edf8d0070ffa95eea19db4a7336fbd210b58))

## [1.5.2](https://github.com/arisu-archive/go-plana/compare/v1.5.1...v1.5.2) (2026-09-25)


### Bug Fixes

* update generated game defaults ([#37](https://github.com/arisu-archive/go-plana/issues/37)) ([449188d](https://github.com/arisu-archive/go-plana/commit/449188dd34b384493ece3f7f036ad0b0d337fb33))

## [1.5.1](https://github.com/arisu-archive/go-plana/compare/v1.5.0...v1.5.1) (2026-08-28)


### Bug Fixes

* update generated game defaults ([#35](https://github.com/arisu-archive/go-plana/issues/35)) ([b7abbfb](https://github.com/arisu-archive/go-plana/commit/b7abbfbe6057b783dd56d87ad69a8e626f42d268))

## [1.5.0](https://github.com/arisu-archive/go-plana/compare/v1.4.0...v1.5.0) (2026-08-25)


### Features

* **ci:** add automated bundle version generation ([#32](https://github.com/arisu-archive/go-plana/issues/32)) ([ce23b54](https://github.com/arisu-archive/go-plana/commit/ce23b549395be1bbff921a2e7845cb9802c10191))
* implement command-line client ([#34](https://github.com/arisu-archive/go-plana/issues/34)) ([5a9267c](https://github.com/arisu-archive/go-plana/commit/5a9267c6ce9a347530a1b179c797353a706f6987))

## [1.4.0](https://github.com/arisu-archive/go-plana/compare/v1.3.0...v1.4.0) (2026-08-25)


### Features

* replace protocol encoder implementation ([89bdca7](https://github.com/arisu-archive/go-plana/commit/89bdca779222b01a9d4c390b7684e89db7f68d1e))


### Continuous Integration

* setup release please ([#29](https://github.com/arisu-archive/go-plana/issues/29)) ([ada0e0a](https://github.com/arisu-archive/go-plana/commit/ada0e0a6312bc6a8e71b862ebcb4fa7c2dfeef98))
* setup workflow for testing ([89bdca7](https://github.com/arisu-archive/go-plana/commit/89bdca779222b01a9d4c390b7684e89db7f68d1e))
