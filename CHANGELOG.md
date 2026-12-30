# Changelog

## [3.0.0](https://github.com/arisu-archive/go-plana/compare/v2.0.5...v3.0.0) (2026-12-30)


### ⚠ BREAKING CHANGES

* **search:** Chain search builder calls or assign their return values. Discarding a return value leaves the builder unchanged. EliminateRaid.GetOpponents no longer writes to the caller’s payload.

### Features

* add custom header support ([e16ad4e](https://github.com/arisu-archive/go-plana/commit/e16ad4eff484541fd1eaca8ccbd77e66db6138bd))
* add WithBossGroup method to request builder ([444dfaf](https://github.com/arisu-archive/go-plana/commit/444dfaf6b08249675fab8694ac7afc4bd18c640a))
* **ci:** add automated bundle version generation ([#32](https://github.com/arisu-archive/go-plana/issues/32)) ([ce23b54](https://github.com/arisu-archive/go-plana/commit/ce23b549395be1bbff921a2e7845cb9802c10191))
* implement command-line client ([#34](https://github.com/arisu-archive/go-plana/issues/34)) ([5a9267c](https://github.com/arisu-archive/go-plana/commit/5a9267c6ce9a347530a1b179c797353a706f6987))
* implement cookie service ([8d1ecf9](https://github.com/arisu-archive/go-plana/commit/8d1ecf9d28aa1372ce58cff8a515bc196050a5e1))
* replace protocol encoder implementation ([89bdca7](https://github.com/arisu-archive/go-plana/commit/89bdca779222b01a9d4c390b7684e89db7f68d1e))
* **request:** add public key bit length to request headers ([4759301](https://github.com/arisu-archive/go-plana/commit/4759301fa01a07fb1badd77e4fe30e57893d4fef))
* support crypto key exchange ([0710d45](https://github.com/arisu-archive/go-plana/commit/0710d457d78fe38f62f3b36a8491327a9700238b))


### Bug Fixes

* add nil check for SessionKey ([3876143](https://github.com/arisu-archive/go-plana/commit/387614387751f556733bd5b79a871fa19f2b72ce))
* add nil check for UserSession in AES encryption step ([40d8b1d](https://github.com/arisu-archive/go-plana/commit/40d8b1d3f1eea46f2ccb561dea82bcbaf6345e02))
* change ErrInvalidSession receiver from pointer to value ([4e47cd5](https://github.com/arisu-archive/go-plana/commit/4e47cd5096067ab2c9e9a8bc170747b25731b8d6))
* correct config URL format for game main config ([e6d67ca](https://github.com/arisu-archive/go-plana/commit/e6d67ca56d7096be0f6f83f529a0ea201b814ad2))
* **deps:** bump plana-flatbuffers to v0.21.0, plana-protos to v1.11.0, and protocol-encoder-go to v2.8.0 ([#51](https://github.com/arisu-archive/go-plana/issues/51)) ([fdefb19](https://github.com/arisu-archive/go-plana/commit/fdefb1912147a7b12073eea5a9668cd13972cf19))
* **deps:** bump plana-flatbuffers to v0.22.0, plana-protos to v1.12.0, and protocol-encoder-go to v2.10.0 ([#62](https://github.com/arisu-archive/go-plana/issues/62)) ([48a88cd](https://github.com/arisu-archive/go-plana/commit/48a88cd2d8d7678721d0612154c13d927974401a))
* **deps:** bump plana-flatbuffers to v0.22.0, plana-protos to v1.12.0, and protocol-encoder-go to v2.9.0 ([#60](https://github.com/arisu-archive/go-plana/issues/60)) ([efc38c6](https://github.com/arisu-archive/go-plana/commit/efc38c6119749530243c5080e25fbb9c44fae378))
* **deps:** update dependencies and improve session key handling ([be49b84](https://github.com/arisu-archive/go-plana/commit/be49b844b9260e1e49166c24a9378d5077f87567))
* **deps:** update module github.com/arisu-archive/plana-flatbuffers to v0.10.0 ([be83095](https://github.com/arisu-archive/go-plana/commit/be83095ce22339f142ac3af37fce3513472f4955))
* **deps:** update module github.com/arisu-archive/plana-flatbuffers to v0.8.0 ([#9](https://github.com/arisu-archive/go-plana/issues/9)) ([b45462b](https://github.com/arisu-archive/go-plana/commit/b45462bd5e4236899948ee4ace869653f23bbe2f))
* **deps:** update module github.com/arisu-archive/plana-protos to v1 ([#5](https://github.com/arisu-archive/go-plana/issues/5)) ([49e177d](https://github.com/arisu-archive/go-plana/commit/49e177df2227a24dae40ce796f18c23331f0772f))
* **deps:** update module github.com/arisu-archive/plana-protos to v1.5.2 ([e97d0a2](https://github.com/arisu-archive/go-plana/commit/e97d0a26dbe6deafd099a1a9c3cb84ccb46bb423))
* **deps:** update module github.com/arisu-archive/plana-protos to v1.5.4 ([#27](https://github.com/arisu-archive/go-plana/issues/27)) ([77d9f97](https://github.com/arisu-archive/go-plana/commit/77d9f97d79ce98ddff6fd8f53537b245a6611396))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.27.3 ([#7](https://github.com/arisu-archive/go-plana/issues/7)) ([61128cf](https://github.com/arisu-archive/go-plana/commit/61128cf9b2000df656da13b179f8e39799845945))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.28.2 ([#22](https://github.com/arisu-archive/go-plana/issues/22)) ([fb808f2](https://github.com/arisu-archive/go-plana/commit/fb808f292eadfa504383532fb3b5582dde1634c2))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.28.3 ([#25](https://github.com/arisu-archive/go-plana/issues/25)) ([0eebbc8](https://github.com/arisu-archive/go-plana/commit/0eebbc8ea7a3726e376db0b933bdd631b5076505))
* **deps:** update module github.com/onsi/gomega to v1.38.3 ([#8](https://github.com/arisu-archive/go-plana/issues/8)) ([d726bae](https://github.com/arisu-archive/go-plana/commit/d726bae92cb936ccf983f012dbc3dceae1b6d91c))
* **deps:** update plana-flatbuffers to v0.12.0 and plana-protos to v1.5.1 ([5a83c10](https://github.com/arisu-archive/go-plana/commit/5a83c1017ddf356923c945223150660ededb47e6))
* get ticket require session now ([db1460a](https://github.com/arisu-archive/go-plana/commit/db1460ab1bff36d43f392b4b2529740a39bc51e4))
* **http:** close the original response body on every decode path ([ff40baf](https://github.com/arisu-archive/go-plana/commit/ff40baf5282c298e70ad7442cb1c6113aa7f8982))
* improve session key validation in packet population ([58580f4](https://github.com/arisu-archive/go-plana/commit/58580f48e45ef4563338f5eae7171eaf209cb83a))
* incorrect data type in cookie structure ([63d6010](https://github.com/arisu-archive/go-plana/commit/63d60109c98a023f958c5bcedfb37bf215aec020))
* incorrect get cookie response structure ([0a47553](https://github.com/arisu-archive/go-plana/commit/0a4755367fc782f9dc4f9ac5a170cd596b246d4c))
* invalid payload format ([519dd5b](https://github.com/arisu-archive/go-plana/commit/519dd5b111db53aa8ef161e6a6bd20c57cc787d6))
* missing bundle version in game api ([f630f95](https://github.com/arisu-archive/go-plana/commit/f630f95f57373da3737a4b2299b7881e0b73e51a))
* missing decode base64 in encrypted response ([b957d3e](https://github.com/arisu-archive/go-plana/commit/b957d3ecd6d97f243ce19ebe48fa4b08d5a859fa))
* missing packet unmarhsalling logic ([1c0d1e6](https://github.com/arisu-archive/go-plana/commit/1c0d1e6b23aebd526eb00a3ceda3032ddc2206ce))
* missing request header in encoding request ([f3c0dbf](https://github.com/arisu-archive/go-plana/commit/f3c0dbf00f6ec2d4a7989dea7e523cf16aa43bb1))
* **protocol:** update error protocol check from "Protocol_Error" to "Error" ([9387104](https://github.com/arisu-archive/go-plana/commit/9387104eaca800fa2bcf300354a868ea84ba6a5e))
* **release:** attach linux-amd64 binary to releases ([#64](https://github.com/arisu-archive/go-plana/issues/64)) ([0a28ea3](https://github.com/arisu-archive/go-plana/commit/0a28ea3294cb7e03f31b510f52ef7a34d8c3bcc3))
* remove meaningless session key checking ([7561bc8](https://github.com/arisu-archive/go-plana/commit/7561bc8a5fefaed0fb320322a52ea08b2f821df5))
* rename clan member list request for consistency ([7ce34d7](https://github.com/arisu-archive/go-plana/commit/7ce34d7da6a4862d982b134a98c1d78e45245c16))
* **search:** isolate builder state and apply options before encoding ([3ba13bd](https://github.com/arisu-archive/go-plana/commit/3ba13bd9a292245f1b831a1f4a5365a23c3ea2fb))
* update error handling methods for consistency ([2fad7e4](https://github.com/arisu-archive/go-plana/commit/2fad7e491d1734f02d27bad1757d067823ef74e5))
* update generated game defaults ([#35](https://github.com/arisu-archive/go-plana/issues/35)) ([b7abbfb](https://github.com/arisu-archive/go-plana/commit/b7abbfbe6057b783dd56d87ad69a8e626f42d268))
* update generated game defaults ([#37](https://github.com/arisu-archive/go-plana/issues/37)) ([449188d](https://github.com/arisu-archive/go-plana/commit/449188dd34b384493ece3f7f036ad0b0d337fb33))
* update generated game defaults ([#39](https://github.com/arisu-archive/go-plana/issues/39)) ([56c6edf](https://github.com/arisu-archive/go-plana/commit/56c6edf8d0070ffa95eea19db4a7336fbd210b58))
* update generated game defaults ([#41](https://github.com/arisu-archive/go-plana/issues/41)) ([fdeed47](https://github.com/arisu-archive/go-plana/commit/fdeed47b31ec2b70e2bdb17aea9fb6dbc5c41e9f))
* update generated game defaults ([#44](https://github.com/arisu-archive/go-plana/issues/44)) ([359f3e9](https://github.com/arisu-archive/go-plana/commit/359f3e9d9b15339c3eda28e28b63f35cfe4b2204))
* update generated game defaults ([#49](https://github.com/arisu-archive/go-plana/issues/49)) ([cf3a3e4](https://github.com/arisu-archive/go-plana/commit/cf3a3e4902898593cd0ef37cd0bfbf958e0e8a4c))
* update generated game defaults ([#55](https://github.com/arisu-archive/go-plana/issues/55)) ([24fdac8](https://github.com/arisu-archive/go-plana/commit/24fdac8d0d6e692e2135c11349a2a7fc0db3b855))
* use the v2 module path for the Plana client and CLI ([#58](https://github.com/arisu-archive/go-plana/issues/58)) ([31b5b17](https://github.com/arisu-archive/go-plana/commit/31b5b178b04f906490e8c05f2849d8cbfb980a68))


### Code Refactoring

* **client:** improve client copy method to share http.Client configuration ([2e10343](https://github.com/arisu-archive/go-plana/commit/2e10343f8c4b30e16bc7940f81830db0e3e40021))
* **cookie:** add authentication support ([5b67b78](https://github.com/arisu-archive/go-plana/commit/5b67b78942e2265df714bb3674ee76cae43559ab))
* **cookie:** allow client to accept token for service authentication ([203b422](https://github.com/arisu-archive/go-plana/commit/203b422392712ed7b99eccc2a1f1db2b1274b270))
* make the user credential mutable ([0204ce5](https://github.com/arisu-archive/go-plana/commit/0204ce52db5dd994b6c9285b41f861b3656e8a4e))
* **queuing:** replace deprecated route with new protocol ([e67e529](https://github.com/arisu-archive/go-plana/commit/e67e5295e5648d737b83b333217d64c762462b40))
* update external http client configuration to use a struct ([1bdcfb3](https://github.com/arisu-archive/go-plana/commit/1bdcfb32b046a162b480a3906fb29145fce38a4e))


### Miscellaneous Chores

* adopt go-foundation 0.2.0 for local checks and CI ([#53](https://github.com/arisu-archive/go-plana/issues/53)) ([692456c](https://github.com/arisu-archive/go-plana/commit/692456cde5143b59a48158f2ffa644a86f13d45f))
* allow override request default setting ([0f6fc10](https://github.com/arisu-archive/go-plana/commit/0f6fc10c341fe3e7085cf0c1e3a8796ace42ee94))
* **dep:** bump plana-protos version ([9e919a1](https://github.com/arisu-archive/go-plana/commit/9e919a141066640a8053b24746eae33e570265ff))
* **dep:** bump plana-protos version to v1.1.0 ([5dd5e2d](https://github.com/arisu-archive/go-plana/commit/5dd5e2d77972e13b2fc05508652f43a862ebfaf2))
* **deps:** update dependency go to v1.25.4 ([#2](https://github.com/arisu-archive/go-plana/issues/2)) ([5394414](https://github.com/arisu-archive/go-plana/commit/5394414ff3ee8cf2024cf21d5d5d3ae20e755a53))
* **deps:** update dependency go to v1.25.5 ([#6](https://github.com/arisu-archive/go-plana/issues/6)) ([820f894](https://github.com/arisu-archive/go-plana/commit/820f894a06e3e9b009a9ede90cb89989747c2529))
* **deps:** update dependency go to v1.25.6 ([#12](https://github.com/arisu-archive/go-plana/issues/12)) ([ab5bd28](https://github.com/arisu-archive/go-plana/commit/ab5bd28f877ab95a04495926c1a84a4c571b93e2))
* **deps:** update dependency go to v1.26.1 ([278ec2c](https://github.com/arisu-archive/go-plana/commit/278ec2c1998138e7cf84dc1b73052370a8e77004))
* **deps:** update dependency go to v1.26.2 ([#18](https://github.com/arisu-archive/go-plana/issues/18)) ([f940587](https://github.com/arisu-archive/go-plana/commit/f940587c9a3f288ca5fc8396ad09a8f3abee30c5))
* initialize project ([aad714c](https://github.com/arisu-archive/go-plana/commit/aad714cb35f1eac1e767b6d437b82fac6f669fd1))
* **master:** release 1.4.0 ([#31](https://github.com/arisu-archive/go-plana/issues/31)) ([dedef07](https://github.com/arisu-archive/go-plana/commit/dedef07a9f9753991e4a78c64eeb9f35c286eb14))
* **master:** release 1.5.0 ([#33](https://github.com/arisu-archive/go-plana/issues/33)) ([2050b1f](https://github.com/arisu-archive/go-plana/commit/2050b1fa37e46a8dd9cbffb3d75ae43eae3e977e))
* **master:** release 1.5.1 ([#36](https://github.com/arisu-archive/go-plana/issues/36)) ([6b65dfb](https://github.com/arisu-archive/go-plana/commit/6b65dfb51964dd644f41e01c7d2dc5145363256a))
* **master:** release 1.5.2 ([#38](https://github.com/arisu-archive/go-plana/issues/38)) ([7be19f5](https://github.com/arisu-archive/go-plana/commit/7be19f54da15eb8584ca0256399c0706813c3b81))
* **master:** release 1.5.3 ([#40](https://github.com/arisu-archive/go-plana/issues/40)) ([cce4a3b](https://github.com/arisu-archive/go-plana/commit/cce4a3b4404cadb334cd4e8d0cb73e135fb0fca1))
* **master:** release 1.5.4 ([#42](https://github.com/arisu-archive/go-plana/issues/42)) ([a92a92b](https://github.com/arisu-archive/go-plana/commit/a92a92be730c5fbe86faaade4a6c71c01b8da452))
* **master:** release 1.5.5 ([#46](https://github.com/arisu-archive/go-plana/issues/46)) ([f218138](https://github.com/arisu-archive/go-plana/commit/f218138b13030962cd16a45d7b0c5d754a251ae2))
* **master:** release 1.5.6 ([#48](https://github.com/arisu-archive/go-plana/issues/48)) ([4b65c35](https://github.com/arisu-archive/go-plana/commit/4b65c35efa9661771d8aa9f9dfbf9425b64032d5))
* **master:** release 1.5.7 ([#50](https://github.com/arisu-archive/go-plana/issues/50)) ([6ee546b](https://github.com/arisu-archive/go-plana/commit/6ee546be7ad4f2273e02d41c9b746907aac7f7a7))
* **master:** release 2.0.0 ([#52](https://github.com/arisu-archive/go-plana/issues/52)) ([d9aff19](https://github.com/arisu-archive/go-plana/commit/d9aff19e1397604d8740b3c59724cad99ec8e003))
* **master:** release 2.0.1 ([#57](https://github.com/arisu-archive/go-plana/issues/57)) ([3ab27aa](https://github.com/arisu-archive/go-plana/commit/3ab27aa7e5546e8bb61cf4a8399565ef50c44f18))
* **master:** release 2.0.2 ([#59](https://github.com/arisu-archive/go-plana/issues/59)) ([6612680](https://github.com/arisu-archive/go-plana/commit/66126802a0a1fd0361d412fa20fcbb508f5a7c6b))
* **master:** release 2.0.3 ([#61](https://github.com/arisu-archive/go-plana/issues/61)) ([26324cd](https://github.com/arisu-archive/go-plana/commit/26324cd55d05cbdf7a10b73c1d4042d5bfdfd9bb))
* **master:** release 2.0.4 ([#63](https://github.com/arisu-archive/go-plana/issues/63)) ([ed0c2ef](https://github.com/arisu-archive/go-plana/commit/ed0c2eff955749e6e3a398c083d76020a71bba14))
* **master:** release 2.0.5 ([#65](https://github.com/arisu-archive/go-plana/issues/65)) ([93ca462](https://github.com/arisu-archive/go-plana/commit/93ca462692b5db2e9654094f6b3e7ecc9bf2f770))


### Documentation

* add README document ([d250aa2](https://github.com/arisu-archive/go-plana/commit/d250aa2ad9915c01bcc2e3443a0b9516b289e2df))


### Continuous Integration

* add bump-deps workflow, App token, and fix release-please package name ([#45](https://github.com/arisu-archive/go-plana/issues/45)) ([cd27c35](https://github.com/arisu-archive/go-plana/commit/cd27c353bf7afa052974e19903fd119dd674a8e8))
* add encoder_version input to bump-deps workflow ([#47](https://github.com/arisu-archive/go-plana/issues/47)) ([82abd85](https://github.com/arisu-archive/go-plana/commit/82abd85aefcf3a3743f848f2de24149f178b5fd9))
* run checks automatically on bundle update PRs ([#56](https://github.com/arisu-archive/go-plana/issues/56)) ([076363a](https://github.com/arisu-archive/go-plana/commit/076363acde903156020689fa64741585ab0b9fac))
* run checks on Ubuntu only and remove vet:cross ([#54](https://github.com/arisu-archive/go-plana/issues/54)) ([2f53ed8](https://github.com/arisu-archive/go-plana/commit/2f53ed80a17a7b1badfcc7445f299f0e7b63e64e))
* setup release please ([#29](https://github.com/arisu-archive/go-plana/issues/29)) ([ada0e0a](https://github.com/arisu-archive/go-plana/commit/ada0e0a6312bc6a8e71b862ebcb4fa7c2dfeef98))
* setup workflow for testing ([89bdca7](https://github.com/arisu-archive/go-plana/commit/89bdca779222b01a9d4c390b7684e89db7f68d1e))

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
