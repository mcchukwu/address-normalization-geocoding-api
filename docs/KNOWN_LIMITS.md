# Known limits

This project is finished as an engineering reference implementation. These
limits are deliberate, not hidden bugs.

## Accuracy

- No tier-A ground-truth set exists. Accuracy is unmeasured.
- OpenStreetMap coverage is thin for building-level addresses outside a few
  states. The gazetteer cannot return what it does not contain.
- Scoring weights and thresholds are provisional. They must not be tuned
  without a stored evaluation run.
- The fixture source is demo data. It is not an accuracy claim.

## Resolution

- Token and suffix matching is weak. `wuse 2` can miss `wuse 2 district`.
- Long roads reduce confidence instead of widening a radius or choosing a
  segment. `Allen Avenue` and `Ikorodu Road` can fall back to a locality.
- There is no dedicated POI precision class.
- There is no clarification question when two candidates are close.
- Corrections are stored but never consumed. They do not change later answers.

## Operations

- The service is designed for one server. There is no high availability.
- Rate limits are in memory. A restart resets them, and two instances would
  each allow the full limit.
- The auth cache lets a revoked key work for up to a minute.
- The gazetteer rebuild is manual. There is no scheduler.
- Raw-text retention and request partitions depend on cron jobs; they are not
  automatic.
- Backups are a nightly dump. The documented RPO is 24 hours and the RTO is
  about an hour, not a zero-loss guarantee.
- Alert rules exist, but no delivery target is configured by default.
- The load test covers the fixture path at 50 RPS. The full Nigeria gazetteer
  and the 300 ms claim are not measured.

## Scope

- No Google or NDAPS adapter.
- No autocomplete, SDK or hosted dashboard.
- No multi-region, Kubernetes or Redis.
- No commercial licence review of the OSM or geoBoundaries obligations.

## What would move a limit

Each limit has a clear next step, but none is part of this closure:

- collect a tier-A set, then tune and publish
- add token matching and a long-road policy, with a stored run each time
- consume accepted corrections as a tenant overlay
- run the load test on the full gazetteer and set the latency claim from it
- move rate limits and sessions out of process if a second instance is needed
