<!-- SPDX-License-Identifier: MIT -->

# SemVer

[![CI](https://github.com/ffurrer2/semver/workflows/CI/badge.svg)](https://github.com/ffurrer2/semver/actions?query=workflow%3ACI)
[![MIT License](https://img.shields.io/github/license/ffurrer2/semver)](https://github.com/ffurrer2/semver/blob/main/LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/ffurrer2/semver)](https://img.shields.io/github/go-mod/go-version/ffurrer2/semver)
[![Go Report Card](https://goreportcard.com/badge/github.com/ffurrer2/semver)](https://goreportcard.com/report/github.com/ffurrer2/semver)
[![GitHub Release](https://img.shields.io/github/v/release/ffurrer2/semver?sort=semver)](https://github.com/ffurrer2/semver/releases/latest)

SemVer is a command-line utility for working with [Semantic Versions](https://semver.org/).

## Install

### Homebrew

```shell
brew install ffurrer2/tap/semver
```

### Scoop

```shell
scoop bucket add ffurrer2 https://github.com/ffurrer2/scoop-bucket
scoop install semver
```

### Verify signatures

First, verify the checksum file’s signature with [Cosign](https://docs.sigstore.dev/quickstart/quickstart-cosign/):

```shell
$ VERSION=2.14.0
$ cosign verify-blob \
  --certificate-identity "https://github.com/ffurrer2/semver/.github/workflows/release.yml@refs/tags/v${VERSION}" \
  --certificate-oidc-issuer "https://token.actions.githubusercontent.com" \
  --bundle semver_checksums.txt.sigstore.json semver_checksums.txt
Verified OK
```

Only after that succeeds, verify the downloaded artefacts with GNU `sha256sum`:

```shell
$ sha256sum --check --ignore-missing semver_checksums.txt
semver_2.14.0_darwin_arm64.tar.gz: OK
```

### Verify attestation

```shell
$ gh attestation verify semver_2.14.0_darwin_arm64.tar.gz --repo ffurrer2/semver
✓ Verification succeeded!
```

### Build from source

```shell
go install github.com/ffurrer2/semver/v2/cmd/semver@latest
```

## Usage

### help

```console
$ semver help
The semantic version utility

Usage:
  semver [command]

Available Commands:
  compare     Compare semantic versions
  completion  Generate the autocompletion script for the specified shell
  filter      Filter semantic versions
  format      Format and print semantic versions
  help        Help about any command
  next        Increment semantic versions
  sort        Sort semantic versions
  validate    Validate semantic versions
  version     Print version information

Flags:
      --allow-leading-v[=true|false]   accept a single lowercase v before a semantic version
  -h, --help[=true|false]              help for semver

Use "semver [command] --help" for more information about a command.
```

By default, `semver` requires strict semantic versions. Use `--allow-leading-v` to
accept a single lowercase `v` prefix in arguments or on standard input.
`filter` preserves the original input, while `sort` prints versions without the prefix.

```console
$ semver compare --allow-leading-v v1.2.3 1.2.3
0
```

### compare

```console
$ semver compare 1.0.0 1.0.0-alpha.1
1
```

### filter

```console
$ semver filter 1.0.0 1.0 v1.0.0 1.0.0-alpha.1
1.0.0
```

### format

```console
$ semver format 'v{{.Major}}.{{.Minor}}.{{.Patch}}' 1.0.0-alpha+001
v1.0.0
```

### next major/minor/patch

```console
$ semver next major 1.0.0-alpha+001
1.0.0
```

### sort

```console
$ semver sort 1.1.1 1.0.0 1.0.1
1.0.0
1.0.1
1.1.1
```

### validate

```console
$ semver validate 1.0.0-alpha+001
$ echo $?
0
```

### version

```console
$ semver version
semver version: 1.8.0
git commit:     10c573e1ec0a6aa302c6ace2d995793139ebc1e6
git tree state: clean
```

## Licence

This project is licenced under the [MIT Licence](LICENSE).
