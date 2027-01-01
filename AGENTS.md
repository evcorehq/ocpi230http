# AGENTS.md

This file is for people and coding agents who change `ocpi230http`. It
lists the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocpi230http` reads and writes what OCPI 2.3.0 Edition 2 puts around and inside
an HTTP message: the headers, the pagination, the response format, the status
codes, the JSON of each object, Versions and Credentials. The package `message`
joins them into complete HTTP requests and responses. The
[plan](docs/plans/transport-library.md) lists its decisions and its tasks.

What belongs to another piece. Do not add it here:

- The classes of the other modules, and their rules:
  [ocpi230types](https://github.com/evcorehq/ocpi230types).
- The requests and the responses of one module: the library of that module, such
  as [ocpilocations](https://github.com/evcorehq/ocpilocations).
- Clients, servers, TLS, retries and limits on the size of a body: the programs
  that use this library.
- Registration, storage of tokens and the choice of a version: the core of the
  OCPI engine.
- OCPI 2.2.1 and 2.1.1: their own libraries. This module does not import them.

## Terminology

The code uses the words of the OCPI spec. Reading the code should feel like
reading the spec.

| Term | Meaning |
| --- | --- |
| Class | A type with named fields. The spec calls the main ones objects |
| enum | A type with a closed list of values |
| OpenEnum | A type with known values that also allows others |
| Cardinality | How often a field occurs: `1`, `?` (0 or 1), `*` (0 or more), `+` (1 or more) |
| Module | A part of OCPI, such as Locations or CDRs |
| Credentials token | The token in the `Authorization` header. It is not a Token of the Tokens module |
| Response format | The JSON object around every response: `data`, `status_code`, `status_message`, `timestamp` |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).

`make api-diff`, `make release-check`, `make test-coverage` and
`make lint-levels` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the OCPI engine.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | The coverage run, then the fuzzers and the end-to-end tests |
| `make check` | Lint, unit, functional, integration and script tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 16 in Docker |
| `make test-e2e` | End-to-end tests only (`*_e2e_test.go`, `-tags=e2e`), two engines in Docker |
| `make test-race` | Unit, functional and integration tests with the race detector |
| `make test-coverage` | Unit, functional and integration tests under `-race`, each package held to its floor (90%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default `100000x`, inputs) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make generate` | Write `classes_gen.go` again. A test fails if the file is out of date |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level, set by its name and build constraint; a change adds the tests
  its section 3 asks for.
- **Spec first.** Every OCPI rule cites its version, chapter and section. The
  spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi), at the tag of the
  version: `v2.3.0-ed2` for OCPI 2.3.0 Edition 2.
- **When the spec is not clear,** use the spec text, then the spec examples,
  then the changelog. If none of them settles it, do not enforce a rule, and
  record the gap.
- **Unknown JSON fields are accepted.** OCPI 2.3.0 forbids refusing a payload
  because of a field the spec does not name. Return them to the caller.
- **Error text never holds a refused value.** It gives the length. A Token `uid`
  identifies a driver.
- **Tokens are secrets.** No way of printing a value shows a credentials token,
  and no error holds one, not even in a field.
- **Standard library and `ocpi230types` only.** Tests use `testing` only: no
  testify.
- **Report, do not decide.** Functions return errors. The package never panics,
  logs or exits, and never sends a request.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the plan leaves a point open that changes the API, write
  your reading as "Proposal" in the pull request. Do not settle it alone.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
  Mark a breaking change with `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.
