# eish

Drop-in wrappers for `grep`, `head`, `tail`, and `rg` that save unfiltered stdin when piped output is filtered away. Built for AI coding agents that pipe long-running command output through filters and lose the actual errors.

## Problem

AI agents routinely do this:

```
⏺ Bash(make build 2>&1 | tail -20)
  ⎿  building pkg/server...
     building pkg/client...
     ... (18 lines of successful builds)

⏺ Bash(go test ./... | grep FAIL)
  ⎿  (empty — no output)
```

The build error was on line 12 of 200. `tail -20` threw it away. The agent re-runs the command, wastes another 60 seconds, and maybe pipes it through a different filter that also misses the error.

## How it works

eish installs as symlinks for `grep`, `head`, `tail`, and `rg`. It transparently execs the real system command. When stdin is a pipe, it tees input to a temp file (up to 25MB). If the filter produces little or no output, eish reports where the full unfiltered input was saved:

```
⏺ Bash(go test ./... | grep FAIL)
  ⎿  eish: no output matched filter `grep FAIL`, full input (847 lines, 12.3KB) saved to /tmp/eish-grep-1234567890
```

The agent can then read `/tmp/eish-grep-1234567890` to see the full output without re-running the slow command.

When the unfiltered input is small (< 5 lines, < 4KB), eish dumps it directly to stderr so the agent sees it immediately:

```
⏺ Bash(deploy.sh 2>&1 | grep success)
  ⎿  [unfiltered] error: authentication failed
     [unfiltered] exit code 1
```

When multiple eish commands are chained, only the last one reports, including upstream temp files:

```
⏺ Bash(make build 2>&1 | grep -i error | head -1 | grep FATAL)
  ⎿  eish: no input reached `grep FATAL`
     eish: upstream input saved to /tmp/eish-head-123 (8 lines, 372B)
     eish: upstream input saved to /tmp/eish-grep-456 (200 lines, 12.3KB)
```

## Install

```
go build -o eish .
./eish install ~/.local/bin
```

Creates symlinks (`grep -> eish`, `head -> eish`, `tail -> eish`, `rg -> eish`). Ensure `~/.local/bin` is before `/usr/bin` in `PATH`.

Re-running is idempotent — updates the binary if changed, skips correct symlinks.

## Direct usage

Without symlinks:

```
eish run grep pattern
eish run tail -20
```

## When it stays silent

- Reading from files (not stdin pipe): pure passthrough, zero overhead
- Filter produces >= 5 output lines: the filter worked, no intervention needed
- Stdin was fast (< 5s) and filter produced some output: not a slow-command scenario
- Stdout goes to another eish in the pipeline: defers to downstream
