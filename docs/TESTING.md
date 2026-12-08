# Testing the product, from fastest to most realistic

Run these in order; each one catches a different kind of failure.

| # | Command | Needs | Time | Catches |
| --- | --- | --- | --- | --- |
| 1 | `make demo` | Go 1.27 | seconds | the API boots, auth works, the answer shape is right |
| 2 | `make check` | Go 1.27 | seconds | formatting, vet, logic bugs, data races, router drifting from openapi.yaml |
| 3 | `make verify-all` | Docker and Compose | a few minutes | migrations, schema, OSM staging, gazetteer build, the real server, rate limits, revocation, metrics, the probe, production-mode boot, the accuracy report |
| 4 | `TEST_DATABASE_URL=... go test -race ./...` | a migrated database; for the gazetteer and evaluation tests also the test map staged (see below) | seconds | SQL mistakes, permission gaps (connects as a superuser, then `SET ROLE geocode_api`) |
| 5 | `psql "$DB_URL" -f tests/verify.sql` | a migrated database | seconds | broken constraints, grants, partition and retention functions. Rolled back; safe on a database with data |
| 6 | `scripts/contract.sh` against a running server | schemathesis (`pip install schemathesis`) | about a minute | the server disagreeing with the OpenAPI contract on thousands of generated requests |
| 7 | the real data load, then curl | the Nigeria files (see "Real data") | the load takes a while | real-world names, spelling, scale |
| 8 | `geoeval run -set e1-lite` | your 60 door-step addresses | seconds | accuracy, calibration, false confidence: the CV numbers |

## Operator and load checks

```sh
make prod-demo        # local PostGIS + API + Prometheus + Grafana
make backup           # dump the local production database
make drill-restore    # restore into a scratch database and print counts
LOAD_KEY=... make loadtest
```

`prod-demo` uses fixture data so it works without the Nigeria extract. It
proves the stack and the dashboard; `verify-all` proves the gazetteer and the
production configuration. See `docs/OPERATIONS.md` and `docs/LOAD_TEST.md`.

## 3 in detail: the one-command end-to-end test

    make verify-all

It builds a small e2e image, starts a throwaway PostGIS database, runs everything against the small test
map in `testdata/`, and drops the database and its throwaway login at the end. It never touches your real
database, your `geocode_app` login, or the active gazetteer. It ends with a count of passed and failed
checks and exits non-zero on any failure. If the server cannot start it prints the server's log.

You do not need `psql` or `osm2pgsql` on the host. To run the script directly, for debugging, use a
superuser URL:

    PG_ADMIN_URL='postgres://postgres:YOURPASSWORD@localhost:5432/postgres?sslmode=disable' scripts/e2e.sh

The database can be the Docker one as long as port 5432 is published to the host and the URL is a
superuser.

## 2 in detail: the database-backed Go tests

For the key, store, evaluation and gazetteer tests, stage the test map into the database you point at:

    psql "$DB_URL" -c 'CREATE SCHEMA IF NOT EXISTS osm_stage'
    osm2pgsql -d "$DB_URL" -O flex -S scripts/osm2pgsql-gazetteer.lua --slim --drop testdata/mini.osm
    TEST_DATABASE_URL="$DB_URL" go test -race -count=1 ./...

(Use a test database, not the one holding your real gazetteer: the gazetteer test builds a version, activates
it, and restores the previous active version afterwards.)

## Real data (6)

    # put nigeria-latest.osm.pbf in data/osm/ and the two geoBoundaries GeoJSON files in data/boundaries/
    ETL_DATABASE_URL=... scripts/build-gazetteer.sh
    # restart the API, then try addresses you know:
    curl -s localhost:8080/v1/geocode -H "X-API-Key: $KEY" -d '{"address":"opp. first bank, allen avenue, ikeja"}'

Things to look for: an answer on the right road; `precision` honest about what it knows (a long road should
come back as `locality`, not `street`); `warnings` explaining a missing pin (`low_confidence`,
`ambiguous_place`, `landmark_not_matched`).

## Looking at real answers

    API_KEY=gk_... scripts/try.sh "opp. first bank, allen avenue, ikeja"   # one address, explained
    API_KEY=gk_... scripts/sanity.sh                                       # 18 addresses, one line each
    API_KEY=gk_... scripts/sanity.sh my-addresses.txt                      # your own list

## Not covered yet

A load test of the 300 ms p95 target on the full gazetteer: run it after the real data load, because
query time depends on the data size.
