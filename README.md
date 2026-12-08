# Nigerian Address Normalization & Geocoding API

[![test](https://github.com/mcchukwu/address-normalization-geocoding-api/actions/workflows/test.yml/badge.svg)](https://github.com/mcchukwu/address-normalization-geocoding-api/actions/workflows/test.yml)
[![license: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Turns messy Nigerian address text into structured parts and a coordinate that
always says how sure it is. An answer carries a precision class (building,
street, locality, LGA, state), a radius and a confidence. When the evidence is
not good enough it returns no pin and names the supplied parts it could not
match, instead of guessing.

Go, PostgreSQL/PostGIS, REST/OpenAPI.

**This is an engineering reference implementation, not a measured product.**
Accuracy has not been measured, because there is no ground-truth set. See
[Status](#status) and [docs/KNOWN_LIMITS.md](docs/KNOWN_LIMITS.md).

## Try it in one minute

Requires Go 1.27. No database and no downloads.

```sh
make demo
```

In another terminal:

```sh
API_KEY=devkey scripts/try.sh "opp. first bank, allen avenue, ikeja, lagos"
```

The fixture source returns an answer with the same shape a real gazetteer
build returns. The coordinates are approximate demo data, not an accuracy
claim. A generated transcript is in [docs/EXAMPLES.md](docs/EXAMPLES.md).

## Verify it

```sh
make doctor       # check Go, Docker and ports
make check        # gofmt, vet and race tests
make verify-all   # Docker: PostGIS, migrations, schema checks and end to end
```

`make verify-all` creates a throwaway database, loads `testdata/mini.osm`,
builds a gazetteer, starts the real server and runs the end-to-end checks. It
does not touch your development database or the real gazetteer.

The e2e image installs `psql`, `osm2pgsql` and Go, so you do not need those on
the host. The first run builds the image and takes a few minutes.

## The full stack

For the database-backed path:

```sh
make setup        # copy .env.example to .env if missing
make dev          # PostGIS + migrations + API in Docker
```

Then create a key and call it:

```sh
docker compose exec api /keys create -tenant-name "Me" -name dev -scopes geocode,normalize
API_KEY=gk_... scripts/try.sh "opp. first bank, allen avenue, ikeja"
```

To use real data, download the OSM extract and the geoBoundaries files (see
[Data](#data)), then:

```sh
scripts/build-gazetteer.sh
```

The API follows the active gazetteer build within 30 seconds; no restart is
needed. Until one exists, geocoding answers `503 not_ready`.

For the local production stack (PostGIS, API, Prometheus, Grafana):

```sh
make prod-demo
make backup
make drill-restore
```

The full runbook is in [docs/OPERATIONS.md](docs/OPERATIONS.md).

## API at a glance

Base path `/v1`. JSON in and out. Errors are RFC 9457
`application/problem+json`.

| Method and path | Purpose | Scope |
| --- | --- | --- |
| `POST /v1/normalize` | parse an address, no geocoding | `normalize` |
| `POST /v1/geocode` | one address, with hints and `max_candidates` | `geocode` |
| `POST /v1/geocode:batch` | up to 100 items, with per-item status | `geocode` |
| `POST /v1/corrections` | submit the true location for a previous request | `corrections:write` |
| `GET /healthz` | liveness, no auth | none |
| `GET /readyz` | readiness, checks the database as the restricted role | none |
| `GET /v1/meta` | build and active data version, no auth | none |

Every successful geocode returns `result` (or `null`), `normalized`,
`candidates`, `warnings`, `unmatched`, `data_version` and `request_id`.
Unresolved is `200` with `result: null`, never a made-up pin.

The contract is [openapi/openapi.yaml](openapi/openapi.yaml). A Go test fails
if the router drifts from it. `docs/index.html` is generated from it.

## How it works

1. Normalize the text with a Nigerian dictionary: abbreviations, landmark
   relations, roman numerals, state aliases and hints.
2. Ask every source for candidates concurrently, with a timeout and panic
   recovery.
3. Score candidates on name similarity, context agreement, ambiguity and road
   length.
4. Pick the finest precision whose confidence clears its bar, without dropping
   a supplied part. If nothing qualifies, return no pin and say what was
   missing.

The PostGIS gazetteer is built from OpenStreetMap plus geoBoundaries
boundaries. Builds are immutable and versioned, so a bad build can be followed
by a good one with no downtime migration.

## Data

| File | Where to get it | Put it in |
| --- | --- | --- |
| `nigeria-latest.osm.pbf` | https://download.geofabrik.de/africa/nigeria-latest.osm.pbf | `data/osm/` |
| geoBoundaries NGA ADM1 and ADM2, GeoJSON | https://www.geoboundaries.org/ | `data/boundaries/` |

The code is MIT. The data is not; see
[docs/DATA_LICENCES.md](docs/DATA_LICENCES.md).

## Configuration

| Variable | Meaning |
| --- | --- |
| `GEOCODE_ENV` | `dev` or `prod`; prod refuses unsafe settings |
| `DATABASE_URL` | the API's restricted login |
| `AUTH_MODE` | `local` keys in the database, `http` external service, `static` dev only |
| `SOURCES` | `gazetteer`; `fixture` is demo data for development only |
| `HASH_KEY` | at least 16 characters; required in prod |
| `DEFAULT_RATE_PER_MIN` | per-tenant default, 60 |
| `MAX_BODY_BYTES` | request body limit, 128 KiB |
| `SOURCE_TIMEOUT_MS` | per-source timeout, 800 ms |
| `ADDR`, `ADMIN_ADDR` | public listener and metrics listener |

## Tests

| Command | What it covers |
| --- | --- |
| `make check` | formatting, vet, race tests |
| `make verify-all` | migrations, schema checks, e2e in Docker |
| `make contract` | generated requests against a running server (needs schemathesis) |
| `scripts/sanity.sh` | 18 real addresses against a running API |
| `geoeval run -set e1-lite` | accuracy on your own ground-truth addresses |

More in [docs/TESTING.md](docs/TESTING.md).

## Layout

| Path | What |
| --- | --- |
| `openapi/openapi.yaml` | the contract |
| `migrations/` | schema, numbered up and down files |
| `internal/resolver` | normalizer, pipeline, source interface |
| `internal/gazetteer` | builder, PostGIS source, active-version watcher |
| `internal/api` | HTTP layer, auth gate, handlers, problem documents |
| `internal/store` | tenants, request log, corrections |
| `internal/evaluate` | accuracy measurement |
| `cmd/` | `geocoded`, `gazetteer`, `keys`, `geoeval`, `probe` |
| `scripts/` | demo, verify, build, migrate, e2e, contract |
| `deploy/` | the local production stack and runbooks |

## Status

Built and tested: the contract, schema, gazetteer build, scoring, keys,
evaluation tool, probe, monitoring rules and the e2e suite.

Last verified: 2026-12-08. `make check`, `make demo-smoke` and `make verify-all`
pass; the Dockerized suite reports 53 of 53 checks. The local production stack
starts, serves, shows the answer-quality dashboard, and passes a backup and
restore drill. The fixture source handled 50 RPS with p95 1 ms on 8 CPUs; the
full gazetteer is not measured. See [docs/EVIDENCE.md](docs/EVIDENCE.md).

Not done, and deliberately out of scope for this closure:

- measured accuracy (no tier-A ground-truth set)
- a load test on the full Nigeria gazetteer (the 300 ms claim is unverified for
  real data)
- a public deployment
- alert delivery (rules exist; no destination is configured)
- consuming corrections
- token matching, long-road policy and a POI precision class
- a data-licence legal review

See [docs/KNOWN_LIMITS.md](docs/KNOWN_LIMITS.md) for the full list.

## Licence, contributing, security

- Code: [MIT](LICENSE).
- Data: OSM ODbL and geoBoundaries CC BY 4.0; see
  [docs/DATA_LICENCES.md](docs/DATA_LICENCES.md).
- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md).
- Security: [SECURITY.md](SECURITY.md).
