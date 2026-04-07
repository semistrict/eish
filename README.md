# eish

Drop-in wrappers for `grep`, `head`, `tail`, and `rg` that transparently save unfiltered stdin to a temp file when piped output is lost.

## Problem

When a long-running command's output is piped through filters, errors get silently dropped:

```
make build 2>&1 | tail -5      # real error on line 12 is gone
go test ./... | grep FAIL       # no matches, no clue what happened
```

## How it works

eish wraps the real system command. When stdin is a pipe, it tees input to a temp file (up to 25MB). If the filter produces little or no output, eish reports where the full input was saved:

```
eish: no output matched filter `grep FAIL`, full input (847 lines, 12.3KB) saved to /tmp/eish-grep-1234567890
```

When multiple eish commands are chained, only the last one reports, and it includes upstream temp files:

```
eish: no input reached `grep -F adsasd`
eish: upstream input saved to /tmp/eish-head-123 (8 lines, 372B)
eish: upstream input saved to /tmp/eish-rg-456 (12 lines, 623B)
```

For small inputs (< 5 lines, < 4KB), the content is dumped directly to stderr:

```
[unfiltered] error: build failed at step 3
[unfiltered] exit code 1
```

## Install

```
go build -o eish .
./eish install ~/.local/bin
```

This copies the binary and creates symlinks (`grep -> eish`, `head -> eish`, etc.). Ensure `~/.local/bin` is in your `PATH` before `/usr/bin`.

Re-running `eish install` is idempotent — it updates the binary if changed and skips existing correct symlinks.

## Usage

Once installed, just use `grep`, `head`, `tail`, and `rg` as normal. eish is transparent — it execs the real command and only adds behavior when stdin is a pipe.

You can also invoke directly without symlinks:

```
eish run grep pattern
eish run tail -20
```
