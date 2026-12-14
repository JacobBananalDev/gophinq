package taskrunner

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDevelopmentTasks(t *testing.T) {
	isolateGitEnvironment(t)
	repo := filepath.Join(t.TempDir(), "repository with spaces")
	nested := filepath.Join(repo, "nested directory")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "internal", "tool"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "init", "--quiet", repo)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("initialize repository: %v\n%s", err, output)
	}
	for name, content := range map[string]string{
		"go.mod":                     "module example.com/fixture\n\ngo 1.22\n",
		"fixture.go":                 "package fixture\nfunc Value() int { return 1 }\n",
		"fixture_test.go":            "package fixture\nimport \"testing\"\nfunc TestValue(t *testing.T) { Value() }\nfunc TestFailure(t *testing.T) { t.Fatal(\"intentional failure\") }\nfunc BenchmarkValue(b *testing.B) { for i := 0; i < b.N; i++ { Value() } }\n",
		"internal/tool/tool.go":      "package tool\nfunc Value() int { return 2 }\n",
		"internal/tool/tool_test.go": "package tool\nimport \"testing\"\nfunc TestValue(t *testing.T) { Value() }\n",
	} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")
	t.Chdir(nested)

	var stdout, stderr bytes.Buffer
	runner := New(&stdout)
	if err := RegisterDevelopmentTasks(runner, &stderr); err != nil {
		t.Fatal(err)
	}

	if err := runner.Run([]string{"version"}); err != nil {
		t.Fatalf("version: %v; stderr: %s", err, &stderr)
	}
	if !strings.HasPrefix(stdout.String(), "go version ") {
		t.Errorf("version output = %q", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()

	if err := runner.Run([]string{"build"}); err != nil {
		t.Fatalf("build from nested directory: %v; stderr: %s", err, &stderr)
	}
	err := runner.Run([]string{"build", "-not-a-real-flag"})
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || !strings.Contains(stderr.String(), "not-a-real-flag") {
		t.Fatalf("build with invalid flag: error = %v; stderr: %s", err, &stderr)
	}
	stdout.Reset()
	stderr.Reset()

	if err := runner.Run([]string{"unit-test", "-run", "^TestValue$"}); err != nil {
		t.Fatalf("test with forwarded arguments: %v; stdout: %s; stderr: %s", err, &stdout, &stderr)
	}
	if !strings.Contains(stdout.String(), "example.com/fixture") {
		t.Errorf("test output = %q, want fixture package", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()

	if err := runner.Run([]string{"bench", "-benchtime=1x"}); err != nil {
		t.Fatalf("bench with forwarded arguments: %v; stdout: %s; stderr: %s", err, &stdout, &stderr)
	}
	if !strings.Contains(stdout.String(), "BenchmarkValue") || !strings.Contains(stdout.String(), "B/op") {
		t.Errorf("benchmark output = %q, want benchmark and allocation results", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()

	t.Run("race requires supported environment", func(t *testing.T) {
		t.Setenv("CGO_ENABLED", "0")
		err := runner.Run([]string{"race", "-run", "^TestValue$"})
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || stderr.Len() == 0 {
			t.Errorf("race without cgo: error = %v; stderr = %q", err, stderr.String())
		}
	})
	stdout.Reset()
	stderr.Reset()

	err = runner.Run([]string{"unit-test"})
	if !errors.As(err, &exitErr) || exitErr.ExitCode() == 0 {
		t.Fatalf("failing test error = %v, want subprocess failure", err)
	}
	if !strings.Contains(stdout.String(), "intentional failure") {
		t.Errorf("failing test output = %q, want failure details", stdout.String())
	}
}

func TestDevelopmentTaskOutsideRepository(t *testing.T) {
	isolateGitEnvironment(t)
	t.Chdir(t.TempDir())
	var stderr bytes.Buffer
	runner := New(&bytes.Buffer{})
	if err := RegisterDevelopmentTasks(runner, &stderr); err != nil {
		t.Fatal(err)
	}
	err := runner.Run([]string{"build"})
	if err == nil || !strings.Contains(err.Error(), "resolve repository root") || stderr.Len() == 0 {
		t.Errorf("build outside repository: error = %v; stderr = %q", err, stderr.String())
	}
}

func TestDevelopmentTaskHelp(t *testing.T) {
	var out bytes.Buffer
	runner := New(&out)
	if err := RegisterDevelopmentTasks(runner, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for name, task := range runner.tasks {
		task.Run = func([]string) error {
			t.Errorf("task %q ran while displaying help", name)
			return nil
		}
		runner.tasks[name] = task
	}
	for name, task := range runner.tasks {
		out.Reset()
		if err := runner.Run([]string{name, "--help"}); err != nil {
			t.Errorf("help for %q: %v", name, err)
		}
		if !strings.Contains(out.String(), task.Description) {
			t.Errorf("help for %q missing description: %q", name, out.String())
		}
	}
}

func TestRemovedTasks(t *testing.T) {
	runner := New(&bytes.Buffer{})
	if err := RegisterDevelopmentTasks(runner, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"test", "coverage", "fmt-check", "vet", "verify", "check", "check-all",
		"security", "gosec", "tools-install", "setup", "hooks-install", "hooks-uninstall",
	} {
		if err := runner.Run([]string{name}); !errors.Is(err, ErrUsage) {
			t.Errorf("removed task %q: error = %v, want usage error", name, err)
		}
	}
}

func TestFormattingTasks(t *testing.T) {
	isolateGitEnvironment(t)
	repo := filepath.Join(t.TempDir(), "repository with spaces")
	nested := filepath.Join(repo, "nested directory")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "init", "--quiet", repo)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("initialize repository: %v\n%s", err, output)
	}
	path := filepath.Join(repo, "unformatted.go")
	original := []byte("package fixture\nfunc Value() int{return 1}\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(nested)

	var stdout, stderr bytes.Buffer
	runner := New(&stdout)
	if err := RegisterDevelopmentTasks(runner, &stderr); err != nil {
		t.Fatal(err)
	}

	if err := runner.Run([]string{"fmt"}); err != nil {
		t.Fatalf("fmt: %v; stderr: %s", err, &stderr)
	}
	formatted, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(formatted, original) {
		t.Error("fmt did not format the source")
	}
	if err := os.WriteFile(path, []byte("package\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	err = runner.Run([]string{"fmt"})
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || stderr.Len() == 0 {
		t.Errorf("fmt with invalid source: error = %v; stderr = %q", err, stderr.String())
	}
}

func isolateGitEnvironment(t *testing.T) {
	t.Helper()
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "GIT_") {
			t.Setenv(name, "")
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestDevelopmentTaskRegistrationFailure(t *testing.T) {
	runner := New(&bytes.Buffer{})
	if err := runner.Register(Task{
		Name: "version", Description: "Existing task",
		Run: func([]string) error { return nil },
	}); err != nil {
		t.Fatal(err)
	}
	if err := RegisterDevelopmentTasks(runner, &bytes.Buffer{}); err == nil {
		t.Error("RegisterDevelopmentTasks() accepted a duplicate task")
	}
}
