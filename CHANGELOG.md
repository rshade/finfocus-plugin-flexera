# Changelog

## [0.1.3](https://github.com/rshade/finfocus-plugin-flexera/compare/v0.1.2...v0.1.3) (2026-12-31)


### Features

* **server:** return Flexera cost anomalies as recommendations ([#61](https://github.com/rshade/finfocus-plugin-flexera/issues/61)) ([1f7e224](https://github.com/rshade/finfocus-plugin-flexera/commit/1f7e2243576ce0768138a4461560abf4048fc363)), closes [#38](https://github.com/rshade/finfocus-plugin-flexera/issues/38)


### Bug Fixes

* **client:** route Bill Analysis and recommendation requests to the Optima host ([#58](https://github.com/rshade/finfocus-plugin-flexera/issues/58)) ([d24eb28](https://github.com/rshade/finfocus-plugin-flexera/commit/d24eb28f21d22ec059d1ed6aba0cd9ea272b1cb0))
* **deps:** update github.com/flexera-public/unified-go-client digest to b1dc00e ([#49](https://github.com/rshade/finfocus-plugin-flexera/issues/49)) ([07ac6c4](https://github.com/rshade/finfocus-plugin-flexera/commit/07ac6c49626c18f8b7852239b3e8c1b7e9246b9f))
* **server:** accept --port so FinFocus core can launch the plugin ([#56](https://github.com/rshade/finfocus-plugin-flexera/issues/56)) ([89ac9e5](https://github.com/rshade/finfocus-plugin-flexera/commit/89ac9e59f6070001cea52cb8f551f65626cace28))
* **server:** project cost for the descriptor arn ([#59](https://github.com/rshade/finfocus-plugin-flexera/issues/59)) ([4e04709](https://github.com/rshade/finfocus-plugin-flexera/commit/4e04709163e5ddffa560ce4f535e6bb5016c63ad)), closes [#47](https://github.com/rshade/finfocus-plugin-flexera/issues/47)


### Documentation

* add the FinFocus logo to the README ([#48](https://github.com/rshade/finfocus-plugin-flexera/issues/48)) ([291f471](https://github.com/rshade/finfocus-plugin-flexera/commit/291f471044a47ea70426230495975eb1f1375159))
* ITAM spike verdicts and OpenSpec proposals for [#44](https://github.com/rshade/finfocus-plugin-flexera/issues/44)-[#46](https://github.com/rshade/finfocus-plugin-flexera/issues/46) ([#54](https://github.com/rshade/finfocus-plugin-flexera/issues/54)) ([748b81d](https://github.com/rshade/finfocus-plugin-flexera/commit/748b81de88bd1997fc82048a63fa18f02512d2c3))
* link FinFocus to finfocus.dev ([#51](https://github.com/rshade/finfocus-plugin-flexera/issues/51)) ([9d8485b](https://github.com/rshade/finfocus-plugin-flexera/commit/9d8485b3a99871bd7abdd4e58c0b16ac6789bde6))
* link Flexera One and FinFocus from the README ([8855ced](https://github.com/rshade/finfocus-plugin-flexera/commit/8855ced4e38eea30526da27c2753817ce200d080))
* link the FinFocus docs at finfocus.dev ([#32](https://github.com/rshade/finfocus-plugin-flexera/issues/32)) ([1233a43](https://github.com/rshade/finfocus-plugin-flexera/commit/1233a43a54c7f5fe3d0f1e60a81a46ee27304a8d))
* park Bill Analysis contract commitments ([#60](https://github.com/rshade/finfocus-plugin-flexera/issues/60)) ([6d18050](https://github.com/rshade/finfocus-plugin-flexera/commit/6d180504885e3803df49e92da1bdf2b733612be3)), closes [#40](https://github.com/rshade/finfocus-plugin-flexera/issues/40)

## [0.1.2](https://github.com/rshade/finfocus-plugin-flexera/compare/v0.1.1...v0.1.2) (2026-10-06)


### Features

* **server:** add read-only budgets ([712fa16](https://github.com/rshade/finfocus-plugin-flexera/commit/712fa162f117fec5168d0bf2c83ea4082a004d92)), closes [#5](https://github.com/rshade/finfocus-plugin-flexera/issues/5)
* **server:** add recommendation rpcs ([#20](https://github.com/rshade/finfocus-plugin-flexera/issues/20)) ([fbeb29c](https://github.com/rshade/finfocus-plugin-flexera/commit/fbeb29cb3bf4b67bc9ff39ad5e2a6a826b69453f)), closes [#4](https://github.com/rshade/finfocus-plugin-flexera/issues/4)


### Bug Fixes

* **server:** accept pulumi type tokens ([#26](https://github.com/rshade/finfocus-plugin-flexera/issues/26)) ([9afa6d3](https://github.com/rshade/finfocus-plugin-flexera/commit/9afa6d3d254f7a3f4732049ba47d09689e5739be)), closes [#19](https://github.com/rshade/finfocus-plugin-flexera/issues/19)

## [0.1.1](https://github.com/rshade/finfocus-plugin-flexera/compare/v0.1.0...v0.1.1) (2026-10-06)


### Features

* harden cost RPCs and CI gates ([6e96f0c](https://github.com/rshade/finfocus-plugin-flexera/commit/6e96f0c52104a77fa24291a1457456e30ddc3dbe))
* **server:** query costs via flexera client ([b0492f2](https://github.com/rshade/finfocus-plugin-flexera/commit/b0492f24baf268c384c25575b1a29286d84fbabc))
* **server:** query costs via flexera client ([f3eccd5](https://github.com/rshade/finfocus-plugin-flexera/commit/f3eccd5c612c2b71887b3373315bf2637b9286b7)), closes [#2](https://github.com/rshade/finfocus-plugin-flexera/issues/2)


### Bug Fixes

* **ci:** satisfy the failing checks ([a9349ed](https://github.com/rshade/finfocus-plugin-flexera/commit/a9349edeeebcbbe77a9083da208fd633a29e3636))
* **ci:** set the initial release to 0.1.0 ([fda9d46](https://github.com/rshade/finfocus-plugin-flexera/commit/fda9d46d5641724bf1484c0bae4cb2777559c61b))
* **release:** bump patch for feat commits before 1.0 ([#17](https://github.com/rshade/finfocus-plugin-flexera/issues/17)) ([abef33d](https://github.com/rshade/finfocus-plugin-flexera/commit/abef33d520d4ea442cd5f55f8fe3f93b040e0a4e))
* **release:** keep the component out of the tag and use family archive names ([#16](https://github.com/rshade/finfocus-plugin-flexera/issues/16)) ([aab53b3](https://github.com/rshade/finfocus-plugin-flexera/commit/aab53b321cfc4501b2ed365c54551aeccdca4370))
* request tag dimensions for billing centers ([478eab5](https://github.com/rshade/finfocus-plugin-flexera/commit/478eab57b5cb22bba938356a472e2caf71b8ad7d))

## 0.1.0 (2026-10-06)


### Features

* harden cost RPCs and CI gates ([6e96f0c](https://github.com/rshade/finfocus-plugin-flexera/commit/6e96f0c52104a77fa24291a1457456e30ddc3dbe))
* **server:** query costs via flexera client ([b0492f2](https://github.com/rshade/finfocus-plugin-flexera/commit/b0492f24baf268c384c25575b1a29286d84fbabc))
* **server:** query costs via flexera client ([f3eccd5](https://github.com/rshade/finfocus-plugin-flexera/commit/f3eccd5c612c2b71887b3373315bf2637b9286b7)), closes [#2](https://github.com/rshade/finfocus-plugin-flexera/issues/2)


### Bug Fixes

* **ci:** satisfy the failing checks ([a9349ed](https://github.com/rshade/finfocus-plugin-flexera/commit/a9349edeeebcbbe77a9083da208fd633a29e3636))
* **ci:** set the initial release to 0.1.0 ([fda9d46](https://github.com/rshade/finfocus-plugin-flexera/commit/fda9d46d5641724bf1484c0bae4cb2777559c61b))
