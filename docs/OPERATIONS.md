# Operations

This is the runbook for the local production stack. It is also the checklist
for a real server; the only differences are the domain, TLS and off-host
backups.

## Start the stack locally

```sh
make prod-demo
```

The first run creates `deploy/.env.prod` with random secrets, starts PostGIS,
runs the migrations, creates the restricted API role, starts the API,
Prometheus and Grafana, and issues a demo key.

| Service | URL |
| --- | --- |
| API | http://127.0.0.1:8080 |
| API metrics | http://127.0.0.1:9090/metrics |
| Prometheus | http://127.0.0.1:9091 |
| Grafana | http://127.0.0.1:3000 |

The local stack uses `SOURCES=fixture` so it works without the Nigeria
extract. It proves the stack, not the gazetteer. The e2e suite proves the
gazetteer and the production configuration.

Stop it without deleting data:

```sh
make prod-down
```

## What to watch

The Grafana dashboard is split into traffic and answer quality.

| Signal | PromQL | Why it matters |
| --- | --- | --- |
| Availability | `probe:availability:30d` | what a caller experiences |
| p95 latency | `geocode:latency_p95_seconds:rate5m{traffic_class="real"}` | the 300 ms target |
| 5xx ratio | `geocode:server_error_ratio:rate5m{traffic_class="real"}` | server health |
| Fallback rate | `geocode:fallback_ratio:rate5m{traffic_class="real"}` | answers with a pin despite an unmatched supplied part |
| Unresolved rate | `geocode:unresolved_ratio:rate5m{traffic_class="real"}` | answers with no pin |
| Low confidence | `geocode:low_confidence_ratio:rate5m{traffic_class="real"}` | the evidence was not good enough |
| Warnings | `sum by (warning) (rate(geocode_warnings_total[5m]))` | which part of the pipeline is failing |
| Unmatched parts | `sum by (kind) (rate(geocode_unmatched_total[5m]))` | what callers supply that the data cannot confirm |
| Confidence | `histogram_quantile(0.5, sum by (le, precision) (rate(geocode_confidence_bucket[5m])))` | drift in the answer claim |
| Source latency | `geocode:source_latency_p95:rate5m` | the database or a source is slow |
| DB pool | `geocode_db_pool_wait_total` | connection pressure |

## Alerts and first actions

| Alert | First action |
| --- | --- |
| `ApiDown` | Check `docker compose ps` and the API log. A config error exits at start. |
| `ProbeFailing` | Call `/healthz` and `/readyz`. If readyz fails, the database is the problem. |
| `ProbeStale` | The probe process or its key is gone. Check the probe log and the key. |
| `LatencyAboveTarget` | Look at source latency and DB pool wait before changing anything. |
| `ServerErrorsHigh` | Read the request log and the API log for the error code. |
| `RequestLogDropping` | The database writer is behind. Check disk and DB latency. |
| `SourceFailing` | The gazetteer query is failing. Check `readyz` and the database. |
| `FallbackHigh` | The data or the matching is weaker than usual. Check unmatched kinds. |
| `LowConfidenceHigh` | The same: inspect warnings and the data version. |
| `DBPoolWaiting` | Queries are holding connections. Check slow queries and pool size. |

Delivery is not configured by default. Add Alertmanager or a webhook in
`deploy/monitoring/` before relying on alerts. An alert without a destination
is decoration.

## Backups and recovery

```sh
make backup          # writes /tmp/geocode-<timestamp>.dump
make drill-restore   # restores into a scratch database and prints row counts
```

The drill never touches the live database. For a real server, copy the dump
off the host and run the drill once a month.

| Target | Current value |
| --- | --- |
| RPO | 24 hours (nightly dump) |
| RTO | about one hour (restore plus a smoke test) |
| Retention | keep the last 7 daily dumps and 4 weekly dumps |

The compose stack does not schedule backups. Add a cron entry or a systemd
timer on the server:

```cron
30 2 * * * cd /srv/geocode && ./scripts/backup.sh /var/backups/geocode-$(date +\%F).dump
```

## Incident runbook

### The API is down

1. `docker compose -f deploy/compose.prod.yaml ps`
2. Read the last 50 lines of the API log.
3. A configuration error (missing secret, `AUTH_MODE=static`, fixture in prod)
   exits at start. Fix the environment and restart.
4. If the database is down, start it first; the API reconnects.

### `readyz` returns 503

1. Check the database container and disk.
2. Connect as the restricted role: `psql "$DATABASE_URL" -c 'SELECT 1'`.
3. If the role is missing or its password changed, rerun
   `deploy/creat-app-role.sh`.

### A bad gazetteer build

The API reads `gaz.active_version`. Point it back at the previous build:

```sql
UPDATE gaz.active_version
SET data_version_id = (SELECT id FROM gaz.data_versions WHERE label = '<previous>');
```

No restart is needed; the watcher picks it up within 30 seconds.

### Authentication outage

`AUTH_MODE=http` fails closed with `503 auth_unavailable`. Check the
introspector and the network. `AUTH_MODE=local` only needs the database.

### A key leaked

1. `keys revoke <prefix>` for the key.
2. The cache lets it work for up to one minute. If that is too long, restart
   the API.
3. Issue a replacement and update the caller.

### Disk full

1. Check `docker system df` and the database size.
2. Drop old request partitions:
   `SELECT app.drop_old_request_partitions(90);`
3. Purge expired raw text: `SELECT app.purge_expired_raw_text();`
4. Rotate container logs and remove old backups.

### Certificate expiry

Caddy renews certificates itself. If renewal fails, check that ports 80 and
443 are reachable and that the DNS record still points at the server.

## Limits

- One API instance. Rate limits and the auth cache are in memory.
- No automatic gazetteer rebuild.
- No automatic partition or retention job; use cron.
- No Alertmanager by default.
- Accuracy is unmeasured. See `docs/ACCURACY.md`.
