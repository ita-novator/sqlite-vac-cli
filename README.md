# sqlite-vac-cli

`vac` releases free pages from a SQLite database with `PRAGMA incremental_vacuum`
and prints the page counters before and after the run. It shells out to the
`sqlite3` binary, so it builds without cgo and has no Go dependencies.

## Quick start

```console
$ go build -o vac .
$ ./vac app.db --pages 200
{
  "database": "app.db",
  "pages_requested": 200,
  "before": {"page_size": 4096, "page_count": 18420, "freelist_count": 812},
  "after": {"page_size": 4096, "page_count": 18220, "freelist_count": 612},
  "reclaimed_pages": 200,
  "reclaimed_bytes": 819200
}
```

Install from source when you want the binary on your path:

```console
$ go install github.com/ita-novator/sqlite-vac-cli@latest
```

## How it works

1. Read `PRAGMA auto_vacuum` and refuse to continue unless it returns `2`.
2. Read `page_size`, `page_count` and `freelist_count` in a single query.
3. Run `PRAGMA incremental_vacuum(N)`.
4. Read the same counters again and diff them.

A database without incremental auto vacuum keeps its freelist untouched, so
`vac` stops with an error instead of reporting a meaningless zero.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--pages` | `200` | Maximum number of free pages to release per run |
| `--sqlite` | `sqlite3` | Path to the sqlite3 shell |
| `--post` | empty | HTTP endpoint that receives the JSON report |

`--post` sends the report as `application/json` with a five second timeout and
fails on any non 2xx status.

## Output

Reports are plain JSON on stdout, which makes them easy to pipe into `jq`:

```console
$ ./vac app.db --pages 50 | jq '.reclaimed_bytes'
204800
```

Errors go to stderr with a `vac:` prefix.

## Project layout

```
main.go                     flag parsing, JSON output, HTTP posting
internal/vacuum/vacuum.go   plan validation, pragma parsing, report building
internal/sqlite/runner.go   sqlite3 shell wrapper
```

## Development and tests

```console
$ go vet ./...
$ go test ./...
```

The tests use a fake runner, so the suite runs without a sqlite3 binary.

## Limitations

Incremental vacuum only shrinks the freelist; it never rewrites live pages.
Run it in a loop or raise `--pages` when the database is mostly free pages.

## Exit codes

`0` on success and `1` for a usage error, a missing sqlite3 binary, a database
without incremental auto vacuum, or a failed HTTP post.
