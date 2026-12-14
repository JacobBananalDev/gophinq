package taskrunner

import (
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
		args        func([]string) []string
		repository  bool
	}{
		{
			name:        "version",
			description: "Show the Go version",
			args:        func(args []string) []string { return append([]string{"version"}, args...) },
		},
		{
			name:        "build",
			description: "Build all packages",
			args: func(args []string) []string {
				command := append([]string{"build"}, args...)
				return append(command, "./...")
			},
			repository: true,
		},
		{
			name:        "test",
			description: "Test all packages",
			args: func(args []string) []string {
				return append([]string{"test", "./..."}, args...)
			},
			repository: true,
		},
	}

	for _, task := range tasks {
		err := r.Register(Task{
			Name:        task.name,
			Description: task.description,
			MaxArgs:     -1,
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
				cmd := exec.Command("go", command...)
				cmd.Dir = dir
				cmd.Stdin = os.Stdin
				cmd.Stdout = r.out
				cmd.Stderr = stderr
				if err := cmd.Run(); err != nil {
					return fmt.Errorf("run go %s: %w", task.name, err)
				}
				return nil
			},
		})
		if err != nil {
			return fmt.Errorf("register development task %q: %w", task.name, err)
		}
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
