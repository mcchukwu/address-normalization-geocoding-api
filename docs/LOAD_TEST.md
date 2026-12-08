# Load test

The goal is to know what the API does under a stated load, not to produce a
marketing number. Measure first; change code only when the profile says where
the time goes.

## Run it

Against the local production stack:

```sh
export LOAD_KEY=<the key printed by make prod-demo>
LOAD_RPS=20 LOAD_DURATION=30s make loadtest
```

Against any other running instance:

```sh
LOAD_URL=https://api.example.com LOAD_KEY=gk_... make loadtest
```

The generator sends the 18 addresses from `scripts/sanity.sh` round-robin. It
reports the achieved rate, ok/failed counts, every status code, and p50, p95,
p99 and max latency.

## Record the context

A number without context is not evidence. Record:

- commit and `data_version`
- CPU and RAM of the API host
- whether the source is `fixture` or `gazetteer`, and whether the data is the
  real Nigeria extract
- RPS, worker count and duration

## Results

| Date | Commit | Data | RPS | p50 | p95 | p99 | Errors | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-08 | `a64204e-dirty` | fixture | 20 | 0 s | 1 ms | 1 ms | 0 | local stack, 8 CPU / 15 GiB |
| 2026-12-08 | `a64204e-dirty` | fixture | 50 | 0 s | 1 ms | 1 ms | 0 | local stack, 8 CPU / 15 GiB |

The fixture run proves the harness. The number that matters is the run against
the real Nigeria gazetteer. Until that exists, the 300 ms claim is unverified
and must not be quoted.

## What to look at when it is slow

1. Source latency: `geocode:source_latency_p95:rate5m`.
2. DB pool wait: `geocode_db_pool_wait_total` and
   `geocode_db_pool_wait_seconds_total`.
3. One geocode currently runs several sequential SQL queries. Measure before
   combining them.
4. Batch concurrency is 8 workers. Measure before changing it.
