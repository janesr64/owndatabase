# owndatabase

A tiny embedded key-value store with a thin relational layer on top,
written in Go.

No external deps except testify for tests. Uses an LSM-tree-ish approach:
write-ahead log + in-memory sorted array, compacted to read-only SSTable
files.

## What's here

- `internal/db/` — the library package
- `main.go` — a demo that walks through KV ops, table CRUD, SQL parsing,
  transactions, and compaction
- Tests live inside `internal/db/` as white-box tests

## Features

- KV store: Get, Set, Del, Range scans, Seek, snapshot-isolated transactions
- Relational layer: schemas with typed columns, primary + secondary indices
- SQL parser: CREATE TABLE, INSERT, SELECT, UPDATE, DELETE with WHERE
- Compaction: merges the WAL into SSTable files, automatic or manual
- Crash recovery: CRC32-guarded WAL with dual-slot metadata

## Quick start

    go run .       # runs the demo
    go test ./...  # runs all tests

## What it isn't

A production database. The LSM compaction is basic, there's no query
optimizer, no concurrency beyond snapshot isolation, and the WAL doesn't
fsync on every write. But it works, the tests pass, and the SQL parser
handles enough syntax to be fun to play with.
