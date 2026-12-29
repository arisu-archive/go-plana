# Contributing

## Prerequisites and setup

1. Install [Go](https://go.dev/) and [Task](https://taskfile.dev/). The module
   targets `go 1.25.0` as its minimum Go version and selects the `go1.27.5`
   development toolchain via `go.mod` (`Taskfile.yml` sets `GOTOOLCHAIN=auto`
   and `GOFLAGS=-mod=readonly`).
2. Run `task doctor` to inspect the active Go, Task, and pinned repository tool
   versions.
3. Run `task hooks:install` to install the Lefthook Git hooks.

All other development tools (`golangci-lint`, `lefthook`, `govulncheck`,
`actionlint`, `gitleaks`, `editorconfig-checker`, and `pinact`) are pinned in
`Taskfile.yml` and run via `go run ...@version` (module-cache first, no global
installation required). To use a pre-installed binary for a single run, override
its Task variable, for example:

```sh
task lint GOLANGCI_LINT=golangci-lint
```

`.vscode/settings.json` already configures `golangci-lint-v2` and `gopls`
(`gofumpt` and local import grouping for `github.com/arisu-archive/go-plana`).

## Common tasks

```sh
task doctor              # Print active Go, Task, and pinned tool versions
task build               # Compile every package
task fmt                 # Format Go files (gci + gofumpt + goimports)
task fmt:check           # Fail if any Go file is not formatted
task lint                # Verify .golangci.yml and lint default + integration builds
task vet                 # Run go vet (default + integration)
task vet:cross           # Run go vet for Windows builds
task test:race           # Run unit tests with -race and -shuffle=on
task test:integration    # Run tests with -tags=integration under -race
task test:cover          # Run race-enabled tests with atomic coverage profile
task mod:check           # Verify go.mod and go.sum without modifying them
task editorconfig:check  # Check .editorconfig compliance across the repo
task actions:lint        # Lint .github/workflows with actionlint
task actions:pin:check   # Verify workflow actions are pinned to full commit SHAs
task secrets:check       # Scan repository files for leaked secrets with gitleaks
task ci                  # Run the full local CI verification suite (alias: task check)
task vulncheck           # Run govulncheck against reachable packages (requires network)
```

## Git hooks

`task hooks:install` enables Lefthook across five lifecycle stages:

- `pre-commit` (parallel): conflict/whitespace check, >1 MiB staged file guard,
  `gitleaks` staged secret scan, `.editorconfig` check, staged Go formatting,
  `go vet`, all linters (`task lint`), `go.mod` check, `.golangci.yml` /
  `lefthook.yml` schema validation, and `actionlint` / `pinact` workflow checks.
- `commit-msg`: Conventional Commits format check (for example,
  `feat: add client option` or `fix(ci): pin workflow`). Merge and revert
  commits are accepted.
- `pre-push` (parallel): full local CI gate (`build`, `fmt:check`, `vet`,
  `vet:cross`, `lint`, `mod:check`, `hooks:check`, `editorconfig:check`,
  `actions:lint`, `actions:pin:check`, `secrets:check`, `test:race`).
- `post-merge` / `post-checkout`: runs `go mod download` whenever `go.mod` or
  `go.sum` changes. A new worktree skips it, and Go downloads modules on demand.

`git commit` is refused while `task lint` finds something. The check runs when a
Go file, `go.mod`, `go.sum`, or `.golangci.yml` is staged. It reads the whole
working tree, so unfinished work that you did not stage can also stop a commit.
Put that work aside with `git stash push --keep-index --include-untracked`,
commit, then run `git stash pop`. Merge commits and rebases skip `pre-commit`,
and `pre-push` checks them.

Local personal overrides for Lefthook can be placed in `.lefthook-local.yml`,
which is gitignored.

## Pull request and check workflow

1. For substantial changes, open an issue first to discuss the approach.
2. Keep Go source code compatible with the minimum module version (`go 1.25.0`)
   unless a version change is explicitly agreed upon.
3. Keep tool versions pinned in `Taskfile.yml` (not duplicated in hooks or CI)
   and keep `Taskfile.yml` commands cross-platform across Linux, macOS, and
   Windows.
4. Keep GitHub Actions references pinned to full commit SHAs
   (`task actions:pin:check`).
5. Add or update tests (`plana` uses Ginkgo and Gomega;
   `internal/cmd/generate-defaults` uses standard `testing`) and document public
   API changes.
6. Use Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`, etc.); Release
   Please uses commit history to prepare release PRs and changelogs.
7. Run `task ci` (plus `task test:cover` and `task vulncheck` when online)
   before opening a pull request targeting `master`.

GitHub Actions CI runs `task ci` across Linux, macOS, and Windows (`checks`),
runs `task vulncheck` on Linux (`vulncheck`), and runs `task test:cover` in the
`verify` job to upload the atomic coverage report to Codecov once the matrix
passes.

To report a security vulnerability privately instead of opening a public issue
or pull request, see [SECURITY.md](SECURITY.md).
