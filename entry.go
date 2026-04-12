package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

var supportedCmds = []string{"grep", "head", "tail", "rg", "git"}

func main() {
	invokedAs := filepath.Base(os.Args[0])

	if invokedAs == "eish" {
		if len(os.Args) >= 2 && os.Args[1] == "install" {
			install(os.Args[2:])
			return
		}
		if len(os.Args) >= 3 && os.Args[1] == "run" {
			invokedAs = os.Args[2]
			os.Args = append([]string{invokedAs}, os.Args[3:]...)
		} else {
			fmt.Fprintln(os.Stderr, "usage: eish install DIR | eish run CMD [ARGS...]")
			os.Exit(1)
		}
	}

	realBin := findReal(invokedAs)
	if realBin == "" {
		fmt.Fprintf(os.Stderr, "eish: cannot find real %s in PATH\n", invokedAs)
		os.Exit(1)
	}

	if invokedAs == "git" {
		runGit(realBin, os.Args[1:])
		return
	}

	buf, stdin := newStdinBuffer(invokedAs)

	cmd := exec.Command(realBin, os.Args[1:]...)
	cmd.Stderr = os.Stderr

	if buf == nil {
		// No pipe on stdin — pure passthrough, no behavioral changes.
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Run()
		os.Exit(cmd.ProcessState.ExitCode())
	}

	// Piped stdin — tee input to buffer, count output lines.
	cmd.Stdin = stdin
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintf(os.Stderr, "eish: %v\n", err)
		os.Exit(1)
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "eish: %v\n", err)
		os.Exit(1)
	}

	tmp := make([]byte, 32*1024)
	for {
		n, err := stdout.Read(tmp)
		if n > 0 {
			countAndWrite(tmp[:n])
		}
		if err != nil {
			break
		}
	}

	cmd.Wait()
	exitCode := cmd.ProcessState.ExitCode()

	buf.finish()
	os.Exit(exitCode)
}

func findReal(name string) string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	self, _ = filepath.EvalSymlinks(self)
	selfDir := filepath.Dir(self)

	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == selfDir {
			continue
		}
		candidate := filepath.Join(dir, name)
		// Skip other eish symlinks to avoid recursion.
		if target, err := os.Readlink(candidate); err == nil && filepath.Base(target) == "eish" {
			continue
		}
		fi, err := os.Stat(candidate)
		if err == nil && !fi.IsDir() && fi.Mode()&0111 != 0 {
			return candidate
		}
	}
	return ""
}

func install(args []string) {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: eish install DIR")
		os.Exit(1)
	}
	dir := args[0]

	info, err := os.Stat(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "eish: %s: %v\n", dir, err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "eish: %s: not a directory\n", dir)
		os.Exit(1)
	}

	checkPathOrder(dir)

	self, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "eish: cannot determine own path: %v\n", err)
		os.Exit(1)
	}
	self, _ = filepath.EvalSymlinks(self)

	dst := filepath.Join(dir, "eish")
	if dst != self {
		// Symlink rather than copy so dst always resolves to self's inode.
		// This avoids OS caching issues with copied binaries.
		current, _ := os.Readlink(dst)
		if current == self {
			// already correct symlink
		} else {
			os.Remove(dst)
			if err := os.Symlink(self, dst); err != nil {
				fmt.Fprintf(os.Stderr, "eish: symlink %s: %v\n", dst, err)
				os.Exit(1)
			}
			fmt.Printf("symlinked %s -> %s\n", dst, self)
		}
	}

	for _, name := range supportedCmds {
		link := filepath.Join(dir, name)
		if target, err := os.Readlink(link); err == nil && target == "eish" {
			continue // already correct
		} else if _, err := os.Lstat(link); err == nil {
			fmt.Fprintf(os.Stderr, "eish: %s already exists (not ours), skipping\n", link)
			continue
		}
		if err := os.Symlink("eish", link); err != nil {
			fmt.Fprintf(os.Stderr, "eish: symlink %s: %v\n", link, err)
			continue
		}
		fmt.Printf("symlinked %s -> eish\n", link)
	}
}

func sameBinary(a, b string) bool {
	ai, err := os.Stat(a)
	if err != nil {
		return false
	}
	bi, err := os.Stat(b)
	if err != nil {
		return false
	}
	if os.SameFile(ai, bi) {
		return true
	}
	if ai.Size() != bi.Size() {
		return false
	}
	da, err := os.ReadFile(a)
	if err != nil {
		return false
	}
	db, err := os.ReadFile(b)
	if err != nil {
		return false
	}
	return string(da) == string(db)
}

func checkPathOrder(dir string) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return
	}
	absDir, _ = filepath.EvalSymlinks(absDir)

	systemDirs := map[string]bool{
		"/usr/bin":       true,
		"/bin":           true,
		"/usr/local/bin": true,
	}

	pathDirs := filepath.SplitList(os.Getenv("PATH"))

	// First pass: check if dir is in PATH at all.
	found := false
	for _, d := range pathDirs {
		resolved, _ := filepath.EvalSymlinks(d)
		if resolved == "" {
			resolved = d
		}
		if resolved == absDir {
			found = true
			break
		}
	}
	if !found {
		fmt.Fprintf(os.Stderr, "warning: %s is not in PATH — eish symlinks won't be found\n", dir)
		fmt.Fprintf(os.Stderr, "  fix: add %s to your PATH\n", dir)
		return
	}

	// Second pass: check if dir comes before system dirs.
	for _, d := range pathDirs {
		resolved, _ := filepath.EvalSymlinks(d)
		if resolved == "" {
			resolved = d
		}
		if resolved == absDir {
			return // dir is before any system dir — good
		}
		if systemDirs[resolved] {
			fmt.Fprintf(os.Stderr, "warning: %s is after %s in PATH — eish symlinks won't shadow system commands\n", dir, d)
			fmt.Fprintf(os.Stderr, "  fix: move %s before %s in your PATH\n", dir, d)
			return
		}
	}
}
