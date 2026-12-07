package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	output := stdout.String() + stderr.String()
	if !strings.Contains(output, "agore-skill") || !strings.Contains(output, "release") {
		t.Errorf("help output = %q", output)
	}
}

func TestRunVersionDefault(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	output := stdout.String() + stderr.String()
	if !strings.Contains(output, version) {
		t.Errorf("version output = %q, want it to contain %q", output, version)
	}
	if !strings.Contains(output, "dev") {
		t.Errorf("version output = %q, want the local default %q", output, "dev")
	}
}

func TestRunVersionInjected(t *testing.T) {
	original := version
	version = "0.2.0"
	t.Cleanup(func() { version = original })

	var stdout, stderr bytes.Buffer
	if code := run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	output := stdout.String() + stderr.String()
	if !strings.Contains(output, "0.2.0") {
		t.Errorf("version output = %q, want it to contain %q", output, "0.2.0")
	}
}

func TestRunHelpListsCommands(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	output := stdout.String() + stderr.String()
	for _, command := range []string{"init", "create", "inspect", "lint", "eval", "release", "help"} {
		if !strings.Contains(output, command) {
			t.Errorf("help output does not list %q", command)
		}
	}
}

func TestRunFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"not-a-command"}, &stdout, &stderr); code != 1 {
		t.Fatalf("exit code = %d", code)
	}
}
