package main

import "testing"

func TestRealMainRefusesPathArguments(t *testing.T) {
	t.Parallel()
	for _, cmd := range []string{cmdFix, "check"} {
		got := realMain([]string{cmd, "pkg/file.go"})
		if got != exitUsage {
			t.Fatalf("%s with a path: got exit %d, want %d; a path it would ignore must be refused", cmd, got, exitUsage)
		}
	}
}
