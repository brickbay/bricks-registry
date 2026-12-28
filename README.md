# bricks-registry

<img src="assets/logo.svg" width="72" height="72" alt="Brickbay">

[![CI](https://github.com/brickbay/bricks-registry/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/brickbay/bricks-registry/actions/workflows/ci.yml)
![catalog version](assets/badge-catalog.svg)
![go version](assets/badge-go.svg)

Generated static JSON catalog of every Brickbay brick across ecosystem repos. CI builds it from each repo's `brick.json` files; tools, docs, and agents consume `catalog.json` instead of crawling repos.

The catalog shape and determinism rules are specified in [`bricks-spec/docs/catalog.md`](../bricks-spec/docs/catalog.md) and [`schema/catalog.schema.json`](../bricks-spec/schema/catalog.schema.json). Manifests are validated with the `bricks-spec` Go module, which embeds both schemas.

## Artifact

| File | Purpose |
| --- | --- |
| [`catalog.json`](catalog.json) | The catalog. Deterministic; no timestamps or commit SHAs, so CI can fail on drift. |
| [`registry.config.json`](registry.config.json) | Source repos to scan: `name`, `url`, `ref`. |
| [`internal/registry/registry.go`](internal/registry/registry.go) | Scanner and catalog builder (`BuildCatalog`). |
| [`cmd/generate/main.go`](cmd/generate/main.go) | CLI to build or check the catalog. |

## Generate

Requires Go 1.24 or newer. The module depends on `github.com/brickbay/bricks-spec` and uses `replace` to the sibling `../bricks-spec` checkout, so keep the repos side by side. No third-party dependencies.

```text
make generate          # scan sibling repo checkouts next to this repo
make generate-remote   # git clone each configured repo at its ref into a temp dir
make catalog-check     # fail if catalog.json is out of date
make check             # gofmt check, go vet, go test -race
```

Or directly:

```text
go run ./cmd/generate --root <dir> --out <file> --config <file> --remote --check
```

Generation scans each source repo for `brick.json` files (skipping `.git`, `node_modules`, `vendor`, `dist`, `build`, `coverage`), validates every brick directory with the `bricks-spec` rules (schema, directory name, README), and fails listing all errors. Brick ids are `<repo>/<name>`; bricks are sorted by id.

## How CI works

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) checks out this repo plus `bricks-spec`, `bricks-go`, `bricks-ui`, and `bricks-js` at `main` as sibling directories, runs the tests, and fails if `catalog.json` differs from a fresh generation. A weekly schedule catches upstream brick changes that were not yet cataloged.

## Adding a source repo

1. Add `{ "name", "url", "ref" }` to `registry.config.json`.
2. Add its checkout to the CI workflow.
3. Run `make generate` and commit `catalog.json`.

## Consuming the catalog

Read `catalog.json` over HTTPS (for example from `raw.githubusercontent.com`) or from a checkout. Each brick entry carries its manifest fields plus `id`, `repo`, `path`, `manifest`, and `readme`. Brick versions come from each repo's native package metadata or tags; catalog versioning is an open decision, so only `ref` is recorded today.
