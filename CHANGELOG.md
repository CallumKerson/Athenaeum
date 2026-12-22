# Changelog

## [2.5.2](https://github.com/CallumKerson/Athenaeum/compare/v2.5.1...v2.5.2) (2026-12-22)


### Bug Fixes

* **deps:** update module golang.org/x/image to v0.49.0 ([#384](https://github.com/CallumKerson/Athenaeum/issues/384)) ([9cfa732](https://github.com/CallumKerson/Athenaeum/commit/9cfa73293783f26c2372a3a623d99f43befda827))

## [2.5.1](https://github.com/CallumKerson/Athenaeum/compare/v2.5.0...v2.5.1) (2026-12-20)


### Bug Fixes

* make release publishing retryable ([#367](https://github.com/CallumKerson/Athenaeum/issues/367)) ([640ca3c](https://github.com/CallumKerson/Athenaeum/commit/640ca3c32bfa20135966f01990f7ac1c21c421bc))

## [2.5.0](https://github.com/CallumKerson/Athenaeum/compare/v2.4.1...v2.5.0) (2026-12-18)


### Features

* read the date a book was added from its metadata ([#345](https://github.com/CallumKerson/Athenaeum/issues/345)) ([4eff999](https://github.com/CallumKerson/Athenaeum/commit/4eff999ddd16b473437a2540fcc1b8f60a2e6d8c))
* support MP3 audiobooks ([#366](https://github.com/CallumKerson/Athenaeum/issues/366)) ([327338d](https://github.com/CallumKerson/Athenaeum/commit/327338d792ad4c9aba79d217f80e75da730dbad8))


### Bug Fixes

* guard the filter script's sort and length lookups ([#355](https://github.com/CallumKerson/Athenaeum/issues/355)) ([4448bdb](https://github.com/CallumKerson/Athenaeum/commit/4448bdb67d9e8e9dd605db0dd8ecb9f116692b6f))

## [2.4.1](https://github.com/CallumKerson/Athenaeum/compare/v2.4.0...v2.4.1) (2026-11-17)


### Continuous Integration

* sign release archives with packslip so mise can install them ([#343](https://github.com/CallumKerson/Athenaeum/issues/343)) ([a207d97](https://github.com/CallumKerson/Athenaeum/commit/a207d97c85f679466eb92211d449e30fa966c7ee))

## [2.4.0](https://github.com/CallumKerson/Athenaeum/compare/v2.3.1...v2.4.0) (2026-11-17)


### Features

* **site:** add ExclusionsFromSite to hide genres from the HTML pages ([#341](https://github.com/CallumKerson/Athenaeum/issues/341)) ([49137f7](https://github.com/CallumKerson/Athenaeum/commit/49137f716485fe2abc6c013471944ed8283d5d05))

## [2.3.1](https://github.com/CallumKerson/Athenaeum/compare/v2.3.0...v2.3.1) (2026-11-16)


### Bug Fixes

* **deps:** update github.com/gomarkdown/markdown digest to 13f9312 ([#330](https://github.com/CallumKerson/Athenaeum/issues/330)) ([014703c](https://github.com/CallumKerson/Athenaeum/commit/014703cd76eb9251685b7c5e5e2b74acf2c8692a))
* **deps:** update module github.com/shopspring/decimal to v1.6.0 ([#336](https://github.com/CallumKerson/Athenaeum/issues/336)) ([7ab0fbb](https://github.com/CallumKerson/Athenaeum/commit/7ab0fbbead242ade0e2edf928b2391a77ece2d01))

## [2.3.0](https://github.com/CallumKerson/Athenaeum/compare/v2.2.0...v2.3.0) (2026-11-16)


### Features

* **site:** add a page for every series ([#326](https://github.com/CallumKerson/Athenaeum/issues/326)) ([6e4f26e](https://github.com/CallumKerson/Athenaeum/commit/6e4f26e6e3609299d2a8f8fea3a3c2ae540e3938))
* **site:** add a stats page for the library ([#328](https://github.com/CallumKerson/Athenaeum/issues/328)) ([ca3d8dc](https://github.com/CallumKerson/Athenaeum/commit/ca3d8dcf0306304ec3d1709fc49a8e377c07a4ed))
* **site:** filter and sort the book, series, author and narrator lists ([#327](https://github.com/CallumKerson/Athenaeum/issues/327)) ([06063dc](https://github.com/CallumKerson/Athenaeum/commit/06063dc2ab7f5ad950b239bdccc1763c196a1847))
* **site:** give every book its own page ([#324](https://github.com/CallumKerson/Athenaeum/issues/324)) ([6dde4ef](https://github.com/CallumKerson/Athenaeum/commit/6dde4ef863449441b511c1e5d7dc4d38b1c0b9ee))
* **site:** give the site a new look with a cover-led home page ([#325](https://github.com/CallumKerson/Athenaeum/issues/325)) ([f43f62a](https://github.com/CallumKerson/Athenaeum/commit/f43f62a78a8d30a2f6ec35f48af01067d079b9a6))
* **site:** show book covers on the browsable pages ([#323](https://github.com/CallumKerson/Athenaeum/issues/323)) ([a2eee3c](https://github.com/CallumKerson/Athenaeum/commit/a2eee3cea05d3f8e4c2520c417ae991225b9e177))


### Bug Fixes

* **deps:** update github.com/gomarkdown/markdown digest to f839536 ([#296](https://github.com/CallumKerson/Athenaeum/issues/296)) ([a8a26fe](https://github.com/CallumKerson/Athenaeum/commit/a8a26fe3d55f47ef3770cfc5c6e03b4ad2aa25d9))

## [2.2.0](https://github.com/CallumKerson/Athenaeum/compare/v2.1.0...v2.2.0) (2026-10-01)


### Features

* **audiobooks:** support omnibus series sequences ([#247](https://github.com/CallumKerson/Athenaeum/issues/247)) ([2a133d3](https://github.com/CallumKerson/Athenaeum/commit/2a133d351ba31ea2dcddeee3e1bfea1a2b2f8efc))


### Bug Fixes

* **cmd:** expand ~ in configured paths ([#264](https://github.com/CallumKerson/Athenaeum/issues/264)) ([033c3de](https://github.com/CallumKerson/Athenaeum/commit/033c3de7c196adf7a22aaeb349da5261b99216c6))
* **cmd:** refuse to build an empty library ([#262](https://github.com/CallumKerson/Athenaeum/issues/262)) ([2fb1a8e](https://github.com/CallumKerson/Athenaeum/commit/2fb1a8ee5fdfc9b001cab9e40883bdcfb3b47aec))
* **cmd:** require and validate Host ([#263](https://github.com/CallumKerson/Athenaeum/issues/263)) ([c47266e](https://github.com/CallumKerson/Athenaeum/commit/c47266eaa203aaeb4e328bea71fc7f253bd513d7))
* **cmd:** retry a failed Overcast ping on the next build ([#267](https://github.com/CallumKerson/Athenaeum/issues/267)) ([2427b92](https://github.com/CallumKerson/Athenaeum/commit/2427b920bd63719df97d531ad044b5f4d5b03cda))
* **deps:** update github.com/gomarkdown/markdown digest to 13c5cf4 ([#252](https://github.com/CallumKerson/Athenaeum/issues/252)) ([78106cc](https://github.com/CallumKerson/Athenaeum/commit/78106cc9bbc366121d89cae40620f3ab9ef13e24))
* **deps:** update module github.com/callumkerson/podcasts/v2 to v2.1.0 ([#244](https://github.com/CallumKerson/Athenaeum/issues/244)) ([ccb1fea](https://github.com/CallumKerson/Athenaeum/commit/ccb1feabf0b5870d11aba3c144a943dace89df5e))
* **deps:** update module github.com/stretchr/testify to v1.12.1 ([#248](https://github.com/CallumKerson/Athenaeum/issues/248)) ([acc97ea](https://github.com/CallumKerson/Athenaeum/commit/acc97ea5c6a643d199e01fd71c0b5aec9c4f7854))
* **feed:** omit the book number for a series without a sequence ([#266](https://github.com/CallumKerson/Athenaeum/issues/266)) ([5fb6133](https://github.com/CallumKerson/Athenaeum/commit/5fb61339c371c8d5ca7c35093d74b26b9d466dd1))
* **fsutil:** sync file contents before the atomic rename ([#268](https://github.com/CallumKerson/Athenaeum/issues/268)) ([98ded81](https://github.com/CallumKerson/Athenaeum/commit/98ded811cd132d5532463b546ad294e169121353))
* **scan:** skip an m4b with no readable duration ([#274](https://github.com/CallumKerson/Athenaeum/issues/274)) ([a84827c](https://github.com/CallumKerson/Athenaeum/commit/a84827cf517fe204b24da6cf683a826d446bd124))
* **scan:** skip unreadable directories instead of failing the build ([#265](https://github.com/CallumKerson/Athenaeum/issues/265)) ([0e492d6](https://github.com/CallumKerson/Athenaeum/commit/0e492d6b50421c54d904b7a9582dc5c4973b0e0a))
* **site:** keep a feed whose name changed only in case ([#261](https://github.com/CallumKerson/Athenaeum/issues/261)) ([c387c1b](https://github.com/CallumKerson/Athenaeum/commit/c387c1bb0e50d713d2f08bf44ee436e6764811bf))
* **site:** only sweep files a previous build wrote ([#260](https://github.com/CallumKerson/Athenaeum/issues/260)) ([a164ab8](https://github.com/CallumKerson/Athenaeum/commit/a164ab8ee3b7e1de1b03252a5a008bd3787f30d0))

## [2.1.0](https://github.com/CallumKerson/Athenaeum/compare/v2.0.1...v2.1.0) (2026-07-26)


### Features

* **site:** rework site to include all feeds ([#238](https://github.com/CallumKerson/Athenaeum/issues/238)) ([118b627](https://github.com/CallumKerson/Athenaeum/commit/118b62749c4a04c27e631f23f62b7fd687a4fa76))

## [2.0.1](https://github.com/CallumKerson/Athenaeum/compare/v2.0.0...v2.0.1) (2026-07-26)


### Bug Fixes

* **deps:** update github.com/gomarkdown/markdown digest to 8435af3 ([#236](https://github.com/CallumKerson/Athenaeum/issues/236)) ([b646268](https://github.com/CallumKerson/Athenaeum/commit/b64626871af688235b9c76625cca0ef87c38d82b))
* **deps:** update module github.com/pelletier/go-toml/v2 to v2.4.3 ([#228](https://github.com/CallumKerson/Athenaeum/issues/228)) ([29a4af6](https://github.com/CallumKerson/Athenaeum/commit/29a4af623e059eaa5a9fa8c2aee77b736cbf4a31))

## [2.0.0](https://github.com/CallumKerson/Athenaeum/compare/v1.15.0...v2.0.0) (2026-07-25)


### ⚠ BREAKING CHANGES

* the server is removed. `athenaeum run` and `athenaeum update`, the `/update`, `/health`, `/ready` and `/version` endpoints, and the Docker image no longer exist. Configuration moves from YAML to TOML at `~/.config/athenaeum/athenaeum.toml`, and the Homebrew cask no longer installs a launchd service — run `brew services stop athenaeum` once after upgrading.

### Features

* replace the server with a static feed generator ([#224](https://github.com/CallumKerson/Athenaeum/issues/224)) ([2e34743](https://github.com/CallumKerson/Athenaeum/commit/2e34743c4af59e3e790718f65e2f5793c7952b4a))


### Bug Fixes

* **deps:** update github.com/gomarkdown/markdown digest to 37c66b8 ([#182](https://github.com/CallumKerson/Athenaeum/issues/182)) ([cbb2dc1](https://github.com/CallumKerson/Athenaeum/commit/cbb2dc15fed4ff76e3f5aa2a31e200b4879355fc))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.4 ([#168](https://github.com/CallumKerson/Athenaeum/issues/168)) ([aa090b0](https://github.com/CallumKerson/Athenaeum/commit/aa090b06bb4cc581ed6c96c40166d7499acc1208))
* **deps:** update module github.com/go-chi/chi/v5 to v5.2.5 ([#176](https://github.com/CallumKerson/Athenaeum/issues/176)) ([9c0974d](https://github.com/CallumKerson/Athenaeum/commit/9c0974d2b1383b442077745415a1a8f9a93f6a25))
* **deps:** update module github.com/pelletier/go-toml/v2 to v2.3.0 ([#200](https://github.com/CallumKerson/Athenaeum/issues/200)) ([b563413](https://github.com/CallumKerson/Athenaeum/commit/b563413fdaddf5b1786ce969422ff6d2686f7dac))
* **deps:** update module github.com/pelletier/go-toml/v2 to v2.3.1 ([#203](https://github.com/CallumKerson/Athenaeum/issues/203)) ([4582071](https://github.com/CallumKerson/Athenaeum/commit/4582071ba614d14708598dd70b51fa6114ff6470))
* **deps:** update module github.com/pelletier/go-toml/v2 to v2.4.0 ([#217](https://github.com/CallumKerson/Athenaeum/issues/217)) ([22f5e76](https://github.com/CallumKerson/Athenaeum/commit/22f5e763da93c7d6afdfacf482752c17928cb67c))
* **deps:** update module github.com/sirupsen/logrus to v1.9.4 ([#165](https://github.com/CallumKerson/Athenaeum/issues/165)) ([67db165](https://github.com/CallumKerson/Athenaeum/commit/67db165bca2e125a000ce7cccaec7260d552856b))
* **deps:** update module github.com/spf13/cobra to v1.10.2 ([#159](https://github.com/CallumKerson/Athenaeum/issues/159)) ([50e23f1](https://github.com/CallumKerson/Athenaeum/commit/50e23f1c2dd8c96a68c648eac3feeb915d8a1875))
* update release to use homebrew casks ([#154](https://github.com/CallumKerson/Athenaeum/issues/154)) ([4a9aa78](https://github.com/CallumKerson/Athenaeum/commit/4a9aa780d87ab80a2585c0c487bba322f3923c02))

## [1.15.0](https://github.com/CallumKerson/Athenaeum/compare/v1.14.30...v1.15.0) (2025-11-29)


### Features

* add support for episode images in podcast feeds ([#145](https://github.com/CallumKerson/Athenaeum/issues/145)) ([e3b2d16](https://github.com/CallumKerson/Athenaeum/commit/e3b2d16f15117ea38b5b70137fe02ac7e974afdb))

## [1.14.30](https://github.com/CallumKerson/Athenaeum/compare/v1.14.29...v1.14.30) (2025-11-29)


### Bug Fixes

* fix release process ([#146](https://github.com/CallumKerson/Athenaeum/issues/146)) ([84af719](https://github.com/CallumKerson/Athenaeum/commit/84af7198bfa72746f20487507bd8e9657fd0d80d))

## [1.14.29](https://github.com/CallumKerson/Athenaeum/compare/v1.14.28...v1.14.29) (2025-11-29)


### Bug Fixes

* **deps:** update github.com/gomarkdown/markdown digest to 2e2c118 ([#107](https://github.com/CallumKerson/Athenaeum/issues/107)) ([9cf6f0c](https://github.com/CallumKerson/Athenaeum/commit/9cf6f0cc79fb13bc32e52c0d9df462fd7e5ac351))
* **deps:** update module github.com/callumkerson/podcasts to v1 ([#104](https://github.com/CallumKerson/Athenaeum/issues/104)) ([dfbfa0f](https://github.com/CallumKerson/Athenaeum/commit/dfbfa0f74ce661ece701e9ae0bcda54e8eab6142))
