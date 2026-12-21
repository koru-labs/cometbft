# koru-labs/cometbft: the pitau fork

The CometBFT build pitau runs. Upstream is [cometbft/cometbft](https://github.com/cometbft/cometbft).

## Branches

| Branch | What it is |
|---|---|
| `main` | A plain mirror of upstream `main`. Never commit to it; it exists to resync from. |
| `pitau` | The default branch: an upstream release branch (now `v0.40.x`) plus pitau's fixes. CI, releases and every pull request target it. |

Feature and fix pull requests to `pitau` are **squash-merged**: the squash commit is the PR title, and release-please reads it, so the title is a conventional commit (`fix(store): ...`, `feat: ...`, `chore: ...`).

## Resyncing with upstream

A resync is a **merge commit**, never a squash: squashing drops the merge base and the next resync conflicts.

```bash
git remote add upstream https://github.com/cometbft/cometbft.git   # once
git fetch upstream --no-tags
git switch -c chore/upstream-v0.40.2 origin/pitau
git merge upstream/v0.40.x            # or the upstream release tag
git rm -r --ignore-unmatch .github/workflows/<upstream files> .goreleaser.yml .github/mergify.yml .github/dependabot.yml
```

- Upstream CI files were removed here: a modify/delete conflict on them resolves with `git rm` (keep our `.github/workflows/`).
- Fetch and push with `--no-tags`: upstream's release tags must not land on `origin`.
- Open the PR with the title `chore: merge upstream v0.40.2` and merge it with a **merge commit**. No version footer is needed: the merged upstream commits bump our version's minor part (see Releases), and the binary picks up the new upstream release by itself.

## OpenTelemetry traces

Not in upstream: CometBFT exports spans of its consensus work over OTLP (`internal/tracing`), so Tempo shows each height next to pitau's own `abci` spans.

**Configuration** is the standard OpenTelemetry environment only; `config.toml` has no setting.

| Variable | Effect |
|---|---|
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`, else `OTEL_EXPORTER_OTLP_ENDPOINT` | Turns export on (`http://127.0.0.1:4318`, `http://127.0.0.1:4317` for gRPC). Unset: nothing is traced, at no cost |
| `OTEL_EXPORTER_OTLP_TRACES_PROTOCOL`, else `OTEL_EXPORTER_OTLP_PROTOCOL` | `http/protobuf` (the default, also `http`) or `grpc`; anything else stops the node at startup |
| `OTEL_SERVICE_NAME` | `service.name`; default `cometbft` |
| `OTEL_RESOURCE_ATTRIBUTES` | Extra resource attributes; `service.instance.id` defaults to the node's moniker, `host.name` is set |
| `OTEL_TRACES_SAMPLER`, `OTEL_TRACES_SAMPLER_ARG` | The SDK's sampler; default every height. `traceidratio` keeps the same heights on every node and in pitau (`PITAU_OTLP_SAMPLE_RATIO`), as the trace id is derived (below) |
| `OTEL_BSP_*` | The batch processor's queue (default 2,048 spans), batch size and delay |

Export never holds consensus up: spans go through a batch processor that drops them when its queue is full, and export errors are logged at most once a minute. On stop the node flushes for up to 5 seconds.

**Spans**, one trace per height:

| Span | Parent | Attributes |
|---|---|---|
| `height` | none (root) | `height`, `chain_id`; at commit `rounds`, `txs`, `proposer` (this node proposed it), `block_hash` |
| `propose`, `prevote`, `precommit`, `commit` | `height` | `height`, `round`. A step span runs from entering the step to entering the next one, so it includes the wait for votes; a new round opens new step spans |
| `abci.PrepareProposal`, `abci.ProcessProposal`, `abci.ExtendVote`, `abci.VerifyVoteExtension`, `abci.FinalizeBlock`, `abci.Commit` | the current step | `method`, `height`; span kind client, error status when the call failed |

Block sync, state sync, WAL replay, the mempool, gossip and RPC are not traced: an ABCI call for any height other than the one being decided gets no span.

**Trace id.** A height's trace id is the first 16 bytes of `SHA-256("pitau-trace/v1" || network || height as 8 bytes big-endian)`. `network` is the 32 raw bytes of the genesis `app_state.evm_genesis_hash`, pitau's genesis binding, which pitau refuses to start without and checks against its own EVM genesis hash. The hex is read with or without `0x`, in either case. pitau derives the same id for its `abci` span of a height (koru-labs/pitau `pitau_exec::height_trace`), so one trace holds every validator's CometBFT and pitau spans of that height. Only trace ids are derived: span ids are random, and the spans of one height share no parent span, so Tempo shows several roots (each node's `height`, and pitau's `abci` spans under a parent never exported) and may warn of a missing root. A genesis without a parsable 32-byte `evm_genesis_hash` gets random trace ids, which do not link to pitau's, and a warning at startup. With `OTEL_TRACES_SAMPLER=traceidratio` the decision is made from the trace id, so every node, and pitau at the same ratio, keeps the same heights. Changing the derivation is a change on both sides: `internal/tracing/tracing_test.go` and pitau's `height_trace.rs` pin the same trace id and sampling vectors.

**Logs.** A line the consensus state or the block executor (`module=consensus`, `module=state`) logs while a step span is open carries `trace_id` and `span_id` (lower-case hex). With `log_format = "json"`, Grafana's Loki data source links it to the trace (`"trace_id"\s*:\s*"([A-Fa-f0-9]+)"`).

## Releases

`.github/workflows/release.yml` runs release-please on every push to `pitau` (`release-please-config.json`, `.release-please-manifest.json`).

- **Tags are `pitau-vX.Y.Z`** (`pitau-v0.1.0`): our own semantic version, independent of upstream's. A `fix:` or `perf:` bumps the patch, a `feat:` the minor; while we are below 1.0.0 a breaking change (`!`, `BREAKING CHANGE:`) also bumps the minor (`bump-minor-pre-major`). Other types release nothing.
- **An upstream sync continues the count.** The merge brings upstream's own `feat:`/`feat!:` commits, so the next release bumps our minor (`pitau-v0.3.2` → `pitau-v0.4.0`); the counter is never reset. From 1.0.0 on, a sync with upstream breaking changes would bump our major: set the version with a `Release-As: X.Y.Z` footer in the merge commit if that is not wanted.
- **The binary names both.** The build sets `version.TMCoreSemVer` to `<upstream release>-pitau.<our version>`, the upstream release being the nearest `v*` tag of the commit (`git describe --match 'v[0-9]*' --exclude '*-pitau*'`), and `version.TMGitCommitHash` to the commit: `cometbft version` prints `0.40.1-pitau.0.1.0+<commit>`. A pull request build reports the last release's version and its own commit.
- **No `release` run, no release.** If a push to `pitau` started no `release` run (the merge of #11 on 2026-12-14 started none), its commits wait for the next push: merge a `fix:` pull request to release them.
- Unreleased commits keep the release PR `chore(pitau): release pitau 0.1.1` open with its `CHANGELOG-pitau.md` entry and the manifest; `release.yml` turns on auto-merge, so it merges once `ci-ok` passed and someone approved it. Merging it tags the release; the tag is built, copied to S3 and attached to the GitHub release.
- **History.** `v1.0.0-pitau.0` (2026-12-10) was cut with release-please's prerelease versioning, which read upstream's breaking commits as ours; its tag and GitHub release were deleted, its S3 objects (`cometbft/v1.0.0-pitau.0/`) kept until no environment pins it. The `pitau-v` scheme starts at `pitau-v0.1.0`: `release-please-config.json` sets `bootstrap-sha` (the last commit before the scheme, so upstream's history is not read), and `initial-version: 0.1.0`, the version of the first release: without an earlier release, release-please ignores the manifest and starts at 1.0.0.

## CI

All jobs run on GitHub-hosted `ubuntu-latest` (the repository is public; a fork's pull request never reaches our runners).

| Workflow | Trigger | Does |
|---|---|---|
| `pr.yml` | pull request to `pitau` | `lint.yml` (`make lint`), `test.yml` (`make test-group-NN`, 20 groups), `checks.yml`, `e2e.yml`, `build.yml`, then `s3-upload.yml` once every test passed (only for branches of this repository, so S3 holds only tested builds); `ci-ok` passes only if all of them did (or were skipped), and is the one check the `pitau` ruleset requires. On release-please's own PR (`release-please--*` branch) every job is skipped and `ci-ok` passes: it changes only versions and the changelog, and `release.yml` builds the tag once it merges |
| `checks.yml` | reusable | generated mocks and metrics up to date (`make mockery metrics`), `make proto-lint`, generated protobuf code up to date (`make proto-gen`), `make test_integrations` |
| `e2e.yml` | reusable | Docker testnets from `test/e2e`: `networks/ci`, `networks/libp2p-ci`, `networks/mldsa65` and `networks_regressions/*` |
| `nightly.yml` | 02:00 UTC daily, or by hand | e2e on generated testnets (5 groups) and the regressions; go-fuzz on mempool, p2p and rpc for 10 minutes each, crashers kept as an artifact for 7 days; a failure shows as a failed run |
| `release.yml` | push to `pitau` | release-please; when a release PR was merged, `build.yml` on the tag, `s3-upload.yml` and `gh-release.yml`; it turns on auto-merge (squash) for the release PR, which then merges once `ci-ok` passed and someone approved it |
| `build.yml` | reusable | matrix over `platforms` (`{arch, goarch, runner}`, now `x86_64`): static `CGO_ENABLED=0 go build -tags cometbft ./cmd/cometbft`, `cometbft.md5`, artifact `cometbft-<arch>` |
| `s3-upload.yml` | reusable | `aws s3 cp` with the OIDC role in the repository variable `AWS_ROLE_ARN` |
| `gh-release.yml` | reusable | `cometbft-linux-<arch>` and its `.md5` on the GitHub release, the MD5s in its notes |

**Artifacts** go to `s3://koru-artifacts-176202287811/cometbft/<key>/<arch>/` (`cometbft`, `cometbft.md5`), one key per build: the release tag (`pitau-v0.1.0`) or a pull request's full head commit SHA. Deployment pins that key.

**Settings.**
- AWS: the repository variable `AWS_ROLE_ARN` names the role `gh-oidc-cometbft-prod` (terraform-aws-infrastructure-gh-runners, `module "github_oidc"`), which is trusted on this repository's pull requests and on `pitau`, and may only push under `cometbft/`. Pull requests from forks get no OIDC token.
- Secrets `RELEASE_APP_ID` and `RELEASE_APP_PRIVATE_KEY` (organization): the `koru-labs-release` App opens the release PR (a PR opened with `GITHUB_TOKEN` runs no workflows) and creates the tag and release; it has contents and pull requests: write.
- Go: `.go-version` (`1.25`, the latest patch release).
