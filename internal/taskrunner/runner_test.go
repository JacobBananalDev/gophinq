package taskrunner

import (
	"bytes"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestRegister(t *testing.T) {
	handler := func([]string) error { return nil }
	valid := Task{
		Name:        "example",
		Description: "Run an example task",
		MinArgs:     1,
		MaxArgs:     -1,
		Run:         handler,
	}

	tests := []struct {
		name    string
		task    Task
		wantErr bool
	}{
		{name: "valid", task: valid},
		{name: "empty name", task: Task{Name: "", Description: valid.Description, Run: handler}, wantErr: true},
		{name: "whitespace in name", task: Task{Name: "not valid", Description: valid.Description, Run: handler}, wantErr: true},
		{name: "control character in name", task: Task{Name: "not\x00valid", Description: valid.Description, Run: handler}, wantErr: true},
		{name: "option-like name", task: Task{Name: "-example", Description: valid.Description, Run: handler}, wantErr: true},
		{name: "empty description", task: Task{Name: "example", Description: " ", Run: handler}, wantErr: true},
		{name: "negative minimum", task: Task{Name: "example", Description: valid.Description, MinArgs: -1, Run: handler}, wantErr: true},
		{name: "invalid maximum", task: Task{Name: "example", Description: valid.Description, MaxArgs: -2, Run: handler}, wantErr: true},
		{name: "maximum below minimum", task: Task{Name: "example", Description: valid.Description, MinArgs: 2, MaxArgs: 1, Run: handler}, wantErr: true},
		{name: "nil handler", task: Task{Name: "example", Description: valid.Description}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := New(io.Discard)
			initialCount := len(runner.tasks)
			err := runner.Register(tt.task)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Register() error = %v, want error %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if len(runner.tasks) != initialCount {
					t.Errorf("failed registration changed the registry: %v", runner.tasks)
				}
				return
			}
			if _, ok := runner.tasks[tt.task.Name]; !ok {
				t.Errorf("registered task %q not found", tt.task.Name)
			}
		})
	}
}

