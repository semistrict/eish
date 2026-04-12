package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Subcommands that modify repository state. eish requires git status
// to have been read for the current repo before allowing these.
var gitWriteCmds = map[string]bool{
	"add":         true,
	"commit":      true,
	"push":        true,
	"pull":        true,
	"reset":       true,
	"restore":     true,
	"checkout":    true,
	"switch":      true,
	"merge":       true,
	"rebase":      true,
	"cherry-pick": true,
	"revert":      true,
	"stash":       true,
	"rm":          true,
	"mv":          true,
	"clean":       true,
}

// runGit wraps a real git binary with a status-read gate on write
// commands. Always calls os.Exit — never returns.
func runGit(realGit string, args []string) {
	if !isLikelyCalledByAgent() {
		os.Exit(gitPassthrough(realGit, args))
	}

	sub := gitSubcommand(args)

	if sub == "status" {
		cmd := exec.Command(realGit, args...)
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		os.Stdout.Write(out)
		code := cmdExitCode(err)
		if code == 0 {
			saveStatusHash(realGit, out)
		}
		os.Exit(code)
	}

	if gitWriteCmds[sub] {
		if !hasStatusHash(realGit) {
			rejectGitWrite(realGit, sub)
		}
		clearStatusHash(realGit)
	}

	os.Exit(gitPassthrough(realGit, args))
}

// gitSubcommand extracts the subcommand from git args, skipping
// global flags like -C, -c, --git-dir, etc.
func gitSubcommand(args []string) string {
	consumesNext := map[string]bool{
		"-C": true, "-c": true,
		"--git-dir":      true,
		"--work-tree":    true,
		"--namespace":    true,
		"--super-prefix": true,
	}
	skip := false
	for _, a := range args {
		if skip {
			skip = false
			continue
		}
		if consumesNext[a] {
			skip = true
			continue
		}
		if strings.HasPrefix(a, "-") {
			continue
		}
		return a
	}
	return ""
}

func gitPassthrough(bin string, args []string) int {
	cmd := exec.Command(bin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmdExitCode(cmd.Run())
}

func cmdExitCode(err error) int {
	if err == nil {
		return 0
	}
	if e, ok := err.(*exec.ExitError); ok {
		return e.ExitCode()
	}
	return 1
}

// statusHashPath returns the marker file path for the current repo,
// or "" if not inside a git repository.
func statusHashPath(realGit string) string {
	cmd := exec.Command(realGit, "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	root := strings.TrimSpace(string(out))
	h := sha256.Sum256([]byte(root))
	return filepath.Join(os.TempDir(), fmt.Sprintf("eish-git-status-%x", h[:8]))
}

func saveStatusHash(realGit string, statusOutput []byte) {
	path := statusHashPath(realGit)
	if path == "" {
		return
	}
	h := sha256.Sum256(statusOutput)
	os.WriteFile(path, []byte(fmt.Sprintf("%x\n", h)), 0o644)
}

func hasStatusHash(realGit string) bool {
	path := statusHashPath(realGit)
	if path == "" {
		return true // not in a repo; let git itself handle the error
	}
	_, err := os.Stat(path)
	return err == nil
}

func clearStatusHash(realGit string) {
	if path := statusHashPath(realGit); path != "" {
		os.Remove(path)
	}
}

// rejectGitWrite blocks a write command, shows the current status, and
// saves the status hash so the caller can retry after reviewing.
func rejectGitWrite(realGit string, sub string) {
	cmd := exec.Command(realGit, "status")
	cmd.Stderr = os.Stderr
	out, _ := cmd.Output()

	// Save hash so retry works after the agent has seen the status.
	saveStatusHash(realGit, out)

	fmt.Fprintf(os.Stderr, "eish: blocked 'git %s'\n", sub)
	fmt.Fprintf(os.Stderr, "eish: git write commands are gated behind a status check to prevent AI agents from\n")
	fmt.Fprintf(os.Stderr, "eish: modifying a repo without first reading its current state. Current status:\n\n")
	os.Stderr.Write(out)
	fmt.Fprintf(os.Stderr, "\neish: if the above looks correct, re-run 'git %s' to proceed.\n", sub)
	os.Exit(1)
}
