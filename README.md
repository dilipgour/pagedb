# pagedb

A disk-based key-value store written from scratch in Go, with no database libraries.

> **Status:** work in progress. The write-ahead log (WAL) and crash recovery work. The B+tree and key-value API are not built yet.

## WAL record format

All integers are little-endian.

| Field   | Size (bytes) | Notes |
|---------|--------------|-------|
| crc32   | 4 | IEEE CRC32 of every byte after this field |
| length  | 4 | payload length |
| LSN     | 8 | log sequence number |
| type    | 1 | 1 = PAGE, 2 = COMMIT |
| payload | `length` | PAGE: pageID (8) + page image (4096). COMMIT: empty |

## Recovery

1. Read records in order and hold PAGE records in memory.
2. On COMMIT, write the held pages to the data file at `pageID × 4096`.
3. Stop at a clean end, a truncated record or a checksum mismatch. Uncommitted pages are discarded.
4. `fsync` the data file.

Full page images make replay idempotent, so running recovery twice is safe.

## Run the tests

```
go test -v
```

## Known limitations

- The WAL is not truncated after recovery, so records appended after a damaged tail cannot be recovered.
- An invalid record length returns an error instead of being treated as a damaged tail.
- LSNs are assigned by the caller.

## Roadmap

- [x] WAL record encoding with checksums
- [x] Crash recovery
- [ ] WAL checkpoint and truncation
- [ ] Page layout and B+tree
- [ ] Get, Set, Delete, range scan
- [ ] Transactions / MVCC