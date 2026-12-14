# safeextract

`safeextract` unpacks a tar archive into a destination directory and refuses any
entry whose name is absolute, contains `..`, or otherwise resolves outside that
directory. Symlinks, hard links, devices, and other non-regular members are
skipped rather than recreated.

## Quick start

```sh
go install github.com/otomorsa/safeextract@latest
safeextract bundle.tar --dir out/
```

A run against a small release bundle:

```
$ safeextract bundle.tar --dir out/
wrote 12 files and 3 directories (18422 bytes)
$ ls out
bin  conf  README.txt
```

Preview without touching disk:

```
$ safeextract bundle.tar --dir out/ --dry-run
would write 12 files and 3 directories (18422 bytes)
```

A hostile member stops the run and names the offending path:

```
$ safeextract hostile.tar --dir out/
safeextract: extract: unsafe path: parent path "../etc/cron.d/job"
```

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--dir` | `.` | Destination directory, created when missing |
| `--dry-run` | `false` | Report planned writes without touching disk |
| `--max-mib` | `64` | Largest single entry accepted, in MiB |
| `--max-entries` | `4096` | Largest number of archive members accepted |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Archive extracted, or dry run completed |
| `1` | Unsafe member, limit hit, malformed archive, or I/O failure |

## How it works

Every member name is cleaned and joined onto the destination, then re-checked
with `filepath.Rel` to confirm the result still sits inside it. Only directory
and regular-file members are written; everything else lands in the skipped list
and is printed after the run.

## Project layout

```
main.go                 flag parsing, exit codes, summary output
extract/extract.go      SafeJoin, Extract, size and entry guards
extract/extract_test.go traversal, limit, and round-trip tests
```

## Development

```sh
go vet ./...
go test ./...
```

Tests build archives in memory, so nothing escapes `t.TempDir()`.

## Limitations

Hard links are skipped rather than resolved, so archives that rely on them lose
duplicate copies. Modes are normalised to `0644` for files and `0755` for
directories.

## License

MIT, see `LICENSE`.