func TestRunDispatchAndArguments(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		min         int
		max         int
		wantArgs    []string
		wantCalled  bool
		wantUsage   bool
		wantMessage string
	}{
		{name: "unknown task", args: []string{"unknown"}, wantUsage: true, wantMessage: "unknown task"},
		{name: "too few", args: []string{"example"}, min: 1, max: 2, wantUsage: true, wantMessage: "1 to 2"},
		{name: "too many", args: []string{"example", "one", "two", "three"}, min: 1, max: 2, wantUsage: true, wantMessage: "1 to 2"},
		{name: "fixed count", args: []string{"example", "one", "two"}, min: 1, max: 2, wantArgs: []string{"one", "two"}, wantCalled: true},
		{name: "forward flags and spaces", args: []string{"example", "--flag", "a path"}, max: -1, wantArgs: []string{"--flag", "a path"}, wantCalled: true},
		{name: "unlimited minimum", args: []string{"example"}, min: 1, max: -1, wantUsage: true, wantMessage: "at least 1"},
		{name: "exact count", args: []string{"example", "extra"}, wantUsage: true, wantMessage: "expected 0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := New(io.Discard)
			called := false
			var gotArgs []string
			err := runner.Register(Task{
				Name: "example", Description: "Example task",
				MinArgs: tt.min, MaxArgs: tt.max,
				Run: func(args []string) error {
					called = true
					gotArgs = args
					return nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			err = runner.Run(tt.args)
			if errors.Is(err, ErrUsage) != tt.wantUsage {
				t.Fatalf("Run() error = %v, want usage error %v", err, tt.wantUsage)
			}
			if err != nil && (tt.wantMessage == "" || !strings.Contains(err.Error(), tt.wantMessage)) {
				t.Errorf("Run() error = %v, want message containing %q", err, tt.wantMessage)
			}
			if called != tt.wantCalled || !slices.Equal(gotArgs, tt.wantArgs) {
				t.Errorf("handler called = %v, args = %q; want %v, %q", called, gotArgs, tt.wantCalled, tt.wantArgs)
			}
		})
	}
}

func TestRunPropagatesHandlerError(t *testing.T) {
	runner := New(io.Discard)
	wantErr := errors.New("command failed")
	if err := runner.Register(Task{
		Name: "example", Description: "Example task",
		Run: func([]string) error { return wantErr },
	}); err != nil {
		t.Fatal(err)
	}
	err := runner.Run([]string{"example"})
	if !errors.Is(err, wantErr) || !strings.Contains(err.Error(), "example") {
		t.Errorf("Run() error = %v, want wrapped task error", err)
	}
}

func TestHelp(t *testing.T) {
	var out bytes.Buffer
	runner := New(&out)
	for _, name := range []string{"zebra", "alpha"} {
		if err := runner.Register(Task{
			Name: name, Description: "Description for " + name,
			Run: func([]string) error { return nil },
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := runner.Run(nil); err != nil {
		t.Fatal(err)
	}
	want := "  GOPHINQ / DEVELOPMENT TASKS\n\n" +
		"  Usage:\n" +
		"    ./run.ysh <task> [arguments]\n" +
		"    ./run.sh <task> [arguments]\n" +
		"    .\\run.ps1 <task> [arguments]\n" +
		"    go run ./cmd/task <task> [arguments]\n\n" +
		"  Available tasks:\n" +
		"    alpha  Description for alpha\n" +
		"    zebra  Description for zebra\n\n" +
		"  Task help: ./run.ysh <task> --help\n"
	if got := out.String(); got != want {
		t.Errorf("help = %q, want %q", got, want)
	}
	out.Reset()
	if err := runner.Run([]string{"help"}); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != want {
		t.Errorf("explicit help = %q, want %q", got, want)
	}
	if err := runner.Run([]string{"help", "extra"}); !errors.Is(err, ErrUsage) {
		t.Errorf("help with arguments: error = %v, want usage error", err)
	}
	if err := runner.Register(Task{Name: "help", Description: "Replacement", Run: func([]string) error { return nil }}); err == nil {
		t.Error("Register() accepted the reserved help task")
	}
	for _, flag := range []string{"-h", "--help"} {
		out.Reset()
		if err := runner.Run([]string{flag}); err != nil || out.String() != want {
			t.Errorf("Run(%q): error = %v, output = %q", flag, err, out.String())
		}
	}
}

func TestTaskHelp(t *testing.T) {
	var out bytes.Buffer
	runner := New(&out)
	var called bool
	var gotArgs []string
	if err := runner.Register(Task{
		Name: "example", Description: "Run an example task",
		Usage: "example [flags]", Details: "More details",
		MaxArgs: -1,
		Run: func(args []string) error {
			called = true
			gotArgs = args
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}

	want := "  GOPHINQ / EXAMPLE\n\n" +
		"  Usage:\n" +
		"    ./run.ysh example [flags]\n" +
		"    ./run.sh example [flags]\n" +
		"    .\\run.ps1 example [flags]\n" +
		"    go run ./cmd/task example [flags]\n\n" +
		"  Run an example task\n\n" +
		"  More details\n\n" +
		"  All tasks: go run ./cmd/task help\n"
	for _, args := range [][]string{{"example", "-h"}, {"example", "--help"}, {"help", "example"}} {
		out.Reset()
		if err := runner.Run(args); err != nil || out.String() != want || called {
			t.Errorf("Run(%q): error = %v, called = %v, output = %q", args, err, called, out.String())
		}
	}
	args := []string{"--", "--help"}
	if err := runner.Run(append([]string{"example"}, args...)); err != nil || !called || !slices.Equal(gotArgs, args) {
		t.Errorf("forwarded arguments: error = %v, called = %v, args = %q", err, called, gotArgs)
	}
	if err := runner.Run([]string{"help", "missing"}); !errors.Is(err, ErrUsage) {
		t.Errorf("help for unknown task: error = %v, want usage error", err)
	}
}

func TestHelpColor(t *testing.T) {
	var out bytes.Buffer
	runner := New(&out)
	if err := runner.Register(Task{Name: "example", Description: "Example", Run: func([]string) error { return nil }}); err != nil {
		t.Fatal(err)
	}
	if runner.color {
		t.Fatal("buffer output unexpectedly enabled color")
	}
	runner.color = true
	if err := runner.Run(nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[1;36m") || !strings.Contains(out.String(), "\x1b[32m") {
		t.Errorf("colored help = %q, want ANSI colors", out.String())
	}
	t.Setenv("NO_COLOR", "1")
	file, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	if supportsColor(file) {
		t.Error("NO_COLOR did not disable color")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if supportsColor(file) {
		t.Error("TERM=dumb did not disable color")
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) {
	return 0, nil
}

func TestHelpWriteFailure(t *testing.T) {
	wantErr := errors.New("write failed")
	for _, tt := range []struct {
		name string
		out  io.Writer
		want error
	}{
		{name: "writer error", out: errorWriter{err: wantErr}, want: wantErr},
		{name: "short write", out: shortWriter{}, want: io.ErrShortWrite},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := New(tt.out).Run(nil)
			if !errors.Is(err, tt.want) {
				t.Errorf("Run() error = %v, want %v", err, tt.want)
			}
		})
	}
	if err := New(nil).Run(nil); err == nil {
		t.Error("Run() with nil help writer succeeded")
	}
}

func TestRegisterDuplicatePreservesOriginal(t *testing.T) {
	runner := New(io.Discard)
	original := Task{
		Name:        "example",
		Description: "Original task",
		Run:         func([]string) error { return nil },
	}
	if err := runner.Register(original); err != nil {
		t.Fatal(err)
	}

	duplicate := original
	duplicate.Description = "Replacement task"
	if err := runner.Register(duplicate); err == nil {
		t.Fatal("Register() accepted a duplicate name")
	}
	if got := runner.tasks[original.Name].Description; got != original.Description {
		t.Errorf("registered description = %q, want %q", got, original.Description)
	}
}
