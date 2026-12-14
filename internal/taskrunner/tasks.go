package taskrunner

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// RegisterDevelopmentTasks registers the available Go development tasks.
func RegisterDevelopmentTasks(r *Runner, stderr io.Writer) error {
	tasks := []struct {
		name        string
		description string
		program     string
		args        func([]string) []string
		repository  bool
		maxArgs     int
		checkFormat bool
	}{
		{
			name:        "version",
			description: "Show the Go version",
			program:     "go",
			args:        func(args []string) []string { return append([]string{"version"}, args...) },
			maxArgs:     -1,
		},
		{
			name:        "build",
			description: "Build all packages",
			program:     "go",
			args: func(args []string) []string {
				command := append([]string{"build"}, args...)
				return append(command, "./...")
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "test",
			description: "Test all packages",
			program:     "go",
			args: func(args []string) []string {
				return append([]string{"test", "./..."}, args...)
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "coverage",
			description: "Report test coverage for each package",
			program:     "go",
			args: func(args []string) []string {
				return append([]string{"test", "-cover", "./..."}, args...)
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "race",
			description: "Run tests with race detection",
			program:     "go",
			args: func(args []string) []string {
				return append([]string{"test", "-race", "./..."}, args...)
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "bench",
			description: "Run benchmarks separately with allocation reporting",
			program:     "go",
			args: func(args []string) []string {
				return append([]string{"test", "./...", "-run", "^$", "-bench=.", "-benchmem"}, args...)
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "vet",
			description: "Vet all packages",
			program:     "go",
			args: func(args []string) []string {
				command := append([]string{"vet"}, args...)
				return append(command, "./...")
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "verify",
			description: "Verify module dependencies",
			program:     "go",
			args:        func([]string) []string { return []string{"mod", "verify"} },
			repository:  true,
		},
		{
			name:        "fmt",
			description: "Format Go files",
			program:     "gofmt",
			args:        func([]string) []string { return []string{"-w", "."} },
			repository:  true,
		},
		{
			name:        "fmt-check",
			description: "Check Go formatting without modifying files",
			program:     "gofmt",
			args:        func([]string) []string { return []string{"-l", "."} },
			repository:  true,
			checkFormat: true,
		},
	}

	for _, task := range tasks {
		err := r.Register(Task{
			Name:        task.name,
			Description: task.description,
			MaxArgs:     task.maxArgs,
			Run: func(args []string) error {
				var dir string
				if task.repository {
					var err error
					dir, err = repositoryRoot(stderr)
					if err != nil {
						return err
					}
				}
				command := task.args(args)
				cmd := exec.Command(task.program, command...)
				cmd.Dir = dir
				cmd.Stdin = os.Stdin
				cmd.Stdout = r.out
				cmd.Stderr = stderr
				var unformatted bytes.Buffer
				if task.checkFormat {
					if r.out == nil {
						return errors.New("format check output writer is nil")
					}
					cmd.Stdout = io.MultiWriter(r.out, &unformatted)
				}
				if err := cmd.Run(); err != nil {
					return fmt.Errorf("run %s: %w", task.program, err)
				}
				if task.checkFormat && unformatted.Len() != 0 {
					return errors.New("Go files need formatting; run the fmt task")
				}
				return nil
			},
		})
		if err != nil {
			return fmt.Errorf("register development task %q: %w", task.name, err)
		}
	}
	if err := r.Register(Task{
		Name:        "check",
		Description: "Run standard non-mutating checks",
		Run: func([]string) error {
			for _, name := range []string{"fmt-check", "build", "test", "vet", "verify"} {
				if err := r.Run([]string{name}); err != nil {
					return err
				}
			}
			return nil
		},
	}); err != nil {
		return fmt.Errorf("register development task %q: %w", "check", err)
	}
	return nil
}

func repositoryRoot(stderr io.Writer) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Stderr = stderr
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}
	root := strings.TrimSuffix(strings.TrimSuffix(string(output), "\n"), "\r")
	if root == "" {
		return "", fmt.Errorf("resolve repository root: git returned an empty path")
	}
	return root, nil
}
