# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

CLI tool and Go library for [Semantic Versions](https://semver.org/). Module path: `github.com/ffurrer2/semver/v2`. The Go version comes from `go.mod` (CI uses `go-version-file`).

## Commands

Tasks are defined with [Task](https://taskfile.dev/) (`Taskfile.yml` plus `tasks/*.yml`):

```shell
task build               # static binary → artifacts/bin/ (CGO_ENABLED=0, version injected via ldflags)
task test                # go test -race with coverage → artifacts/coverage-results/, then container-structure-test
                         #   (needs image ghcr.io/ffurrer2/semver:latest, built by `task goreleaser:snapshot`)
task go:test             # Go tests only (no Docker needed)
task lint                # golangci-lint + markdownlint + yamllint (the latter two run via Docker)
task golangcilint:lint   # golangci-lint only (config: .github/linters/.golangci.yml)
task fmt                 # go mod edit -fmt + gofumpt -extra + goimports -local <module>
```

`golangcilint:lint` runs with `--issues-exit-code 0`, so it never fails. Read its output; don't rely on the exit code.

Tests use Ginkgo/Gomega (each package has a `*_suite_test.go`). Run a single package or a focused spec:

```shell
go test -race ./pkg/semver/...
go test -race ./pkg/semver/... -ginkgo.focus="NextMajor"
```

## Architecture

- `pkg/semver/`: the public library (`Parse`, `MustParse`, `IsValid`, `CompareTo`, `Next*`, `Builder`, `BySemVer`). The only internal package it may import is `internal/pkg/number`. Keep it free of Cobra and CLI code.
- `cmd/semver/`: the Cobra CLI, package `main`. Each subcommand has its own file and registers itself with `rootCmd` (or `nextCmd`) in `init()`.
- `internal/pkg/cli`: subcommands accept versions as args, or read them from stdin one per line when no args are given. `cli.Apply` handles one item at a time (filter, validate, format). `cli.Map` collects all input first (sort).
- `internal/pkg/predicate`: generic `And`/`Or`/`Negate` combinators, used by the `filter` subcommand.
- `internal/pkg/app`: version info. `app.version` is set by ldflags and falls back to `debug.ReadBuildInfo()`.
- Releases go through GoReleaser (`build/package/.goreleaser.yaml`, `build/package/Dockerfile`). `test/semver_container_test.yml` checks the built image.

## SemVer behavior that must not regress

- `CompareTo` implements spec §11 precedence: numeric vs. lexical pre-release identifiers, and a larger identifier set wins ties.
- On a pre-release, `NextMajor/NextMinor/NextPatch` strip the pre-release and build metadata **without incrementing** (`1.0.0-alpha` → `1.0.0`). This is intentional.
- On overflow, `Next*` panics with the exported `ErrNext*UintOverflow` errors, and tests assert that.
- `Builder.Build()` returns `(*SemVer, bool)` and does not panic.

## Conventions

- Every source file (Go, YAML, shell, Markdown) starts with an SPDX header: `// SPDX-License-Identifier: MIT`, `# ...`, or `<!-- ... -->`.
- Max line length is 160. golangci-lint uses `default: all`.
- depguard allows only stdlib, `github.com/ffurrer2/semver/v2`, `spf13/cobra`, `samber/lo`, `github.com/onsi`, and `go-task/slim-sprig/v3`. A new dependency must be added to `.github/linters/.golangci.yml`. Its license must also be allowed in `.licensed.yml` (apache-2.0, bsd-3-clause, mit), and `.licenses/` is regenerated with `task licensed:cache` (it also rewrites `golang.org/x` licenses from `other` to `bsd-3-clause`).
- Use `math/rand/v2`, not `math/rand`. Use stdlib `errors` and `context`, not `pkg/errors` or `x/net/context`.
- GitHub Actions are pinned by full SHA with a version comment. Renovate manages updates.
- Commit messages follow Conventional Commits (e.g. `fix(golint): ...`, `chore(deps): ...`).
