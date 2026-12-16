package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHelpListsOnlyFiveCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d stderr = %s", code, stderr.String())
	}
	output := stdout.String() + stderr.String()
	if !strings.Contains(output, "agore-skill") {
		t.Errorf("help output = %q", output)
	}
	for _, command := range []string{"init", "create", "inspect", "lint", "release"} {
		if !strings.Contains(output, command) {
			t.Errorf("help missing %q", command)
		}
	}
	for _, forbidden := range []string{"eval ", "completion", " evaluates "} {
		if strings.Contains(output, forbidden) {
			t.Errorf("help contains forbidden %q:\n%s", forbidden, output)
		}
	}
	if strings.Contains(output, "\x1b[") {
		t.Errorf("non-TTY help contains ANSI: %q", output)
	}
}

func TestRunVersion(t *testing.T) {
	original := version
	t.Cleanup(func() { version = original })
	for _, tc := range []struct{ set, want string }{{"dev", "dev"}, {"0.2.0", "0.2.0"}} {
		version = tc.set
		var stdout, stderr bytes.Buffer
		if code := run([]string{"--version"}, &stdout, &stderr); code != 0 {
			t.Fatalf("version exit = %d", code)
		}
		if !strings.Contains(stdout.String()+stderr.String(), tc.want) {
			t.Errorf("version output = %q want %q", stdout.String()+stderr.String(), tc.want)
		}
	}
}

func TestRunFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"not-a-command"}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d", code)
	}
}
