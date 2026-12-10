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
- Open the PR with the title `chore: merge upstream v0.40.2` and merge it with a **merge commit**. When the upstream base version changes, the merge commit message ends with a `Release-As:` footer that restarts the fork counter:

  ```
  chore: merge upstream v0.40.2

  Release-As: 0.40.2-pitau.1
  ```

## Releases

`.github/workflows/release.yml` runs release-please on every push to `pitau` (`release-please-config.json`, `.release-please-manifest.json`).

- **Versions** are `<upstream version>-pitau.<N>`, tagged `v0.40.1-pitau.1`: Go accepts these tags (a `go.mod` `replace` can name one), and the upstream base is visible. A `fix:`, `perf:` or `feat:` bumps `N`; other types release nothing. A resync sets the version with `Release-As:`.
- Unreleased commits keep the release PR `chore(pitau): release 0.40.1-pitau.N` open with its `CHANGELOG-pitau.md` entry and the manifest. Merging it tags the release; the tag is built, copied to S3 and attached to the GitHub release.
- **The version is set by us, never by upstream's commits.** Merged upstream history carries upstream's own `feat!:`/`BREAKING CHANGE` commits; release-please would turn them into a major bump. `v1.0.0-pitau.0` (2026-12-10) was cut that way, by mistake: the first release had no earlier release to start from and read all of upstream's history. `0.40.1-pitau.1` restored the scheme with a `Release-As:` footer. Every resync must set `Release-As:`, and a release PR whose version is not `<upstream version>-pitau.<N>` is closed, not merged.
- The version is in the binary: the build sets `version.TMCoreSemVer` to the manifest version and `version.TMGitCommitHash` to the commit with `-ldflags -X`, so `cometbft version` prints `0.40.1-pitau.1+<commit>`. A pull request build reports the last release's version and its own commit.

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

**Artifacts** go to `s3://koru-artifacts-176202287811/cometbft/<key>/<arch>/` (`cometbft`, `cometbft.md5`), one key per build: the release tag (`v0.40.1-pitau.1`) or a pull request's full head commit SHA. Deployment pins that key.

**Settings.**
- AWS: the repository variable `AWS_ROLE_ARN` names the role `gh-oidc-cometbft-prod` (terraform-aws-infrastructure-gh-runners, `module "github_oidc"`), which is trusted on this repository's pull requests and on `pitau`, and may only push under `cometbft/`. Pull requests from forks get no OIDC token.
- Secrets `RELEASE_APP_ID` and `RELEASE_APP_PRIVATE_KEY` (organization): the `koru-labs-release` App opens the release PR (a PR opened with `GITHUB_TOKEN` runs no workflows) and creates the tag and release; it has contents and pull requests: write.
- Go: `.go-version` (`1.25`, the latest patch release).
