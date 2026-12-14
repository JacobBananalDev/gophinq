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
		usage       string
		details     string
		program     string
		args        func([]string) []string
		repository  bool
		maxArgs     int
	}{
		{
			name:        "version",
			description: "Show the Go version",
			usage:       "version [go version arguments]",
			program:     "go",
			args:        func(args []string) []string { return append([]string{"version"}, args...) },
			maxArgs:     -1,
		},
		{
			name:        "build",
			description: "Build all packages",
			usage:       "build [go build flags]",
			program:     "go",
			args: func(args []string) []string {
				command := append([]string{"build"}, args...)
				return append(command, "./...")
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "unit-test",
			description: "Run unit tests for all packages",
			usage:       "unit-test [go test flags]",
			program:     "go",
			args: func(args []string) []string {
				return append([]string{"test", "./..."}, args...)
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "race",
			description: "Run tests with race detection",
			usage:       "race [go test flags]",
			details:     "Requires a supported platform and, where required, CGO and a C compiler.",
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
			usage:       "bench [go test flags]",
			details:     "Runs go test ./... -run ^$ -bench=. -benchmem.\nNormal tests are skipped by default; try -benchtime=1x for a quick run.",
			program:     "go",
			args: func(args []string) []string {
				return append([]string{"test", "./...", "-run", "^$", "-bench=.", "-benchmem"}, args...)
			},
			repository: true,
			maxArgs:    -1,
		},
		{
			name:        "fmt",
			description: "Format Go files",
			details:     "Runs gofmt -w . and modifies Go files.",
			program:     "gofmt",
			args:        func([]string) []string { return []string{"-w", "."} },
			repository:  true,
		},
	}

	for _, task := range tasks {
		err := r.Register(Task{
			Name:        task.name,
			Description: task.description,
			Usage:       task.usage,
			Details:     task.details,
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
				cmd := exec.Command(task.program, command...) // #nosec G204 -- Executables are fixed; flags come from the trusted local CLI.
				cmd.Dir = dir
				return r.runCommand(cmd, stderr)
			},
		})
		if err != nil {
			return fmt.Errorf("register development task %q: %w", task.name, err)
		}
	}
	for _, task := range []struct {
		name        string
		description string
		details     string
		tool        string
	}{
		{name: "lint", description: "Run Go vet and security analysis", details: "Runs go vet and gosec. Run go mod download first to prepare tool dependencies.", tool: "github.com/securego/gosec/v2/cmd/gosec"},
		{name: "vuln", description: "Check for known Go vulnerabilities", details: "Runs govulncheck. Run go mod download first to prepare tool dependencies.", tool: "golang.org/x/vuln/cmd/govulncheck"},
	} {
		err := r.Register(Task{
			Name:        task.name,
			Description: task.description,
			Details:     task.details,
			Run: func([]string) error {
				root, err := repositoryRoot(stderr)
				if err != nil {
					return err
				}
				env := securityEnvironment(os.Environ(), task.name == "lint")
				if task.name == "lint" {
					vet := exec.Command("go", "vet", "./...")
					vet.Dir = root
					vet.Env = env
					if err := r.runCommand(vet, stderr); err != nil {
						return err
					}
				}
				cmd := exec.Command("go", "tool", task.tool, "./...") // #nosec G204 -- Tool paths come from the fixed task registry.
				cmd.Dir = root
				cmd.Env = env
				if err := r.runCommand(cmd, stderr); err != nil {
					return err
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

func (r *Runner) runCommand(cmd *exec.Cmd, stderr io.Writer) error {
	cmd.Stdin = os.Stdin
	cmd.Stdout = r.out
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run %s: %w", cmd.Path, err)
	}
	return nil
}

func securityEnvironment(env []string, stripGosecAI bool) []string {
	filtered := make([]string, 0, len(env)+3)
	var flags string
	for _, entry := range env {
		name, value, _ := strings.Cut(entry, "=")
		name = strings.ToUpper(name)
		if stripGosecAI && strings.HasPrefix(name, "GOSEC_AI_") {
			continue
		}
		switch name {
		case "GOFLAGS":
			flags = value
		case "GOPROXY", "GOTOOLCHAIN":
		default:
			filtered = append(filtered, entry)
		}
	}
	return append(filtered, "GOPROXY=off", "GOTOOLCHAIN=local", "GOFLAGS="+strings.TrimSpace(flags+" -mod=readonly"))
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
