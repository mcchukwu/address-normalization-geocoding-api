# Changelog

## v0.1.0 - 2026-12-08

First production-ready reference release. The engineering is complete; accuracy
is explicitly unmeasured.

### API and data

- `POST /v1/geocode`, `POST /v1/normalize`, `POST /v1/geocode:batch`,
  `POST /v1/corrections`, `GET /healthz`, `GET /readyz`, `GET /v1/meta`.
- Versioned, hot-reloadable PostGIS gazetteer built from OpenStreetMap and
  geoBoundaries.
- No silent broad fallback: `unmatched` names every supplied part the answer
  could not confirm.
- API keys, scopes, per-tenant rate limits, RFC 9457 problems and a request log
  with privacy controls.

### Operations

- Local production stack: PostGIS, API, Prometheus, Grafana, with random local
  secrets and a one-command start.
- Answer-quality metrics: warnings, unmatched kinds, fallback rate, confidence
  histogram, source latency and database pool pressure.
- Alert rules for availability, latency, 5xx, source failures, fallback,
  low confidence and pool wait.
- Backup and restore drill scripts.
- Production images embed version, commit and build time.

### Verification

- `make demo` runs the API with fixture data and no database.
- `make check` runs formatting, vet and race tests.
- `make verify-all` runs migrations, schema checks and the end-to-end suite in
  Docker: 53 of 53 checks pass.
- `make docs-check` checks the OpenAPI contract and regenerates the examples
  and HTML reference.
- CI runs all of the above plus `govulncheck` and image builds.

### Known limits

- Accuracy is unmeasured. There is no tier-A ground-truth set.
- Single instance; in-memory rate limits and auth cache.
- Corrections are stored but not consumed.
- The full Nigeria gazetteer load test is not recorded; the 300 ms claim is
  unverified.
- No alert delivery is configured by default.

See `docs/KNOWN_LIMITS.md`, `docs/ACCURACY.md` and `docs/EVIDENCE.md`.
