package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const maxBufferBytes = 25 << 20 // 25 MB

var outLines int

// countAndWrite writes p to stdout and counts newlines.
func countAndWrite(p []byte) {
	for _, b := range p {
		if b == '\n' {
			outLines++
		}
	}
	os.Stdout.Write(p)
}

type stdinBuffer struct {
	file    *os.File
	cmdline string
	pipeDir string // /tmp/eish-<ppid>/ shared between pipeline siblings
	seqFile string // our file in pipeDir (named by PID)
	written int64
	inLines int
	start   time.Time
	end     time.Time
	started bool
}

// newStdinBuffer creates a buffer for stdin if stdin is a pipe.
// Returns nil and raw stdin if stdin is not a pipe.
func newStdinBuffer(cmdName string) (*stdinBuffer, io.Reader) {
	fi, err := os.Stdin.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return nil, os.Stdin
	}

	f, err := os.CreateTemp("/tmp", "eish-"+cmdName+"-*")
	if err != nil {
		return nil, os.Stdin
	}
	buf := &stdinBuffer{
		file:    f,
		cmdline: strings.Join(os.Args, " "),
	}

	// Register in shared pipeline directory keyed by parent PID.
	buf.pipeDir = fmt.Sprintf("/tmp/eish-ppid-%d", os.Getppid())
	os.MkdirAll(buf.pipeDir, 0o755)
	buf.seqFile = filepath.Join(buf.pipeDir, strconv.Itoa(os.Getpid()))
	os.WriteFile(buf.seqFile, []byte{}, 0o644)

	return buf, io.TeeReader(os.Stdin, buf)
}

func (b *stdinBuffer) Write(p []byte) (int, error) {
	now := time.Now()
	if !b.started {
		b.start = now
		b.started = true
	}
	b.end = now

	for _, c := range p {
		if c == '\n' {
			b.inLines++
		}
	}

	remaining := maxBufferBytes - b.written
	if remaining <= 0 {
		return len(p), nil
	}
	toWrite := p
	if int64(len(p)) > remaining {
		toWrite = p[:remaining]
	}
	b.file.Write(toWrite)
	b.written += int64(len(toWrite))
	return len(p), nil
}

func (b *stdinBuffer) finish() {
	if b == nil {
		return
	}
	b.file.Close()

	if !b.started {
		os.Remove(b.file.Name())
		upstreamBufs := collectUpstreamBufs(b.pipeDir, b.seqFile)
		b.deregister()
		if len(upstreamBufs) > 0 {
			// We got no input but upstream eish deposited temp files.
			fmt.Fprintf(os.Stderr, "eish: no input reached `%s`\n", b.cmdline)
			sort.Strings(upstreamBufs)
			for _, path := range upstreamBufs {
				if fi, err := os.Stat(path); err == nil {
					fmt.Fprintf(os.Stderr, "eish: upstream input saved to %s (%d lines, %s)\n", path, countLines(path), humanBytes(fi.Size()))
				}
			}
		}
		return
	}

	// If stdout is a pipe AND other eish siblings are alive, we're in the
	// middle of a pipeline. Deposit our temp file for downstream to collect.
	// The last eish (stdout → terminal) always reports.
	if isStdoutPipe() && aliveSiblings(b.pipeDir, b.seqFile) > 0 {
		os.WriteFile(b.seqFile, []byte(b.file.Name()), 0o644)
		return
	}

	// We're the last (or only) eish. Collect upstream temp file paths.
	upstreamBufs := collectUpstreamBufs(b.pipeDir, b.seqFile)
	b.deregister()

	elapsed := b.end.Sub(b.start)
	minElapsed := 5 * time.Second
	if v := os.Getenv("EISH_MIN_ELAPSED"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			minElapsed = d
		}
	}

	shouldWarn := outLines < 5 && elapsed >= minElapsed
	if outLines == 0 && b.inLines > 0 {
		shouldWarn = true
	}

	if !shouldWarn {
		os.Remove(b.file.Name())
		cleanupFiles(upstreamBufs)
		return
	}

	// Report.
	if b.inLines < 5 && b.written < 4096 && len(upstreamBufs) == 0 {
		// Small input, no upstream chain: dump directly to stderr with prefix.
		data, err := os.ReadFile(b.file.Name())
		os.Remove(b.file.Name())
		if err == nil {
			for _, line := range strings.SplitAfter(string(data), "\n") {
				if line != "" {
					fmt.Fprintf(os.Stderr, "eish: [unfiltered] %s", line)
				}
			}
		}
		return
	}

	if outLines == 0 {
		fmt.Fprintf(os.Stderr, "eish: no output matched filter `%s`, full input (%d lines, %s) saved to %s\n",
			b.cmdline, b.inLines, humanBytes(b.written), b.file.Name())
	} else {
		fmt.Fprintf(os.Stderr, "eish: full input saved to %s\n", b.file.Name())
	}

	// Report upstream buffers.
	sort.Strings(upstreamBufs)
	for _, path := range upstreamBufs {
		if fi, err := os.Stat(path); err == nil {
			fmt.Fprintf(os.Stderr, "eish: upstream input also saved to %s (%d lines, %s)\n", path, countLines(path), humanBytes(fi.Size()))
		}
	}
}

func (b *stdinBuffer) deregister() {
	if b.seqFile != "" {
		os.Remove(b.seqFile)
	}
	if b.pipeDir != "" {
		os.Remove(b.pipeDir) // only succeeds if empty
	}
}

// collectUpstreamBufs reads temp file paths deposited by other eish siblings.
func collectUpstreamBufs(dir, ownSeqFile string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var bufs []string
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if path == ownSeqFile {
			continue
		}
		data, err := os.ReadFile(path)
		os.Remove(path) // clean up sibling's registration
		if err != nil || len(data) == 0 {
			continue
		}
		bufs = append(bufs, strings.TrimSpace(string(data)))
	}
	return bufs
}

// aliveSiblings counts other live eish processes in pipeDir (excluding ownSeqFile).
func aliveSiblings(dir, ownSeqFile string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if path == ownSeqFile {
			continue
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if syscall.Kill(pid, 0) == nil {
			count++
		}
	}
	return count
}

func isStdoutPipe() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice == 0 && !fi.Mode().IsRegular()
}

func cleanupFiles(paths []string) {
	for _, p := range paths {
		os.Remove(p)
	}
}

func countLines(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n := 0
	for _, b := range data {
		if b == '\n' {
			n++
		}
	}
	return n
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1fMB", float64(n)/float64(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1fKB", float64(n)/float64(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}
