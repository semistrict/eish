package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var binaryPath string
var realGitPath string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "eish-test-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)

	binaryPath = filepath.Join(tmp, "eish")
	build := exec.Command("go", "build", "-o", binaryPath, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		panic("failed to build: " + err.Error())
	}

	// Find the real git binary, skipping any eish wrappers.
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		candidate := filepath.Join(dir, "git")
		if target, err := os.Readlink(candidate); err == nil && filepath.Base(target) == "eish" {
			continue
		}
		if fi, err := os.Stat(candidate); err == nil && fi.Mode()&0111 != 0 {
			realGitPath = candidate
			break
		}
	}
	if realGitPath == "" {
		realGitPath = "/usr/bin/git"
	}

	os.Exit(m.Run())
}

// eishCmd returns an exec.Cmd that runs our binary as the given command name
// by symlinking. args are passed as command arguments.
func eishCmd(t *testing.T, name string, args ...string) *exec.Cmd {
	t.Helper()
	link := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.Symlink(binaryPath, link))
	return exec.Command(link, args...)
}

// sysCmd returns an exec.Cmd for the real system binary.
func sysCmd(name string, args ...string) *exec.Cmd {
	bin := filepath.Join("/usr/bin", name)
	return exec.Command(bin, args...)
}

type cmdResult struct {
	stdout   string
	stderr   string
	exitCode int
}

func run(cmd *exec.Cmd) cmdResult {
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		code = -1
	}
	return cmdResult{stdout: stdout.String(), stderr: stderr.String(), exitCode: code}
}

func runWithStdin(cmd *exec.Cmd, stdin string) cmdResult {
	cmd.Stdin = strings.NewReader(stdin)
	return run(cmd)
}

func testdataPath(name string) string {
	return filepath.Join("testdata", name)
}
