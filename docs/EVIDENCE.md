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

## Verify-all: pending

`make verify-all` builds a Docker image and runs the full end-to-end suite.
The first attempt on 2026-12-08 failed while pulling image layers because of a
network timeout, not a code failure. Re-run it and record the final pass count
here.

## Load test: pending

## Restore drill: pending

## Local production rehearsal: pending

## Release

Tag: pending
