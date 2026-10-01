# temp-janitor

`tjanitor` removes child directories under a base directory when their modification time is older than a TTL. It scans only immediate children, skips symlinks, and defaults to a 24-hour TTL.

```sh
go install github.com/ladimerdorovskih/temp-janitor@latest
tjanitor /tmp --ttl 24h --dry-run
```

```text
would remove /tmp/old-build (modified 2024-05-29T10:14:03Z)
would remove /tmp/stale-cache (modified 2024-05-30T02:41:17Z)
2 candidate(s)
```

## How it works

- `tjanitor` reads the base directory and inspects each immediate child directory.
- A directory is stale when its own modification time is before `now - ttl`.
- Symlinked directories and regular files are ignored.
- Candidates are sorted by path before any output or deletion.
- Without `--dry-run`, each candidate is removed with `os.RemoveAll`.

The scan does not recurse into a candidate before planning. Nested files and directories are removed as part of the selected top-level directory.

## Options

| Flag | Default | Description |
| --- | --- | --- |
| `--ttl` | `24h` | Maximum age before a directory is considered stale. Accepts Go duration strings such as `90m` or `48h`. |
| `--dry-run` | `false` | Print candidates without deleting them. |

The base directory must be provided exactly once. The command refuses to scan `/` and rejects non-positive TTL values.

## Examples

Preview a cleanup:

```sh
tjanitor /var/tmp --ttl 12h --dry-run
```

Apply the same cleanup:

```sh
tjanitor /var/tmp --ttl 12h
```

```text
remove /var/tmp/worker-8f21 (modified 2024-05-28T18:03:11Z)
1 removed
```

## Development

Run the test suite:

```sh
go test ./...
```

The implementation uses only the Go standard library. Table tests create temporary directories and set their modification times to exercise TTL selection, dry-run behavior, and symlink handling.

## Limitations

- Only immediate child directories are considered; the base directory itself is never removed.
- Modification time is read from the directory entry, not from the newest file inside it.
- There is no pattern filter or retention count. Keep the base directory dedicated to disposable data.
