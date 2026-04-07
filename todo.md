# eish: flag support todo

Based on actual Claude Code usage across ~100 projects.

## head

| Flag | Usage count | Description | Implemented |
|------|-------------|-------------|-------------|
| `-N` | ~4800 | Print first N lines (e.g. `head -20`) | Yes |
| `-n N` | 1 | Print first N lines (POSIX form) | Yes |
| `-c N` | ~20 | Print first N bytes | No |

## tail

| Flag | Usage count | Description | Implemented |
|------|-------------|-------------|-------------|
| `-N` | ~3700 | Print last N lines (e.g. `tail -5`) | No |
| `-n N` | 1 | Print last N lines (POSIX form) | Yes |
| `-n +N` | 5 | Print starting from line N | No |
| `-c N` | 0 | Print last N bytes | No |

## grep

| Flag | Usage count | Description | Implemented |
|------|-------------|-------------|-------------|
| (none) | 498 | Basic pattern match | Yes |
| `-E` | 545 | Extended regex (ERE) | No |
| `-i` | 232 | Case-insensitive match | No |
| `-v` | 171 | Invert match | Yes |
| `-A N` | 83+ | Print N lines after match | No |
| `-B N` | 9+ | Print N lines before match | No |
| `-c` | 59 | Print count of matching lines | No |
| `-q` | 51 | Quiet: exit 0 if match found, no output | No |
| `-o` | 22 | Print only the matching part of the line | No |
| `-n` | 9 | Prefix each line with line number | No |
| `-r` | 3 | Recursive search | No |

### grep combined flags (observed)

- `-i -E` (14)
- `-i -A2` (2), `-i -A5` (1)
- `-oE` (9), `-oP` (3)
- `-A2 -B2` (3), `-A2 -i` (3)
- `-A5 -B5` (1), `-A5 -i` (1)
- `-B2 -A5` (4), `-B2 -A10` (4), `-B2 -A15` (1), `-B2 -A3` (1), `-B2 -A2` (1)
- `-B1 -A3` (2), `-B1 -A8` (2), `-B1 -A20` (1), `-B1 -A1` (1)
- `-B1 -A3 -iE` (2)
- `-B0 -A0` (1)

## Notes

- head's `-N` shorthand (e.g. `head -20`) is a BSD/GNU extension, not POSIX. POSIX only has `-n N`.
- tail's `-N` shorthand is the same situation.
- Go's `regexp` package uses RE2 syntax, which is already a superset of POSIX ERE, so `-E` can be a no-op.
- `-oP` uses PCRE (Perl-compatible regex). Go's `regexp` doesn't support this. Could skip or use a PCRE library.
- `-q` is useful in shell conditionals (`if grep -q pattern file; then ...`).
- `-r` implies reading directory trees, which is a bigger lift.
