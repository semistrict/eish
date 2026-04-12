package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

var (
	agentOnce     sync.Once
	agentDetected bool
)

// isLikelyCalledByAgent reports whether any ancestor process in the
// current process tree is a known AI coding agent.
func isLikelyCalledByAgent() bool {
	agentOnce.Do(func() {
		agentDetected = detectAgent()
	})
	return agentDetected
}

var knownAgents = map[string]bool{
	"claude":   true,
	"codex":    true,
	"opencode": true,
}

func detectAgent() bool {
	pid := os.Getpid()
	for range 20 {
		ppid, name := procInfo(pid)
		if ppid == 0 || ppid == pid {
			return false
		}
		if knownAgents[filepath.Base(name)] {
			return true
		}
		pid = ppid
	}
	return false
}

// procInfo returns the parent PID and command name for pid.
func procInfo(pid int) (ppid int, name string) {
	out, err := exec.Command("/bin/ps", "-o", "ppid=,comm=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0, ""
	}
	fields := strings.Fields(strings.TrimSpace(string(out)))
	if len(fields) < 2 {
		return 0, ""
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, ""
	}
	return n, strings.Join(fields[1:], " ")
}
