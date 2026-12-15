# tcpprobe

TCP connect latency probe. Reads `host:port` targets, dials each one through a
fixed worker pool, and prints per-target latency plus a summary.

## Quick start

```
go build -o tcpprobe .
./tcpprobe targets.txt --workers 16
```

`targets.txt` holds one endpoint per line; blank lines and `#` comments are
skipped:

```
# archive mirrors
db-archive-1.internal:5432
db-archive-2.internal:5432
10.4.9.12:9000
```

Output:

```
db-archive-1.internal:5432          1.83 ms
db-archive-2.internal:5432          2.07 ms
10.4.9.12:9000                       fail  dial tcp 10.4.9.12:9000: i/o timeout

3 targets, 2 ok, 1 failed
min 1.83 ms  mean 1.95 ms  p95 2.07 ms  max 2.07 ms
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--workers` | `16` | concurrent dial workers |
| `--timeout` | `2s` | per-dial timeout, Go duration syntax |
| `--json` | `false` | emit a JSON report instead of the table |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | every target connected |
| `1` | at least one dial failed, or the target file could not be read |
| `2` | bad flags or wrong argument count |

## JSON report

`--json` replaces the table with one indented document:

| Field | Type | Notes |
| --- | --- | --- |
| `generated` | RFC 3339 time | probe start, UTC |
| `workers` | integer | worker count for the run |
| `timeout_ms` | number | per-dial timeout in milliseconds |
| `summary` | object | `total`, `ok`, `failed`, `min_ms`, `max_ms`, `mean_ms`, `p95_ms` |
| `results` | array | one entry per target |

Each result carries `target`, `ok` and `latency_ms` in milliseconds; `error`
appears only when the dial failed.

```
./tcpprobe targets.txt --json > probe-7732791.json
```

## Tests

```
go test ./...
```

Source: https://github.com/nzors/tcpprobe
