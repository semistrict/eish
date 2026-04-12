package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func eishEnvCmd(t *testing.T, name string, env []string, args ...string) *exec.Cmd {
	t.Helper()
	link := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.Symlink(binaryPath, link))
	cmd := exec.Command(link, args...)
	cmd.Env = append(os.Environ(), env...)
	return cmd
}

var bufferEnv = []string{"EISH_MIN_ELAPSED=0s"}

func TestBuffer_NoWarnWhenEnoughOutput(t *testing.T) {
	// grep matches many lines → no warning
	cmd := eishEnvCmd(t, "grep", bufferEnv, "line", testdataPath("twenty.txt"))
	result := run(cmd)
	assert.Equal(t, 0, result.exitCode)
	assert.Equal(t, "", result.stderr)
	assert.Contains(t, result.stdout, "line 1\n")
}

func TestBuffer_WarnWhenFewOutputFromStdin(t *testing.T) {
	// grep matches nothing from stdin → should warn
	stdin := "aaa\nbbb\nccc\nddd\neee\nfff\nggg\nhhh\niii\njjj\n"
	cmd := eishEnvCmd(t, "grep", bufferEnv, "NOTFOUND")
	result := runWithStdin(cmd, stdin)
	assert.Equal(t, 1, result.exitCode)
	assert.Equal(t, "", result.stdout)
	assert.Contains(t, result.stderr, "no output matched filter")
	assert.Contains(t, result.stderr, "saved to /tmp/eish-grep-")

	// Clean up the temp file mentioned in stderr
	for _, word := range strings.Fields(result.stderr) {
		if strings.HasPrefix(word, "/tmp/eish-grep-") {
			os.Remove(word)
		}
	}
}

func TestBuffer_SmallInputDumpedToStderr(t *testing.T) {
	// Input < 5 lines and < 4KB, no match → dumped directly to stderr
	stdin := "one\ntwo\n"
	cmd := eishEnvCmd(t, "grep", bufferEnv, "NOTFOUND")
	result := runWithStdin(cmd, stdin)
	assert.Equal(t, 1, result.exitCode)
	assert.Equal(t, "eish: [unfiltered] one\neish: [unfiltered] two\n", result.stderr)
}

func TestBuffer_NoWarnFromFile(t *testing.T) {
	// File args (not stdin) → no buffer, no warning
	cmd := eishEnvCmd(t, "grep", bufferEnv, "NOTFOUND", testdataPath("twenty.txt"))
	result := run(cmd)
	assert.Equal(t, 1, result.exitCode)
	assert.Equal(t, "", result.stderr)
}

func TestBuffer_WarnWhenNoOutputEvenIfFast(t *testing.T) {
	// Fast stdin, zero output, not piped to another eish → should warn
	stdin := "aaa\nbbb\nccc\nddd\neee\nfff\n"
	cmd := eishEnvCmd(t, "grep", []string{"EISH_MIN_ELAPSED=1h"}, "NOTFOUND")
	result := runWithStdin(cmd, stdin)
	assert.Equal(t, 1, result.exitCode)
	assert.Contains(t, result.stderr, "no output matched filter")

	for _, word := range strings.Fields(result.stderr) {
		if strings.HasPrefix(word, "/tmp/eish-grep-") {
			os.Remove(word)
		}
	}
}

func TestBuffer_NoWarnWhenFewOutputAndFast(t *testing.T) {
	// Fast stdin, 1-4 output lines, elapsed < threshold → no warn
	cmd := eishEnvCmd(t, "grep", []string{"EISH_MIN_ELAPSED=1h"}, "aaa")
	result := runWithStdin(cmd, "aaa\nbbb\nccc\n")
	assert.Equal(t, 0, result.exitCode)
	assert.Equal(t, "", result.stderr)
}

func TestBuffer_ChainSkipsUpstreamWarning(t *testing.T) {
	// eish-grep | eish-tail: upstream grep should NOT warn, downstream tail should
	// Build a pipeline: stdin → eish-grep NOTFOUND → eish-tail -1
	grepLink := filepath.Join(t.TempDir(), "grep")
	require.NoError(t, os.Symlink(binaryPath, grepLink))
	tailDir := t.TempDir()
	tailLink := filepath.Join(tailDir, "tail")
	require.NoError(t, os.Symlink(binaryPath, tailLink))

	// Use bash to set up the pipeline
	stdin := strings.Repeat("line\n", 100)
	pipeCmd := exec.Command("bash", "-c",
		"EISH_MIN_ELAPSED=0s "+grepLink+" NOTFOUND | EISH_MIN_ELAPSED=0s "+tailLink+" -1")
	result := runWithStdin(pipeCmd, stdin)

	// Downstream tail should report. Only one "saved to" message, not two.
	// Pipeline exit code is from tail (last command), not grep.
	assert.Equal(t, 0, result.exitCode)

	// There should NOT be two separate "no output matched" warnings
	noOutputCount := strings.Count(result.stderr, "no output matched")
	assert.LessOrEqual(t, noOutputCount, 1, "should have at most one 'no output matched' warning, got stderr: %s", result.stderr)

	// Clean up any temp files
	for _, word := range strings.Fields(result.stderr) {
		if strings.HasPrefix(word, "/tmp/eish-") {
			os.Remove(word)
		}
	}
}

func TestBuffer_TempFileCleanedUpOnSuccess(t *testing.T) {
	// grep matches >= 5 lines → no warning, temp file cleaned up
	stdin := "hello 1\nhello 2\nhello 3\nhello 4\nhello 5\nhello 6\n"
	cmd := eishEnvCmd(t, "grep", bufferEnv, "hello")
	result := runWithStdin(cmd, stdin)
	assert.Equal(t, 0, result.exitCode)
	assert.Equal(t, stdin, result.stdout)
	assert.Equal(t, "", result.stderr)

	// Verify no temp files leaked
	matches, _ := filepath.Glob("/tmp/eish-grep-*")
	for _, m := range matches {
		t.Errorf("leaked temp file: %s", m)
		os.Remove(m)
	}
}
