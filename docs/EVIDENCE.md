# Evidence

Dated proof that the repository works. Keep this page short and concrete.
Commands are run from the repository root on the date shown.

## Baseline: 2026-12-08, commit 7624484

Starting point before the closure work.

```text
$ make test
?    github.com/mcchukwu/address-normalization-geocoding-api/cmd/gazetteer  [no test files]
...
ok   github.com/mcchukwu/address-normalization-geocoding-api/internal/api      1.063s
ok   github.com/mcchukwu/address-normalization-geocoding-api/internal/auth     1.020s
ok   github.com/mcchukwu/address-normalization-geocoding-api/internal/evaluate 1.017s
ok   github.com/mcchukwu/address-normalization-geocoding-api/internal/gazetteer 1.014s
ok   github.com/mcchukwu/address-normalization-geocoding-api/internal/store    1.008s
```

```text
$ make check
# gofmt clean, go vet clean, all packages pass
```

```text
$ make demo-smoke
demo: ok
{"input":"opp. first bank, allen avenue, ikeja, lagos",...}
```

## Verify-all: 2026-12-08, commit a64204e plus the closure branch

`make verify-all` built the e2e image, started a throwaway PostGIS database and
ran the full suite.

```text
53 passed, 0 failed
```

The run covered migrations, `tests/verify.sql`, the OSM test map, the
gazetteer build, keys, the real server over HTTP, validation, corrections,
rate limits, request logging, metrics, the probe, production-mode boot, key
revocation and the geoeval report.

## Local production rehearsal: 2026-12-08

`make prod-demo` started PostGIS, the API, Prometheus 3.16.0 and Grafana
13.0.2 on localhost with random local secrets and pinned images. The API
reported:

```json
{"version":"a64204e-dirty","commit":"a64204e","built":"2026-12-08T04:16:23Z","go":"go1.27.0","data_version":"dev"}
```

The dashboard was reachable on `http://127.0.0.1:3000`, and the answer-quality
counters appeared after one request:

```text
geocode_warnings_total{warning="landmark_not_matched",traffic_class="real"} 1
geocode_unmatched_total{kind="landmark",traffic_class="real"} 1
geocode_fallbacks_total{traffic_class="real"} 1
geocode_confidence_count{precision="street",traffic_class="real"} 1
```

The stack uses `SOURCES=fixture`. It proves the stack, not the gazetteer.

Prometheus was scraping the API (`geocode-api` up; the probe target is down
because it is not started locally). This query returned the 40 fallbacks from
the load test:

```text
geocode_fallbacks_total{instance="api:9090",job="geocode-api",traffic_class="real"} 40
```

Grafana's search API returned the provisioned dashboard:

```text
Address geocoding API: overview (dash-db)
```

## Load test: 2026-12-08

Host: 8 CPUs, 15 GiB RAM, Linux 7.3.6. API and database in Docker, fixture
source, commit `a64204e-dirty`.

```text
20 RPS, 10 s: 200 requests, 0 failed, 200x 200, p50 0 s, p95 1 ms, p99 1 ms, max 68 ms
50 RPS, 10 s: 500 requests, 0 failed, 200x 200, p50 0 s, p95 1 ms, p99 1 ms, max 3 ms
```

This is a lower bound. The fixture source is in memory. The full Nigeria
gazetteer run is not recorded, so the 300 ms target is still unverified for
real data.

## Restore drill: 2026-12-08

```text
$ make backup
backup: /tmp/geocode-20261208T041730Z.dump

$ make drill-restore
restored into geocode_restore_2784524:
  features 0
  keys 2
  requests 702
  tenants 2
restore drill: ok
```

`features` is 0 because the local stack uses the fixture source. The drill
restores into a scratch database and drops it afterwards.

## Release

Tag: `v0.1.0`, 2026-12-08. The tag points at the commit that contains this
page, `CHANGELOG.md` and the verified closure work.
