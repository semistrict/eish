package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gitEishCmd(t *testing.T, repoDir string, args ...string) *exec.Cmd {
	t.Helper()
	link := filepath.Join(t.TempDir(), "git")
	require.NoError(t, os.Symlink(binaryPath, link))
	cmd := exec.Command(link, args...)
	cmd.Dir = repoDir
	return cmd
}

func initGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init"},
		{"config", "user.email", "test@test.com"},
		{"config", "user.name", "Test"},
	} {
		cmd := exec.Command(realGitPath, args...)
		cmd.Dir = dir
		require.NoError(t, cmd.Run(), "git %v", args)
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "file.txt"), []byte("hello\n"), 0o644))
	return dir
}

func TestGit_WriteBlockedWithoutStatus(t *testing.T) {
	repo := initGitRepo(t)
	r := run(gitEishCmd(t, repo, "add", "file.txt"))
	assert.Equal(t, 1, r.exitCode)
	assert.Contains(t, r.stderr, "blocked 'git add'")
	assert.Contains(t, r.stderr, "re-run 'git add'")
	assert.Contains(t, r.stderr, "file.txt") // status shown in rejection
}

func TestGit_WriteSucceedsOnRetry(t *testing.T) {
	repo := initGitRepo(t)

	// First attempt blocked but saves hash.
	r := run(gitEishCmd(t, repo, "add", "file.txt"))
	assert.Equal(t, 1, r.exitCode)

	// Retry succeeds because rejection saved the hash.
	r = run(gitEishCmd(t, repo, "add", "file.txt"))
	assert.Equal(t, 0, r.exitCode)
}

func TestGit_WriteSucceedsAfterExplicitStatus(t *testing.T) {
	repo := initGitRepo(t)
	run(gitEishCmd(t, repo, "status"))
	r := run(gitEishCmd(t, repo, "add", "file.txt"))
	assert.Equal(t, 0, r.exitCode)
}

func TestGit_HashClearedAfterWrite(t *testing.T) {
	repo := initGitRepo(t)

	// status → add clears hash → commit blocked
	run(gitEishCmd(t, repo, "status"))
	run(gitEishCmd(t, repo, "add", "file.txt"))

	r := run(gitEishCmd(t, repo, "commit", "-m", "test"))
	assert.Equal(t, 1, r.exitCode)
	assert.Contains(t, r.stderr, "blocked")
}

func TestGit_FullWorkflow(t *testing.T) {
	repo := initGitRepo(t)

	// status → add
	run(gitEishCmd(t, repo, "status"))
	r := run(gitEishCmd(t, repo, "add", "file.txt"))
	assert.Equal(t, 0, r.exitCode)

	// status → commit
	run(gitEishCmd(t, repo, "status"))
	r = run(gitEishCmd(t, repo, "commit", "-m", "initial"))
	assert.Equal(t, 0, r.exitCode)
}

func TestGit_ReadCommandsPassThrough(t *testing.T) {
	repo := initGitRepo(t)

	// log in empty repo exits non-zero but should NOT be blocked
	r := run(gitEishCmd(t, repo, "log"))
	assert.NotContains(t, r.stderr, "blocked")

	// diff always passes through
	r = run(gitEishCmd(t, repo, "diff"))
	assert.Equal(t, 0, r.exitCode)
	assert.NotContains(t, r.stderr, "blocked")
}

func TestGit_StatusShowsOutput(t *testing.T) {
	repo := initGitRepo(t)
	r := run(gitEishCmd(t, repo, "status"))
	assert.Equal(t, 0, r.exitCode)
	assert.Contains(t, r.stdout, "file.txt")
}

func TestGit_PushPassesThroughWithoutStatus(t *testing.T) {
	repo := initGitRepo(t)
	r := run(gitEishCmd(t, repo, "push"))
	// push is not gated — real git will fail (no remote), but not blocked by eish
	assert.NotContains(t, r.stderr, "blocked")
}

func TestGit_CommitBlockedWithoutStatus(t *testing.T) {
	repo := initGitRepo(t)
	r := run(gitEishCmd(t, repo, "commit", "-m", "test"))
	assert.Equal(t, 1, r.exitCode)
	assert.Contains(t, r.stderr, "blocked")
}
