# Changelog

## [0.21.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.20.0...v0.21.0) (2027-01-01)


### Features

* Add API log listing and lookup by request ID (v0.1.1881) ([4d8b9c7](https://github.com/knocklabs/knock-mgmt-go/commit/4d8b9c7a8f5c76715ac9f9e3564b09ddb5fb2ce2))
* add channel upsert, validate, and delete plus message type archive controls (v0.1.1882) ([11bf6b9](https://github.com/knocklabs/knock-mgmt-go/commit/11bf6b93a5403cf3a6e8708b16d7e930adf9d005))
* Commit responses now include promoted_at, the time a promote copied a commit (v0.1.1875) ([edae831](https://github.com/knocklabs/knock-mgmt-go/commit/edae831f4c72e3ac9f2636b1c89018843c41819a))

## [0.20.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.19.0...v0.20.0) (2026-12-29)


### Features

* Add analytics retrieval for messages, broadcasts, channels, guides, and workflows (v0.1.1872) ([5610155](https://github.com/knocklabs/knock-mgmt-go/commit/5610155a30a1b165729cbdc58285ab850df68072))
* add API key and signing key management, plus more warehouse connection types (v0.1.1869) ([a89e63a](https://github.com/knocklabs/knock-mgmt-go/commit/a89e63a5c7dfadeb8e8deb66d548f8b061ff16f4))
* Archive, unarchive, set default, and discard changes for email layouts (v0.1.1860) ([241f84c](https://github.com/knocklabs/knock-mgmt-go/commit/241f84cdbd2cf206c243d6602de39020d7d80628))
* List warehouse sync runs can now return the system_issue status (v0.1.1863) ([11b1f98](https://github.com/knocklabs/knock-mgmt-go/commit/11b1f98ba5e7f3cb193180c14f91f2d970f30162))
* update mapi spec to v0.1.1861 ([0057ac2](https://github.com/knocklabs/knock-mgmt-go/commit/0057ac26be5fb823f35b17484e21723a5420f4e8))
* update mapi spec to v0.1.1865 ([ba5875e](https://github.com/knocklabs/knock-mgmt-go/commit/ba5875e8dc7d7954e5ee11a3f3e6dc5bcf493085))

## [0.19.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.18.0...v0.19.0) (2026-12-21)


### Features

* add audience update steps and reusable step links to workflows and broadcasts (v0.1.1854) ([29fb667](https://github.com/knocklabs/knock-mgmt-go/commit/29fb667b58f7d484c223ab7b466429e24bae7023))
* Add translation archive, discard, and unarchive methods plus guide and workflow options (v0.1.1859) ([108923e](https://github.com/knocklabs/knock-mgmt-go/commit/108923e590e9c165818cf47dab343d0ef96b5769))
* Broadcast workflows can now include data, object, tenant, user, and wait-for-event steps (v0.1.1850) ([b870cd1](https://github.com/knocklabs/knock-mgmt-go/commit/b870cd185b0c2fb80cfa6c362ee42efb7c01ff6d))
* check translation integration access and list sync runs with did_not_finish status (v0.1.1852) ([67c3f1d](https://github.com/knocklabs/knock-mgmt-go/commit/67c3f1d9ad3c094389d6fa862ad86ec065acb916))


### Bug Fixes

* audit log listing can filter entries by integration request source (v0.1.1853) ([759cb8b](https://github.com/knocklabs/knock-mgmt-go/commit/759cb8b529e8ab16e4ad174540bb71165a92add3))

## [0.18.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.17.0...v0.18.0) (2026-12-09)


### Features

* Add integration_source_key to workflow event triggers for upserts and validation (v0.1.1845) ([705233f](https://github.com/knocklabs/knock-mgmt-go/commit/705233f5182a9b40edfe0ff6d0af287746e86f07))
* Run broadcasts and workflows from a specific message-sending step by ref (v0.1.1847) ([7cd9ee7](https://github.com/knocklabs/knock-mgmt-go/commit/7cd9ee7e69186322c4a52c6baa8936c2121038ce))
* update mapi spec to v0.1.1843 ([0417612](https://github.com/knocklabs/knock-mgmt-go/commit/0417612b92d1abba85608c7c50a4a83bb0dabcec))
* Upsert message types can now set the optional preserve_semver flag (v0.1.1848) ([ca63c08](https://github.com/knocklabs/knock-mgmt-go/commit/ca63c084ca2ae5e7f419c6bd741f7ac939282085))

## [0.17.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.16.0...v0.17.0) (2026-12-02)


### Features

* add discard, revert, archive, and proof-of-work account creation (v0.1.1812) ([ca6b921](https://github.com/knocklabs/knock-mgmt-go/commit/ca6b921969c403188e789e03f6a1d799571e5289))
* add listing and retrieving channel providers with their settings (v0.1.1825) ([49b2283](https://github.com/knocklabs/knock-mgmt-go/commit/49b2283a19442f74117960345a6734e14e0b1fb2))
* add warehouse upsert, archive, connection test, and sync retry methods (v0.1.1833) ([71933b9](https://github.com/knocklabs/knock-mgmt-go/commit/71933b967654ea7af33f4e3ea910043a139bfc27))
* Create, update, and delete environments and delete sources via the SDK (v0.1.1813) ([5d6c2d9](https://github.com/knocklabs/knock-mgmt-go/commit/5d6c2d99d6c055c6066836caa8b94060096a624e))
* update mapi spec to v0.1.1822 ([a3250da](https://github.com/knocklabs/knock-mgmt-go/commit/a3250da420023f4f9750cae8a17c8666ba3f294a))


### Bug Fixes

* cap audience segments and conditions at 10 items in upsert and validate (v0.1.1829) ([088be2c](https://github.com/knocklabs/knock-mgmt-go/commit/088be2ca9b26ea44ca673e82b9404a3f81be5316))

## [0.16.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.15.0...v0.16.0) (2026-11-17)


### Features

* Add archive, unarchive, and discard changes for partials (v0.1.1793) ([e9acda0](https://github.com/knocklabs/knock-mgmt-go/commit/e9acda03f00e1880130fcc27b2d9230cc478b791))
* Add headless account creation and warehouse sync management (v0.1.1788) ([de43c4a](https://github.com/knocklabs/knock-mgmt-go/commit/de43c4a65fb5db012b659345d155bdd4cddbee9f))
* Archive, unarchive, and discard changes for workflows and guides, plus exit criteria on workflows (v0.1.1792) ([b853ee4](https://github.com/knocklabs/knock-mgmt-go/commit/b853ee49875d054f6b87d0232f8caa6308932c2c))
* Send feedback to Knock and read headless account usage limits (v0.1.1804) ([6c61b6c](https://github.com/knocklabs/knock-mgmt-go/commit/6c61b6c9345972abf0e4e4426be49e01cf6cbdab))


### Bug Fixes

* remove goal attachment from guides, broadcasts, and workflows (v0.1.1771) ([f4ce36d](https://github.com/knocklabs/knock-mgmt-go/commit/f4ce36dcbe75b25b75a98b3939802993cbbada5e))


### Chores

* rename warehouse sync SDK methods to match other resources ([f952549](https://github.com/knocklabs/knock-mgmt-go/commit/f952549986594fd21130de4de615dd808af47a1b))

## [0.15.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.14.0...v0.15.0) (2026-11-05)


### Features

* Exchange for API key accepts an optional type query parameter (v0.1.1768) ([74046e0](https://github.com/knocklabs/knock-mgmt-go/commit/74046e0ccc9e0d8c6f0509d67e780c071a5eace2))

## [0.14.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.13.0...v0.14.0) (2026-11-04)


### Features

* add get and upsert environment defaults for environments (v0.1.1766) ([20e4cc7](https://github.com/knocklabs/knock-mgmt-go/commit/20e4cc7a3b84d34124b12cb3be4bf29e057ac831))

## [0.13.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.12.0...v0.13.0) (2026-11-03)


### Features

* Attach goals to workflows, guides, and broadcasts, and list or detach them (v0.1.1758) ([d929163](https://github.com/knocklabs/knock-mgmt-go/commit/d92916367ef022e15e6bd77505af5bf0b6c1ed96))
* Run a broadcast or workflow for a single message-sending channel step (v0.1.1732) ([2fba47f](https://github.com/knocklabs/knock-mgmt-go/commit/2fba47ff843d38e564e339caea61c4c19ccd1eb0))
* update mapi spec to v0.1.1727 ([50d92af](https://github.com/knocklabs/knock-mgmt-go/commit/50d92af722c3015b999bd1732d115d8e0c26fbc7))
* update mapi spec to v0.1.1741 ([6ed89ef](https://github.com/knocklabs/knock-mgmt-go/commit/6ed89efffde4e683ed3518d9b3f513b123964980))
* update mapi spec to v0.1.1743 ([b69cf7a](https://github.com/knocklabs/knock-mgmt-go/commit/b69cf7ac8edc8faa8d43d46c7e2e4308ace7cb90))

## [0.12.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.11.0...v0.12.0) (2026-10-21)


### Features

* Add asset creation, upload requests, and archiving (v0.1.1711) ([23f2119](https://github.com/knocklabs/knock-mgmt-go/commit/23f2119d3446c34513d8f95fbcb002479cfe8c88))
* Add webhook management and workflow trigger events to the SDK (v0.1.1716) ([c78f6ac](https://github.com/knocklabs/knock-mgmt-go/commit/c78f6acd71e0c1192131c910d645421750d8e7dc))
* update mapi spec to v0.1.1692 ([1936c3e](https://github.com/knocklabs/knock-mgmt-go/commit/1936c3e55e457794439250a4b7b4e3c4a1504f04))
* update mapi spec to v0.1.1696 ([60a36b7](https://github.com/knocklabs/knock-mgmt-go/commit/60a36b7b5dee7ecb4ac8c9340a4b0b7d1af14824))
* update mapi spec to v0.1.1700 ([72565e4](https://github.com/knocklabs/knock-mgmt-go/commit/72565e482ef6f2b6851c38d11fb100f038e5e19b))
* update mapi spec to v0.1.1702 ([751b420](https://github.com/knocklabs/knock-mgmt-go/commit/751b420983b3c7143ef8944dffdc29467564f546))

## [0.11.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.10.0...v0.11.0) (2026-10-13)


### Features

* update mapi spec to v0.1.1683 ([9560290](https://github.com/knocklabs/knock-mgmt-go/commit/95602904451593ff2a155ddd8bb128b105ade921))
* update mapi spec to v0.1.1684 ([1d6e484](https://github.com/knocklabs/knock-mgmt-go/commit/1d6e4840861ade99ec59abec16f104b685a68d61))

## [0.10.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.9.0...v0.10.0) (2026-10-12)


### Features

* update mapi spec to v0.1.1680 ([62b5400](https://github.com/knocklabs/knock-mgmt-go/commit/62b5400c20c65876e3321bbe54c24b73115666ab))

## [0.9.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.8.0...v0.9.0) (2026-10-08)


### Features

* update mapi spec to v0.1.1677 ([022defe](https://github.com/knocklabs/knock-mgmt-go/commit/022defef5536570f8e54f885f49a2be420365f48))

## [0.8.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.7.0...v0.8.0) (2026-10-06)


### Features

* update mapi spec to v0.1.1663 ([4bb0a98](https://github.com/knocklabs/knock-mgmt-go/commit/4bb0a98c9628829f4badb81892aecd72427ccc09))
* update mapi spec to v0.1.1664 ([b8c1186](https://github.com/knocklabs/knock-mgmt-go/commit/b8c1186ec28ad285efc18d35f0dafb656df19ebb))
* update mapi spec to v0.1.1671 ([fa31b7c](https://github.com/knocklabs/knock-mgmt-go/commit/fa31b7cecb05a9c47f5d4163392d8dd160bf1206))

## [0.7.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.6.0...v0.7.0) (2026-09-30)


### Features

* update mapi spec to v0.1.1662 ([20fef88](https://github.com/knocklabs/knock-mgmt-go/commit/20fef8827004106b404f4f2b32d842983e08d922))

## [0.6.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.5.0...v0.6.0) (2026-09-22)


### Features

* update mapi spec to v0.1.1626 ([9070c75](https://github.com/knocklabs/knock-mgmt-go/commit/9070c75972e69d236fa59319b0e698515a2c6ccc))
* update mapi spec to v0.1.1628 ([40703d1](https://github.com/knocklabs/knock-mgmt-go/commit/40703d109952b0dfa0ca10cb489ea5f54dc3a38f))
* update mapi spec to v0.1.1634 ([6bb20e9](https://github.com/knocklabs/knock-mgmt-go/commit/6bb20e9d34e3c024f439913f752f189f8cf004dc))
* update mapi spec to v0.1.1636 ([880d4c2](https://github.com/knocklabs/knock-mgmt-go/commit/880d4c231b627a22f0271386a337f15ca99170b8))
* update mapi spec to v0.1.1641 ([d344e3f](https://github.com/knocklabs/knock-mgmt-go/commit/d344e3fa228045690e1ac40fb5841ddb56b74f68))
* update mapi spec to v0.1.1645 ([0a83dc6](https://github.com/knocklabs/knock-mgmt-go/commit/0a83dc6b9c365bf3cd125a8b319df7a9ff48fbb4))

## [0.5.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.4.0...v0.5.0) (2026-09-08)


### Features

* update mapi spec to v0.1.1624 ([414ce41](https://github.com/knocklabs/knock-mgmt-go/commit/414ce41c6788d3f2fb24e35f85cf3aaddb3f3b0d))

## [0.4.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.3.0...v0.4.0) (2026-09-03)


### Features

* **stlc:** refresh MAPI stainless config with stlc autoconfig ([8beaa20](https://github.com/knocklabs/knock-mgmt-go/commit/8beaa203f2e3fc65c9126a788fc8c51b0fdf5f84))
* update mapi spec to v0.1.1545 ([9ab2356](https://github.com/knocklabs/knock-mgmt-go/commit/9ab2356f7b81442202e9bd740083f1ce0e5ad157))
* update mapi spec to v0.1.1546 ([95fbe10](https://github.com/knocklabs/knock-mgmt-go/commit/95fbe1011a73f412cb1d10f98c732b3f82bfcb6a))
* update mapi spec to v0.1.1548 ([8421bb7](https://github.com/knocklabs/knock-mgmt-go/commit/8421bb76798ae8c0752b86b7235282d526d2a3a6))
* update mapi spec to v0.1.1551 ([34eb12d](https://github.com/knocklabs/knock-mgmt-go/commit/34eb12d1eeb8390924e6f228d37242bd4a4ce858))
* update mapi spec to v0.1.1581 ([dee1f00](https://github.com/knocklabs/knock-mgmt-go/commit/dee1f00a1774d42eb434ca312ad4d357cc0b8de2))
* update mapi spec to v0.1.1586 ([6fff4dc](https://github.com/knocklabs/knock-mgmt-go/commit/6fff4dc78ab2bc9f3b5f83d2876ecb0f560122fb))
* update mapi spec to v0.1.1588 ([2663d69](https://github.com/knocklabs/knock-mgmt-go/commit/2663d69cb43cda239aed6497bddca5cd3fb73566))
* update mapi spec to v0.1.1593 ([0530ac1](https://github.com/knocklabs/knock-mgmt-go/commit/0530ac188a7d61743713700894b3e5f73a4546dc))
* update mapi spec to v0.1.1595 ([49fbbc5](https://github.com/knocklabs/knock-mgmt-go/commit/49fbbc584f9159dd7686c368e0b9f35c0d846a74))
* update mapi spec to v0.1.1596 ([72c0e96](https://github.com/knocklabs/knock-mgmt-go/commit/72c0e96f059a999791993b5ef6e492a13feae87f))
* update mapi spec to v0.1.1607 ([c86a32e](https://github.com/knocklabs/knock-mgmt-go/commit/c86a32e639f452d02208cc0f8cffb726a82c0da2))
* update mapi spec to v0.1.1616 ([6a6cd21](https://github.com/knocklabs/knock-mgmt-go/commit/6a6cd21b4f68ab4f0d4c2d4a09b8a0bc2e6ea91e))
* update mapi spec to v0.1.1617 ([095b845](https://github.com/knocklabs/knock-mgmt-go/commit/095b845e762aa9f04e53a68ec6d980ab140d2669))


### Chores

* add CODEOWNERS with @knocklabs/product as default owner ([3c4cf77](https://github.com/knocklabs/knock-mgmt-go/commit/3c4cf77569fd5753cc83ee54f6e465855edc0f7b))
* forward SDK_WRITE_TOKEN to the back-sync workflow ([62d15cb](https://github.com/knocklabs/knock-mgmt-go/commit/62d15cb9e4f927da54004d445dd04ec9c5385732))
* reconcile orphaned sealed commit after release back-sync ([82b5318](https://github.com/knocklabs/knock-mgmt-go/commit/82b5318d80b770425c6f6773ae9536990a1ab790))

## [0.3.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.2.0...v0.3.0) (2026-07-16)


### Features

* set publish release settings ([105f135](https://github.com/knocklabs/knock-mgmt-go/commit/105f1351589568708c17168469a752fe01c55ad2))
* update mapi spec to v0.1.1514 ([846b950](https://github.com/knocklabs/knock-mgmt-go/commit/846b95012f86b92a96be140c5b048ed5b069737a))
* update mapi spec to v0.1.1524 ([b96d0f5](https://github.com/knocklabs/knock-mgmt-go/commit/b96d0f570d3996d9f940fa89092f5cb08e94c9bc))


### Chores

* set the same query_settings from api ([bbeb36f](https://github.com/knocklabs/knock-mgmt-go/commit/bbeb36facd15a5528651e0e8ca3b669385a895e5))
* stainless migration test changes ([7819b7f](https://github.com/knocklabs/knock-mgmt-go/commit/7819b7f95c2ef71efd58298d8defc83ee7781c30))
* trivial test changes ([b0467ec](https://github.com/knocklabs/knock-mgmt-go/commit/b0467ec931cccacfca77618ea7a05898b426e8c6))

## 0.2.0 (2026-07-09)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.1.0...v0.2.0)

### Features

* **api:** api update ([2e60a45](https://github.com/knocklabs/knock-mgmt-go/commit/2e60a453811fd7b38e50ec03f7663c6e689c52b1))

## 0.1.0 (2026-07-01)

Full Changelog: [v0.0.1-alpha.0...v0.1.0](https://github.com/knocklabs/knock-mgmt-go/compare/v0.0.1-alpha.0...v0.1.0)

### ⚠ BREAKING CHANGES

* **client:** rename resp package
* **client:** improve core function names
* **client:** improve union variant names
* **client:** improve param subunions & deduplicate types

### Features

* **api:** add missing in-app feed step ([b4bf821](https://github.com/knocklabs/knock-mgmt-go/commit/b4bf82134e83f8fb0323fa35ee28b23f63753431))
* **api:** add new guide methods ([e02db9e](https://github.com/knocklabs/knock-mgmt-go/commit/e02db9e7a54047a8c0d38d8b40c638e42debfde4))
* **api:** add support for broadcasts ([83948aa](https://github.com/knocklabs/knock-mgmt-go/commit/83948aa3040ad24cd1a823a4ee7897d479c24cae))
* **api:** add variable get ([c77d596](https://github.com/knocklabs/knock-mgmt-go/commit/c77d59673e3dbce520ecc4273418eaaa5d07ad89))
* **api:** added audience methods and models ([300792f](https://github.com/knocklabs/knock-mgmt-go/commit/300792f922fce007a995bb43abd1703664dfff36))
* **api:** added channel config ([b178aa8](https://github.com/knocklabs/knock-mgmt-go/commit/b178aa8ffd6f4e77c2b74c1ffe42bd4f9bf18e74))
* **api:** api update ([e6c7ea0](https://github.com/knocklabs/knock-mgmt-go/commit/e6c7ea09650ff9b414b5a8b297c43be2f2e7ba52))
* **api:** api update ([8d077a1](https://github.com/knocklabs/knock-mgmt-go/commit/8d077a124161bc9d2f3e17d5e75a54c0b65d11bc))
* **api:** api update ([ae76ba1](https://github.com/knocklabs/knock-mgmt-go/commit/ae76ba1605d7d1e71f5dea4b57513b1ad6c37345))
* **api:** api update ([db29a04](https://github.com/knocklabs/knock-mgmt-go/commit/db29a0463a0fd3845d11d62db8ae0d65ebcfcd2a))
* **api:** api update ([4f84f90](https://github.com/knocklabs/knock-mgmt-go/commit/4f84f90f0279ee0ff7b94d6003ff89774e95e633))
* **api:** api update ([235e1c4](https://github.com/knocklabs/knock-mgmt-go/commit/235e1c495d013275cb01549982db4f6272d6bda5))
* **api:** api update ([3392235](https://github.com/knocklabs/knock-mgmt-go/commit/3392235817849d2b3242f3655ceae502f9da0056))
* **api:** api update ([c0eb3fe](https://github.com/knocklabs/knock-mgmt-go/commit/c0eb3fec5bf98782ec0f036e7f5c11b165512f1a))
* **api:** api update ([dbbd78c](https://github.com/knocklabs/knock-mgmt-go/commit/dbbd78cdd6df963c79e4ef8f014ec47bc0a92584))
* **api:** api update ([45e31b3](https://github.com/knocklabs/knock-mgmt-go/commit/45e31b33757bd1f5e7eaa689673f5e0bd2badcea))
* **api:** api update ([544aec5](https://github.com/knocklabs/knock-mgmt-go/commit/544aec5aa634a0c3fa57ee5d95e1e4db7405c050))
* **api:** api update ([106c44d](https://github.com/knocklabs/knock-mgmt-go/commit/106c44dc89e73ee09f29bba505e78110200a9961))
* **api:** api update ([66d89a8](https://github.com/knocklabs/knock-mgmt-go/commit/66d89a804d3dd17708373a6a0ff6b68120a22be3))
* **api:** api update ([8784a26](https://github.com/knocklabs/knock-mgmt-go/commit/8784a2693a117c20c9d35ea517869ca1761a6c13))
* **api:** api update ([50f8cc9](https://github.com/knocklabs/knock-mgmt-go/commit/50f8cc9b8224be7ab4f61fcbe27bdaaeff47a5c3))
* **api:** api update ([8be4ef7](https://github.com/knocklabs/knock-mgmt-go/commit/8be4ef72889396414aeacaf20f73253810d9a893))
* **api:** api update ([76a179c](https://github.com/knocklabs/knock-mgmt-go/commit/76a179c808594672c10361f2456b80767d078bec))
* **api:** api update ([9b7ff9d](https://github.com/knocklabs/knock-mgmt-go/commit/9b7ff9df569ec82872fdc3c2f42324c69f5e5047))
* **api:** api update ([dc2dd8e](https://github.com/knocklabs/knock-mgmt-go/commit/dc2dd8e64d22c5bd0473a0f2c32a717613bb0113))
* **api:** api update ([75fb2f1](https://github.com/knocklabs/knock-mgmt-go/commit/75fb2f111814989d365ec1969fd30594d4aac74c))
* **api:** api update ([7d6a636](https://github.com/knocklabs/knock-mgmt-go/commit/7d6a636add18a6b60a844ee0964894067fdf65a8))
* **api:** api update ([b315024](https://github.com/knocklabs/knock-mgmt-go/commit/b315024c3695b5cd80374acce193b34b90b8ab8e))
* **api:** api update ([16804f9](https://github.com/knocklabs/knock-mgmt-go/commit/16804f98b54b9b55aa2c88cf84877b0cd8b0ce07))
* **api:** api update ([81df832](https://github.com/knocklabs/knock-mgmt-go/commit/81df8324138bc14b9c9e6a1c32e25695faca0a6f))
* **api:** api update ([4fc228e](https://github.com/knocklabs/knock-mgmt-go/commit/4fc228ed8f0c9275e1b00be61e23bf68a180447f))
* **api:** api update ([a563a9c](https://github.com/knocklabs/knock-mgmt-go/commit/a563a9ce4fb3f22502331f89ae1e674188f8f401))
* **api:** api update ([e0057f3](https://github.com/knocklabs/knock-mgmt-go/commit/e0057f33130137abcc12719e7945212be5f9df1b))
* **api:** api update ([c255cae](https://github.com/knocklabs/knock-mgmt-go/commit/c255cae97494d930be083df14a8e63bd2508fcdf))
* **api:** api update ([f8a347c](https://github.com/knocklabs/knock-mgmt-go/commit/f8a347cd9c41ee0d7c6ce0b117d20287ba34b6d1))
* **api:** api update ([d53ecde](https://github.com/knocklabs/knock-mgmt-go/commit/d53ecde92087f60a1c49332365c87ad75f794974))
* **api:** api update ([fe8770a](https://github.com/knocklabs/knock-mgmt-go/commit/fe8770aca5178383ebbaa70012065792de4ea2e4))
* **api:** api update ([bb73e39](https://github.com/knocklabs/knock-mgmt-go/commit/bb73e3953c8192c96e9d5f5ad529e725b46357cc))
* **api:** api update ([3c920d5](https://github.com/knocklabs/knock-mgmt-go/commit/3c920d5b4c343320f93bd47ee92e9c59b66698ff))
* **api:** api update ([ecc14bd](https://github.com/knocklabs/knock-mgmt-go/commit/ecc14bdf79f0dda8f07a0ddbe9cfebc2e8bfd7ab))
* **api:** api update ([443f792](https://github.com/knocklabs/knock-mgmt-go/commit/443f7921f654d661dc059ffa3c4b0f39ab9d598f))
* **api:** api update ([2f36d42](https://github.com/knocklabs/knock-mgmt-go/commit/2f36d42e9916b5efaf61df4cb7bbd3f31d6184e2))
* **api:** api update ([853c9af](https://github.com/knocklabs/knock-mgmt-go/commit/853c9af43d6055fd36d8046062effe53d72d25c3))
* **api:** api update ([119aa99](https://github.com/knocklabs/knock-mgmt-go/commit/119aa990c37ac240b52a60b0d01a3811e8d074c6))
* **api:** api update ([7e045c0](https://github.com/knocklabs/knock-mgmt-go/commit/7e045c0a5ca8c8eeb857d7b3d45b1c8b5f894b2b))
* **api:** api update ([7b089f6](https://github.com/knocklabs/knock-mgmt-go/commit/7b089f6bbdab26fe24198d757129a181d83420aa))
* **api:** api update ([db74c7a](https://github.com/knocklabs/knock-mgmt-go/commit/db74c7ae988821c834262aaee105cd7140397aff))
* **api:** api update ([f11d105](https://github.com/knocklabs/knock-mgmt-go/commit/f11d1050e4dd4173179aa262b93bd15abe541d80))
* **api:** api update ([b4259ba](https://github.com/knocklabs/knock-mgmt-go/commit/b4259baccf2caa503ce93ec5983646717b65e383))
* **api:** api update ([567ef8c](https://github.com/knocklabs/knock-mgmt-go/commit/567ef8c14576c47fa918b42dc06d285ea3d42d4e))
* **api:** api update ([99a576f](https://github.com/knocklabs/knock-mgmt-go/commit/99a576f48b4068b52a1d7e81640d756cc011f855))
* **api:** api update ([f26c57f](https://github.com/knocklabs/knock-mgmt-go/commit/f26c57f97318f9d5e093cae9cc7a798a300bee55))
* **api:** api update ([3d3f8b2](https://github.com/knocklabs/knock-mgmt-go/commit/3d3f8b273589b354fcbc7be4b5aebbe30d226d8c))
* **api:** api update ([19621c8](https://github.com/knocklabs/knock-mgmt-go/commit/19621c8033a67db5883d47c9a86d8f199aa2edf5))
* **api:** api update ([29eab28](https://github.com/knocklabs/knock-mgmt-go/commit/29eab28881353a234efe37c69b2772640464b39c))
* **api:** api update ([bb44e5f](https://github.com/knocklabs/knock-mgmt-go/commit/bb44e5f763c8edeece7910ae6d29a350295ccbca))
* **api:** api update ([6a3bd4b](https://github.com/knocklabs/knock-mgmt-go/commit/6a3bd4b985e25c733a3473645e72609fbbe3a4f9))
* **api:** api update ([c72ae37](https://github.com/knocklabs/knock-mgmt-go/commit/c72ae3712175d9cecd83c1f32da16085611dbd40))
* **api:** api update ([c72693b](https://github.com/knocklabs/knock-mgmt-go/commit/c72693b88902e1db6f3275929570635d2f1f87e8))
* **api:** api update ([ca86df2](https://github.com/knocklabs/knock-mgmt-go/commit/ca86df225be2388aeb3eb8bc8a6a58885e1367a4))
* **api:** api update ([5156d19](https://github.com/knocklabs/knock-mgmt-go/commit/5156d19cb2022b8de6ac215718bd746e02ea59e9))
* **api:** api update ([c190be6](https://github.com/knocklabs/knock-mgmt-go/commit/c190be6d1bbead17795d9014bc8b1375bcac70a6))
* **api:** api update ([0c3cd2f](https://github.com/knocklabs/knock-mgmt-go/commit/0c3cd2fc27db50ba89e13b02436664b083cae03c))
* **api:** api update ([e7cb0e3](https://github.com/knocklabs/knock-mgmt-go/commit/e7cb0e3bf379493e262a72c3ed35f9f7874d4502))
* **api:** api update ([f5dd1e2](https://github.com/knocklabs/knock-mgmt-go/commit/f5dd1e233370e5413d903847ed708d15c1b6dd96))
* **api:** api update ([c721087](https://github.com/knocklabs/knock-mgmt-go/commit/c721087a6bee453b493d8b28cc8149f807eb13b6))
* **api:** api update ([0771de5](https://github.com/knocklabs/knock-mgmt-go/commit/0771de52db4b581f5af04fc27b90b1247f76c3de))
* **api:** manual updates ([ca5ba0d](https://github.com/knocklabs/knock-mgmt-go/commit/ca5ba0d7ffa4fe8f3714a0262bcbaa05bd8ad4a4))
* **api:** manual updates ([855a0b7](https://github.com/knocklabs/knock-mgmt-go/commit/855a0b7437a633acd43bcd8f5ab15fe17238a35d))
* **api:** manual updates ([defa811](https://github.com/knocklabs/knock-mgmt-go/commit/defa8117532cf834ce2c857aa5f1d3dd8ba9e48d))
* **api:** manual updates ([c617154](https://github.com/knocklabs/knock-mgmt-go/commit/c61715404ab10805168705ef5e06732935665941))
* **api:** manual updates ([f1cde05](https://github.com/knocklabs/knock-mgmt-go/commit/f1cde057736ccbb20c1a4524716c2bc3a7f370b9))
* **api:** manual updates ([15a6b00](https://github.com/knocklabs/knock-mgmt-go/commit/15a6b0034c5f28150e59913072b9b40c74bdcd7e))
* **api:** manual updates ([c07ab8f](https://github.com/knocklabs/knock-mgmt-go/commit/c07ab8f4c36d87d1db0d7999ed693433011ed58b))
* **api:** support branch operations ([804a910](https://github.com/knocklabs/knock-mgmt-go/commit/804a9108ef35a0f298d2b5c55040c402ae6690e3))
* **client:** add a convenient param.SetJSON helper ([e60eb22](https://github.com/knocklabs/knock-mgmt-go/commit/e60eb228ffd3498658911f4d23269c5d07244bb9))
* **client:** add support for endpoint-specific base URLs in python ([636e299](https://github.com/knocklabs/knock-mgmt-go/commit/636e299263e847f80c9a8082854c1af217d20383))
* **client:** add support for reading base URL from environment variable ([5295bd5](https://github.com/knocklabs/knock-mgmt-go/commit/5295bd5ffcbff249c1ac8efc895fb8190c322a3d))
* **client:** allow overriding unions ([4aac1d3](https://github.com/knocklabs/knock-mgmt-go/commit/4aac1d398f21220948547f84d477192c59b2f458))
* **client:** experimental support for unmarshalling into param structs ([5f9bb02](https://github.com/knocklabs/knock-mgmt-go/commit/5f9bb02e8efc3e33fda1c29e6b1b12409043041c))
* **client:** improve param subunions & deduplicate types ([c92f31c](https://github.com/knocklabs/knock-mgmt-go/commit/c92f31c8c533b5a62fd33515ea2f0951e9365bd1))
* **client:** optimize json encoder for internal types ([fade826](https://github.com/knocklabs/knock-mgmt-go/commit/fade826853fcc8504006a8bf430bb96d244a1465))
* **client:** rename resp package ([8b7284b](https://github.com/knocklabs/knock-mgmt-go/commit/8b7284b4912c4e0a90ad526e954e8a848ce625bb))
* **client:** support more time formats ([2c59d0e](https://github.com/knocklabs/knock-mgmt-go/commit/2c59d0e2ad7e6b82d34f94c40834cc80d43558b9))
* **encoder:** support bracket encoding form-data object members ([b3bb4d9](https://github.com/knocklabs/knock-mgmt-go/commit/b3bb4d931ac9fec71526a4d4a65ad80d395b1a0c))
* **go:** add default http client with timeout ([1df4540](https://github.com/knocklabs/knock-mgmt-go/commit/1df454073c8cb8431781de488e92b3316b95b2a2))
* **internal:** support comma format in multipart form encoding ([7cdac45](https://github.com/knocklabs/knock-mgmt-go/commit/7cdac451e6623d9151335e798173fa528166d5aa))
* **mapi:** adds data sources ([8055aec](https://github.com/knocklabs/knock-mgmt-go/commit/8055aec62ebdcc2f3f4e97dce0ef591e61bbe7bb))
* support setting headers via env ([73672d9](https://github.com/knocklabs/knock-mgmt-go/commit/73672d9681bf98373690f0cdd1d812c58cbbff7d))


### Bug Fixes

* allow canceling a request while it is waiting to retry ([f368d78](https://github.com/knocklabs/knock-mgmt-go/commit/f368d7885304f78bd97d14f4d1529ee451bc998e))
* **client:** cast to raw message when converting to params ([b6bf625](https://github.com/knocklabs/knock-mgmt-go/commit/b6bf625eb59471236f5fe33434bb02f63d891604))
* **client:** clean up reader resources ([88f2eff](https://github.com/knocklabs/knock-mgmt-go/commit/88f2eff54cb7ea07d74995f8e859cc427a5a0c2b))
* **client:** correctly set stream key for multipart ([96f320a](https://github.com/knocklabs/knock-mgmt-go/commit/96f320aaaccb2b8d47d1b5ffc9172774b3a9e136))
* **client:** correctly specify Accept header with */* instead of empty ([e1a9dff](https://github.com/knocklabs/knock-mgmt-go/commit/e1a9dffe70d9c9d0a7f3e183d1eeaf6bcfbc8eb6))
* **client:** correctly update body in WithJSONSet ([54fea9a](https://github.com/knocklabs/knock-mgmt-go/commit/54fea9adf548b09edd880b05a498d411f72a2476))
* **client:** don't panic on marshal with extra null field ([08c2460](https://github.com/knocklabs/knock-mgmt-go/commit/08c246006b2a9b41cb8317530cf1117fbbb738c6))
* **client:** improve core function names ([6315b5e](https://github.com/knocklabs/knock-mgmt-go/commit/6315b5e81d614321f849f67d1c59e5b4bd303c07))
* **client:** improve docs ([943ee07](https://github.com/knocklabs/knock-mgmt-go/commit/943ee07ff5181408992883a84de3c93fde805457))
* **client:** improve union variant names ([22b1924](https://github.com/knocklabs/knock-mgmt-go/commit/22b192401990ec74434558b87d14911571959405))
* **client:** resolve issue with optional multipart files ([75d3f98](https://github.com/knocklabs/knock-mgmt-go/commit/75d3f98027f0364c16fc887ee6b127e1beee44bd))
* **client:** time format encoding fix ([2698588](https://github.com/knocklabs/knock-mgmt-go/commit/2698588f97f123aa74ceb743cb25d503f22dd49b))
* **client:** unmarshal responses properly ([cb1b1aa](https://github.com/knocklabs/knock-mgmt-go/commit/cb1b1aa696c29c36918e2c28999995a27b8191db))
* **docs:** add missing pointer prefix to api.md return types ([e591149](https://github.com/knocklabs/knock-mgmt-go/commit/e59114944e864352e9227b21ebd159ba5891a7c5))
* **encoder:** correctly serialize NullStruct ([75ab468](https://github.com/knocklabs/knock-mgmt-go/commit/75ab46883d12e7bb3ab93d800e572661bf8ae659))
* fix error ([012bf9e](https://github.com/knocklabs/knock-mgmt-go/commit/012bf9ed2d5d8e2da936958ce287c8155f110a4f))
* fix request delays for retrying to be more respectful of high requested delays ([6623b1a](https://github.com/knocklabs/knock-mgmt-go/commit/6623b1a83169fa21d0909aaac113a9249946a015))
* **go:** avoid panic when http.DefaultTransport is wrapped ([e2361fb](https://github.com/knocklabs/knock-mgmt-go/commit/e2361fb60410114a9ddbd5198e01c4e19498d151))
* handle empty bodies in WithJSONSet ([6587994](https://github.com/knocklabs/knock-mgmt-go/commit/6587994903cca60ccbfc203a8edca747960f9b20))
* **internal:** skip tests that depend on mock server ([8a4fa29](https://github.com/knocklabs/knock-mgmt-go/commit/8a4fa296188179a47ec2c1ef2003df284e698025))
* **mcp:** correct code tool API endpoint ([11816cd](https://github.com/knocklabs/knock-mgmt-go/commit/11816cd8f2d76acabbe8df5f8effc74375271e37))
* **pagination:** handle errors when applying options ([51a89e7](https://github.com/knocklabs/knock-mgmt-go/commit/51a89e7d7ffa63d873c30325578ac77ed7d68028))
* prevent duplicate ? in query params ([d2be8c3](https://github.com/knocklabs/knock-mgmt-go/commit/d2be8c3fa7f2347cf4b350de3ee49207217c4d5f))
* rename param to avoid collision ([394cad3](https://github.com/knocklabs/knock-mgmt-go/commit/394cad35a8c598868eb6678a1b37802f50c36926))
* skip usage tests that don't work with Prism ([547bea1](https://github.com/knocklabs/knock-mgmt-go/commit/547bea1061195e7c6fa0ebc3a637d1d37b173b4d))


### Chores

* add float64 to valid types for RegisterFieldValidator ([4b983eb](https://github.com/knocklabs/knock-mgmt-go/commit/4b983ebf3c524c4550b3b3c55a18752a96d72b4d))
* avoid embedding reflect.Type for dead code elimination ([06a9828](https://github.com/knocklabs/knock-mgmt-go/commit/06a9828253abca0118129cd2554e1469a657241a))
* bump gjson version ([88cb1b3](https://github.com/knocklabs/knock-mgmt-go/commit/88cb1b33ceb400f4218030d6efdc7f8954f7c1d9))
* **ci:** add build step ([a2f8cda](https://github.com/knocklabs/knock-mgmt-go/commit/a2f8cda9b0ef5096c057d6cf1821335c7874938a))
* **ci:** add timeout thresholds for CI jobs ([fa4cd58](https://github.com/knocklabs/knock-mgmt-go/commit/fa4cd58536790f837cfdd95d3eb5483c8767ec94))
* **ci:** only use depot for staging repos ([11bd708](https://github.com/knocklabs/knock-mgmt-go/commit/11bd70835e55f55af50db83cc2dad38701db9602))
* **ci:** skip lint on metadata-only changes ([4490338](https://github.com/knocklabs/knock-mgmt-go/commit/449033892d6025d19eeaab21ba2bcd7db3843e08))
* **ci:** skip uploading artifacts on stainless-internal branches ([9a4292e](https://github.com/knocklabs/knock-mgmt-go/commit/9a4292eb11e2904219c9ce481d5241b230ceac5a))
* **ci:** support opting out of skipping builds on metadata-only commits ([afffd18](https://github.com/knocklabs/knock-mgmt-go/commit/afffd1882de78f49702c8a112fc6b913f27df110))
* **client:** fix multipart serialisation of Default() fields ([c9b8b76](https://github.com/knocklabs/knock-mgmt-go/commit/c9b8b76686a2da45d080c338f4e08dc9125ab0dd))
* configure new SDK language ([eb50d16](https://github.com/knocklabs/knock-mgmt-go/commit/eb50d1602868127ebfe5db1b6211c7c9e930972c))
* configure new SDK language ([fa03cdb](https://github.com/knocklabs/knock-mgmt-go/commit/fa03cdbda35db51fe72c23202a7d78ef90427158))
* configure new SDK language ([6a65a80](https://github.com/knocklabs/knock-mgmt-go/commit/6a65a80e61ecb0c096a8ffcf0b0e982855fe9e2e))
* **docs:** add missing descriptions ([c3858d8](https://github.com/knocklabs/knock-mgmt-go/commit/c3858d818fe2976800052d54748742454f44e8a1))
* **docs:** document pre-request options ([96cc1cf](https://github.com/knocklabs/knock-mgmt-go/commit/96cc1cf6ae6e340ca3a68770fccc365cc6259e7c))
* **docs:** grammar improvements ([05305a3](https://github.com/knocklabs/knock-mgmt-go/commit/05305a3f7827840c7ce0893c8b8658145aa219c0))
* **docs:** update respjson package name ([3de1900](https://github.com/knocklabs/knock-mgmt-go/commit/3de1900feb02361c631d6be73418512daaa8ccd6))
* elide duplicate aliases ([f733579](https://github.com/knocklabs/knock-mgmt-go/commit/f733579d64034cd51f6aa66f012221a7b8802137))
* improve devcontainer setup ([b71d463](https://github.com/knocklabs/knock-mgmt-go/commit/b71d463fab177ddd22c33d614a9dd2bbccfd622a))
* **internal:** codegen related update ([3394237](https://github.com/knocklabs/knock-mgmt-go/commit/339423755b89c2359f7a8f08aa2145e8f260e6ed))
* **internal:** codegen related update ([693096a](https://github.com/knocklabs/knock-mgmt-go/commit/693096ae0a4077bf5e0a07d56962a972a79491a7))
* **internal:** codegen related update ([79c7b51](https://github.com/knocklabs/knock-mgmt-go/commit/79c7b51e4d9feb6da92d2ca61aa2bd2ce6e2bf44))
* **internal:** codegen related update ([dab746c](https://github.com/knocklabs/knock-mgmt-go/commit/dab746cf93dbd75e14231c1660fc34ec166dfd2a))
* **internal:** grammar fix (it's -&gt; its) ([a7e7b97](https://github.com/knocklabs/knock-mgmt-go/commit/a7e7b9791256a7db333a49f6ce4a58abd2077a8e))
* **internal:** minor cleanup ([4336739](https://github.com/knocklabs/knock-mgmt-go/commit/4336739143cf701835e4c38e16b2af48bf8eeeb5))
* **internal:** more robust bootstrap script ([8c66314](https://github.com/knocklabs/knock-mgmt-go/commit/8c663141667c925673063a7284e76871ff3ca1cd))
* **internal:** move custom custom `json` tags to `api` ([7d864be](https://github.com/knocklabs/knock-mgmt-go/commit/7d864bee4fbfe461efe83a5f17b4c144f50f0be8))
* **internal:** remove mock server code ([de0b06f](https://github.com/knocklabs/knock-mgmt-go/commit/de0b06ffcf61627ebe7196faa700df74eac5d455))
* **internal:** support default value struct tag ([d97a00e](https://github.com/knocklabs/knock-mgmt-go/commit/d97a00e34fce4dc0f63edad597dd64ad6791f2e0))
* **internal:** tweak CI branches ([824059a](https://github.com/knocklabs/knock-mgmt-go/commit/824059a9caf9f3fc43e347081f7f849315c23385))
* **internal:** update `actions/checkout` version ([faa00f7](https://github.com/knocklabs/knock-mgmt-go/commit/faa00f73c855c8a8e0abd50fd9415c121a0af735))
* **internal:** update gitignore ([ef5c9f3](https://github.com/knocklabs/knock-mgmt-go/commit/ef5c9f3209e9f136f30d0ab4cc0270a0e77b94dd))
* **internal:** use explicit returns ([0c49c5a](https://github.com/knocklabs/knock-mgmt-go/commit/0c49c5a38b6553262ee2059c07c5c50235599433))
* **internal:** use explicit returns in more places ([c1fdd2c](https://github.com/knocklabs/knock-mgmt-go/commit/c1fdd2c93384e31ac783bbd8668e47ff76d7b73b))
* make go mod tidy continue on error ([5fbddb1](https://github.com/knocklabs/knock-mgmt-go/commit/5fbddb10691f8a4ca1918d1b6a02bea865593908))
* **readme:** improve formatting ([3c9b6ef](https://github.com/knocklabs/knock-mgmt-go/commit/3c9b6ef7ee739fc9e781781f385b1f1143318d50))
* redact api-key headers in debug logs ([2be8103](https://github.com/knocklabs/knock-mgmt-go/commit/2be81037b5cec60283274fc947452bb622e2a898))
* remove unnecessary error check for url parsing ([1fd4fac](https://github.com/knocklabs/knock-mgmt-go/commit/1fd4fac0d43477d103b848cd655357b40817d013))
* **test:** update skip reason message ([1a07573](https://github.com/knocklabs/knock-mgmt-go/commit/1a075739e81ebec6f917ce264722a59c1e7e88c3))
* update docs for api:"required" ([3e8409f](https://github.com/knocklabs/knock-mgmt-go/commit/3e8409f3f57621fec47be9bfbce49c2d61906d5a))
* update mock server docs ([2f6c902](https://github.com/knocklabs/knock-mgmt-go/commit/2f6c902c8e2d269b9f0b420188772dec742e4aed))
* update SDK settings ([a976a8b](https://github.com/knocklabs/knock-mgmt-go/commit/a976a8bc64bbae14bdc444827ef2c6232b5e319a))
* **utils:** add internal resp to param utility ([c90111e](https://github.com/knocklabs/knock-mgmt-go/commit/c90111ebfd0975b46db4befb225b6aac87f2a5be))


### Documentation

* update documentation links to be more uniform ([b1faa18](https://github.com/knocklabs/knock-mgmt-go/commit/b1faa18bf578b3a494bf5454783e33a9f6d501d3))
