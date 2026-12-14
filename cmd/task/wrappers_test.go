package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestWrappers(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "repository with spaces")
	if err := os.MkdirAll(filepath.Join(repo, "cmd", "task"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"go.mod": "module example.com/wrapper-test\n\ngo 1.22\n",
		"cmd/task/main.go": `package main
import ("encoding/json"; "fmt"; "os")
func main() {
	if err := json.NewEncoder(os.Stdout).Encode(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(os.Args) > 1 && os.Args[1] == "fail" { os.Exit(7) }
}
`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, name := range []string{"run.sh", "run.ysh", "run.ps1"} {
		source := filepath.Join("..", "..", name)
		info, err := os.Stat(source)
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && name != "run.ps1" && info.Mode().Perm()&0o111 == 0 {
			t.Fatalf("%s is not executable", name)
		}
		content, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name), content, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}

	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=local", "GOPROXY=off")
	baseline := exec.Command("go", "run", "./cmd/task", "fail", "argument with spaces")
	baseline.Dir = repo
	baseline.Env = env
	var baselineErr bytes.Buffer
	baseline.Stderr = &baselineErr
	baselineExit := commandExit(t, baseline.Run())
	if baselineExit == 0 || !strings.Contains(baselineErr.String(), "exit status 7") {
		t.Fatalf("direct go run exit = %d, stderr = %q", baselineExit, baselineErr.String())
	}

	for _, name := range []string{"run.sh", "run.ysh", "run.ps1"} {
		t.Run(name, func(t *testing.T) {
			var shell string
			switch name {
			case "run.sh", "run.ysh":
				if runtime.GOOS == "windows" {
					t.Skip("POSIX entry points target Linux and macOS")
				}
				if name == "run.ysh" {
					if _, err := exec.LookPath("ysh"); err != nil {
						t.Skip("YSH is unavailable")
					}
				}
			case "run.ps1":
				var err error
				shell, err = exec.LookPath("pwsh")
				if err != nil && runtime.GOOS == "windows" {
					shell, err = exec.LookPath("powershell")
				}
				if err != nil {
					t.Skip("PowerShell is unavailable")
				}
			}

			script := filepath.Join(repo, name)
			invoke := func(args ...string) (int, string, string) {
				t.Helper()
				var cmd *exec.Cmd
				if shell == "" {
					cmd = exec.Command(script, args...)
				} else {
					cmd = exec.Command(shell, append([]string{"-NoProfile", "-File", script}, args...)...)
				}
				cmd.Dir = t.TempDir()
				cmd.Env = append(env, "CDPATH=/nonexistent")
				var stdout, stderr bytes.Buffer
				cmd.Stdout = &stdout
				cmd.Stderr = &stderr
				code := commandExit(t, cmd.Run())
				return code, stdout.String(), stderr.String()
			}

			if shell != "" {
				version := exec.Command(shell, "-NoProfile", "-Command", "$PSVersionTable.PSVersion.ToString()")
				output, err := version.Output()
				if err != nil {
					t.Fatalf("check PowerShell version: %v", err)
				}
				var major, minor int
				if _, err := fmt.Sscanf(strings.TrimSpace(string(output)), "%d.%d", &major, &minor); err != nil {
					t.Fatalf("parse PowerShell version %q: %v", output, err)
				}
				if major < 7 || major == 7 && minor < 3 {
					code, _, stderr := invoke()
					if code == 0 || !strings.Contains(stderr, "PowerShell 7.3 or later is required") {
						t.Errorf("unsupported PowerShell: exit = %d, stderr = %q", code, stderr)
					}
					return
				}
			}

			code, stdout, stderr := invoke()
			var noArgs []string
			if err := json.Unmarshal([]byte(stdout), &noArgs); err != nil || code != 0 || len(noArgs) != 0 {
				t.Fatalf("no arguments: exit = %d, stdout = %q, stderr = %q; decode error = %v", code, stdout, stderr, err)
			}

			want := []string{"--flag", "argument with spaces", "", `quote"here`, `back\slash`}
			code, stdout, stderr = invoke(want...)
			var got []string
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("decode output: %v; stdout = %q; stderr = %q", err, stdout, stderr)
			}
			if code != 0 || !slices.Equal(got, want) {
				t.Errorf("exit = %d, args = %q, want exit 0 and args %q; stderr = %q", code, got, want, stderr)
			}

			code, stdout, stderr = invoke("fail", "argument with spaces")
			if code != baselineExit || !strings.Contains(stderr, "exit status 7") {
				t.Errorf("failure exit = %d, stdout = %q, stderr = %q; want exit %d", code, stdout, stderr, baselineExit)
			}
		})
	}
}

func commandExit(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("start command: %v", err)
	}
	return exitErr.ExitCode()
}
