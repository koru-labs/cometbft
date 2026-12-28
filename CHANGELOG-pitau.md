# Changelog

## [0.2.0](https://github.com/koru-labs/cometbft/compare/pitau-v0.1.1...pitau-v0.2.0) (2026-12-28)


### Features

* derive trace ids only from app_state.evm_genesis_hash ([d27af49](https://github.com/koru-labs/cometbft/commit/d27af49dd7d04e197fbbeacd8a45e47312054625))
* export consensus spans over OpenTelemetry ([eaa2a45](https://github.com/koru-labs/cometbft/commit/eaa2a45b41037e735f6559a51efb28db052682e5))
* export consensus spans over OpenTelemetry ([a6d7a93](https://github.com/koru-labs/cometbft/commit/a6d7a93b08b1c7cee78c090d716d166e17ce75f3))


### Bug Fixes

* **lint:** allow the standard library's go/ packages beside go.opentelemetry.io ([1478f4d](https://github.com/koru-labs/cometbft/commit/1478f4d0a4bdb9a217645301971696340742f203))

## [0.1.1](https://github.com/koru-labs/cometbft/compare/pitau-v0.1.0...pitau-v0.1.1) (2026-12-15)


### Bug Fixes

* **abci:** socket client never loses a request when the app dies ([97815f3](https://github.com/koru-labs/cometbft/commit/97815f3e4190b096a60620b869d1c0f4c9705c35))
* **abci:** socket client never loses a request when the app dies ([ee7d273](https://github.com/koru-labs/cometbft/commit/ee7d273cbe60ea1f062cb1b28900814c431a5ae4))
* **abci:** socket server closes a connection accepted while it stops ([d5fc30b](https://github.com/koru-labs/cometbft/commit/d5fc30b421cf4bd615a6c3e216e59eb3eb38a9dc))
* **abci:** socket server closes a connection accepted while it stops ([5108767](https://github.com/koru-labs/cometbft/commit/51087679ed2d2ce7b9e8921af228aad2a98cb0b3))
* release the ABCI socket client fix ([65f03cd](https://github.com/koru-labs/cometbft/commit/65f03cd6db5eea8cce0e2c7d5bbb156bbb182552))

## 0.1.0 (2026-12-10)


### Features

* release cometbft as pitau-vX.Y.Z ([#7](https://github.com/koru-labs/cometbft/issues/7)) ([e1cdb99](https://github.com/koru-labs/cometbft/commit/e1cdb998a6fb28c854114f01122b47a6b35df3f0))

## [1.0.0-pitau.0](https://github.com/koru-labs/cometbft/compare/v0.40.1-pitau.0...v1.0.0-pitau.0) (2026-12-10)


### ⚠ BREAKING CHANGES

* **state:** median time no longer considers nil precommits ([#5901](https://github.com/koru-labs/cometbft/issues/5901))
* **app_mempool:** remove app mempool & related abci methods from main ([#5693](https://github.com/koru-labs/cometbft/issues/5693))
* **metrics:** `peer_send_queue_size` ([#5648](https://github.com/koru-labs/cometbft/issues/5648))
* merge project Krakatoa into main ([#5615](https://github.com/koru-labs/cometbft/issues/5615))

### Features

* **abci/server:** accept pre-bound listener in socket and gRPC servers ([#5904](https://github.com/koru-labs/cometbft/issues/5904)) ([d27fe6a](https://github.com/koru-labs/cometbft/commit/d27fe6a814434d506480380117a35a9ffe6d2045))
* **abci:** indicate lock-free calls via ctx ([#5791](https://github.com/koru-labs/cometbft/issues/5791)) ([9fcf861](https://github.com/koru-labs/cometbft/commit/9fcf8612cc6ca87f49084c6b76953246ad6a2964))
* Add Consensus Peer Height Metrics ([#5517](https://github.com/koru-labs/cometbft/issues/5517)) ([787f4a1](https://github.com/koru-labs/cometbft/commit/787f4a11a16c5a3b056b86572b257b4b92954bf5))
* Add ml-dsa 65 key type ([#5875](https://github.com/koru-labs/cometbft/issues/5875)) ([606b419](https://github.com/koru-labs/cometbft/commit/606b4197148fcf8396779d0abe2157966b10f3ea))
* Add secp256k1eth key type ([#5907](https://github.com/koru-labs/cometbft/issues/5907)) ([1c55dd4](https://github.com/koru-labs/cometbft/commit/1c55dd4f0f98a9542d9fc11335b73f2c1fed1e2a))
* Add unmarhsal json to secp256k1eth ([#5990](https://github.com/koru-labs/cometbft/issues/5990)) ([0ca6260](https://github.com/koru-labs/cometbft/commit/0ca6260621c8e6cb38d5e3450307d91d3193af70))
* **cli:** print lib-p2p peer id ([#5667](https://github.com/koru-labs/cometbft/issues/5667)) ([c3c2dfd](https://github.com/koru-labs/cometbft/commit/c3c2dfd709b29aef29ccd17e46defc92d882cced))
* Comet kms  ([#5905](https://github.com/koru-labs/cometbft/issues/5905)) ([a81ee50](https://github.com/koru-labs/cometbft/commit/a81ee504c0bba47f9eee2503b210f1a0c132badf))
* **config:** add EventBusBufferCapacity setting ([#5849](https://github.com/koru-labs/cometbft/issues/5849)) ([4df23c5](https://github.com/koru-labs/cometbft/commit/4df23c5933aeeb00655ef9314cbc9748a047b481))
* **consensus:** add combined blocksync→consensus ingestion ([#5633](https://github.com/koru-labs/cometbft/issues/5633)) ([456b00a](https://github.com/koru-labs/cometbft/commit/456b00aca9a44e395095fcbb757caf863e9f8dc0))
* **consensus:** additional validation for vote ext signatures ([#5873](https://github.com/koru-labs/cometbft/issues/5873)) ([109a851](https://github.com/koru-labs/cometbft/commit/109a85105f6f51ee1974325fca844db9457cc361))
* **lib-p2p:** add priority queue for inbound envelopes ([#5494](https://github.com/koru-labs/cometbft/issues/5494)) ([7b2b241](https://github.com/koru-labs/cometbft/commit/7b2b2413fac11afbb184eedbdc59a3ee78e67105))
* libp2p experimental warning ([#5692](https://github.com/koru-labs/cometbft/issues/5692)) ([a83b1f0](https://github.com/koru-labs/cometbft/commit/a83b1f0d07cc279872672119a46e23ea2cb17057))
* **lp2p:** broadcasting: reuse encoded bytes ([#5567](https://github.com/koru-labs/cometbft/issues/5567)) ([baeb6df](https://github.com/koru-labs/cometbft/commit/baeb6df618a8233bac210fedeff30167b2ad871a))
* **lp2p:** implement Peer info methods for /net_info compatibility ([#5619](https://github.com/koru-labs/cometbft/issues/5619)) ([284338b](https://github.com/koru-labs/cometbft/commit/284338bcd3d96ddbfaf01648747c1220add1c09e))
* **lp2p:** implement resource limiter ([#5671](https://github.com/koru-labs/cometbft/issues/5671)) ([567939f](https://github.com/koru-labs/cometbft/commit/567939ff708d2320159541ff554b5afe10a21691))
* **lp2p:** make reactor queue configurable ([#5662](https://github.com/koru-labs/cometbft/issues/5662)) ([7c1b94c](https://github.com/koru-labs/cometbft/commit/7c1b94c14024f0d6a17b34ceb1db6748bd0e5311))
* **lp2p:** move addressbook into config.toml ([#5590](https://github.com/koru-labs/cometbft/issues/5590)) ([6837f04](https://github.com/koru-labs/cometbft/commit/6837f04ce6c122a1c575f5281c8ba171df8dd9d4))
* **lp2p:** stop/reconnect peers that failed  ([#5618](https://github.com/koru-labs/cometbft/issues/5618)) ([a6184c7](https://github.com/koru-labs/cometbft/commit/a6184c7d834de3d90552aded5b3c63d4b1b4be62))
* **lp2p:** support persistent & unconditional peers ([#5582](https://github.com/koru-labs/cometbft/issues/5582)) ([fd6c662](https://github.com/koru-labs/cometbft/commit/fd6c66249c8f31f2f87193dd0657c5005ef0b01a))
* merge project Krakatoa into main ([#5615](https://github.com/koru-labs/cometbft/issues/5615)) ([f833026](https://github.com/koru-labs/cometbft/commit/f833026c47baad204e124f85cdf804b88648eac7))
* **p2p:** add adaptive sync for comet-p2p ([#5705](https://github.com/koru-labs/cometbft/issues/5705)) ([ddfd4f7](https://github.com/koru-labs/cometbft/commit/ddfd4f71bb8530df78a42cdd3aa6871dcf025b43))
* **p2p:** add experimental support for lib-p2p ([#5463](https://github.com/koru-labs/cometbft/issues/5463)) ([50ff261](https://github.com/koru-labs/cometbft/commit/50ff26187fe8106667cebeaaf4cbf5a193db7a9f))
* support libp2p's noise connection protocol for privval/kms ([#5911](https://github.com/koru-labs/cometbft/issues/5911)) ([d7bff39](https://github.com/koru-labs/cometbft/commit/d7bff39f3c5b904b18edba3f187ebd9f65ccb8af))
* Support pkcs11 backend for comet kms ([#5912](https://github.com/koru-labs/cometbft/issues/5912)) ([9ea3447](https://github.com/koru-labs/cometbft/commit/9ea34470f336c0d664b332268f6bfdcaa77e9ac1))
* Update DefaultBlockParams ([#5987](https://github.com/koru-labs/cometbft/issues/5987)) ([c911146](https://github.com/koru-labs/cometbft/commit/c9111462e85fd0fadecc9e272339dbccf42ab7fc))


### Bug Fixes

* **abci:** add InsertTx/ReapTxs to socket transport ([#5958](https://github.com/koru-labs/cometbft/issues/5958)) ([a18dee4](https://github.com/koru-labs/cometbft/commit/a18dee4a89f26638f940b1643786c0253d6dd98d))
* **abci:** fix deadlock when response callback re-enters the client ([#5850](https://github.com/koru-labs/cometbft/issues/5850)) ([2eeb81a](https://github.com/koru-labs/cometbft/commit/2eeb81ae552dc8348f4c892fe33020808ef049da))
* **abci:** prevent panic on unlock in socket server panic recovery ([#5593](https://github.com/koru-labs/cometbft/issues/5593)) ([320e79e](https://github.com/koru-labs/cometbft/commit/320e79ef982a69a5e32ec98a49ef6b6db1ad9c4f))
* **adaptiveSync:** simplify loop, reuse blockExec.ValidateBlock ([#5717](https://github.com/koru-labs/cometbft/issues/5717)) ([8026106](https://github.com/koru-labs/cometbft/commit/80261066beb581b720ebf11393bd51a2063dfd3b))
* **autopool:** modify recovery of `autopool` workers ([#5775](https://github.com/koru-labs/cometbft/issues/5775)) ([5174e31](https://github.com/koru-labs/cometbft/commit/5174e31bea9475f51747087901b594710a46f0df))
* **blocksync:** `ExtendedCommit` verification via verified next blocks last commit ([#5629](https://github.com/koru-labs/cometbft/issues/5629)) ([5a15a21](https://github.com/koru-labs/cometbft/commit/5a15a212bb3b928f394bb9ae24ed88e2ee695970))
* **blocksync:** ensure full verification of `second.LastCommit` during sync ([#5753](https://github.com/koru-labs/cometbft/issues/5753)) ([d0de3f1](https://github.com/koru-labs/cometbft/commit/d0de3f1cedce6f1887db3114fd04918293c8cb8b))
* **blocksync:** fix deadlock in AddBlock caused by holding pool.mtx during sendError ([#5931](https://github.com/koru-labs/cometbft/issues/5931)) ([87d5264](https://github.com/koru-labs/cometbft/commit/87d5264799a9b30618a0dee4be5e680f070d305a))
* **blocksync:** fix redo event loss, stale event cancellation, and optimize retry timer ([#5592](https://github.com/koru-labs/cometbft/issues/5592)) ([e338da3](https://github.com/koru-labs/cometbft/commit/e338da318d9e15d89b026fe53558817477337403))
* **blocksync:** hold pool.mtx and recompute maxPeerHeight in Enable() ([#5888](https://github.com/koru-labs/cometbft/issues/5888)) ([7cb3517](https://github.com/koru-labs/cometbft/commit/7cb35171b176ad9f8079345e89d7d5544fd2c9c5))
* **blocksync:** prevent maxPeerHeight poisoning ([#5803](https://github.com/koru-labs/cometbft/issues/5803)) ([a7e53f0](https://github.com/koru-labs/cometbft/commit/a7e53f045dfec621358196a4df550d1cd02d5167))
* **blocksync:** removeTimedoutPeers deadlock found via Byzantine prevote gossip race ([#5839](https://github.com/koru-labs/cometbft/issues/5839)) ([55ea853](https://github.com/koru-labs/cometbft/commit/55ea8536d004161ad95b91b4ffc41ddfbfc9e0cb))
* **blocksync:** tolerate late BlockResponse from honest peers after switching to consensus ([#5959](https://github.com/koru-labs/cometbft/issues/5959)) ([17bb385](https://github.com/koru-labs/cometbft/commit/17bb3853e4e374aa5bc84341588a346f6e8f9b2e))
* **blocksync:** use full commit verification in blocksync ([#5711](https://github.com/koru-labs/cometbft/issues/5711)) ([6cca90c](https://github.com/koru-labs/cometbft/commit/6cca90c604640ae07d05cb6259001ddfd1d1ce99))
* **blocksync:** validate blocksync response sender and signature count ([#5860](https://github.com/koru-labs/cometbft/issues/5860)) ([4590e7a](https://github.com/koru-labs/cometbft/commit/4590e7ace1a387599213670276bc6593aff338a2))
* **consensus:** correct off-by-one in double_sign_check_height loop ([#5668](https://github.com/koru-labs/cometbft/issues/5668)) ([6e8065b](https://github.com/koru-labs/cometbft/commit/6e8065b722e379f80bcbcbfe660276b448a7464e))
* **consensus:** release cs.mtx before sending to statsMsgQueue ([#5813](https://github.com/koru-labs/cometbft/issues/5813)) ([bd8bb65](https://github.com/koru-labs/cometbft/commit/bd8bb6553bdc9c0b043c5dff4545ad3e94667363))
* correct typos and misleading comments in documentation ([#5588](https://github.com/koru-labs/cometbft/issues/5588)) ([22a60cc](https://github.com/koru-labs/cometbft/commit/22a60cc73ccb58fa390d11b977ff04522c2ffa0e))
* **docs:** replace non-existent DefaultValidatorConfig with DefaultConfig ([#5488](https://github.com/koru-labs/cometbft/issues/5488)) ([15b4b21](https://github.com/koru-labs/cometbft/commit/15b4b21ac8640c8302d6c10e8e0c17f8f99a296b))
* **evidence:** use structured logging for consensus buffer flush error ([#5465](https://github.com/koru-labs/cometbft/issues/5465)) ([9e2bfdf](https://github.com/koru-labs/cometbft/commit/9e2bfdf4122568b98a6a8ede6e45fb174d04a67c))
* Fix race condition in privval shutdown ([#5934](https://github.com/koru-labs/cometbft/issues/5934)) ([eabe04b](https://github.com/koru-labs/cometbft/commit/eabe04b9bfc4867fe491f9fced21fb04553c3fd5))
* **http:** remove stale error check in test ([#5577](https://github.com/koru-labs/cometbft/issues/5577)) ([a1f4820](https://github.com/koru-labs/cometbft/commit/a1f48208f6b89052b07204d78b9a3ea3b9dcfdec))
* **light:** stop witness comparison after divergence checks ([#5820](https://github.com/koru-labs/cometbft/issues/5820)) ([24e5aeb](https://github.com/koru-labs/cometbft/commit/24e5aeb13ea1688e4088944e1b43ac38e155ccac))
* **lint:** Remove deprecated `// +build` directives in favor of `//go:build` ([#5475](https://github.com/koru-labs/cometbft/issues/5475)) ([a58f23e](https://github.com/koru-labs/cometbft/commit/a58f23e9ccddb2ceaa53b769c77b0098b21e059c))
* **lp2p:** enforce stream max size ([#5647](https://github.com/koru-labs/cometbft/issues/5647)) ([0027193](https://github.com/koru-labs/cometbft/commit/00271936093e1af7369a02e32a89e57dbb8882d4))
* **lp2p:** fallback to conn remote addr when resolving inbound peer ([#5879](https://github.com/koru-labs/cometbft/issues/5879)) ([d7e47b7](https://github.com/koru-labs/cometbft/commit/d7e47b757f49adbab6a564521412333f89554a9d))
* **lp2p:** fix autopool deadlock ([#5584](https://github.com/koru-labs/cometbft/issues/5584)) ([ab7b1c4](https://github.com/koru-labs/cometbft/commit/ab7b1c478ae847edce2679feefc35f1559b91daf))
* **lp2p:** metrics labels for pre-marshaled msgs ([#5642](https://github.com/koru-labs/cometbft/issues/5642)) ([fa705b0](https://github.com/koru-labs/cometbft/commit/fa705b039be29eb94c8cdb078b786482fdc66e8e))
* **lp2p:** peer connection race ([#5594](https://github.com/koru-labs/cometbft/issues/5594)) ([87466db](https://github.com/koru-labs/cometbft/commit/87466dbf75d52f8e45259c19c250c970dbe941f4))
* **lp2p:** reactor panic recovery ([#5816](https://github.com/koru-labs/cometbft/issues/5816)) ([6bf6b89](https://github.com/koru-labs/cometbft/commit/6bf6b8980d386325d1ddacd5c2064151c6cdf933))
* **lp2p:** use remote peer ID for receive metrics ([32bce2c](https://github.com/koru-labs/cometbft/commit/32bce2cd61be21aacc88deb8031f923e9dcce66b))
* **lp2p:** use remote peer ID for receive metrics ([#5537](https://github.com/koru-labs/cometbft/issues/5537)) ([6779baf](https://github.com/koru-labs/cometbft/commit/6779bafeadee6f8bc65f495f199333968fdc2534))
* **mempool:** allow CheckTx retries ([#5802](https://github.com/koru-labs/cometbft/issues/5802)) ([b523a65](https://github.com/koru-labs/cometbft/commit/b523a65f734414e62339e42842f751bb5795ff6f))
* **mempool:** fix setRecheckFull/setDone race causing spurious ErrRecheckFull ([#5837](https://github.com/koru-labs/cometbft/issues/5837)) ([3b0311f](https://github.com/koru-labs/cometbft/commit/3b0311fc6a8c6b7024e3b1e226a5f9808ba3ccf1))
* **mempool:** Implement `MsgBytesFilter` in Reactor to prevent heap amplification ([#5946](https://github.com/koru-labs/cometbft/issues/5946)) ([70dbf65](https://github.com/koru-labs/cometbft/commit/70dbf6506b269284a8cadfd3e7fa1a96c2f9806e))
* **mempool:** include proto framing overhead in AppReactor batch size to prevent peer teardown ([#5956](https://github.com/koru-labs/cometbft/issues/5956)) ([6f03c7c](https://github.com/koru-labs/cometbft/commit/6f03c7c59574b28792f72ff03b15493a61cba175))
* **mempool:** return correct number of transactions in ReapMaxTxs ([2a79c77](https://github.com/koru-labs/cometbft/commit/2a79c776235e930ae26a8f11e2d0ed7f50294a81))
* **mempool:** return correct number of transactions in ReapMaxTxs ([#5550](https://github.com/koru-labs/cometbft/issues/5550)) ([a4e24e3](https://github.com/koru-labs/cometbft/commit/a4e24e34b1a930be26791c57d6d080aae92757c8))
* **mempool:** truncate proto field number to int32 in filter's ReadTag ([#5948](https://github.com/koru-labs/cometbft/issues/5948)) ([096ac14](https://github.com/koru-labs/cometbft/commit/096ac149f3f8b0c7d939da058a6a35feccef74f0))
* **metrics:** `peer_send_queue_size` ([#5648](https://github.com/koru-labs/cometbft/issues/5648)) ([57b6f51](https://github.com/koru-labs/cometbft/commit/57b6f513183783d7db343f641cb6e75fffbc5933))
* **node:** close partial listeners on startRPC failure ([#5869](https://github.com/koru-labs/cometbft/issues/5869)) ([754e62b](https://github.com/koru-labs/cometbft/commit/754e62b828979d98808ba09a9d41b67553e84f04))
* **p2p:** replace fixed sleeps with deterministic peer-wait in switch tests ([#5918](https://github.com/koru-labs/cometbft/issues/5918)) ([fd3ad6d](https://github.com/koru-labs/cometbft/commit/fd3ad6dbef3795bffb4d23b792cb806e1bf289e9))
* **privval:** Ephemeral Port Exhaustion ([#5433](https://github.com/koru-labs/cometbft/issues/5433)) ([8f382ed](https://github.com/koru-labs/cometbft/commit/8f382edb9bafecf04dfce78fe80fe53cca7125f8))
* **proto:** lock buf version (backport [#6057](https://github.com/koru-labs/cometbft/issues/6057)) ([#6160](https://github.com/koru-labs/cometbft/issues/6160)) ([6e6b5db](https://github.com/koru-labs/cometbft/commit/6e6b5db33b3bafc1be25d4f6275b8ee257aa5120))
* **rpc/jsonrpc:** reject non-finite, fractional, and out-of-int64-range numeric IDs ([#5861](https://github.com/koru-labs/cometbft/issues/5861)) ([0506107](https://github.com/koru-labs/cometbft/commit/05061079810ae02b28b950e7ab80c09c4a3a6f5c))
* **state:** accept the pre-fix median block time when validating ([#8](https://github.com/koru-labs/cometbft/issues/8)) ([a183200](https://github.com/koru-labs/cometbft/commit/a18320023e734ae521b3e82a9ace351e2e4d1e39))
* **state:** median time no longer considers nil precommits ([#5901](https://github.com/koru-labs/cometbft/issues/5901)) ([b471ffb](https://github.com/koru-labs/cometbft/commit/b471ffbe728968c606e62c1a352480f2d4c7b30c))
* **statesync:** run combined_mode after state sync  ([#5663](https://github.com/koru-labs/cometbft/issues/5663)) ([9387871](https://github.com/koru-labs/cometbft/commit/93878717edb5f1953b8b425241fdbdc1e2ce42e3))
* **store:** bound compaction runs, never compact ranges holding live keys ([7a64e91](https://github.com/koru-labs/cometbft/commit/7a64e91cc8ebdaff0364e30dbf00f1c3e12dc6d2))
* **store:** prune the headers kept for evidence, compact pruned ranges online ([fe17f22](https://github.com/koru-labs/cometbft/commit/fe17f220b1af3e63b4b3709036dd91314d26899d))
* **types/time:** require strict majority crossing in WeightedMedian (GHSA-xhmq-g59g-c4cv) ([63da07e](https://github.com/koru-labs/cometbft/commit/63da07ed4befc66b65ee5c0e9415e1f3ac573642))
* **types:** add signed header validation to light client attack evidence ([#5757](https://github.com/koru-labs/cometbft/issues/5757)) ([336b47c](https://github.com/koru-labs/cometbft/commit/336b47cf5d5ea5d44155efe6888c85dde2cd3938))
* **types:** correct buffer offset in ProposerPriorityHash ([#5613](https://github.com/koru-labs/cometbft/issues/5613)) ([64857fd](https://github.com/koru-labs/cometbft/commit/64857fd7c776fa1132bef038af23c9d3c6453d22))
* **types:** properly handle nil votes ([#5777](https://github.com/koru-labs/cometbft/issues/5777)) ([e784b3e](https://github.com/koru-labs/cometbft/commit/e784b3e074bd8371138f68277b72e6131c3aef3e))
* **types:** remove duplicate height assignment in HeaderFromProto ([380b9e5](https://github.com/koru-labs/cometbft/commit/380b9e56dd33ca11c467fb2d48d75d6311754b9c))
* **types:** remove duplicate height assignment in HeaderFromProto ([#5546](https://github.com/koru-labs/cometbft/issues/5546)) ([b72cf89](https://github.com/koru-labs/cometbft/commit/b72cf89c26113391382228600deab18389fd72ff))
* **types:** use correct variable in evidence MaxBytes error message ([d9a4063](https://github.com/koru-labs/cometbft/commit/d9a40636cfcafc25574f41f506bf2f57f4e0565f))
* **types:** use correct variable in evidence MaxBytes error message ([#5510](https://github.com/koru-labs/cometbft/issues/5510)) ([0a4241a](https://github.com/koru-labs/cometbft/commit/0a4241a39de847998b5ab3caf25ac7deb14fec4e))
* typos in documentation files ([#5524](https://github.com/koru-labs/cometbft/issues/5524)) ([406c7e4](https://github.com/koru-labs/cometbft/commit/406c7e4adbd8f47cc79e17efbbb9621d2b01d58f))
* Update privval max remote signer size ([#5985](https://github.com/koru-labs/cometbft/issues/5985)) ([1c63985](https://github.com/koru-labs/cometbft/commit/1c63985b272163309312dff5fc92f85270df689d))
* use CheckTxUnlocked in AppMempool's CheckTx method ([#5666](https://github.com/koru-labs/cometbft/issues/5666)) ([d939d1e](https://github.com/koru-labs/cometbft/commit/d939d1e7c932481e50764343de5544fe208d4388))
* Wait on channel before broadcast ([#5800](https://github.com/koru-labs/cometbft/issues/5800)) ([9b7c838](https://github.com/koru-labs/cometbft/commit/9b7c838f89c5ef4931d924f8613523361713aae1))


### Performance Improvements

* **autofile:** skip fsync in FlushAndSync when no new data was written ([#5866](https://github.com/koru-labs/cometbft/issues/5866)) ([a1f2d94](https://github.com/koru-labs/cometbft/commit/a1f2d94ae5dc66e62921685e46a9928b788178e8))
* **consensus:** reuse encode/decode buffers in WALEncoder and WALDecoder ([#5865](https://github.com/koru-labs/cometbft/issues/5865)) ([0a3796f](https://github.com/koru-labs/cometbft/commit/0a3796fa16cb660d33efb3b9576f235d64de8fc4))
* **consensus:** skip fsync for unsigned internal messages (block parts) ([#5695](https://github.com/koru-labs/cometbft/issues/5695)) ([62a15e7](https://github.com/koru-labs/cometbft/commit/62a15e75371982c4cfe42298bcbaf24439bb758d))
* **execution:** cache validator set within a block cycle ([#5834](https://github.com/koru-labs/cometbft/issues/5834)) ([4917228](https://github.com/koru-labs/cometbft/commit/491722899415a31193a0060de8cb98a7590a0408))


### Reverts

* remove app mempool & related abci changes ([#5790](https://github.com/koru-labs/cometbft/issues/5790)) ([766ab92](https://github.com/koru-labs/cometbft/commit/766ab925b6191ba445bb99a315c17dbdcc0286b2))


### Miscellaneous Chores

* **app_mempool:** remove app mempool & related abci methods from main ([#5693](https://github.com/koru-labs/cometbft/issues/5693)) ([b781927](https://github.com/koru-labs/cometbft/commit/b78192775ef7dd7528393c849f613235c273036e))
