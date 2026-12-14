package taskrunner

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	if err := runner.Run([]string{"vet"}); err != nil {
		t.Fatalf("vet from nested directory: %v; stderr: %s", err, &stderr)
	}
	if err := runner.Run([]string{"verify"}); err != nil {
		t.Fatalf("verify from nested directory: %v; stderr: %s", err, &stderr)
	}
	if !strings.Contains(stdout.String(), "all modules verified") {
		t.Errorf("verify output = %q, want module verification", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()

	err := runner.Run([]string{"build", "-not-a-real-flag"})
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || !strings.Contains(stderr.String(), "not-a-real-flag") {
		t.Fatalf("build with invalid flag: error = %v; stderr: %s", err, &stderr)
	}
	stdout.Reset()
	stderr.Reset()

	err = runner.Run([]string{"vet", "-not-a-real-flag"})
	if !errors.As(err, &exitErr) || !strings.Contains(stderr.String(), "not-a-real-flag") {
		t.Fatalf("vet with invalid flag: error = %v; stderr: %s", err, &stderr)
	}
	if err := runner.Run([]string{"verify", "extra"}); !errors.Is(err, ErrUsage) {
		t.Errorf("verify with arguments: error = %v, want usage error", err)
	}
	stdout.Reset()
	stderr.Reset()

	if err := runner.Run([]string{"test", "-run", "^TestValue$"}); err != nil {
		t.Fatalf("test with forwarded arguments: %v; stdout: %s; stderr: %s", err, &stdout, &stderr)
	}
	if !strings.Contains(stdout.String(), "example.com/fixture") {
		t.Errorf("test output = %q, want fixture package", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()

	if err := runner.Run([]string{"coverage", "-run", "^TestValue$"}); err != nil {
		t.Fatalf("coverage with forwarded arguments: %v; stdout: %s; stderr: %s", err, &stdout, &stderr)
	}
	covered := make(map[string]bool)
	for line := range strings.SplitSeq(stdout.String(), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "ok" && strings.Contains(line, "coverage:") {
			covered[fields[1]] = true
		}
	}
	for _, name := range []string{"example.com/fixture", "example.com/fixture/internal/tool"} {
		if !covered[name] {
			t.Errorf("coverage output does not identify %s: %q", name, stdout.String())
		}
	}
	stdout.Reset()
	stderr.Reset()

	err = runner.Run([]string{"coverage"})
	if !errors.As(err, &exitErr) || !strings.Contains(stdout.String(), "intentional failure") {
		t.Errorf("coverage with failing test: error = %v; stdout = %q", err, stdout.String())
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

	err = runner.Run([]string{"test"})
	if !errors.As(err, &exitErr) || exitErr.ExitCode() == 0 {
		t.Fatalf("failing test error = %v, want subprocess failure", err)
	}
	if !strings.Contains(stdout.String(), "intentional failure") {
		t.Errorf("failing test output = %q, want failure details", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("invalid module file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = runner.Run([]string{"verify"})
	if !errors.As(err, &exitErr) || stderr.Len() == 0 {
		t.Errorf("verify with invalid module: error = %v; stderr = %q", err, stderr.String())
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

func TestCheck(t *testing.T) {
	tests := []struct {
		name    string
		failAt  string
		wantRun []string
	}{
		{name: "success", wantRun: []string{"fmt-check", "build", "test", "vet", "verify"}},
		{name: "format failure", failAt: "fmt-check", wantRun: []string{"fmt-check"}},
		{name: "test failure", failAt: "test", wantRun: []string{"fmt-check", "build", "test"}},
		{name: "verification failure", failAt: "verify", wantRun: []string{"fmt-check", "build", "test", "vet", "verify"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := New(&bytes.Buffer{})
			if err := RegisterDevelopmentTasks(runner, &bytes.Buffer{}); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"security", "gosec", "vuln"} {
				if err := runner.Register(Task{
					Name: name, Description: "Security task",
					Run: func([]string) error { return nil },
				}); err != nil {
					t.Fatal(err)
				}
			}
			failure := errors.New("check failed")
			var called []string
			for name, task := range runner.tasks {
				if name == "check" {
					continue
				}
				task.Run = func([]string) error {
					called = append(called, name)
					if name == tt.failAt {
						return failure
					}
					return nil
				}
				runner.tasks[name] = task
			}

			if err := runner.Run([]string{"check", "extra"}); !errors.Is(err, ErrUsage) {
				t.Errorf("check with arguments: error = %v, want usage error", err)
			}
			if len(called) != 0 {
				t.Fatalf("check with arguments ran tasks: %v", called)
			}
			err := runner.Run([]string{"check"})
			if tt.failAt == "" && err != nil || tt.failAt != "" && !errors.Is(err, failure) {
				t.Errorf("check error = %v, failure at %q", err, tt.failAt)
			}
			if !slices.Equal(called, tt.wantRun) {
				t.Errorf("check ran %v, want %v", called, tt.wantRun)
			}
		})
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

	err := runner.Run([]string{"fmt-check"})
	if err == nil || !strings.Contains(stdout.String(), "unformatted.go") {
		t.Fatalf("fmt-check: error = %v; stdout = %q", err, stdout.String())
	}
	if err := runner.Run([]string{"fmt-check", "-w"}); !errors.Is(err, ErrUsage) {
		t.Errorf("fmt-check with arguments: error = %v, want usage error", err)
	}
	afterCheck, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(afterCheck, original) {
		t.Errorf("fmt-check changed the source: %q", afterCheck)
	}

	writeErr := errors.New("output failed")
	runner.out = errorWriter{err: writeErr}
	if err := runner.Run([]string{"fmt-check"}); !errors.Is(err, writeErr) {
		t.Errorf("fmt-check with failing writer: error = %v, want %v", err, writeErr)
	}
	runner.out = &stdout
	stdout.Reset()
	stderr.Reset()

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
	if err := runner.Run([]string{"fmt-check"}); err != nil {
		t.Fatalf("fmt-check after fmt: %v; stderr: %s", err, &stderr)
	}

	if err := os.WriteFile(path, []byte("package\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	err = runner.Run([]string{"fmt-check"})
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || stderr.Len() == 0 {
		t.Errorf("fmt-check with invalid source: error = %v; stderr = %q", err, stderr.String())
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
