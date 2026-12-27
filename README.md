# tcpprobe

TCP connect latency probe. Give it a file with one `host:port` per line and it dials every target with a bounded worker pool, then reports counts plus p50 and p95 latency.

```
go run . targets.txt --workers 16 --timeout 2s --format json
```

Lines without a port fall back to 80, and blank lines or `#` comments are skipped. A bad flag or unreadable target file exits 1; individual connection failures show up in the report instead.

JSON output carries `targets`, `ok`, `failed`, `p50_ms`, `p95_ms` and a `results` array with one entry per target.

Source: https://github.com/enss021/tcpprobe
