package taskrunner

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSnapshotRejectsEscapingSymlink(t *testing.T) {
	data := "object blob 7\n../evil\n"
	entry := indexEntry{mode: "120000", object: "object", path: "link"}
	err := readIndexObjects(bufio.NewReader(strings.NewReader(data)), t.TempDir(), []indexEntry{entry})
	if err == nil || !strings.Contains(err.Error(), "outside") {
		t.Errorf("escaping symlink: %v", err)
	}
}

func hookRepository(t *testing.T) string {
	t.Helper()
	isolateGitEnvironment(t)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "empty-git-config"))
	t.Setenv("GOPHINQ_HOOK_ACTIVE", "")
	repo := filepath.Join(t.TempDir(), "repository with spaces")
	if err := os.MkdirAll(filepath.Join(repo, ".hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitForHookTest(t, repo, "init", "--quiet")
	for _, name := range []string{"pre-commit", "post-commit", "post-checkout"} {
		if err := os.WriteFile(filepath.Join(repo, ".hooks", name), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(repo)
	return repo
}

func gitForHookTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestHookInstallation(t *testing.T) {
	repo := hookRepository(t)
	var out, stderr bytes.Buffer
	if err := RunHooks([]string{"install"}, &out, &stderr); err != nil {
		t.Fatalf("install: %v; stderr: %s", err, &stderr)
	}
	if got := gitForHookTest(t, repo, "config", "--local", "--get", "core.hooksPath"); got != ".hooks" {
		t.Fatalf("hooksPath = %q", got)
	}
	if err := RunHooks([]string{"install"}, &out, &stderr); err != nil {
		t.Fatalf("reinstall: %v", err)
	}
	if err := RunHooks([]string{"uninstall"}, &out, &stderr); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	cmd := exec.Command("git", "config", "--local", "--get", "core.hooksPath")
	cmd.Dir = repo
	if err := cmd.Run(); err == nil {
		t.Fatal("repository hook configuration remains after uninstall")
	}

	custom := filepath.Join(repo, ".git", "hooks", "pre-push")
	if err := os.WriteFile(custom, []byte("custom"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := RunHooks([]string{"install"}, &out, &stderr); err == nil || !strings.Contains(err.Error(), "existing hook") {
		t.Fatalf("install with custom hook: %v", err)
	}
	if err := os.Remove(custom); err != nil {
		t.Fatal(err)
	}
	gitForHookTest(t, repo, "config", "--local", "core.hooksPath", "custom-hooks")
	if err := RunHooks([]string{"install"}, &out, &stderr); err == nil {
		t.Fatal("installed over custom hook configuration")
	}
	if err := RunHooks([]string{"uninstall"}, &out, &stderr); err == nil {
		t.Fatal("removed custom hook configuration")
	}
	if got := gitForHookTest(t, repo, "config", "--local", "--get", "core.hooksPath"); got != "custom-hooks" {
		t.Errorf("custom hooksPath changed to %q", got)
	}
	gitForHookTest(t, repo, "config", "--local", "--unset", "core.hooksPath")
	gitForHookTest(t, repo, "config", "--global", "core.hooksPath", "global-hooks")
	if err := RunHooks([]string{"install"}, &out, &stderr); err == nil {
		t.Fatal("installed over global hook configuration")
	}
	if got := gitForHookTest(t, repo, "config", "--global", "--get", "core.hooksPath"); got != "global-hooks" {
		t.Errorf("global hooksPath changed to %q", got)
	}
	gitForHookTest(t, repo, "config", "--global", "--unset", "core.hooksPath")
	gitForHookTest(t, repo, "config", "--local", "extensions.worktreeConfig", "true")
	gitForHookTest(t, repo, "config", "--worktree", "core.hooksPath", "worktree-hooks")
	if err := RunHooks([]string{"install"}, &out, &stderr); err == nil {
		t.Fatal("installed over worktree-specific hook configuration")
	}
	if got := gitForHookTest(t, repo, "config", "--worktree", "--get", "core.hooksPath"); got != "worktree-hooks" {
		t.Errorf("worktree hooksPath changed to %q", got)
	}
}

func TestPreCommitUsesIndexSnapshot(t *testing.T) {
	repo := hookRepository(t)
	fakeDir := t.TempDir()
	source := filepath.Join(fakeDir, "main.go")
	program := `package main
import ("fmt"; "os"; "strings")
func main() {
	data, err := os.ReadFile("sample.go")
	if err != nil || string(data) != os.Getenv("EXPECTED_SOURCE") {
		fmt.Fprintln(os.Stderr, "not running against staged source")
		os.Exit(21)
	}
	if os.Getenv("GOPROXY") != "off" || os.Getenv("GOTOOLCHAIN") != "local" ||
		os.Getenv("GOWORK") != "off" || !strings.Contains(os.Getenv("GOFLAGS"), "-mod=readonly") ||
		os.Getenv("GOSEC_AI_PROVIDER") != "" || os.Getenv("GOPHINQ_HOOK_ACTIVE") != "1" {
		fmt.Fprintln(os.Stderr, "incorrect hook environment")
		os.Exit(22)
	}
	f, err := os.OpenFile(os.Getenv("HOOK_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil { os.Exit(23) }
	_, err = fmt.Fprintln(f, strings.Join(os.Args[1:], " "))
	if err != nil { os.Exit(24) }
	if f.Close() != nil { os.Exit(25) }
	if os.Args[1] == os.Getenv("FAIL_ON") { os.Exit(26) }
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
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build fake go: %v\n%s", err, out)
	}
	t.Setenv("PATH", fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GOSEC_AI_PROVIDER", "test-provider")
	log := filepath.Join(t.TempDir(), "commands")
	t.Setenv("HOOK_LOG", log)
	staged := "package sample\n\nfunc Value() int { return 1 }\n"
	t.Setenv("EXPECTED_SOURCE", staged)
	sample := filepath.Join(repo, "sample.go")
	if err := os.WriteFile(sample, []byte(staged), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".gitattributes"), []byte("*.go text eol=crlf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitForHookTest(t, repo, "add", ".gitattributes", "sample.go")
	working := "package sample\nfunc broken(){\n"
	if err := os.WriteFile(sample, []byte(working), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if err := RunHooks([]string{"pre-commit"}, &out, &stderr); err != nil {
		t.Fatalf("pre-commit: %v; stdout: %s; stderr: %s", err, &out, &stderr)
	}
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := "test ./...\nvet ./...\ntool github.com/securego/gosec/v2/cmd/gosec ./...\n"
	if string(got) != want {
		t.Errorf("commands = %q, want %q", got, want)
	}
	if got, err := os.ReadFile(sample); err != nil || string(got) != working {
		t.Errorf("working file changed: %q, %v", got, err)
	}
	if got := gitForHookTest(t, repo, "show", ":sample.go"); got != strings.TrimSpace(staged) {
		t.Errorf("staged file changed: %q", got)
	}

	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAIL_ON", "vet")
	if err := RunHooks([]string{"pre-commit"}, &out, &stderr); err == nil {
		t.Fatal("vet failure did not block pre-commit")
	}
	got, err = os.ReadFile(log)
	if err != nil || string(got) != "test ./...\nvet ./...\n" {
		t.Errorf("commands after vet failure = %q, %v", got, err)
	}
	t.Setenv("FAIL_ON", "tool")
	if err := RunHooks([]string{"pre-commit"}, &out, &stderr); err == nil {
		t.Fatal("scanner failure did not block pre-commit")
	}

	if err := os.WriteFile(sample, []byte("package sample\nfunc Value() int{return 1}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitForHookTest(t, repo, "add", "sample.go")
	if err := os.WriteFile(sample, []byte(staged), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RunHooks([]string{"pre-commit"}, &out, &stderr); err == nil || !strings.Contains(err.Error(), "formatting") {
		t.Errorf("unformatted staged file: %v", err)
	}
}

func TestPostHooks(t *testing.T) {
	sourceRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	repo := hookRepository(t)
	if err := os.WriteFile(filepath.Join(repo, "file"), []byte("content\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("GitInvokesManagedHooks", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Git hook execution is verified on POSIX; Windows requires Git for Windows")
		}
		repo := hookRepository(t)
		for _, name := range []string{
			".hooks/pre-commit", ".hooks/post-commit", ".hooks/post-checkout",
			"cmd/hooks/main.go", "internal/taskrunner/hooks.go",
			"internal/taskrunner/runner.go", "internal/taskrunner/tasks.go",
		} {
			content, err := os.ReadFile(filepath.Join(sourceRoot, filepath.FromSlash(name)))
			if err != nil {
				t.Fatal(err)
			}
			dst := filepath.Join(repo, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				t.Fatal(err)
			}
			mode := os.FileMode(0o644)
			if strings.HasPrefix(name, ".hooks/") {
				mode = 0o755
			}
			if err := os.WriteFile(dst, content, mode); err != nil {
				t.Fatal(err)
			}
		}
		for name, content := range map[string]string{
			"go.mod": "module github.com/JacobBananalDev/gophinq\n\ngo 1.27.5\n\n" +
				"tool github.com/securego/gosec/v2/cmd/gosec\n\n" +
				"require github.com/securego/gosec/v2 v2.0.0\n\n" +
				"replace github.com/securego/gosec/v2 => ./fakegosec\n",
			"fakegosec/go.mod":            "module github.com/securego/gosec/v2\n\ngo 1.27.5\n",
			"fakegosec/cmd/gosec/main.go": "package main\n\nfunc main() {}\n",
		} {
			path := filepath.Join(repo, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		var out, stderr bytes.Buffer
		if err := RunHooks([]string{"install"}, &out, &stderr); err != nil {
			t.Fatalf("install: %v; stderr: %s", err, &stderr)
		}
		gitForHookTest(t, repo, "add", ".")
		output := gitForHookTest(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-m", "hook integration")
		if !strings.Contains(output, "Commit: ") || !strings.Contains(output, "hook integration") || !strings.Contains(output, "Branch: ") {
			t.Errorf("commit output missing post-commit information: %q", output)
		}
		output = gitForHookTest(t, repo, "switch", "-c", "other")
		if !strings.Contains(output, "Branch: other") || !strings.Contains(output, "go version ") {
			t.Errorf("branch checkout output: %q", output)
		}
		output = gitForHookTest(t, repo, "checkout", "--", "go.mod")
		if output != "" {
			t.Errorf("file checkout output = %q, want none", output)
		}
	})
	gitForHookTest(t, repo, "add", "file")
	gitForHookTest(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qm", "example summary")
	var out, stderr bytes.Buffer
	if err := RunHooks([]string{"post-commit"}, &out, &stderr); err != nil {
		t.Fatalf("post-commit: %v; stderr: %s", err, &stderr)
	}
	if !strings.Contains(out.String(), "example summary") || !strings.Contains(out.String(), "Branch: ") {
		t.Errorf("post-commit output: %q", out.String())
	}
	out.Reset()
	if err := RunHooks([]string{"post-checkout", "old", "new", "0"}, &out, &stderr); err != nil || out.Len() != 0 {
		t.Errorf("file checkout: %v; output: %q", err, out.String())
	}
	if err := RunHooks([]string{"post-checkout", "old", "new", "1"}, &out, &stderr); err != nil {
		t.Fatalf("branch checkout: %v; stderr: %s", err, &stderr)
	}
	if !strings.Contains(out.String(), "Branch: ") || !strings.Contains(out.String(), "go version ") {
		t.Errorf("branch checkout output: %q", out.String())
	}
	t.Setenv("GOPHINQ_HOOK_ACTIVE", "1")
	if err := RunHooks([]string{"pre-commit"}, &out, &stderr); err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Errorf("recursive hook: %v", err)
	}
}
