# Contributing

The fastest path is the fixture demo. It needs Go 1.27 and nothing else.

```sh
make setup
make doctor
make demo          # API on :8080 with fixture data, no database
make check         # gofmt, vet and race tests
```

In another terminal:

```sh
API_KEY=devkey scripts/try.sh "opp. first bank, allen avenue, ikeja"
```

The full gate runs in Docker. It creates a throwaway PostGIS database, loads
the small test map, builds a gazetteer, starts the real server and runs the
end-to-end checks:

```sh
make verify-all
```

## What to change

- OpenAPI is the contract. Update `openapi/openapi.yaml` first, then the
  handler. `make lint` checks it.
- A behaviour change needs a test that fails without it. Tests travel with the
  behaviour they protect.
- Schema changes must pass `tests/verify.sql` (`make verify` against a running
  dev database).
- Do not change scoring weights or thresholds without a stored evaluation run.
  The current baseline is deliberately unmeasured; see `docs/ACCURACY.md`.

## Commits

Use `area: lowercase imperative summary`, one intent per commit. Examples:

```text
api: expose unmatched address parts
docs: generate examples from a real run
deploy: add a local production stack
```

Do not commit `.env`, keys, database dumps or the Nigeria PBF.

## Checks before a pull request

```sh
make check
make verify-all
make lint
```
