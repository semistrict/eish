# eish - ai footgun prevention

usage:
```
  go run github.com/semistrict/eish@latest install ~/.local/bin
```

installs wrapper binaries to that dir for coding agents to use. wrappers are designed to prevent common ai pitfalls, like:

> *eish! you piped that through tail and now the actual error is gone*
>
> *eish! the whole stack trace was on line 12 of 200*

eish wraps `grep`, `head`, `tail`, and `rg`. when a filter swallows its input, eish saves the full stdin to a temp file and tells you where it is. if the input was small, it dumps it directly to stderr so you see it immediately.

> *eish! you just committed without even looking at what was staged*
>
> *eish mara, you had no idea what was in that working tree*

eish wraps `git`. write commands are blocked until you've run `git status` for that repo. the current status is shown on the first attempt — re-run to proceed. the check is skipped when git isn't being called by an ai agent.

