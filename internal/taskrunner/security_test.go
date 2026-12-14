package taskrunner

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSecurityTasks(t *testing.T) {
	isolateGitEnvironment(t)
	repo := filepath.Join(t.TempDir(), "repository with spaces")
	nested := filepath.Join(repo, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	init := exec.Command("git", "init", "--quiet", repo)
	if output, err := init.CombinedOutput(); err != nil {
		t.Fatalf("initialize repository: %v\n%s", err, output)
	}

	fakeDir := t.TempDir()
	source := filepath.Join(fakeDir, "fake-go.go")
	program := `package main
import ("fmt"; "os"; "strings")
func main() {
	args := strings.Join(os.Args[1:], "|")
	if os.Getenv("GOPROXY") != "off" || os.Getenv("GOTOOLCHAIN") != "local" ||
		!strings.Contains(os.Getenv("GOFLAGS"), "-mod=readonly") ||
		!strings.Contains(os.Getenv("GOFLAGS"), "-tags=fixture") {
		fmt.Fprintln(os.Stderr, "offline environment was not preserved")
		os.Exit(91)
	}
	if strings.Contains(args, "gosec") && (os.Getenv("GOSEC_AI_PROVIDER") != "" || os.Getenv("GOSEC_AI_API_KEY") != "") {
		fmt.Fprintln(os.Stderr, "AI environment was not removed")
		os.Exit(92)
	}
	f, err := os.OpenFile(os.Getenv("FAKE_GO_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(93) }
	if _, err := fmt.Fprintln(f, args); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(94) }
	if err := f.Close(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(95) }
	if strings.HasPrefix(args, "vet|") && os.Getenv("FAKE_VET_FAIL") == "1" { os.Exit(16) }
	if strings.HasPrefix(args, "tool|") && os.Getenv("FAKE_SCANNER_FAIL") == "1" {
		fmt.Fprintln(os.Stderr, "module lookup disabled by GOPROXY=off")
		os.Exit(17)
	}
	fmt.Println(args)
}
`
	if err := os.WriteFile(source, []byte(program), 0o644); err != nil {
		t.Fatal(err)
	}
	goName := "go"
	if runtime.GOOS == "windows" {
		goName += ".exe"
	}
	build := exec.Command("go", "build", "-o", filepath.Join(fakeDir, goName), source)
	build.Env = append(os.Environ(), "GO111MODULE=off", "GOWORK=off", "GOPROXY=off", "GOFLAGS=")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fake Go command: %v\n%s", err, output)
	}
	logPath := filepath.Join(t.TempDir(), "commands")
	t.Setenv("PATH", fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GO_LOG", logPath)
	t.Setenv("GOFLAGS", "-tags=fixture")
	t.Setenv("GOPROXY", "https://example.invalid")
	t.Setenv("GOTOOLCHAIN", "auto")
	t.Setenv("GOSEC_AI_PROVIDER", "test-provider")
	t.Setenv("GOSEC_AI_API_KEY", "test-key")
	t.Chdir(nested)

	var stdout, stderr bytes.Buffer
	runner := New(&stdout)
	if err := RegisterDevelopmentTasks(runner, &stderr); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		task string
		want string
	}{
		{"lint", "vet|./...\ntool|github.com/securego/gosec/v2/cmd/gosec|./...\n"},
		{"vuln", "tool|golang.org/x/vuln/cmd/govulncheck|./...\n"},
	} {
		t.Run(tt.task, func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()
			if err := runner.Run([]string{tt.task}); err != nil {
				t.Fatalf("%s: %v; stderr = %s", tt.task, err, &stderr)
			}
			if stdout.String() != tt.want {
				t.Errorf("%s output = %q, want %q", tt.task, stdout.String(), tt.want)
			}
			t.Setenv("FAKE_SCANNER_FAIL", "1")
			err := runner.Run([]string{tt.task})
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 17 {
				t.Errorf("%s scanner failure = %v, want exit 17", tt.task, err)
			}
			if strings.Contains(err.Error(), "go mod download") {
				t.Errorf("%s scanner failure includes misleading download advice: %v", tt.task, err)
			}
		})
	}

	if err := os.Remove(logPath); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_VET_FAIL", "1")
	err := runner.Run([]string{"lint"})
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 16 {
		t.Errorf("lint vet failure = %v, want exit 16", err)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(log) != "vet|./...\n" {
		t.Errorf("commands after vet failure = %q", log)
	}
}

func TestSecurityTaskMissingModules(t *testing.T) {
	isolateGitEnvironment(t)
	repo := t.TempDir()
	init := exec.Command("git", "init", "--quiet", repo)
	if output, err := init.CombinedOutput(); err != nil {
		t.Fatalf("initialize repository: %v\n%s", err, output)
	}
	mod := "module example.com/fixture\n\ngo 1.27.5\n\n" +
		"tool golang.org/x/vuln/cmd/govulncheck\n\nrequire golang.org/x/vuln v1.11.0\n"
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte(mod), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	t.Setenv("GOMODCACHE", cache)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "")
	t.Chdir(repo)

	var stdout, stderr bytes.Buffer
	runner := New(&stdout)
	if err := RegisterDevelopmentTasks(runner, &stderr); err != nil {
		t.Fatal(err)
	}
	err := runner.Run([]string{"vuln"})
	if err == nil || stderr.Len() == 0 {
		t.Fatalf("vuln without cached modules: error = %v; stderr = %q", err, stderr.String())
	}
	if err := runner.Run([]string{"vuln", "--help"}); err != nil || !strings.Contains(stdout.String(), "go mod download") {
		t.Errorf("vuln help: error = %v; output = %q", err, stdout.String())
	}
	if _, err := os.Stat(filepath.Join(repo, "go.sum")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("vuln unexpectedly created go.sum: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cache, "golang.org", "x", "vuln@v1.11.0")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("vuln unexpectedly installed tool sources: %v", err)
	}
}
