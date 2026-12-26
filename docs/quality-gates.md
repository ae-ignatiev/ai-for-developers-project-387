# Quality gates

Install [mise](https://mise.jdx.dev/getting-started.html) version 2026.12.7
or newer, then run:

```sh
mise trust
mise install
mise run setup
mise run check
```

`mise.toml` pins the checker versions for developers and CI. `hk.pkl` defines
the checks once: staged-file checks before commit, `mise run check` before
push, and the same full command in `.github/workflows/quality.yml`.
Hooks are repository-local and run through mise. They check without fixing
or staging changes. CI also runs weekly and on manual dispatch.
Keep mise on your shell's `PATH` when using these commands.

## Scope

- **rumdl:** tracked Markdown, including this project's Russian specification.
  `CHANGELOG.md` is checked separately with `MD012.maximum = 2` for Release
  Please's two blank lines; `MD013` remains enabled at 80 characters with no
  exception.
- **jactionlint:** tracked GitHub Actions workflows; warnings fail the check.
  ShellCheck checks their embedded shell scripts through jactionlint.
  Its built-in generated-file handling skips policy rules for the Hexlet-owned
  workflow, but still checks correctness and security. No custom suppression
  or baseline is applied. Project-owned workflows must use full-SHA action pins.
- **Betterleaks:** tracked working-tree files plus all local Git refs in the
  full check; staged additions before commit. Output redacts detected secrets,
  inline allow comments are ignored, and live credential validation is off.
  CI fetches complete history.
- **agnix:** tracked agent instruction files, with warnings treated as errors
  and inline suppressions ignored.
- **golangci-lint:** Go linters and gofmt, with configuration validation.
  `go mod tidy -diff` checks module tidiness; `go test -race ./...` tests the
  health response, generated contract and static routing. Build the frontend
  before running Go commands directly: `go:embed` requires its output.
- **Oxlint / oxfmt / TypeScript:** React/TypeScript linting (including JSX
  accessibility checks), formatting and strict type checking. Warnings fail.
  Generated frontend types are not hand-formatted.
- **TypeSpec / vacuum:** compiler and format checks, generation-drift checks,
  and the recommended OpenAPI rules with warnings treated as failures.
  `api/main.tsp` generates `api/openapi.json`, which generates
  `web/src/api.generated.ts`. Both outputs are committed; edit the TypeSpec
  source and run `mise run generate`. The drift check generates into a
  temporary directory, compares bytes and rejects untracked outputs.
- **Hadolint / ShellCheck:** Dockerfile and standalone shell-script checks.
  Hadolint and golangci-lint are GPL-3.0 development/CI tools, approved for
  this project; they are not shipped in the application image.
- **govulncheck / OSV-Scanner:** Go reachable-code and explicit npm lockfile
  vulnerability scans. Network/database failures fail the check too.
  govulncheck uses text mode because its machine-readable modes can return
  zero despite findings. Both scans run on every full check and weekly in CI.
- **Docker smoke:** build an image, run it non-root on a random loopback port,
  poll health for up to 15 seconds, assert status/body/content type, retrieve
  HTML and referenced JavaScript, and remove the test container/image.
  Requests have individual timeouts. This does not execute React in a browser
  and is not an end-to-end UI or accessibility test.

Only tracked files are selected. Add new files to Git before running the full
check. Untracked local experiments and dependencies are not adopted or scanned.
Deleting a file does not remove its secrets from Git history.

## Reproducible builds

Go and Node versions are pinned in `mise.toml`; npm comes with pinned Node.
Application dependencies and npm checker versions are pinned in `package.json`
and resolved in `package-lock.json`. `setup`, Docker and CI use `npm ci`
with lifecycle scripts disabled. The bootstrap does not need those scripts.
TypeScript 5.9.3 is intentional: openapi-typescript 7.13.0 requires TypeScript
5.x, so installing TypeScript 7 would violate its peer dependency.

The Docker build reads Go and Node versions from mise's active toolchain.
Builder image digests are also pinned in `mise.toml`. Update each version
and its matching image digest together; a mismatch fails the image pull.
Use `mise run docker-build`: the Dockerfile requires the pinned image
arguments supplied by that task. BuildKit reports `InvalidDefaultArgInFrom`
warnings because these arguments intentionally have no fallback defaults.
The supplied build arguments resolve to versioned, digest-pinned images.
The multistage image contains only a static Go executable in a non-root
scratch runtime. Node, npm and the checkers are build/development tools only.

The complete check runs before push and in CI and requires Docker; no
network-bound or Docker check is silently skipped. Fast staged checks stay
in the commit hook. `mise run setup` installs the repository-local hooks.

## Deferred checks

Renovate onboarding is deferred for this minimal bootstrap; dependencies
are pinned and vulnerability scans are already enforced. Knip, architecture
rules, coverage thresholds, mutation tests, browser/axe tests, bundle budgets
and API breaking-change comparisons await meaningful code or a released API
baseline. Add booking-specific race tests alongside the booking feature;
the current race-enabled tests only cover the health/bootstrap handler.
There is no custom stylesheet requiring Stylelint yet.
No independent config-schema checker is needed for workflows already checked
by jactionlint; mise, hk, TypeScript, TypeSpec and golangci-lint validate their
own configuration when run.

The upstream catalog has no verified recommendation for container-image
scanning or image-layer efficiency. No tool from its **Under review** list
has been installed.

## Commit-message convention

Commit messages reference the ticket they implement, e.g.
`feat: add booking wizard (#14)`. The `commit-msg` hook (`hk.pkl`) runs
`scripts/check-commit-msg.sh` to enforce it on every commit; the message must
contain a `#<number>` reference. First-line parsing and the git-path resolution
handle linked worktrees. To disable the enforced check, remove the
`ticket-reference` step from the `commit-msg` hook — but keep the ticket
reference in commit messages regardless, and update this section to match.

Release-relevant commits on `main` must follow
[Conventional Commits](https://www.conventionalcommits.org/) so Release Please
can determine version bumps and generate release notes. The hook checks the
ticket reference but does not enforce Conventional Commits.

## Exceptions and CI enforcement

Keep exceptions narrow: a specific path and rule, a reason and human approval.
Security exceptions must expire automatically and be checked on the schedule.
Do not lower check severity or discard findings to make a change pass.

The Hexlet workflow remains unchanged. Its mutable action references are an
upstream-owned limitation, not an endorsement for new workflows.

Release Please pull requests (branch prefix `release-please--`) are treated as
not applicable by Browser evidence preparation, so they need no scenario
fields, and their generated PR body is exempt from template field checks in
`REVIEW.md`. The approved decision is recorded in issue #41. Quality gates,
including strict `CHANGELOG.md` linting, still run on those pull requests.

After pushing, verify the **Quality gates** job runs on the pull request.
Configure it as a required status check in GitHub branch protection if merges
must be blocked; a workflow alone cannot prevent an administrator merging.

## Original adoption verification

Verified locally on 2026-12-13. The original two Markdown files had 66 findings:
MD013: 26, MD069: 19, MD025: 9, MD012: 4, MD032: 4, and one each of MD009,
MD026, MD041 and MD064. Formatting, heading hierarchy and nested lists were
corrected without changing the product requirements. No baseline was needed.

The full proposed file set passes `mise run check`. On an isolated scratch
branch, real violations made the aggregate command exit 1 for rumdl,
jactionlint, ShellCheck, agnix and Betterleaks. An actual commit was rejected
for a staged secret hidden by clean working-tree content. A secret added then
removed in scratch commits still failed the history scan and pre-push hook.
Synthetic credentials were never added to this repository.

The bootstrap adds application gates to the same command and workflow.
GitHub CI and branch protection have not been verified remotely for these
changes; they have not been published as a pull request.

## Bootstrap verification

The initial checker runs found one errcheck issue, one JSX semantic-element
warning, two files needing frontend formatting, and eight OpenAPI findings
(missing description, server, tag, model description and four examples).
These were fixed in the new code/TypeSpec source. No baseline, custom rule
suppression or security exception was created.

Each added checker was observed failing on a real violation in an isolated
scratch branch: Go lint, TypeScript types, Oxlint, oxfmt, vacuum and Hadolint.
ShellCheck and the TypeSpec compiler also rejected bad input. A stale generated
file failed the drift check, and a wrong health response failed the Go tests.
OSV-Scanner detected lodash 4.17.20 in a scratch lockfile; govulncheck detected
a reachable GO-2022-1059 call with golang.org/x/text 0.3.7. Vulnerable fixtures
were confined to the scratch checkout and restored after testing.

`mise run setup`, `mise run build` and the dev API/Vite proxy were exercised
locally. Stopping dev released both ports. Both vulnerability scans passed
on the application's actual dependencies.

The complete `mise run check`, including Docker build/run and HTTP probes,
passed on the proposed file set using a temporary Git index, leaving the
user's staging area unchanged. Each new checker also made the full aggregate
fail on its scratch fixture. A live container returning an incorrect health
body failed the Docker smoke test; after restoring fixtures, the scratch
checkout passed the complete aggregate again.
