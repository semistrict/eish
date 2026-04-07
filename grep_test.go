package main_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func sortedLines(s string) string {
	lines := strings.Split(s, "\n")
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func TestGrep(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		stdin     string
		sortLines bool // compare sorted output (for -r where file order varies)
	}{
		// --- existing / passing ---
		{
			name: "simple match in file",
			args: []string{"hello", testdataPath("mixed.txt")},
		},
		{
			name: "no match in file",
			args: []string{"NOTFOUND", testdataPath("mixed.txt")},
		},
		{
			name: "invert match",
			args: []string{"-v", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "regex match",
			args: []string{"^[0-9]", testdataPath("mixed.txt")},
		},
		{
			name:  "match from stdin",
			args:  []string{"bar"},
			stdin: "foo\nbar\nbaz\nbar baz\n",
		},
		{
			name:  "invert from stdin",
			args:  []string{"-v", "bar"},
			stdin: "foo\nbar\nbaz\nbar baz\n",
		},
		{
			name: "multiple files",
			args: []string{"line", testdataPath("short.txt"), testdataPath("mixed.txt")},
		},
		{
			name: "multiple files no match",
			args: []string{"NOTFOUND", testdataPath("short.txt"), testdataPath("mixed.txt")},
		},
		{
			name:  "empty stdin",
			args:  []string{"something"},
			stdin: "",
		},
		{
			name: "match empty line",
			args: []string{"^$", testdataPath("mixed.txt")},
		},
		{
			name: "dot matches anything",
			args: []string{".", testdataPath("short.txt")},
		},

		// --- -E (extended regex) ---
		{
			name: "E alternation",
			args: []string{"-E", "alpha|gamma", testdataPath("short.txt")},
		},
		{
			name: "E quantifier plus",
			args: []string{"-E", "[0-9]+", testdataPath("mixed.txt")},
		},
		{
			name: "E grouping",
			args: []string{"-E", "(foo|hello) ", testdataPath("mixed.txt")},
		},
		{
			name:  "E from stdin",
			args:  []string{"-E", "^(a|c)$"},
			stdin: "a\nb\nc\nd\n",
		},

		// --- -i (case insensitive) ---
		{
			name: "i match",
			args: []string{"-i", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "i no match",
			args: []string{"-i", "NOTFOUND", testdataPath("mixed.txt")},
		},
		{
			name:  "i from stdin",
			args:  []string{"-i", "FOO"},
			stdin: "foo\nFOO\nFoo\nbar\n",
		},
		{
			name: "i with regex",
			args: []string{"-i", "^hello", testdataPath("mixed.txt")},
		},

		// --- -c (count) ---
		{
			name: "c count matches",
			args: []string{"-c", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "c count no matches",
			args: []string{"-c", "NOTFOUND", testdataPath("mixed.txt")},
		},
		{
			name: "c count multiple files",
			args: []string{"-c", "line", testdataPath("short.txt"), testdataPath("mixed.txt")},
		},
		{
			name:  "c count from stdin",
			args:  []string{"-c", "a"},
			stdin: "aaa\nbbb\nabc\n",
		},

		// --- -q (quiet) ---
		{
			name: "q match exits 0",
			args: []string{"-q", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "q no match exits 1",
			args: []string{"-q", "NOTFOUND", testdataPath("mixed.txt")},
		},
		{
			name:  "q from stdin match",
			args:  []string{"-q", "bar"},
			stdin: "foo\nbar\nbaz\n",
		},
		{
			name:  "q from stdin no match",
			args:  []string{"-q", "xyz"},
			stdin: "foo\nbar\nbaz\n",
		},

		// --- -o (only matching) ---
		{
			name: "o only matching",
			args: []string{"-o", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "o regex match",
			args: []string{"-o", "-E", "[0-9]+", testdataPath("mixed.txt")},
		},
		{
			name: "o no match",
			args: []string{"-o", "NOTFOUND", testdataPath("mixed.txt")},
		},
		{
			name:  "o from stdin",
			args:  []string{"-o", "b.r"},
			stdin: "foo bar baz\nhello\nbar none\n",
		},
		{
			name: "o multiple files",
			args: []string{"-o", "-E", "[a-z]+a", testdataPath("short.txt"), testdataPath("mixed.txt")},
		},

		// --- -n (line numbers) ---
		{
			name: "n line numbers",
			args: []string{"-n", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "n line numbers multiple files",
			args: []string{"-n", "line", testdataPath("short.txt"), testdataPath("mixed.txt")},
		},
		{
			name:  "n line numbers from stdin",
			args:  []string{"-n", "bar"},
			stdin: "foo\nbar\nbaz\nbar baz\n",
		},

		// --- -A N (after context) ---
		{
			name: "A 1 after context",
			args: []string{"-A", "1", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "A 3 after context",
			args: []string{"-A", "3", "^123", testdataPath("mixed.txt")},
		},
		{
			name:  "A 2 from stdin",
			args:  []string{"-A", "2", "bbb"},
			stdin: "aaa\nbbb\nccc\nddd\neee\n",
		},
		{
			name: "A overlapping matches",
			args: []string{"-A", "1", "line", testdataPath("mixed.txt")},
		},

		// --- -B N (before context) ---
		{
			name: "B 1 before context",
			args: []string{"-B", "1", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "B 3 before context",
			args: []string{"-B", "3", "last", testdataPath("mixed.txt")},
		},
		{
			name:  "B 2 from stdin",
			args:  []string{"-B", "2", "ddd"},
			stdin: "aaa\nbbb\nccc\nddd\neee\n",
		},

		// --- -A and -B combined ---
		{
			name: "A 1 B 1 context",
			args: []string{"-A", "1", "-B", "1", "HELLO", testdataPath("mixed.txt")},
		},
		{
			name: "B 2 A 5 context",
			args: []string{"-B", "2", "-A", "5", "^123", testdataPath("mixed.txt")},
		},
		{
			name:  "A 1 B 1 from stdin",
			args:  []string{"-A", "1", "-B", "1", "ccc"},
			stdin: "aaa\nbbb\nccc\nddd\neee\n",
		},

		// --- combined flags ---
		{
			name: "i E case insensitive extended",
			args: []string{"-i", "-E", "hello|foo", testdataPath("mixed.txt")},
		},
		{
			name: "i v invert case insensitive",
			args: []string{"-i", "-v", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "c i count case insensitive",
			args: []string{"-c", "-i", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "o E only matching extended",
			args: []string{"-o", "-E", "(hello|foo)", testdataPath("mixed.txt")},
		},
		{
			name: "n i line numbers case insensitive",
			args: []string{"-n", "-i", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "v c invert count",
			args: []string{"-v", "-c", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "A 2 i context case insensitive",
			args: []string{"-A", "2", "-i", "hello", testdataPath("mixed.txt")},
		},
		{
			name: "B 1 A 3 i E full combo",
			args: []string{"-B", "1", "-A", "3", "-i", "-E", "^hello", testdataPath("mixed.txt")},
		},

		// --- -r (recursive) ---
		{
			name:      "r recursive",
			args:      []string{"-r", "hello", testdataPath("")},
			sortLines: true,
		},
		{
			name: "r recursive no match",
			args: []string{"-r", "NOTFOUND", testdataPath("")},
		},
		{
			name:      "r recursive with i",
			args:      []string{"-r", "-i", "hello", testdataPath("")},
			sortLines: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sysResult, eishResult cmdResult
			if tt.stdin != "" {
				sysResult = runWithStdin(sysCmd("grep", tt.args...), tt.stdin)
				eishResult = runWithStdin(eishCmd(t, "grep", tt.args...), tt.stdin)
			} else {
				sysResult = run(sysCmd("grep", tt.args...))
				eishResult = run(eishCmd(t, "grep", tt.args...))
			}
			sysOut := sysResult.stdout
			eishOut := eishResult.stdout
			if tt.sortLines {
				sysOut = sortedLines(sysOut)
				eishOut = sortedLines(eishOut)
			}
			assert.Equal(t, sysOut, eishOut, "stdout mismatch")
			assert.Equal(t, sysResult.exitCode, eishResult.exitCode, "exit code mismatch")
		})
	}
}
