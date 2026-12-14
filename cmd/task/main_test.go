package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/JacobBananalDev/gophinq/internal/taskrunner"
)

func TestCLI(t *testing.T) {
	name := "task"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	tests := []struct {
		name       string
		args       []string
		wantExit   int
		wantStdout string
		wantStderr string
		wantTasks  bool
	}{
		{name: "no arguments", wantStdout: "Available tasks:", wantTasks: true},
		{name: "help", args: []string{"help"}, wantStdout: "Available tasks:", wantTasks: true},
		{name: "version", args: []string{"version"}, wantStdout: "go version "},
		{name: "unknown task", args: []string{"unknown"}, wantExit: 2, wantStderr: `unknown task "unknown"`},
		{name: "invalid arguments", args: []string{"help", "extra"}, wantExit: 2, wantStderr: `task "help" received 1 arguments`},
		{name: "verify arguments", args: []string{"verify", "extra"}, wantExit: 2, wantStderr: `task "verify" received 1 arguments`},
		{name: "format check arguments", args: []string{"fmt-check", "-w"}, wantExit: 2, wantStderr: `task "fmt-check" received 1 arguments`},
		{name: "check arguments", args: []string{"check", "extra"}, wantExit: 2, wantStderr: `task "check" received 1 arguments`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binary, tt.args...)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			gotExit := 0
			if err != nil {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("run CLI: %v", err)
				}
				gotExit = exitErr.ExitCode()
			}
			if gotExit != tt.wantExit {
				t.Errorf("exit code = %d, want %d; stderr: %s", gotExit, tt.wantExit, &stderr)
			}
			if tt.wantStdout == "" && stdout.Len() != 0 || tt.wantStdout != "" && !strings.Contains(stdout.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want %q", stdout.String(), tt.wantStdout)
			}
			if tt.wantStderr == "" && stderr.Len() != 0 || tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.wantStderr)
			}
			if tt.wantTasks {
				for _, name := range []string{"bench", "build", "check", "coverage", "fmt", "fmt-check", "race", "test", "version", "vet", "verify"} {
					if !strings.Contains(stdout.String(), "  "+name+"\t") {
						t.Errorf("help does not list task %q: %q", name, stdout.String())
					}
				}
			}
		})
	}
}

func TestExitCode(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestExitCodeHelper$")
	cmd.Env = append(os.Environ(), "GOPHINQ_TEST_EXIT_HELPER=1")
	processErr := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(processErr, &exitErr) || exitErr.ExitCode() != 23 {
		t.Fatalf("helper error = %v, want exit code 23", processErr)
	}

	for _, tt := range []struct {
		name string
		err  error
		want int
	}{
		{name: "usage", err: fmt.Errorf("wrapped: %w", taskrunner.ErrUsage), want: 2},
		{name: "process failure", err: fmt.Errorf("wrapped: %w", processErr), want: 23},
		{name: "other failure", err: errors.New("failure"), want: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.err); got != tt.want {
				t.Errorf("exitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRunReportsHelpFailure(t *testing.T) {
	var stderr bytes.Buffer
	if got := run(nil, nil, &stderr); got != 1 {
		t.Errorf("run() exit code = %d, want 1", got)
	}
	if !strings.Contains(stderr.String(), "help output writer is nil") {
		t.Errorf("stderr = %q, want help output error", stderr.String())
	}
}

func TestExitCodeHelper(t *testing.T) {
	if os.Getenv("GOPHINQ_TEST_EXIT_HELPER") == "1" {
		os.Exit(23)
	}
}
