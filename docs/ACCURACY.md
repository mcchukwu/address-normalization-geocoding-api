# Accuracy

**Status: unmeasured.** As of 2026-12-08 there is no tier-A ground-truth set,
so this project makes no accuracy claim. Do not quote a resolution rate, a
median error or a confidence number from the demo.

## What exists

The measurement machinery works:

- `cmd/geoeval` imports a CSV of truth and runs the API's own resolution path.
- `eval.sets`, `eval.cases`, `eval.runs` and `eval.results` store the data and
  every run.
- The report gives resolution rate, precision mix, median error, the share
  within 50/100/500 m and 1 km, calibration and false-confidence rate.
- The e2e suite imports `testdata/eval-sample.csv` and resolves 4 of 6
  synthetic cases. That proves the tool runs; it is not an accuracy result.

## Tiers

| Tier | What it is | Truth coordinates | What it tells you |
| --- | --- | --- | --- |
| A | addresses visited or collected on the ground | yes, at the door | accuracy, calibration, false confidence |
| B | addresses copied from public pages | no | resolution rate, precision mix, failing text styles |
| C | an independent dataset such as GRID3 | yes, not validated | comparison at scale, never published as truth |

## How to measure it

Start from `testdata/e1-lite-template.csv` and delete the example row. The
columns are `raw_text, lat, lng, expected_precision, truth_method, city,
state, style, collected_at, notes, source_url`.

Collect the address the way a customer writes it. Stand at the entrance, take
a GPS fix, and never drag a pin onto a map. Copying a map pin makes the test
circular.

```sh
DATABASE_URL=... go run ./cmd/geoeval import \
  -set e1-lite -tier A -source "door-step GPS" -file my-addresses.csv
DATABASE_URL=... go run ./cmd/geoeval run -set e1-lite
DATABASE_URL=... go run ./cmd/geoeval report -run 1
```

Publish the result with its N, date, thresholds and data version. Sixty
addresses gives roughly plus or minus 11 points.

## Rules

- Do not tune weights or thresholds before a tier-A run exists.
- Do not compare runs made with different data versions without saying so.
- Do not present tier C data as ground truth.
- Do not quote the fixture demo as an accuracy measurement.
