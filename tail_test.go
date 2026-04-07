package main_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTail(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		stdin string
	}{
		// --- existing / passing ---
		{
			name: "default 10 lines from file",
			args: []string{testdataPath("twenty.txt")},
		},
		{
			name: "n 5 from file",
			args: []string{"-n", "5", testdataPath("twenty.txt")},
		},
		{
			name: "n 3 from stdin",
			args: []string{"-n", "3"},
			stdin: "a\nb\nc\nd\ne\n",
		},
		{
			name: "file shorter than default",
			args: []string{testdataPath("short.txt")},
		},
		{
			name: "n 1",
			args: []string{"-n", "1", testdataPath("twenty.txt")},
		},
		{
			name: "multiple files",
			args: []string{testdataPath("short.txt"), testdataPath("mixed.txt")},
		},
		{
			name: "multiple files with n",
			args: []string{"-n", "2", testdataPath("short.txt"), testdataPath("twenty.txt")},
		},
		{
			name:  "default from stdin",
			stdin: "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n",
		},
		{
			name:  "empty stdin",
			stdin: "",
		},
		{
			name:  "single line stdin no newline",
			args:  []string{"-n", "5"},
			stdin: "only line",
		},

		// --- shorthand -N ---
		{
			name: "shorthand -5 from file",
			args: []string{"-5", testdataPath("twenty.txt")},
		},
		{
			name: "shorthand -20 from file",
			args: []string{"-20", testdataPath("twenty.txt")},
		},
		{
			name:  "shorthand -3 from stdin",
			args:  []string{"-3"},
			stdin: "a\nb\nc\nd\ne\n",
		},
		{
			name: "shorthand -1 from file",
			args: []string{"-1", testdataPath("twenty.txt")},
		},
		{
			name: "shorthand -2 multiple files",
			args: []string{"-2", testdataPath("short.txt"), testdataPath("twenty.txt")},
		},

		// --- -n +N (start from line N) ---
		{
			name: "n +5 from file",
			args: []string{"-n", "+5", testdataPath("twenty.txt")},
		},
		{
			name: "n +1 from file (all lines)",
			args: []string{"-n", "+1", testdataPath("twenty.txt")},
		},
		{
			name: "n +18 from file (last few lines)",
			args: []string{"-n", "+18", testdataPath("twenty.txt")},
		},
		{
			name:  "n +3 from stdin",
			args:  []string{"-n", "+3"},
			stdin: "a\nb\nc\nd\ne\n",
		},
		{
			name: "n +100 beyond file length",
			args: []string{"-n", "+100", testdataPath("short.txt")},
		},
		{
			name: "n +1 multiple files",
			args: []string{"-n", "+2", testdataPath("short.txt"), testdataPath("twenty.txt")},
		},

		// --- -c N (byte count) ---
		{
			name: "c 10 bytes from file",
			args: []string{"-c", "10", testdataPath("twenty.txt")},
		},
		{
			name:  "c 5 bytes from stdin",
			args:  []string{"-c", "5"},
			stdin: "hello world\n",
		},
		{
			name: "c larger than file",
			args: []string{"-c", "99999", testdataPath("short.txt")},
		},
		{
			name: "c 0 bytes",
			args: []string{"-c", "0", testdataPath("short.txt")},
		},
		{
			name: "c multiple files",
			args: []string{"-c", "10", testdataPath("short.txt"), testdataPath("twenty.txt")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sysResult, eishResult cmdResult
			if tt.stdin != "" || len(tt.args) == 0 {
				sysResult = runWithStdin(sysCmd("tail", tt.args...), tt.stdin)
				eishResult = runWithStdin(eishCmd(t, "tail", tt.args...), tt.stdin)
			} else {
				sysResult = run(sysCmd("tail", tt.args...))
				eishResult = run(eishCmd(t, "tail", tt.args...))
			}
			assert.Equal(t, sysResult.stdout, eishResult.stdout, "stdout mismatch")
			assert.Equal(t, sysResult.exitCode, eishResult.exitCode, "exit code mismatch")
		})
	}
}
